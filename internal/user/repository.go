package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines persistence operations for users, OAuth identities, and refresh tokens.
type Repository interface {
	FindUserByOAuth(ctx context.Context, provider, providerUserID string) (*User, error)
	FindUserByEmail(ctx context.Context, email string) (*User, error)
	CreateUserWithOAuth(ctx context.Context, email, displayName string, avatarURL *string, provider, providerUserID string) (*User, error)
	LinkOAuthAccount(ctx context.Context, userID uuid.UUID, provider, providerUserID string) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*User, error)
	UpdatePreferences(ctx context.Context, id uuid.UUID, params UpdateProfileParams) (*User, error)
	UpdateFCMToken(ctx context.Context, id uuid.UUID, fcmToken string) error
	SaveRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error
	GetRefreshTokenByHash(ctx context.Context, tokenHash string) (*RefreshToken, error)
	DeleteRefreshTokenByHash(ctx context.Context, tokenHash string) error
}

// PostgresRepository implements Repository using pgxpool.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a new PostgresRepository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

const userColumns = `
	u.id, u.email, u.display_name, u.avatar_url, u.timezone,
	u.target_jlpt, u.daily_new_cards, u.notify_enabled, u.notify_hour,
	u.fcm_token, u.created_at, u.updated_at
`

func scanUser(row pgx.Row) (*User, error) {
	var u User
	err := row.Scan(
		&u.ID, &u.Email, &u.DisplayName, &u.AvatarURL, &u.Timezone,
		&u.TargetJLPT, &u.DailyNewCards, &u.NotifyEnabled, &u.NotifyHour,
		&u.FCMToken, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *PostgresRepository) FindUserByOAuth(ctx context.Context, provider, providerUserID string) (*User, error) {
	query := `
		SELECT ` + userColumns + `
		FROM users u
		JOIN oauth_accounts oa ON oa.user_id = u.id
		WHERE oa.provider = $1 AND oa.provider_user_id = $2
	`
	return scanUser(r.pool.QueryRow(ctx, query, provider, providerUserID))
}

func (r *PostgresRepository) FindUserByEmail(ctx context.Context, email string) (*User, error) {
	query := `SELECT ` + userColumns + ` FROM users u WHERE u.email = $1`
	return scanUser(r.pool.QueryRow(ctx, query, email))
}

func (r *PostgresRepository) CreateUserWithOAuth(
	ctx context.Context,
	email, displayName string,
	avatarURL *string,
	provider, providerUserID string,
) (*User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	insertUserQuery := `
		INSERT INTO users (email, display_name, avatar_url)
		VALUES ($1, $2, $3)
		RETURNING id, email, display_name, avatar_url, timezone,
			target_jlpt, daily_new_cards, notify_enabled, notify_hour,
			fcm_token, created_at, updated_at
	`
	u, err := scanUser(tx.QueryRow(ctx, insertUserQuery, email, displayName, avatarURL))
	if err != nil {
		return nil, fmt.Errorf("insert user: %w", err)
	}

	insertOAuthQuery := `
		INSERT INTO oauth_accounts (user_id, provider, provider_user_id)
		VALUES ($1, $2, $3)
	`
	if _, err := tx.Exec(ctx, insertOAuthQuery, u.ID, provider, providerUserID); err != nil {
		return nil, fmt.Errorf("insert oauth account: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}
	return u, nil
}

func (r *PostgresRepository) LinkOAuthAccount(ctx context.Context, userID uuid.UUID, provider, providerUserID string) error {
	query := `
		INSERT INTO oauth_accounts (user_id, provider, provider_user_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (provider, provider_user_id) DO NOTHING
	`
	_, err := r.pool.Exec(ctx, query, userID, provider, providerUserID)
	return err
}

func (r *PostgresRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*User, error) {
	query := `SELECT ` + userColumns + ` FROM users u WHERE u.id = $1`
	return scanUser(r.pool.QueryRow(ctx, query, id))
}

func (r *PostgresRepository) UpdatePreferences(ctx context.Context, id uuid.UUID, params UpdateProfileParams) (*User, error) {
	query := `
		UPDATE users u
		SET display_name    = $2,
		    timezone        = $3,
		    target_jlpt     = $4,
		    daily_new_cards = $5,
		    notify_enabled  = $6,
		    notify_hour     = $7,
		    updated_at      = NOW()
		WHERE u.id = $1
		RETURNING ` + userColumns
	return scanUser(r.pool.QueryRow(
		ctx,
		query,
		id,
		params.DisplayName,
		params.Timezone,
		params.TargetJLPT,
		params.DailyNewCards,
		params.NotifyEnabled,
		params.NotifyHour,
	))
}

func (r *PostgresRepository) UpdateFCMToken(ctx context.Context, id uuid.UUID, fcmToken string) error {
	query := `
		UPDATE users
		SET fcm_token  = $2,
		    updated_at = NOW()
		WHERE id = $1
	`
	tag, err := r.pool.Exec(ctx, query, id, fcmToken)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *PostgresRepository) SaveRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	query := `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`
	_, err := r.pool.Exec(ctx, query, userID, tokenHash, expiresAt)
	return err
}

func (r *PostgresRepository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (*RefreshToken, error) {
	query := `
		SELECT id, user_id, token_hash, expires_at, created_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`
	var rt RefreshToken
	err := r.pool.QueryRow(ctx, query, tokenHash).Scan(
		&rt.ID, &rt.UserID, &rt.TokenHash, &rt.ExpiresAt, &rt.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidToken
		}
		return nil, err
	}
	return &rt, nil
}

func (r *PostgresRepository) DeleteRefreshTokenByHash(ctx context.Context, tokenHash string) error {
	query := `DELETE FROM refresh_tokens WHERE token_hash = $1`
	_, err := r.pool.Exec(ctx, query, tokenHash)
	return err
}
