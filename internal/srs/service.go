package srs

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/doguhan/phone-app/pkg/fsrs"
	"github.com/google/uuid"
)

const (
	defaultDueLimit = 50
	maxDueLimit     = 200
	eventReviewDone = "review.completed"
)

// Service implements SRS deck, card, due-queue, and review business logic.
type Service struct {
	repo      Repository
	queue     DueQueue
	scheduler fsrs.Scheduler
	progress  ReviewProgress
}

// ReviewProgress updates a user's streak and XP after the review transaction commits.
type ReviewProgress interface {
	UpdateStreak(context.Context, string, time.Time) (int, error)
	AddXP(context.Context, uuid.UUID, int, string) error
}

// NewService creates a new SRS Service.
func NewService(repo Repository, queue DueQueue, scheduler fsrs.Scheduler) *Service {
	return &Service{
		repo:      repo,
		queue:     queue,
		scheduler: scheduler,
	}
}

// SetReviewProgress wires optional streak and XP updates into successful reviews.
func (s *Service) SetReviewProgress(progress ReviewProgress) { s.progress = progress }

// CreateDeck creates a new flashcard deck for the user.
func (s *Service) CreateDeck(ctx context.Context, userID uuid.UUID, req CreateDeckRequest) (*Deck, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, ErrInvalidDeckName
	}
	return s.repo.CreateDeck(ctx, userID, req)
}

// ListDecks returns all decks owned by the user.
func (s *Service) ListDecks(ctx context.Context, userID uuid.UUID) ([]Deck, error) {
	return s.repo.ListDecksByUser(ctx, userID)
}

// AddCard creates a card in the specified deck and enqueues it in the user's due queue.
func (s *Service) AddCard(ctx context.Context, userID, deckID uuid.UUID, req CreateCardRequest) (*Card, error) {
	req.Front = strings.TrimSpace(req.Front)
	req.Back = strings.TrimSpace(req.Back)
	if req.Front == "" || req.Back == "" {
		return nil, ErrInvalidCardContent
	}

	deck, err := s.repo.GetDeckByID(ctx, deckID)
	if err != nil {
		return nil, err
	}
	if deck.UserID != userID {
		return nil, ErrForbidden
	}

	card, state, err := s.repo.CreateCardWithInitialState(ctx, userID, deckID, req)
	if err != nil {
		return nil, err
	}

	if err := s.queue.Push(ctx, userID, card.ID, state.DueAt); err != nil {
		slog.Warn("failed to push new card to due queue", "user_id", userID, "card_id", card.ID, "error", err)
	}

	return card, nil
}

// ListCards returns all cards in a deck if the user owns it or the deck is public.
func (s *Service) ListCards(ctx context.Context, userID, deckID uuid.UUID) ([]Card, error) {
	deck, err := s.repo.GetDeckByID(ctx, deckID)
	if err != nil {
		return nil, err
	}
	if !deck.IsPublic && deck.UserID != userID {
		return nil, ErrForbidden
	}

	return s.repo.ListCardsByDeck(ctx, deckID)
}

// GetDueCards returns cards due for review, reading from Redis first and falling back to PostgreSQL.
func (s *Service) GetDueCards(ctx context.Context, userID uuid.UUID, limit int) ([]CardWithState, error) {
	if limit <= 0 {
		limit = defaultDueLimit
	} else if limit > maxDueLimit {
		limit = maxDueLimit
	}

	now := time.Now().UTC()

	cardIDs, err := s.queue.PopDue(ctx, userID, now, int64(limit))
	if err != nil {
		slog.Warn("due queue pop failed, falling back to db", "user_id", userID, "error", err)
	} else if len(cardIDs) > 0 {
		return s.repo.GetCardsWithStateByIDs(ctx, userID, cardIDs)
	}

	items, err := s.repo.GetDueCardsFromDB(ctx, userID, now, limit)
	if err != nil {
		return nil, err
	}

	if len(items) > 0 {
		dueItems := make([]DueItem, len(items))
		for i, item := range items {
			dueItems[i] = DueItem{
				CardID: item.ID,
				DueAt:  item.CardState.DueAt,
			}
		}
		if err := s.queue.PushBatch(ctx, userID, dueItems); err != nil {
			slog.Warn("failed to warm up due queue", "user_id", userID, "error", err)
		}
	}

	return items, nil
}

// ProcessReview applies FSRS scheduling to a card, persists the state + outbox event, and updates Redis.
func (s *Service) ProcessReview(ctx context.Context, userID uuid.UUID, req SubmitReviewRequest) (*SubmitReviewResponse, error) {
	if req.Rating < int(fsrs.Again) || req.Rating > int(fsrs.Easy) {
		return nil, ErrInvalidRating
	}

	reviewedAt := time.Now().UTC()
	if req.ReviewedAt != nil {
		reviewedAt = req.ReviewedAt.UTC()
	}

	currentState, err := s.repo.GetCardState(ctx, userID, req.CardID)
	if err != nil {
		return nil, err
	}

	nextFSRS, err := s.scheduler.Schedule(toFSRSCard(currentState), fsrs.Rating(req.Rating), reviewedAt)
	if err != nil {
		return nil, fmt.Errorf("schedule review: %w", err)
	}

	nextState := CardState{
		ID:         currentState.ID,
		UserID:     userID,
		CardID:     req.CardID,
		Stability:  nextFSRS.Stability,
		Difficulty: nextFSRS.Difficulty,
		State:      int16(nextFSRS.State),
		DueAt:      nextFSRS.Due.UTC(),
		Reps:       nextFSRS.Reps,
		Lapses:     nextFSRS.Lapses,
		LastReview: nextFSRS.LastReview,
	}

	payloadBytes, err := json.Marshal(ReviewEventPayload{
		UserID:          userID,
		CardID:          req.CardID,
		Rating:          req.Rating,
		ReviewedAt:      reviewedAt,
		DurationMs:      req.DurationMs,
		StabilityAfter:  nextState.Stability,
		DifficultyAfter: nextState.Difficulty,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal review event: %w", err)
	}

	updated, err := s.repo.UpdateCardStateAndEnqueueOutbox(ctx, nextState, eventReviewDone, payloadBytes)
	if err != nil {
		return nil, err
	}

	if err := s.queue.Push(ctx, userID, req.CardID, updated.DueAt); err != nil {
		slog.Warn("failed to update due queue after review", "user_id", userID, "card_id", req.CardID, "error", err)
	}
	if s.progress != nil {
		streak, err := s.progress.UpdateStreak(ctx, userID.String(), reviewedAt)
		if err != nil {
			slog.Error("failed to update review streak", "user_id", userID, "error", err)
		} else {
			xp := CalculateXP(Rating(req.Rating), updated.Difficulty, 1+float64(streak)/100)
			if err := s.progress.AddXP(ctx, userID, xp, reviewWeekKey(reviewedAt)); err != nil {
				slog.Error("failed to award review xp", "user_id", userID, "xp", xp, "error", err)
			}
		}
	}

	return &SubmitReviewResponse{
		CardState: updated,
		NextDue:   updated.DueAt,
	}, nil
}

func reviewWeekKey(t time.Time) string {
	year, week := t.UTC().ISOWeek()
	return fmt.Sprintf("%04d-W%02d", year, week)
}

func toFSRSCard(cs *CardState) fsrs.Card {
	return fsrs.Card{
		Stability:  cs.Stability,
		Difficulty: cs.Difficulty,
		State:      fsrs.CardState(cs.State),
		Due:        cs.DueAt,
		LastReview: cs.LastReview,
		Reps:       cs.Reps,
		Lapses:     cs.Lapses,
	}
}
