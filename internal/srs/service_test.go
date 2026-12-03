package srs

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/doguhan/phone-app/pkg/fsrs"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockSRSRepo struct {
	decks         map[uuid.UUID]*Deck
	cards         map[uuid.UUID]*Card
	states        map[uuid.UUID]*CardState // cardID -> state
	dailyNewLimit map[uuid.UUID]int
	outboxEvents  []string
	dbFallbackCnt int
	dailyLimitErr error
	dueErr        error
	byIDsErr      error
	byIDsCalls    int
	stateErr      error
	updateErr     error
	cacheIDs      []uuid.UUID
	cacheOverride []CardWithState
}

func newMockSRSRepo() *mockSRSRepo {
	return &mockSRSRepo{
		decks:         make(map[uuid.UUID]*Deck),
		cards:         make(map[uuid.UUID]*Card),
		states:        make(map[uuid.UUID]*CardState),
		dailyNewLimit: make(map[uuid.UUID]int),
	}
}

func (m *mockSRSRepo) CreateDeck(_ context.Context, userID uuid.UUID, req CreateDeckRequest) (*Deck, error) {
	now := time.Now().UTC()
	d := &Deck{
		ID:          uuid.New(),
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		IsPublic:    req.IsPublic,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	m.decks[d.ID] = d
	return d, nil
}

func (m *mockSRSRepo) ListDecksByUser(_ context.Context, userID uuid.UUID) ([]Deck, error) {
	var res []Deck
	for _, d := range m.decks {
		if d.UserID == userID {
			res = append(res, *d)
		}
	}
	return res, nil
}

func (m *mockSRSRepo) GetDeckByID(_ context.Context, deckID uuid.UUID) (*Deck, error) {
	d, ok := m.decks[deckID]
	if !ok {
		return nil, ErrDeckNotFound
	}
	return d, nil
}

func (m *mockSRSRepo) UpdateDeck(_ context.Context, deckID uuid.UUID, req UpdateDeckRequest) (*Deck, error) {
	d, ok := m.decks[deckID]
	if !ok {
		return nil, ErrDeckNotFound
	}
	d.Name = req.Name
	d.Description = req.Description
	d.IsPublic = req.IsPublic
	d.UpdatedAt = time.Now().UTC()
	return d, nil
}

func (m *mockSRSRepo) DeleteDeck(_ context.Context, deckID uuid.UUID) ([]uuid.UUID, error) {
	if _, ok := m.decks[deckID]; !ok {
		return nil, ErrDeckNotFound
	}
	var removed []uuid.UUID
	for cid, c := range m.cards {
		if c.DeckID == deckID {
			removed = append(removed, cid)
			delete(m.cards, cid)
			delete(m.states, cid)
		}
	}
	delete(m.decks, deckID)
	return removed, nil
}

func (m *mockSRSRepo) CreateCardWithInitialState(_ context.Context, userID, deckID uuid.UUID, req CreateCardRequest) (*Card, *CardState, error) {
	now := time.Now().UTC()
	c := &Card{
		ID:        uuid.New(),
		DeckID:    deckID,
		Front:     req.Front,
		Back:      req.Back,
		MediaURL:  req.MediaURL,
		CreatedAt: now,
		UpdatedAt: now,
	}
	cs := &CardState{
		ID:         uuid.New(),
		UserID:     userID,
		CardID:     c.ID,
		Difficulty: 5,
		State:      int16(fsrs.StateNew),
		DueAt:      now,
		UpdatedAt:  now,
	}
	m.cards[c.ID] = c
	m.states[c.ID] = cs
	return c, cs, nil
}

func (m *mockSRSRepo) ListCardsByDeck(_ context.Context, deckID uuid.UUID) ([]Card, error) {
	var res []Card
	for _, c := range m.cards {
		if c.DeckID == deckID {
			res = append(res, *c)
		}
	}
	return res, nil
}

func (m *mockSRSRepo) UpdateCard(_ context.Context, deckID, cardID uuid.UUID, req UpdateCardRequest) (*Card, error) {
	c, ok := m.cards[cardID]
	if !ok || c.DeckID != deckID {
		return nil, ErrCardNotFound
	}
	c.Front = req.Front
	c.Back = req.Back
	c.MediaURL = req.MediaURL
	c.UpdatedAt = time.Now().UTC()
	return c, nil
}

func (m *mockSRSRepo) DeleteCard(_ context.Context, deckID, cardID uuid.UUID) error {
	c, ok := m.cards[cardID]
	if !ok || c.DeckID != deckID {
		return ErrCardNotFound
	}
	delete(m.cards, cardID)
	delete(m.states, cardID)
	return nil
}

func (m *mockSRSRepo) GetDailyNewCardLimit(_ context.Context, userID uuid.UUID) (int, error) {
	if m.dailyLimitErr != nil {
		return 0, m.dailyLimitErr
	}
	if limit, ok := m.dailyNewLimit[userID]; ok {
		return limit, nil
	}
	return defaultDailyNewCards, nil
}

func (m *mockSRSRepo) GetDueCardsFromDB(_ context.Context, userID uuid.UUID, now time.Time, limit int) ([]CardWithState, error) {
	m.dbFallbackCnt++
	if m.dueErr != nil {
		return nil, m.dueErr
	}
	var res []CardWithState
	for cid, cs := range m.states {
		if cs.UserID == userID && !cs.DueAt.After(now) {
			if c, ok := m.cards[cid]; ok {
				res = append(res, CardWithState{Card: *c, CardState: *cs})
			}
			if len(res) >= limit {
				break
			}
		}
	}
	return res, nil
}

func (m *mockSRSRepo) GetCardsWithStateByIDs(_ context.Context, userID uuid.UUID, cardIDs []uuid.UUID) ([]CardWithState, error) {
	m.byIDsCalls++
	if m.byIDsErr != nil {
		return nil, m.byIDsErr
	}
	if m.cacheOverride != nil {
		return m.cacheOverride, nil
	}
	var res []CardWithState
	for _, cid := range cardIDs {
		cs, ok := m.states[cid]
		if !ok || cs.UserID != userID {
			continue
		}
		if c, ok := m.cards[cid]; ok {
			res = append(res, CardWithState{Card: *c, CardState: *cs})
		}
	}
	return res, nil
}

func (m *mockSRSRepo) GetCardState(_ context.Context, userID, cardID uuid.UUID) (*CardState, error) {
	if m.stateErr != nil {
		return nil, m.stateErr
	}
	cs, ok := m.states[cardID]
	if !ok || cs.UserID != userID {
		return nil, ErrCardNotFound
	}
	return cs, nil
}

func (m *mockSRSRepo) ResetCardState(_ context.Context, userID, deckID, cardID uuid.UUID) (*CardState, error) {
	c, ok := m.cards[cardID]
	if !ok || c.DeckID != deckID {
		return nil, ErrCardNotFound
	}
	cs, ok := m.states[cardID]
	if !ok || cs.UserID != userID {
		return nil, ErrCardNotFound
	}
	now := time.Now().UTC()
	cs.Stability = 0
	cs.Difficulty = 5
	cs.State = int16(fsrs.StateNew)
	cs.Reps = 0
	cs.Lapses = 0
	cs.LastReview = nil
	cs.DueAt = now
	cs.UpdatedAt = now
	return cs, nil
}

func (m *mockSRSRepo) UpdateCardStateAndEnqueueOutbox(_ context.Context, state CardState, eventType string, _ []byte) (*CardState, error) {
	if m.updateErr != nil {
		return nil, m.updateErr
	}
	cs, ok := m.states[state.CardID]
	if !ok || cs.UserID != state.UserID {
		return nil, ErrCardNotFound
	}
	updated := state
	updated.UpdatedAt = time.Now().UTC()
	m.states[state.CardID] = &updated
	m.outboxEvents = append(m.outboxEvents, eventType)
	return &updated, nil
}

type mockDueQueue struct {
	items    map[uuid.UUID]time.Time
	removed  []uuid.UUID
	popErr   error
	pushed   int
	batched  int
	pushErr  error
	batchErr error
	popIDs   []uuid.UUID
}

func newMockDueQueue() *mockDueQueue {
	return &mockDueQueue{items: make(map[uuid.UUID]time.Time)}
}

func (q *mockDueQueue) Push(_ context.Context, _, cardID uuid.UUID, dueAt time.Time) error {
	q.pushed++
	if q.pushErr != nil {
		return q.pushErr
	}
	q.items[cardID] = dueAt
	return nil
}

func (q *mockDueQueue) PushBatch(_ context.Context, _ uuid.UUID, items []DueItem) error {
	q.batched++
	if q.batchErr != nil {
		return q.batchErr
	}
	for _, item := range items {
		q.items[item.CardID] = item.DueAt
	}
	return nil
}

func (q *mockDueQueue) PopDue(_ context.Context, _ uuid.UUID, now time.Time, limit int64) ([]uuid.UUID, error) {
	if q.popErr != nil {
		return nil, q.popErr
	}
	if q.popIDs != nil {
		return q.popIDs, nil
	}
	var ids []uuid.UUID
	for cid, due := range q.items {
		if !due.After(now) {
			ids = append(ids, cid)
			if int64(len(ids)) >= limit {
				break
			}
		}
	}
	return ids, nil
}

func (q *mockDueQueue) Remove(_ context.Context, _, cardID uuid.UUID) error {
	q.removed = append(q.removed, cardID)
	delete(q.items, cardID)
	return nil
}

func (q *mockDueQueue) Size(_ context.Context, _ uuid.UUID) (int64, error) {
	return int64(len(q.items)), nil
}

type mockProgress struct {
	streakCalls int
	xpAwarded   int
}

func (p *mockProgress) UpdateStreak(_ context.Context, _ string, _ time.Time) (int, error) {
	p.streakCalls++
	return 5, nil
}

func (p *mockProgress) AddXP(_ context.Context, _ uuid.UUID, xp int, _ string) error {
	p.xpAwarded += xp
	return nil
}

func TestDeckCRUD_AndOwnership(t *testing.T) {
	repo := newMockSRSRepo()
	queue := newMockDueQueue()
	svc := NewService(repo, queue, fsrs.NewScheduler(0.9))

	owner := uuid.New()
	other := uuid.New()

	_, err := svc.CreateDeck(context.Background(), owner, CreateDeckRequest{Name: "   "})
	assert.ErrorIs(t, err, ErrInvalidDeckName)

	deck, err := svc.CreateDeck(context.Background(), owner, CreateDeckRequest{Name: "JLPT N5"})
	require.NoError(t, err)

	_, err = svc.UpdateDeck(context.Background(), other, deck.ID, UpdateDeckRequest{Name: "Hijack"})
	assert.ErrorIs(t, err, ErrForbidden)

	updated, err := svc.UpdateDeck(context.Background(), owner, deck.ID, UpdateDeckRequest{Name: "JLPT N4", IsPublic: true})
	require.NoError(t, err)
	assert.Equal(t, "JLPT N4", updated.Name)
	assert.True(t, updated.IsPublic)

	c, err := svc.AddCard(context.Background(), owner, deck.ID, CreateCardRequest{Front: "食べる", Back: "to eat"})
	require.NoError(t, err)

	assert.ErrorIs(t, svc.DeleteDeck(context.Background(), other, deck.ID), ErrForbidden)
	require.NoError(t, svc.DeleteDeck(context.Background(), owner, deck.ID))
	assert.Equal(t, []uuid.UUID{c.ID}, queue.removed)
}

func TestCardCRUD_AndQueueSync(t *testing.T) {
	repo := newMockSRSRepo()
	queue := newMockDueQueue()
	svc := NewService(repo, queue, fsrs.NewScheduler(0.9))

	owner := uuid.New()
	other := uuid.New()
	deck, err := svc.CreateDeck(context.Background(), owner, CreateDeckRequest{Name: "Vocab"})
	require.NoError(t, err)

	_, err = svc.AddCard(context.Background(), other, deck.ID, CreateCardRequest{Front: "a", Back: "b"})
	assert.ErrorIs(t, err, ErrForbidden)
	_, err = svc.AddCard(context.Background(), owner, uuid.New(), CreateCardRequest{Front: "a", Back: "b"})
	assert.ErrorIs(t, err, ErrDeckNotFound)

	_, err = svc.AddCard(context.Background(), owner, deck.ID, CreateCardRequest{Front: "  ", Back: "b"})
	assert.ErrorIs(t, err, ErrInvalidCardContent)

	card, err := svc.AddCard(context.Background(), owner, deck.ID, CreateCardRequest{Front: "猫", Back: "cat"})
	require.NoError(t, err)
	assert.Equal(t, 1, queue.pushed)

	updated, err := svc.UpdateCard(context.Background(), owner, deck.ID, card.ID, UpdateCardRequest{Front: "犬", Back: "dog"})
	require.NoError(t, err)
	assert.Equal(t, "犬", updated.Front)

	assert.ErrorIs(t, svc.DeleteCard(context.Background(), other, deck.ID, card.ID), ErrForbidden)
	require.NoError(t, svc.DeleteCard(context.Background(), owner, deck.ID, card.ID))
	assert.Equal(t, []uuid.UUID{card.ID}, queue.removed)
	assert.ErrorIs(t, svc.DeleteCard(context.Background(), owner, deck.ID, card.ID), ErrCardNotFound)
}

func TestQueueWriteFailuresKeepDatabaseAsSourceOfTruth(t *testing.T) {
	repo, queue := newMockSRSRepo(), newMockDueQueue()
	owner := uuid.New()
	deck, err := repo.CreateDeck(context.Background(), owner, CreateDeckRequest{Name: "queue failure"})
	require.NoError(t, err)
	queue.pushErr = errors.New("redis unavailable")
	svc := NewService(repo, queue, fsrs.NewScheduler(0.9))
	card, err := svc.AddCard(context.Background(), owner, deck.ID, CreateCardRequest{Front: "front", Back: "back"})
	require.NoError(t, err)
	assert.NotNil(t, repo.states[card.ID])
	assert.Equal(t, 1, queue.pushed)

	queue.pushErr = errors.New("redis unavailable")
	_, err = svc.ProcessReview(context.Background(), owner, SubmitReviewRequest{CardID: card.ID, Rating: int(fsrs.Good)})
	require.NoError(t, err)
	assert.Equal(t, 1, repo.states[card.ID].Reps)
	assert.Equal(t, []string{eventReviewDone}, repo.outboxEvents)
}

func TestGetDueCards_RedisHitMissAndDailyNewLimit(t *testing.T) {
	repo := newMockSRSRepo()
	queue := newMockDueQueue()
	svc := NewService(repo, queue, fsrs.NewScheduler(0.9))

	userID := uuid.New()
	repo.dailyNewLimit[userID] = 2

	deck, err := svc.CreateDeck(context.Background(), userID, CreateDeckRequest{Name: "Core"})
	require.NoError(t, err)

	// Add 3 new cards (state=0) + 1 already-reviewed due card (state=2).
	for i := 0; i < 3; i++ {
		_, addErr := svc.AddCard(context.Background(), userID, deck.ID, CreateCardRequest{Front: "w", Back: "m"})
		require.NoError(t, addErr)
	}
	reviewCard, err := svc.AddCard(context.Background(), userID, deck.ID, CreateCardRequest{Front: "rev", Back: "meaning"})
	require.NoError(t, err)
	repo.states[reviewCard.ID].State = int16(fsrs.StateReview)
	repo.states[reviewCard.ID].DueAt = time.Now().UTC().Add(-time.Hour)
	queue.items[reviewCard.ID] = repo.states[reviewCard.ID].DueAt

	// Redis hit: caps new cards to 2, keeps review card => 3 total without DB fallback.
	due, err := svc.GetDueCards(context.Background(), userID, 50)
	require.NoError(t, err)
	assert.Len(t, due, 3)
	assert.Equal(t, 0, repo.dbFallbackCnt)

	// Redis miss: falls back to DB and warms up queue.
	queue.items = make(map[uuid.UUID]time.Time)
	due, err = svc.GetDueCards(context.Background(), userID, 50)
	require.NoError(t, err)
	assert.Len(t, due, 3)
	assert.Equal(t, 1, repo.dbFallbackCnt)
	assert.Equal(t, 1, queue.batched)

	// Redis error: falls back to DB.
	queue.popErr = errors.New("redis down")
	due, err = svc.GetDueCards(context.Background(), userID, 50)
	require.NoError(t, err)
	assert.Len(t, due, 3)
	assert.Equal(t, 2, repo.dbFallbackCnt)
}

func TestGetDueCards_CacheStaleIDsAndFallbackErrorBoundaries(t *testing.T) {
	repo, queue := newMockSRSRepo(), newMockDueQueue()
	svc := NewService(repo, queue, fsrs.NewScheduler(0.9))
	userID := uuid.New()
	queue.popIDs = []uuid.UUID{uuid.New(), uuid.New()}
	repo.cacheOverride = []CardWithState{{Card: Card{ID: uuid.New()}, CardState: CardState{State: int16(fsrs.StateReview)}}}
	items, err := svc.GetDueCards(context.Background(), userID, 10)
	require.NoError(t, err)
	assert.Len(t, items, 1)
	assert.Equal(t, 1, repo.byIDsCalls)
	assert.Zero(t, repo.dbFallbackCnt)
	assert.Zero(t, queue.batched)

	queue.popIDs = nil
	repo.cacheOverride = nil
	repo.dueErr = errors.New("database unavailable")
	items, err = svc.GetDueCards(context.Background(), userID, 10)
	assert.Nil(t, items)
	assert.ErrorIs(t, err, repo.dueErr)
	assert.Zero(t, queue.batched)
}

var errScheduleFailed = errors.New("scheduler failed")

type failingScheduler struct{}

func (failingScheduler) Schedule(fsrs.Card, fsrs.Rating, time.Time) (fsrs.Card, error) {
	return fsrs.Card{}, errScheduleFailed
}
func (failingScheduler) OptimalInterval(fsrs.Card, float64) time.Duration { return time.Hour }

func TestProcessReview_FailuresDoNotWritePartialReview(t *testing.T) {
	repo, queue := newMockSRSRepo(), newMockDueQueue()
	userID, cardID := uuid.New(), uuid.New()
	repo.states[cardID] = &CardState{ID: uuid.New(), UserID: userID, CardID: cardID, State: int16(fsrs.StateNew)}
	progress := &mockProgress{}
	svc := NewService(repo, queue, failingScheduler{})
	svc.SetReviewProgress(progress)
	_, err := svc.ProcessReview(context.Background(), userID, SubmitReviewRequest{CardID: cardID, Rating: int(fsrs.Good)})
	assert.ErrorIs(t, err, errScheduleFailed)
	assert.Empty(t, repo.outboxEvents)
	assert.Zero(t, queue.pushed)
	assert.Zero(t, progress.streakCalls)

	repo.updateErr = errors.New("transaction failed")
	svc = NewService(repo, queue, fsrs.NewScheduler(0.9))
	svc.SetReviewProgress(progress)
	_, err = svc.ProcessReview(context.Background(), userID, SubmitReviewRequest{CardID: cardID, Rating: int(fsrs.Good)})
	assert.ErrorIs(t, err, repo.updateErr)
	assert.Zero(t, queue.pushed)
	assert.Zero(t, progress.streakCalls)
}

func TestProcessReview_UpdatesStateOutboxQueueAndProgress(t *testing.T) {
	repo := newMockSRSRepo()
	queue := newMockDueQueue()
	prog := &mockProgress{}
	svc := NewService(repo, queue, fsrs.NewScheduler(0.9))
	svc.SetReviewProgress(prog)

	userID := uuid.New()
	deck, err := svc.CreateDeck(context.Background(), userID, CreateDeckRequest{Name: "N5"})
	require.NoError(t, err)
	card, err := svc.AddCard(context.Background(), userID, deck.ID, CreateCardRequest{Front: "水", Back: "water"})
	require.NoError(t, err)

	_, err = svc.ProcessReview(context.Background(), userID, SubmitReviewRequest{CardID: card.ID, Rating: 0})
	assert.ErrorIs(t, err, ErrInvalidRating)

	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	resp, err := svc.ProcessReview(context.Background(), userID, SubmitReviewRequest{
		CardID:     card.ID,
		Rating:     int(fsrs.Good),
		DurationMs: 2500,
		ReviewedAt: &now,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, resp.CardState.Reps)
	assert.True(t, resp.NextDue.After(now))
	assert.Equal(t, []string{eventReviewDone}, repo.outboxEvents)
	assert.Equal(t, 1, prog.streakCalls)
	assert.Positive(t, prog.xpAwarded)
}

func TestResetCardProgress(t *testing.T) {
	repo := newMockSRSRepo()
	queue := newMockDueQueue()
	svc := NewService(repo, queue, fsrs.NewScheduler(0.9))

	owner := uuid.New()
	other := uuid.New()
	deck, err := svc.CreateDeck(context.Background(), owner, CreateDeckRequest{Name: "Kanji"})
	require.NoError(t, err)
	card, err := svc.AddCard(context.Background(), owner, deck.ID, CreateCardRequest{Front: "火", Back: "fire"})
	require.NoError(t, err)

	// Review the card so reps/state advance into the future.
	_, err = svc.ProcessReview(context.Background(), owner, SubmitReviewRequest{
		CardID: card.ID,
		Rating: int(fsrs.Easy),
	})
	require.NoError(t, err)
	require.Equal(t, 1, repo.states[card.ID].Reps)

	// Forbidden for another user.
	_, err = svc.ResetCardProgress(context.Background(), other, deck.ID, card.ID)
	assert.ErrorIs(t, err, ErrForbidden)

	// Missing card returns ErrCardNotFound.
	_, err = svc.ResetCardProgress(context.Background(), owner, deck.ID, uuid.New())
	assert.ErrorIs(t, err, ErrCardNotFound)

	// Reset restores New state and re-enqueues in due queue.
	pushedBefore := queue.pushed
	reset, err := svc.ResetCardProgress(context.Background(), owner, deck.ID, card.ID)
	require.NoError(t, err)
	assert.Equal(t, int16(fsrs.StateNew), reset.State)
	assert.Equal(t, 0, reset.Reps)
	assert.Equal(t, 0, reset.Lapses)
	assert.Equal(t, float64(0), reset.Stability)
	assert.Nil(t, reset.LastReview)
	assert.Equal(t, pushedBefore+1, queue.pushed)
}
