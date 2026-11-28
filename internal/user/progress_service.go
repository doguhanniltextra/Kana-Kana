package user

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ProgressService persists lifetime XP and mirrors earned XP to the weekly leaderboard.
type ProgressService struct {
	pool        *pgxpool.Pool
	leaderboard *LeaderboardService
	streaks     *StreakService
}

func NewProgressService(pool *pgxpool.Pool, leaderboard *LeaderboardService, streaks *StreakService) *ProgressService {
	return &ProgressService{pool: pool, leaderboard: leaderboard, streaks: streaks}
}

func (s *ProgressService) UpdateStreak(ctx context.Context, userID string, now time.Time) (int, error) {
	return s.streaks.UpdateStreak(ctx, userID, now)
}

func (s *ProgressService) AddXP(ctx context.Context, userID uuid.UUID, xp int, week string) error {
	if xp <= 0 {
		return nil
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO user_stats (user_id, total_xp) VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET total_xp = user_stats.total_xp + EXCLUDED.total_xp`, userID, xp); err != nil {
		return fmt.Errorf("update total xp: %w", err)
	}
	if err := s.leaderboard.AddXP(ctx, userID.String(), xp, week); err != nil {
		return fmt.Errorf("update weekly leaderboard: %w", err)
	}
	return nil
}
