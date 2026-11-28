package srs

import "errors"

var (
	ErrDeckNotFound       = errors.New("deck not found")
	ErrCardNotFound       = errors.New("card not found")
	ErrForbidden          = errors.New("forbidden")
	ErrInvalidDeckName    = errors.New("deck name cannot be empty")
	ErrInvalidCardContent = errors.New("card front and back cannot be empty")
	ErrInvalidRating      = errors.New("rating must be between 1 and 4")
)
