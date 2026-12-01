package analytics

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultPollInterval = 5 * time.Second
	defaultBatchSize    = 100
)

// OutboxEvent represents one unpublished event row in the outbox table.
type OutboxEvent struct {
	ID        uuid.UUID
	EventType string
	Payload   []byte
	CreatedAt time.Time
}

// EventHandler processes a single outbox event. Returning an error aborts marking the batch processed.
type EventHandler func(ctx context.Context, event OutboxEvent) error

// OutboxStore abstracts fetching and marking a batch of unprocessed outbox events atomically.
type OutboxStore interface {
	ClaimAndProcess(ctx context.Context, limit int, fn func(context.Context, []OutboxEvent) error) (int, error)
}

// PostgresOutboxStore implements OutboxStore using FOR UPDATE SKIP LOCKED inside a transaction.
type PostgresOutboxStore struct {
	pool *pgxpool.Pool
}

// NewPostgresOutboxStore creates a PostgresOutboxStore.
func NewPostgresOutboxStore(pool *pgxpool.Pool) *PostgresOutboxStore {
	return &PostgresOutboxStore{pool: pool}
}

// ClaimAndProcess locks up to limit unprocessed events, passes them to fn, and marks them processed on success.
func (s *PostgresOutboxStore) ClaimAndProcess(ctx context.Context, limit int, fn func(context.Context, []OutboxEvent) error) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin outbox tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	const selectQuery = `
		SELECT id, event_type, payload, created_at
		FROM outbox
		WHERE processed = false
		ORDER BY created_at ASC
		LIMIT $1
		FOR UPDATE SKIP LOCKED
	`
	rows, err := tx.Query(ctx, selectQuery, limit)
	if err != nil {
		return 0, fmt.Errorf("query outbox: %w", err)
	}

	var events []OutboxEvent
	for rows.Next() {
		var ev OutboxEvent
		if err := rows.Scan(&ev.ID, &ev.EventType, &ev.Payload, &ev.CreatedAt); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scan outbox event: %w", err)
		}
		events = append(events, ev)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, fmt.Errorf("iterate outbox rows: %w", err)
	}
	rows.Close()

	if len(events) == 0 {
		return 0, nil
	}

	if err := fn(ctx, events); err != nil {
		return 0, err
	}

	ids := make([]uuid.UUID, len(events))
	for i, ev := range events {
		ids[i] = ev.ID
	}

	const updateQuery = `
		UPDATE outbox
		SET processed = true, processed_at = NOW()
		WHERE id = ANY($1)
	`
	if _, err := tx.Exec(ctx, updateQuery, ids); err != nil {
		return 0, fmt.Errorf("mark outbox processed: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit outbox tx: %w", err)
	}
	return len(events), nil
}

// OutboxWorker polls the outbox table and dispatches events to registered handlers.
type OutboxWorker struct {
	store        OutboxStore
	pollInterval time.Duration
	batchSize    int
	handlers     map[string]EventHandler
	logger       *slog.Logger
}

// NewOutboxWorker creates an OutboxWorker backed by the given OutboxStore.
func NewOutboxWorker(store OutboxStore, pollInterval time.Duration, batchSize int, logger *slog.Logger) *OutboxWorker {
	if pollInterval <= 0 {
		pollInterval = defaultPollInterval
	}
	if batchSize <= 0 {
		batchSize = defaultBatchSize
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &OutboxWorker{
		store:        store,
		pollInterval: pollInterval,
		batchSize:    batchSize,
		handlers:     make(map[string]EventHandler),
		logger:       logger,
	}
}

// RegisterHandler associates an event type with a handler function.
func (w *OutboxWorker) RegisterHandler(eventType string, h EventHandler) {
	if h == nil {
		return
	}
	w.handlers[eventType] = h
}

// Run polls for outbox events until ctx is canceled.
func (w *OutboxWorker) Run(ctx context.Context) error {
	if w.store == nil {
		return fmt.Errorf("outbox worker requires store")
	}

	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if _, err := w.ProcessBatch(ctx); err != nil && ctx.Err() == nil {
				w.logger.Error("outbox batch failed", "error", err)
			}
		}
	}
}

// ProcessBatch claims up to batchSize unprocessed events and invokes matching handlers.
func (w *OutboxWorker) ProcessBatch(ctx context.Context) (int, error) {
	if w.store == nil {
		return 0, fmt.Errorf("outbox worker requires store")
	}

	return w.store.ClaimAndProcess(ctx, w.batchSize, func(ctx context.Context, events []OutboxEvent) error {
		for _, ev := range events {
			handler, ok := w.handlers[ev.EventType]
			if !ok {
				w.logger.Info("ignoring unregistered outbox event", "event_id", ev.ID, "event_type", ev.EventType)
				continue
			}
			if err := handler(ctx, ev); err != nil {
				return fmt.Errorf("handle event %s (%s): %w", ev.EventType, ev.ID, err)
			}
		}
		return nil
	})
}
