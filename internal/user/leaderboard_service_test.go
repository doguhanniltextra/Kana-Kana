package user

import (
	"context"
	"sort"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

type fakeLeaderboardRedis struct {
	sets map[string]map[string]float64
}

func newFakeLeaderboardRedis() *fakeLeaderboardRedis {
	return &fakeLeaderboardRedis{sets: make(map[string]map[string]float64)}
}

func (f *fakeLeaderboardRedis) ZIncrBy(ctx context.Context, key string, increment float64, member string) *redis.FloatCmd {
	cmd := redis.NewFloatCmd(ctx)
	if f.sets[key] == nil {
		f.sets[key] = make(map[string]float64)
	}
	f.sets[key][member] += increment
	cmd.SetVal(f.sets[key][member])
	return cmd
}

func (f *fakeLeaderboardRedis) ZRevRangeWithScores(ctx context.Context, key string, start, stop int64) *redis.ZSliceCmd {
	cmd := redis.NewZSliceCmd(ctx)
	rows := f.sorted(key)
	rows = sliceLeaderboard(rows, start, stop)
	cmd.SetVal(rows)
	return cmd
}

func (f *fakeLeaderboardRedis) ZRevRank(ctx context.Context, key, member string) *redis.IntCmd {
	cmd := redis.NewIntCmd(ctx)
	for i, row := range f.sorted(key) {
		if row.Member == member {
			cmd.SetVal(int64(i))
			return cmd
		}
	}
	cmd.SetErr(redis.Nil)
	return cmd
}

func (f *fakeLeaderboardRedis) ZScore(ctx context.Context, key, member string) *redis.FloatCmd {
	cmd := redis.NewFloatCmd(ctx)
	score, ok := f.sets[key][member]
	if !ok {
		cmd.SetErr(redis.Nil)
	} else {
		cmd.SetVal(score)
	}
	return cmd
}

func (f *fakeLeaderboardRedis) ZRevRange(ctx context.Context, key string, start, stop int64) *redis.StringSliceCmd {
	cmd := redis.NewStringSliceCmd(ctx)
	rows := sliceLeaderboard(f.sorted(key), start, stop)
	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = row.Member.(string)
	}
	cmd.SetVal(ids)
	return cmd
}

func (f *fakeLeaderboardRedis) Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd {
	cmd := redis.NewBoolCmd(ctx)
	cmd.SetVal(true)
	return cmd
}

func (f *fakeLeaderboardRedis) sorted(key string) []redis.Z {
	rows := make([]redis.Z, 0, len(f.sets[key]))
	for member, score := range f.sets[key] {
		rows = append(rows, redis.Z{Member: member, Score: score})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Score == rows[j].Score {
			return rows[i].Member.(string) > rows[j].Member.(string)
		}
		return rows[i].Score > rows[j].Score
	})
	return rows
}

func sliceLeaderboard(rows []redis.Z, start, stop int64) []redis.Z {
	if start < 0 {
		start = int64(len(rows)) + start
	}
	if stop < 0 {
		stop = int64(len(rows)) + stop
	}
	if start < 0 {
		start = 0
	}
	if start >= int64(len(rows)) || stop < start {
		return nil
	}
	if stop >= int64(len(rows)) {
		stop = int64(len(rows)) - 1
	}
	return rows[start : stop+1]
}

func TestLeaderboardThreeUsersAndNeighbors(t *testing.T) {
	ctx := context.Background()
	service := NewLeaderboardService(newFakeLeaderboardRedis())
	week := WeekKey(time.Now().UTC())
	for _, score := range []struct {
		user string
		xp   int
	}{{"alice", 15}, {"bob", 30}, {"carol", 20}} {
		if err := service.AddXP(ctx, score.user, score.xp, week); err != nil {
			t.Fatalf("AddXP(%s): %v", score.user, err)
		}
	}

	top := service.GetTopN(ctx, week, 3)
	if len(top) != 3 || top[0].UserID != "bob" || top[0].XP != 30 || top[0].Rank != 1 ||
		top[1].UserID != "carol" || top[2].UserID != "alice" {
		t.Fatalf("unexpected leaderboard: %#v", top)
	}
	if rank, xp := service.GetUserRank(ctx, "carol", week); rank != 2 || xp != 20 {
		t.Fatalf("GetUserRank() = (%d, %d), want (2, 20)", rank, xp)
	}
	neighbors := service.GetUserNeighbors(ctx, "carol", week, 5)
	if len(neighbors) != 3 || neighbors[0].UserID != "bob" || neighbors[1].UserID != "carol" || neighbors[2].UserID != "alice" {
		t.Fatalf("unexpected neighbors: %#v", neighbors)
	}
}

func TestWeekKeyUsesISOWeekYear(t *testing.T) {
	got := WeekKey(time.Date(2021, time.January, 1, 12, 0, 0, 0, time.UTC))
	if got != "2020-W53" {
		t.Fatalf("WeekKey() = %q, want 2020-W53", got)
	}
}

func TestWeekTTLEndsAtFollowingMondayUTC(t *testing.T) {
	now := time.Date(2026, time.November, 28, 12, 0, 0, 0, time.UTC)
	ttl, err := weekTTL("2026-W48", now)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, time.November, 30, 0, 0, 0, 0, time.UTC).Sub(now)
	if ttl != want {
		t.Fatalf("weekTTL() = %s, want %s", ttl, want)
	}
}
