package fsrs

import (
	"errors"
	"math"
	"time"

	gofsrsv3 "github.com/open-spaced-repetition/go-fsrs/v3"
)

const defaultDesiredRetention = 0.9

// ErrInvalidRating is returned when a rating outside Again(1)..Easy(4) is provided.
var ErrInvalidRating = errors.New("invalid fsrs rating: must be between 1 and 4")

// FSRSScheduler wraps go-fsrs/v3 with deterministic scheduling.
type FSRSScheduler struct {
	engine           *gofsrsv3.FSRS
	desiredRetention float64
}

// NewScheduler creates a deterministic FSRSScheduler targeting the given retention rate.
// If desiredRetention is outside (0, 1), it defaults to 0.9.
func NewScheduler(desiredRetention float64) *FSRSScheduler {
	if desiredRetention <= 0 || desiredRetention >= 1 {
		desiredRetention = defaultDesiredRetention
	}

	params := gofsrsv3.DefaultParam()
	params.RequestRetention = desiredRetention
	params.EnableFuzz = false

	return &FSRSScheduler{
		engine:           gofsrsv3.NewFSRS(params),
		desiredRetention: desiredRetention,
	}
}

// Schedule computes the updated card state after a review with the given rating at now.
func (s *FSRSScheduler) Schedule(card Card, rating Rating, now time.Time) (Card, error) {
	if rating < Again || rating > Easy {
		return Card{}, ErrInvalidRating
	}

	in := toExternalCard(card)
	info := s.engine.Next(in, now, gofsrsv3.Rating(rating))
	out := fromExternalCard(info.Card)
	out.Retrievability = s.engine.GetRetrievability(info.Card, now)

	return out, nil
}

// OptimalInterval estimates the duration until recall probability drops to targetRetention.
func (s *FSRSScheduler) OptimalInterval(card Card, targetRetention float64) time.Duration {
	if card.Stability <= 0 || math.IsNaN(card.Stability) {
		return 24 * time.Hour
	}
	if targetRetention <= 0 || targetRetention >= 1 {
		targetRetention = s.desiredRetention
	}

	// FSRS power-law forgetting curve inverse: I(r, S) = (S / Factor) * (r^(1/Decay) - 1)
	days := (card.Stability / s.engine.Factor) * (math.Pow(targetRetention, 1.0/s.engine.Decay) - 1.0)
	if math.IsNaN(days) || days < 1 {
		days = 1
	}
	// time.Duration stores nanoseconds in a signed int64. Bound the float before
	// conversion so unusually large (or infinite) stability cannot wrap negative.
	const maxWholeDurationDays = float64(math.MaxInt64 / int64(24*time.Hour))
	if math.IsInf(days, 1) || days >= maxWholeDurationDays {
		return time.Duration(math.MaxInt64)
	}

	return time.Duration(math.Round(days)) * 24 * time.Hour
}

func toExternalCard(c Card) gofsrsv3.Card {
	ext := gofsrsv3.Card{
		Stability:  c.Stability,
		Difficulty: c.Difficulty,
		State:      gofsrsv3.State(c.State),
		Due:        c.Due,
		Reps:       uint64(max(c.Reps, 0)),
		Lapses:     uint64(max(c.Lapses, 0)),
	}
	if c.LastReview != nil {
		ext.LastReview = *c.LastReview
	}
	return ext
}

func fromExternalCard(ext gofsrsv3.Card) Card {
	c := Card{
		Stability:  ext.Stability,
		Difficulty: ext.Difficulty,
		State:      CardState(ext.State),
		Due:        ext.Due,
		Reps:       int(ext.Reps),
		Lapses:     int(ext.Lapses),
	}
	if !ext.LastReview.IsZero() {
		lr := ext.LastReview
		c.LastReview = &lr
	}
	return c
}
