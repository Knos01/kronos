package domain

import (
	"testing"
	"time"
)

func TestIntervalScheduleDueTime(t *testing.T) {
	everyThreeDays := IntervalSchedule{Interval: 72 * time.Hour}
	createdAt := mustParse(t, "2026-11-01T08:00:00Z")

	t.Run("one interval after the latest completion", func(t *testing.T) {
		got := everyThreeDays.DueTime(mustParse(t, "2026-11-10T09:30:00Z"), createdAt)
		assertSameInstant(t, got, mustParse(t, "2026-11-13T09:30:00Z"))
	})

	t.Run("one interval after creation when never completed", func(t *testing.T) {
		got := everyThreeDays.DueTime(time.Time{}, createdAt)
		assertSameInstant(t, got, mustParse(t, "2026-11-04T08:00:00Z"))
	})

	// The interval is elapsed time (AD-009): across a clock change the local
	// due time moves by one hour.
	t.Run("72 elapsed hours across the spring clock change", func(t *testing.T) {
		got := everyThreeDays.DueTime(romeTime(t, "2026-03-27 12:00"), createdAt)
		assertSameInstant(t, got, romeTime(t, "2026-03-30 13:00"))
	})

	t.Run("72 elapsed hours across the autumn clock change", func(t *testing.T) {
		got := everyThreeDays.DueTime(romeTime(t, "2026-10-23 12:00"), createdAt)
		assertSameInstant(t, got, romeTime(t, "2026-10-26 11:00"))
	})
}

// romeTime reads a wall-clock time in Europe/Rome, the household's time zone.
func romeTime(t *testing.T, value string) time.Time {
	t.Helper()
	rome, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatalf("load Europe/Rome: %v", err)
	}
	parsed, err := time.ParseInLocation("2006-01-02 15:04", value, rome)
	if err != nil {
		t.Fatalf("bad test time %q: %v", value, err)
	}
	return parsed
}

func assertSameInstant(t *testing.T, got, want time.Time) {
	t.Helper()
	if !got.Equal(want) {
		t.Errorf("got %s, want %s", got.UTC(), want.UTC())
	}
}
