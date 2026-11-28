package user

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// LeaderboardEntry is one user's score and one-based position in a weekly leaderboard.
type LeaderboardEntry struct {
	UserID      string `json:"user_id"`
	DisplayName string `json:"display_name"`
	XP          int    `json:"xp"`
	Rank        int    `json:"rank"`
}

type leaderboardRedis interface {
	ZIncrBy(context.Context, string, float64, string) *redis.FloatCmd
	ZRevRangeWithScores(context.Context, string, int64, int64) *redis.ZSliceCmd
	ZRevRank(context.Context, string, string) *redis.IntCmd
	ZScore(context.Context, string, string) *redis.FloatCmd
	ZRevRange(context.Context, string, int64, int64) *redis.StringSliceCmd
	Expire(context.Context, string, time.Duration) *redis.BoolCmd
}

// LeaderboardService stores weekly XP totals in Redis sorted sets.
type LeaderboardService struct{ rdb leaderboardRedis }

func NewLeaderboardService(rdb leaderboardRedis) *LeaderboardService {
	return &LeaderboardService{rdb: rdb}
}

// WeekKey returns the ISO-8601 week key containing t (for example, 2026-W47).
func WeekKey(t time.Time) string {
	year, week := t.ISOWeek()
	return fmt.Sprintf("%04d-W%02d", year, week)
}

func leaderboardKey(weekKey string) string { return "leaderboard:weekly:" + weekKey }

// weekTTL returns the duration to the Monday 00:00 UTC immediately after the ISO week.
func weekTTL(weekKey string, now time.Time) (time.Duration, error) {
	year, week, err := ParseWeekKey(weekKey)
	if err != nil {
		return 0, err
	}
	jan4 := time.Date(year, time.January, 4, 0, 0, 0, 0, time.UTC)
	weekday := (int(jan4.Weekday()) + 6) % 7
	firstMonday := jan4.AddDate(0, 0, -weekday)
	expiresAt := firstMonday.AddDate(0, 0, week*7)
	ttl := expiresAt.Sub(now.UTC())
	if ttl < 0 {
		return 0, nil
	}
	return ttl, nil
}

// AddXP adds xp to a user's score and expires the set at the end of the week.
func (s *LeaderboardService) AddXP(ctx context.Context, userID string, xp int, weekKey string) error {
	key := leaderboardKey(weekKey)
	ttl, err := weekTTL(weekKey, time.Now())
	if err != nil {
		return err
	}
	if _, err := s.rdb.ZIncrBy(ctx, key, float64(xp), userID).Result(); err != nil {
		return err
	}
	return s.rdb.Expire(ctx, key, ttl).Err()
}

// GetTopN returns up to n users ordered by descending XP. Rank is one-based.
func (s *LeaderboardService) GetTopN(ctx context.Context, weekKey string, n int) []LeaderboardEntry {
	if n <= 0 {
		return nil
	}
	rows, err := s.rdb.ZRevRangeWithScores(ctx, leaderboardKey(weekKey), 0, int64(n-1)).Result()
	if err != nil {
		return nil
	}
	entries := make([]LeaderboardEntry, len(rows))
	for i, row := range rows {
		entries[i] = LeaderboardEntry{UserID: fmt.Sprint(row.Member), XP: int(row.Score), Rank: i + 1}
	}
	return entries
}

// GetUserRank returns the user's one-based rank and XP. Missing users return (0, 0).
func (s *LeaderboardService) GetUserRank(ctx context.Context, userID, weekKey string) (rank int, xp int) {
	key := leaderboardKey(weekKey)
	position, err := s.rdb.ZRevRank(ctx, key, userID).Result()
	if err != nil {
		return 0, 0
	}
	score, err := s.rdb.ZScore(ctx, key, userID).Result()
	if err != nil {
		return 0, 0
	}
	return int(position) + 1, int(score)
}

// GetUserNeighbors returns the user and up to radius entries on either side.
func (s *LeaderboardService) GetUserNeighbors(ctx context.Context, userID, weekKey string, radius int) []LeaderboardEntry {
	if radius < 0 {
		return nil
	}
	key := leaderboardKey(weekKey)
	position, err := s.rdb.ZRevRank(ctx, key, userID).Result()
	if err != nil {
		return nil
	}
	start := position - int64(radius)
	if start < 0 {
		start = 0
	}
	stop := position + int64(radius)
	ids, err := s.rdb.ZRevRange(ctx, key, start, stop).Result()
	if err != nil {
		return nil
	}
	entries := make([]LeaderboardEntry, 0, len(ids))
	for i, id := range ids {
		score, err := s.rdb.ZScore(ctx, key, id).Result()
		if err != nil {
			continue
		}
		entries = append(entries, LeaderboardEntry{UserID: id, XP: int(score), Rank: int(start) + i + 1})
	}
	return entries
}

// ParseWeekKey validates and parses a key into its ISO year and week.
func ParseWeekKey(key string) (int, int, error) {
	if len(key) != 8 || key[4] != '-' || key[5] != 'W' {
		return 0, 0, fmt.Errorf("invalid ISO week key %q", key)
	}
	var year, week int
	if _, err := fmt.Sscanf(key, "%04d-W%02d", &year, &week); err != nil || week < 1 || week > 53 {
		return 0, 0, fmt.Errorf("invalid ISO week key %q", key)
	}
	return year, week, nil
}
