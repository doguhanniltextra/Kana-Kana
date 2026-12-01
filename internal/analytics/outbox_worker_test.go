package analytics

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockOutboxStore struct {
	events    []OutboxEvent
	processed map[uuid.UUID]bool
	lastLimit int
}

func newMockOutboxStore(events ...OutboxEvent) *mockOutboxStore {
	return &mockOutboxStore{
		events:    events,
		processed: make(map[uuid.UUID]bool),
	}
}

func (m *mockOutboxStore) ClaimAndProcess(ctx context.Context, limit int, fn func(context.Context, []OutboxEvent) error) (int, error) {
	m.lastLimit = limit
	var pending []OutboxEvent
	for _, ev := range m.events {
		if m.processed[ev.ID] {
			continue
		}
		pending = append(pending, ev)
		if len(pending) >= limit {
			break
		}
	}
	if len(pending) == 0 {
		return 0, nil
	}
	if err := fn(ctx, pending); err != nil {
		return 0, err
	}
	for _, ev := range pending {
		m.processed[ev.ID] = true
	}
	return len(pending), nil
}

func TestOutboxWorker_ProcessBatch_SuccessAndUnregistered(t *testing.T) {
	ev1 := OutboxEvent{ID: uuid.New(), EventType: "review.completed", Payload: []byte(`{"rating":3}`)}
	ev2 := OutboxEvent{ID: uuid.New(), EventType: "unknown.event", Payload: []byte(`{}`)}
	store := newMockOutboxStore(ev1, ev2)

	worker := NewOutboxWorker(store, 0, 50, nil)
	var handled []uuid.UUID
	worker.RegisterHandler("review.completed", func(_ context.Context, ev OutboxEvent) error {
		handled = append(handled, ev.ID)
		return nil
	})

	count, err := worker.ProcessBatch(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 2, count)
	assert.Equal(t, 50, store.lastLimit)
	assert.Equal(t, []uuid.UUID{ev1.ID}, handled)
	assert.True(t, store.processed[ev1.ID])
	assert.True(t, store.processed[ev2.ID])

	// Second pass finds nothing pending.
	count, err = worker.ProcessBatch(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

func TestOutboxWorker_ProcessBatch_HandlerErrorLeavesUnprocessed(t *testing.T) {
	ev := OutboxEvent{ID: uuid.New(), EventType: "review.completed"}
	store := newMockOutboxStore(ev)
	worker := NewOutboxWorker(store, 0, 10, nil)

	wantErr := errors.New("downstream failure")
	worker.RegisterHandler("review.completed", func(_ context.Context, _ OutboxEvent) error {
		return wantErr
	})

	count, err := worker.ProcessBatch(context.Background())
	require.ErrorIs(t, err, wantErr)
	assert.Equal(t, 0, count)
	assert.False(t, store.processed[ev.ID])
}

func TestOutboxWorker_Run_RespectsContextCancel(t *testing.T) {
	ev := OutboxEvent{ID: uuid.New(), EventType: "review.completed"}
	store := newMockOutboxStore(ev)
	worker := NewOutboxWorker(store, 10*time.Millisecond, 10, nil)

	called := make(chan struct{}, 1)
	worker.RegisterHandler("review.completed", func(_ context.Context, _ OutboxEvent) error {
		select {
		case called <- struct{}{}:
		default:
		}
		return nil
	})

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- worker.Run(ctx)
	}()

	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for outbox worker tick")
	}

	cancel()
	err := <-errCh
	assert.ErrorIs(t, err, context.Canceled)
}
