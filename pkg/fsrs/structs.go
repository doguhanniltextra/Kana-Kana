package fsrs

import "time"

// CardState represents the learning phase of a card in FSRS.
type CardState int16

const (
	StateNew        CardState = 0
	StateLearning   CardState = 1
	StateReview     CardState = 2
	StateRelearning CardState = 3
)

// Rating represents the user's self-evaluation of recall difficulty.
type Rating int

const (
	Again Rating = 1
	Hard  Rating = 2
	Good  Rating = 3
	Easy  Rating = 4
)

// Card holds the FSRS memory state for a single user-card pair.
type Card struct {
	Stability      float64
	Difficulty     float64
	Retrievability float64
	State          CardState
	Due            time.Time
	LastReview     *time.Time
	Reps           int
	Lapses         int
}

// Scheduler computes the next FSRS state and optimal review intervals.
type Scheduler interface {
	Schedule(card Card, rating Rating, now time.Time) (Card, error)
	OptimalInterval(card Card, targetRetention float64) time.Duration
}
