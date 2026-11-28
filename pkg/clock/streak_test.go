package clock

import (
	"testing"
	"time"
)

func mustLoadLocation(t *testing.T, name string) *time.Location {
	t.Helper()
	location, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("load location %q: %v", name, err)
	}
	return location
}

func TestUserDayTokyo2330(t *testing.T) {
	tokyo := mustLoadLocation(t, "Asia/Tokyo")
	now := time.Date(2026, time.January, 12, 23, 30, 0, 0, tokyo)
	got := UserDay(now, tokyo)
	want := time.Date(2026, time.January, 12, 0, 0, 0, 0, tokyo)
	if !got.Equal(want) {
		t.Fatalf("UserDay() = %v, want %v", got, want)
	}
}

func TestUserDaySameInstantCanFallOnDifferentDates(t *testing.T) {
	tokyo := mustLoadLocation(t, "Asia/Tokyo")
	newYork := mustLoadLocation(t, "America/New_York")
	now := time.Date(2026, time.January, 12, 1, 0, 0, 0, time.UTC)
	tokyoDay := UserDay(now, tokyo)
	newYorkDay := UserDay(now, newYork)
	if tokyoDay.Day() == newYorkDay.Day() && tokyoDay.Month() == newYorkDay.Month() {
		t.Fatalf("expected different local dates, got Tokyo %v and New York %v", tokyoDay, newYorkDay)
	}
}

func TestIsStreakActiveYesterdayAndTwoDaysAgo(t *testing.T) {
	tokyo := mustLoadLocation(t, "Asia/Tokyo")
	now := time.Date(2026, time.January, 12, 12, 0, 0, 0, tokyo)

	if !IsStreakActive(now.AddDate(0, 0, -1), now, tokyo) {
		t.Fatal("yesterday's review should keep the streak active")
	}
	if IsStreakActive(now.AddDate(0, 0, -2), now, tokyo) {
		t.Fatal("a review two days ago should not keep the streak active")
	}
}

func TestSecondsUntilEndOfDay(t *testing.T) {
	tokyo := mustLoadLocation(t, "Asia/Tokyo")
	now := time.Date(2026, time.January, 12, 23, 30, 0, 0, tokyo)
	if got, want := SecondsUntilEndOfDay(now, tokyo), 30*60; got != want {
		t.Fatalf("SecondsUntilEndOfDay() = %d, want %d", got, want)
	}
}

func TestSecondsUntilEndOfDayAcrossDST(t *testing.T) {
	newYork := mustLoadLocation(t, "America/New_York")
	// The spring-forward day is 23 hours long. At noon, 12 elapsed hours
	// remain until the next midnight; the skipped hour was earlier that day.
	now := time.Date(2026, time.March, 8, 12, 0, 0, 0, newYork)
	if got, want := SecondsUntilEndOfDay(now, newYork), 12*60*60; got != want {
		t.Fatalf("SecondsUntilEndOfDay() = %d, want %d", got, want)
	}
}
