package srs

import "github.com/doguhan/phone-app/pkg/fsrs"

// Rating is the user's review rating.
type Rating = fsrs.Rating

// CalculateXP returns XP earned for a review. Invalid ratings earn no XP.
func CalculateXP(rating Rating, difficulty float64, streakMultiplier float64) int {
	base := 0
	switch rating {
	case fsrs.Again:
		base = 5
	case fsrs.Hard:
		base = 8
	case fsrs.Good:
		base = 10
	case fsrs.Easy:
		base = 15
	default:
		return 0
	}
	if difficulty < 1 {
		difficulty = 1
	}
	if difficulty > 10 {
		difficulty = 10
	}
	if streakMultiplier < 1 {
		streakMultiplier = 1
	}
	if streakMultiplier > 2 {
		streakMultiplier = 2
	}
	return int(float64(base) * (difficulty / 5) * streakMultiplier)
}
