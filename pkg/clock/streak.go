package clock

import "time"

// UserDay returns midnight at the start of now's calendar day in tz.
// A nil location is treated as UTC.
func UserDay(now time.Time, tz *time.Location) time.Time {
	if tz == nil {
		tz = time.UTC
	}
	local := now.In(tz)
	year, month, day := local.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, tz)
}

// IsStreakActive reports whether the last review occurred today or yesterday
// in the user's timezone. A nil location is treated as UTC.
func IsStreakActive(lastReview, now time.Time, tz *time.Location) bool {
	lastDay := UserDay(lastReview, tz)
	today := UserDay(now, tz)
	yesterday := today.AddDate(0, 0, -1)
	return lastDay.Equal(today) || lastDay.Equal(yesterday)
}

// SecondsUntilEndOfDay returns the whole seconds until the next local
// midnight. The duration is based on the actual elapsed time, so daylight
// saving transitions are handled correctly. A nil location is treated as UTC.
func SecondsUntilEndOfDay(now time.Time, tz *time.Location) int {
	if tz == nil {
		tz = time.UTC
	}
	today := UserDay(now, tz)
	nextDay := today.AddDate(0, 0, 1)
	return int(nextDay.Sub(now).Seconds())
}
