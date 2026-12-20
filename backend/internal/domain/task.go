package domain

import (
	"regexp"
	"time"
)

// Schedule says how a task's due time is computed (FR-001).
type Schedule string

// The two schedule types.
const (
	// ScheduleInterval: due a fixed elapsed time after the latest completion (FR-007).
	ScheduleInterval Schedule = "interval"
	// ScheduleCalendar: due before the next collection day (FR-008, increment 1.4).
	ScheduleCalendar Schedule = "calendar"
)

// Task is a chore. Tasks are data: a task's behaviour follows from these
// fields and, for calendar tasks, from the collection calendar (FR-001).
type Task struct {
	ID       string
	Name     string
	Schedule Schedule
	// Interval is set for interval tasks only, and zero for calendar tasks.
	Interval        time.Duration
	YellowThreshold time.Duration
	// CreatedAt is when the task first appeared in the database. An interval
	// task that was never done counts its first interval from here.
	CreatedAt time.Time
}

// taskIDPattern is the task ID format of the task state and MQTT contract.
var taskIDPattern = regexp.MustCompile(`^[a-z0-9-]+$`)

// ValidTaskID reports whether id can name a task. Task IDs appear in MQTT
// topics, so they are limited to lower-case letters, digits and hyphens.
func ValidTaskID(id string) bool {
	return taskIDPattern.MatchString(id)
}
