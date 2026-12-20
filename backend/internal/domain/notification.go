package domain

import "time"

// RED stubs.

type NotificationKind string

const (
	FirstOverdue  NotificationKind = "overdue"
	DailyReminder NotificationKind = "reminder"
)

type Notification struct {
	TaskID string
	Kind   NotificationKind
	Day    Date
}

type NotificationPolicy struct {
	Location              *time.Location
	ReminderAt            ClockTime
	QuietFrom, QuietUntil ClockTime
}

func (p NotificationPolicy) Owed(taskID string, due, now time.Time, sent []Notification) []Notification {
	return nil
}
