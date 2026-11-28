package clock

import "time"

// Clock provides the current time. Services can receive a Clock so their
// behavior can be controlled in tests.
type Clock interface {
	Now() time.Time
}

// RealClock reads the current system time.
type RealClock struct{}

// Now returns the current local time.
func (RealClock) Now() time.Time {
	return time.Now()
}
