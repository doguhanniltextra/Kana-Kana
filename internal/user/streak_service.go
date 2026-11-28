package user

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/doguhan/phone-app/pkg/clock"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// StreakService persists streak state and keeps a short-lived Redis cache.
type StreakService struct {
	pool *pgxpool.Pool
	rdb  streakRedis
}

type streakRedis interface {
	Get(context.Context, string) *redis.StringCmd
	Set(context.Context, string, interface{}, time.Duration) *redis.StatusCmd
}

func NewStreakService(pool *pgxpool.Pool, rdb streakRedis) *StreakService {
	return &StreakService{pool: pool, rdb: rdb}
}

// UpdateStreak advances a user's streak based on their local calendar day.
func (s *StreakService) UpdateStreak(ctx context.Context, userID string, now time.Time) (int, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return 0, fmt.Errorf("parse user id: %w", err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `INSERT INTO user_stats (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`, id); err != nil {
		return 0, err
	}
	var streak int
	var lastReview *time.Time
	var timezone string
	err = tx.QueryRow(ctx, `SELECT us.current_streak, us.last_review_at, u.timezone
		FROM user_stats us JOIN users u ON u.id = us.user_id WHERE us.user_id = $1 FOR UPDATE OF us`, id).
		Scan(&streak, &lastReview, &timezone)
	if err != nil {
		return 0, err
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc = time.UTC
	}
	if lastReview == nil || !clock.IsStreakActive(*lastReview, now, loc) {
		streak = 1
	} else if !clock.UserDay(*lastReview, loc).Equal(clock.UserDay(now, loc)) {
		streak++
	}
	if _, err := tx.Exec(ctx, `UPDATE user_stats SET current_streak = $2, longest_streak = GREATEST(longest_streak, $2), last_review_at = $3 WHERE user_id = $1`, id, streak, now); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	if s.rdb != nil {
		ttl := time.Duration(clock.SecondsUntilEndOfDay(now, loc)) * time.Second
		if ttl > 0 {
			_ = s.rdb.Set(ctx, streakKey(userID), strconv.Itoa(streak), ttl).Err()
		}
	}
	return streak, nil
}

// GetStreak reads Redis first, then falls back to PostgreSQL. It returns zero
// when the user ID is invalid or the database cannot be read.
func (s *StreakService) GetStreak(ctx context.Context, userID string) int {
	if s.rdb != nil {
		value, err := s.rdb.Get(ctx, streakKey(userID)).Int()
		if err == nil {
			return value
		}
		if !errors.Is(err, redis.Nil) { /* use the database fallback */
		}
	}
	id, err := uuid.Parse(userID)
	if err != nil {
		return 0
	}
	var streak int
	if err := s.pool.QueryRow(ctx, `SELECT current_streak FROM user_stats WHERE user_id = $1`, id).Scan(&streak); err != nil {
		return 0
	}
	return streak
}

func streakKey(userID string) string { return "streak:" + userID }
