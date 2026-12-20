package domain

import "time"

// RED stub.

type Schedule string

const (
	ScheduleInterval Schedule = "interval"
	ScheduleCalendar Schedule = "calendar"
)

type Task struct {
	ID              string
	Name            string
	Schedule        Schedule
	Interval        time.Duration
	YellowThreshold time.Duration
}

func ValidTaskID(id string) bool { return false }
