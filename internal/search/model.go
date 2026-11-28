package search

import "errors"

var (
	ErrEntryNotFound = errors.New("dictionary entry not found")
	ErrInvalidQuery  = errors.New("search query cannot be empty")
	ErrEmptyText     = errors.New("analysis text cannot be empty")
)
