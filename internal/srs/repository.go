package srs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines persistence operations for decks, cards, FSRS states, and outbox events.
type Repository interface {
	CreateDeck(ctx context.Context, userID uuid.UUID, req CreateDeckRequest) (*Deck, error)
	ListDecksByUser(ctx context.Context, userID uuid.UUID) ([]Deck, error)
	GetDeckByID(ctx context.Context, deckID uuid.UUID) (*Deck, error)
	UpdateDeck(ctx context.Context, deckID uuid.UUID, req UpdateDeckRequest) (*Deck, error)
	DeleteDeck(ctx context.Context, deckID uuid.UUID) ([]uuid.UUID, error)
	CreateCardWithInitialState(ctx context.Context, userID, deckID uuid.UUID, req CreateCardRequest) (*Card, *CardState, error)
	ListCardsByDeck(ctx context.Context, deckID uuid.UUID) ([]Card, error)
	UpdateCard(ctx context.Context, deckID, cardID uuid.UUID, req UpdateCardRequest) (*Card, error)
	DeleteCard(ctx context.Context, deckID, cardID uuid.UUID) error
	GetDailyNewCardLimit(ctx context.Context, userID uuid.UUID) (int, error)
	GetDueCardsFromDB(ctx context.Context, userID uuid.UUID, now time.Time, limit int) ([]CardWithState, error)
	GetCardsWithStateByIDs(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) ([]CardWithState, error)
	GetCardState(ctx context.Context, userID, cardID uuid.UUID) (*CardState, error)
	ResetCardState(ctx context.Context, userID, deckID, cardID uuid.UUID) (*CardState, error)
	UpdateCardStateAndEnqueueOutbox(ctx context.Context, state CardState, eventType string, payload []byte) (*CardState, error)
}

// PostgresRepository implements Repository using pgxpool.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a new PostgresRepository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

const deckColumns = `id, user_id, name, description, is_public, created_at, updated_at`
const cardColumns = `id, deck_id, front, back, media_url, created_at, updated_at`
const cardStateColumns = `id, user_id, card_id, stability, difficulty, state, due_at, reps, lapses, last_review, updated_at`

func scanDeck(row pgx.Row) (*Deck, error) {
	var d Deck
	err := row.Scan(&d.ID, &d.UserID, &d.Name, &d.Description, &d.IsPublic, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDeckNotFound
		}
		return nil, err
	}
	return &d, nil
}

func scanCard(row pgx.Row) (*Card, error) {
	var c Card
	err := row.Scan(&c.ID, &c.DeckID, &c.Front, &c.Back, &c.MediaURL, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCardNotFound
		}
		return nil, err
	}
	return &c, nil
}

func scanCardState(row pgx.Row) (*CardState, error) {
	var cs CardState
	err := row.Scan(
		&cs.ID, &cs.UserID, &cs.CardID, &cs.Stability, &cs.Difficulty,
		&cs.State, &cs.DueAt, &cs.Reps, &cs.Lapses, &cs.LastReview, &cs.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCardNotFound
		}
		return nil, err
	}
	return &cs, nil
}

func scanCardWithState(row pgx.Row) (CardWithState, error) {
	var item CardWithState
	err := row.Scan(
		&item.ID, &item.DeckID, &item.Front, &item.Back, &item.MediaURL, &item.CreatedAt, &item.UpdatedAt,
		&item.CardState.ID, &item.CardState.UserID, &item.CardState.CardID,
		&item.CardState.Stability, &item.CardState.Difficulty, &item.CardState.State,
		&item.CardState.DueAt, &item.CardState.Reps, &item.CardState.Lapses,
		&item.CardState.LastReview, &item.CardState.UpdatedAt,
	)
	return item, err
}

func (r *PostgresRepository) CreateDeck(ctx context.Context, userID uuid.UUID, req CreateDeckRequest) (*Deck, error) {
	query := `
		INSERT INTO decks (user_id, name, description, is_public)
		VALUES ($1, $2, $3, $4)
		RETURNING ` + deckColumns
	return scanDeck(r.pool.QueryRow(ctx, query, userID, req.Name, req.Description, req.IsPublic))
}

func (r *PostgresRepository) ListDecksByUser(ctx context.Context, userID uuid.UUID) ([]Deck, error) {
	query := `
		SELECT ` + deckColumns + `
		FROM decks
		WHERE user_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var decks []Deck
	for rows.Next() {
		d, err := scanDeck(rows)
		if err != nil {
			return nil, err
		}
		decks = append(decks, *d)
	}
	return decks, rows.Err()
}

func (r *PostgresRepository) GetDeckByID(ctx context.Context, deckID uuid.UUID) (*Deck, error) {
	query := `SELECT ` + deckColumns + ` FROM decks WHERE id = $1`
	return scanDeck(r.pool.QueryRow(ctx, query, deckID))
}

func (r *PostgresRepository) UpdateDeck(ctx context.Context, deckID uuid.UUID, req UpdateDeckRequest) (*Deck, error) {
	query := `
		UPDATE decks
		SET name        = $2,
		    description = $3,
		    is_public   = $4,
		    updated_at  = NOW()
		WHERE id = $1
		RETURNING ` + deckColumns
	return scanDeck(r.pool.QueryRow(ctx, query, deckID, req.Name, req.Description, req.IsPublic))
}

func (r *PostgresRepository) DeleteDeck(ctx context.Context, deckID uuid.UUID) ([]uuid.UUID, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	rows, err := tx.Query(ctx, `SELECT id FROM cards WHERE deck_id = $1`, deckID)
	if err != nil {
		return nil, fmt.Errorf("list deck card ids: %w", err)
	}
	var cardIDs []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan deck card id: %w", err)
		}
		cardIDs = append(cardIDs, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate deck card ids: %w", err)
	}
	rows.Close()

	tag, err := tx.Exec(ctx, `DELETE FROM decks WHERE id = $1`, deckID)
	if err != nil {
		return nil, fmt.Errorf("delete deck: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrDeckNotFound
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}
	return cardIDs, nil
}

func (r *PostgresRepository) CreateCardWithInitialState(
	ctx context.Context,
	userID, deckID uuid.UUID,
	req CreateCardRequest,
) (*Card, *CardState, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	insertCardQuery := `
		INSERT INTO cards (deck_id, front, back, media_url)
		VALUES ($1, $2, $3, $4)
		RETURNING ` + cardColumns
	card, err := scanCard(tx.QueryRow(ctx, insertCardQuery, deckID, req.Front, req.Back, req.MediaURL))
	if err != nil {
		return nil, nil, fmt.Errorf("insert card: %w", err)
	}

	insertStateQuery := `
		INSERT INTO card_states (user_id, card_id)
		VALUES ($1, $2)
		RETURNING ` + cardStateColumns
	state, err := scanCardState(tx.QueryRow(ctx, insertStateQuery, userID, card.ID))
	if err != nil {
		return nil, nil, fmt.Errorf("insert card_state: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, fmt.Errorf("commit tx: %w", err)
	}
	return card, state, nil
}

func (r *PostgresRepository) ListCardsByDeck(ctx context.Context, deckID uuid.UUID) ([]Card, error) {
	query := `
		SELECT ` + cardColumns + `
		FROM cards
		WHERE deck_id = $1
		ORDER BY created_at ASC
	`
	rows, err := r.pool.Query(ctx, query, deckID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []Card
	for rows.Next() {
		c, err := scanCard(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, *c)
	}
	return cards, rows.Err()
}

func (r *PostgresRepository) UpdateCard(ctx context.Context, deckID, cardID uuid.UUID, req UpdateCardRequest) (*Card, error) {
	query := `
		UPDATE cards
		SET front      = $3,
		    back       = $4,
		    media_url  = $5,
		    updated_at = NOW()
		WHERE id = $1 AND deck_id = $2
		RETURNING ` + cardColumns
	return scanCard(r.pool.QueryRow(ctx, query, cardID, deckID, req.Front, req.Back, req.MediaURL))
}

func (r *PostgresRepository) DeleteCard(ctx context.Context, deckID, cardID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM cards WHERE id = $1 AND deck_id = $2`, cardID, deckID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCardNotFound
	}
	return nil
}

func (r *PostgresRepository) GetDailyNewCardLimit(ctx context.Context, userID uuid.UUID) (int, error) {
	var limit int
	err := r.pool.QueryRow(ctx, `SELECT daily_new_cards FROM users WHERE id = $1`, userID).Scan(&limit)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return defaultDailyNewCards, nil
		}
		return 0, err
	}
	if limit <= 0 {
		return defaultDailyNewCards, nil
	}
	return limit, nil
}

const cardWithStateSelect = `
	SELECT c.id, c.deck_id, c.front, c.back, c.media_url, c.created_at, c.updated_at,
	       cs.id, cs.user_id, cs.card_id, cs.stability, cs.difficulty, cs.state,
	       cs.due_at, cs.reps, cs.lapses, cs.last_review, cs.updated_at
	FROM card_states cs
	JOIN cards c ON c.id = cs.card_id
`

func (r *PostgresRepository) GetDueCardsFromDB(ctx context.Context, userID uuid.UUID, now time.Time, limit int) ([]CardWithState, error) {
	query := cardWithStateSelect + `
		WHERE cs.user_id = $1 AND cs.due_at <= $2
		ORDER BY cs.due_at ASC
		LIMIT $3
	`
	return r.queryCardsWithState(ctx, query, userID, now, limit)
}

func (r *PostgresRepository) GetCardsWithStateByIDs(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) ([]CardWithState, error) {
	if len(cardIDs) == 0 {
		return nil, nil
	}

	query := cardWithStateSelect + `
		WHERE cs.user_id = $1 AND cs.card_id = ANY($2)
		ORDER BY cs.due_at ASC
	`
	return r.queryCardsWithState(ctx, query, userID, cardIDs)
}

func (r *PostgresRepository) queryCardsWithState(ctx context.Context, query string, args ...any) ([]CardWithState, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []CardWithState
	for rows.Next() {
		item, err := scanCardWithState(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) GetCardState(ctx context.Context, userID, cardID uuid.UUID) (*CardState, error) {
	query := `
		SELECT ` + cardStateColumns + `
		FROM card_states
		WHERE user_id = $1 AND card_id = $2
	`
	return scanCardState(r.pool.QueryRow(ctx, query, userID, cardID))
}

func (r *PostgresRepository) ResetCardState(ctx context.Context, userID, deckID, cardID uuid.UUID) (*CardState, error) {
	query := `
		UPDATE card_states cs
		SET stability   = 0,
		    difficulty  = 5,
		    state       = 0,
		    reps        = 0,
		    lapses      = 0,
		    last_review = NULL,
		    due_at      = NOW(),
		    updated_at  = NOW()
		FROM cards c
		WHERE cs.user_id = $1
		  AND cs.card_id = $3
		  AND c.id = cs.card_id
		  AND c.deck_id = $2
		RETURNING cs.id, cs.user_id, cs.card_id, cs.stability, cs.difficulty,
		          cs.state, cs.due_at, cs.reps, cs.lapses, cs.last_review, cs.updated_at
	`
	return scanCardState(r.pool.QueryRow(ctx, query, userID, deckID, cardID))
}

func (r *PostgresRepository) UpdateCardStateAndEnqueueOutbox(
	ctx context.Context,
	state CardState,
	eventType string,
	payload []byte,
) (*CardState, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	updateQuery := `
		UPDATE card_states
		SET stability   = $3,
		    difficulty  = $4,
		    state       = $5,
		    due_at      = $6,
		    reps        = $7,
		    lapses      = $8,
		    last_review = $9,
		    updated_at  = NOW()
		WHERE user_id = $1 AND card_id = $2
		RETURNING ` + cardStateColumns
	updated, err := scanCardState(tx.QueryRow(
		ctx,
		updateQuery,
		state.UserID,
		state.CardID,
		state.Stability,
		state.Difficulty,
		state.State,
		state.DueAt,
		state.Reps,
		state.Lapses,
		state.LastReview,
	))
	if err != nil {
		return nil, fmt.Errorf("update card_state: %w", err)
	}

	outboxQuery := `
		INSERT INTO outbox (event_type, payload)
		VALUES ($1, $2)
	`
	if _, err := tx.Exec(ctx, outboxQuery, eventType, payload); err != nil {
		return nil, fmt.Errorf("insert outbox: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}
	return updated, nil
}
