package fsrs

import (
	"math"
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

func TestSchedule_AllStatesAndRatingsAreDeterministic(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	sched := NewScheduler(0.9)
	cases := []struct {
		name       string
		state      CardState
		rating     Rating
		wantState  CardState
		wantLapses int
	}{
		{"new again", StateNew, Again, StateLearning, 0},
		{"new hard", StateNew, Hard, StateLearning, 0},
		{"new good", StateNew, Good, StateLearning, 0},
		{"new easy", StateNew, Easy, StateReview, 0},
		{"learning again", StateLearning, Again, StateLearning, 0},
		{"learning hard", StateLearning, Hard, StateLearning, 0},
		{"learning good", StateLearning, Good, StateReview, 0},
		{"learning easy", StateLearning, Easy, StateReview, 0},
		{"review again", StateReview, Again, StateRelearning, 1},
		{"review hard", StateReview, Hard, StateReview, 0},
		{"review good", StateReview, Good, StateReview, 0},
		{"review easy", StateReview, Easy, StateReview, 0},
		{"relearning again", StateRelearning, Again, StateRelearning, 0},
		{"relearning hard", StateRelearning, Hard, StateRelearning, 0},
		{"relearning good", StateRelearning, Good, StateReview, 0},
		{"relearning easy", StateRelearning, Easy, StateReview, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			card := Card{State: tc.state, Due: now, Stability: 10, Difficulty: 5, Reps: 2, Lapses: 3}
			if tc.state == StateNew {
				card.Stability, card.Difficulty, card.Reps, card.Lapses = 0, 0, 0, 0
			} else {
				last := now.Add(-24 * time.Hour)
				card.LastReview = &last
			}
			got, err := sched.Schedule(card, tc.rating, now)
			require.NoError(t, err)
			assert.Equal(t, tc.wantState, got.State)
			assert.Equal(t, card.Reps+1, got.Reps)
			assert.Equal(t, card.Lapses+tc.wantLapses, got.Lapses)
			assert.True(t, got.Due.After(now))
			assert.True(t, got.LastReview.Equal(now))
			assert.Positive(t, got.Stability)
			assert.GreaterOrEqual(t, got.Difficulty, 1.0)
			assert.LessOrEqual(t, got.Difficulty, 10.0)
		})
	}
}

func TestSchedule_DefaultAndNegativeInputFieldsAreSafe(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	next, err := NewScheduler(0.9).Schedule(Card{State: StateNew, Due: now, Reps: -8, Lapses: -2}, Good, now)
	require.NoError(t, err)
	assert.Equal(t, 1, next.Reps)
	assert.Equal(t, 0, next.Lapses)
	assert.Equal(t, StateLearning, next.State)
	assert.False(t, next.LastReview.IsZero())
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

func TestOptimalInterval_BoundsInvalidAndExtremeStability(t *testing.T) {
	sched := NewScheduler(0.9)
	for _, stability := range []float64{-1, 0} {
		assert.Equal(t, 24*time.Hour, sched.OptimalInterval(Card{Stability: stability}, 0.9))
	}
	for _, retention := range []float64{0, -1, 1, 2} {
		assert.Positive(t, sched.OptimalInterval(Card{Stability: 10}, retention))
	}
	for _, stability := range []float64{1e300, math.Inf(1)} {
		got := sched.OptimalInterval(Card{Stability: stability}, 0.9)
		assert.Positive(t, got)
		assert.LessOrEqual(t, got, time.Duration(math.MaxInt64))
	}
}
