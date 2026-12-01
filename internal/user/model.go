package user

import "errors"

var (
	ErrInvalidGoogleToken = errors.New("invalid google id token")
	ErrInvalidToken       = errors.New("invalid token")
	ErrTokenExpired       = errors.New("token expired")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidTimezone    = errors.New("invalid timezone")
	ErrInvalidNotifyHour  = errors.New("notify hour must be between 0 and 23")
	ErrInvalidTargetJLPT  = errors.New("target jlpt must be between 1 and 5")
	ErrInvalidDailyCards  = errors.New("daily new cards must be between 1 and 200")
	ErrInvalidDisplayName = errors.New("display name cannot be empty")
	ErrInvalidFCMToken    = errors.New("fcm token cannot be empty")
)
