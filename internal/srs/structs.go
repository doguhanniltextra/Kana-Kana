package srs

import (
	"time"

	"github.com/google/uuid"
)

// Deck represents a collection of flashcards owned by a user.
type Deck struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	IsPublic    bool      `json:"is_public"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Card represents a single flashcard inside a deck.
type Card struct {
	ID        uuid.UUID `json:"id"`
	DeckID    uuid.UUID `json:"deck_id"`
	Front     string    `json:"front"`
	Back      string    `json:"back"`
	MediaURL  *string   `json:"media_url,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CardState holds the FSRS memory state for a user-card pair.
type CardState struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	CardID     uuid.UUID  `json:"card_id"`
	Stability  float64    `json:"stability"`
	Difficulty float64    `json:"difficulty"`
	State      int16      `json:"state"`
	DueAt      time.Time  `json:"due_at"`
	Reps       int        `json:"reps"`
	Lapses     int        `json:"lapses"`
	LastReview *time.Time `json:"last_review,omitempty"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// CardWithState combines card content with its current FSRS scheduling state.
type CardWithState struct {
	Card
	CardState CardState `json:"card_state"`
}

// DueItem pairs a card ID with its scheduled due timestamp for batch queue warm-up.
type DueItem struct {
	CardID uuid.UUID
	DueAt  time.Time
}

// ReviewEventPayload is stored in the outbox table as JSONB for async processing.
type ReviewEventPayload struct {
	UserID          uuid.UUID `json:"user_id"`
	CardID          uuid.UUID `json:"card_id"`
	Rating          int       `json:"rating"`
	ReviewedAt      time.Time `json:"reviewed_at"`
	DurationMs      int       `json:"duration_ms"`
	StabilityAfter  float64   `json:"stability_after"`
	DifficultyAfter float64   `json:"difficulty_after"`
}

// CreateDeckRequest is the input payload for creating a deck.
type CreateDeckRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	IsPublic    bool    `json:"is_public"`
}

// UpdateDeckRequest is the input payload for updating a deck.
type UpdateDeckRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	IsPublic    bool    `json:"is_public"`
}

// CreateCardRequest is the input payload for adding a card to a deck.
type CreateCardRequest struct {
	Front    string  `json:"front"`
	Back     string  `json:"back"`
	MediaURL *string `json:"media_url,omitempty"`
}

// UpdateCardRequest is the input payload for updating an existing card.
type UpdateCardRequest struct {
	Front    string  `json:"front"`
	Back     string  `json:"back"`
	MediaURL *string `json:"media_url,omitempty"`
}

// SubmitReviewRequest is the input payload for submitting a card review.
type SubmitReviewRequest struct {
	CardID     uuid.UUID  `json:"card_id"`
	Rating     int        `json:"rating"`
	DurationMs int        `json:"duration_ms"`
	ReviewedAt *time.Time `json:"reviewed_at,omitempty"`
}

// SubmitReviewResponse is returned after processing a card review.
type SubmitReviewResponse struct {
	CardState *CardState `json:"card_state"`
	NextDue   time.Time  `json:"next_due"`
}
