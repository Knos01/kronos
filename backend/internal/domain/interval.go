package domain

import "time"

// IntervalSchedule is a task that is due a fixed time after its latest
// completion (FR-007).
type IntervalSchedule struct {
	// Interval is elapsed time: three days is always 72 hours, also across
	// a daylight saving change (AD-009).
	Interval time.Duration
}

// DueTime returns when the task is next due. A zero lastCompletedAt means the
// task was never completed, so the interval counts from its creation.
func (s IntervalSchedule) DueTime(lastCompletedAt, createdAt time.Time) time.Time {
	start := lastCompletedAt
	if start.IsZero() {
		start = createdAt
	}
	return start.Add(s.Interval)
}
