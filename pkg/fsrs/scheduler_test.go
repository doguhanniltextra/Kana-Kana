package fsrs

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSchedule_NewCard_Ratings(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	sched := NewScheduler(0.9)

	t.Run("Again keeps short interval", func(t *testing.T) {
		next, err := sched.Schedule(Card{State: StateNew, Due: now}, Again, now)
		require.NoError(t, err)
		assert.Equal(t, 1, next.Reps)
		assert.True(t, next.Due.After(now))
		require.NotNil(t, next.LastReview)
		assert.True(t, next.LastReview.Equal(now))
	})

	t.Run("Good schedules ahead", func(t *testing.T) {
		next, err := sched.Schedule(Card{State: StateNew, Due: now}, Good, now)
		require.NoError(t, err)
		assert.Equal(t, 1, next.Reps)
		assert.Positive(t, next.Stability)
		assert.True(t, next.Due.After(now))
	})

	t.Run("Easy schedules at least 4 days", func(t *testing.T) {
		next, err := sched.Schedule(Card{State: StateNew, Due: now}, Easy, now)
		require.NoError(t, err)
		assert.Equal(t, StateReview, next.State)
		assert.GreaterOrEqual(t, next.Due.Sub(now), 4*24*time.Hour)
	})
}

func TestSchedule_ReviewCard_AgainIncreasesLapsesAndDifficulty(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	sched := NewScheduler(0.9)

	// Graduate card to Review via Easy, then lapse with Again.
	reviewCard, err := sched.Schedule(Card{State: StateNew, Due: now}, Easy, now)
	require.NoError(t, err)
	require.Equal(t, StateReview, reviewCard.State)

	later := reviewCard.Due
	lapsed, err := sched.Schedule(reviewCard, Again, later)
	require.NoError(t, err)
	assert.Equal(t, 1, lapsed.Lapses)
	assert.Equal(t, StateRelearning, lapsed.State)
	assert.Greater(t, lapsed.Difficulty, reviewCard.Difficulty)
	assert.Less(t, lapsed.Due.Sub(later), 24*time.Hour)
}

func TestSchedule_InvalidRating(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	sched := NewScheduler(0.9)

	_, err := sched.Schedule(Card{}, Rating(0), now)
	assert.ErrorIs(t, err, ErrInvalidRating)

	_, err = sched.Schedule(Card{}, Rating(5), now)
	assert.ErrorIs(t, err, ErrInvalidRating)
}

func TestOptimalInterval(t *testing.T) {
	sched := NewScheduler(0.9)

	assert.Equal(t, 24*time.Hour, sched.OptimalInterval(Card{Stability: 0}, 0.9))

	interval := sched.OptimalInterval(Card{Stability: 10}, 0.9)
	assert.Equal(t, 10*24*time.Hour, interval)
}
