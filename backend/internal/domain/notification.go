package domain

import (
	"slices"
	"time"
)

// NotificationKind tells apart the early notice of a collection (OD-037), the
// first message about a red task, and the daily reminders that follow it
// (OD-008).
type NotificationKind string

// The kinds of notification.
const (
	EarlyNotice   NotificationKind = "early"
	FirstOverdue  NotificationKind = "overdue"
	DailyReminder NotificationKind = "reminder"
)

// Notification is one message owed or sent about a task that is red, or about a
// collection to bring out later today. Its task, due time, kind and local day
// identify it, so the notification log can refuse a second one.
type Notification struct {
	TaskID string
	Due    time.Time // when the red period begins; a completion starts a new one
	Kind   NotificationKind
	Day    Date
	// DeliveredAt is when the message was sent, and zero until then. It is
	// not part of the message's identity.
	DeliveredAt time.Time
}

// Same reports whether n and other are the same message. Due times are
// compared as instants, whatever their location.
func (n Notification) Same(other Notification) bool {
	return n.TaskID == other.TaskID && n.Due.Equal(other.Due) && n.Kind == other.Kind && n.Day == other.Day
}

// NotificationPolicy is the household's notification policy (OD-008, FR-011,
// FR-012): one message when a task turns red, then one reminder a day at
// ReminderAt while it stays red, and nothing between QuietFrom and
// QuietUntil. A collection also gets one early notice on the day it is due
// (OD-037). Times are wall-clock times in Location.
type NotificationPolicy struct {
	Location              *time.Location
	ReminderAt            ClockTime
	QuietFrom, QuietUntil ClockTime
}

// HouseholdPolicy is the policy the owner chose (OD-008): reminders at 19:00
// and quiet hours from 22:00 to 08:00, in location.
func HouseholdPolicy(location *time.Location) NotificationPolicy {
	return NotificationPolicy{
		Location:   location,
		ReminderAt: ClockTime{Hour: 19},
		QuietFrom:  ClockTime{Hour: 22},
		QuietUntil: ClockTime{Hour: 8},
	}
}

// Owed returns the notifications owed at now for a task that is due at due,
// given the messages already recorded. Only the messages of this task and this
// red period count, so the caller may pass more. It is empty during the quiet
// hours and, but for the early notice of a collection, before the due time. At
// most one first message is owed per red period, and at most one reminder per
// day: only from the day after the first message was delivered, and never for a
// collection task (OD-034). A reminder that was not sent on its day is not sent
// later.
func (p NotificationPolicy) Owed(task Task, due, now time.Time, sent []Notification) []Notification {
	if p.Quiet(now) {
		return nil
	}
	sent = slices.DeleteFunc(slices.Clone(sent), func(n Notification) bool {
		return n.TaskID != task.ID || !n.Due.Equal(due)
	})
	today := DateAt(now, p.Location)
	if now.Before(due) {
		return p.earlyOwed(task, due, today, sent)
	}
	first := slices.IndexFunc(sent, func(n Notification) bool { return n.Kind == FirstOverdue })
	if first < 0 {
		return []Notification{{TaskID: task.ID, Due: due, Kind: FirstOverdue, Day: today}}
	}
	if task.Schedule == ScheduleCalendar {
		return nil // a missed collection is not made up (OD-034)
	}
	remindedToday := slices.ContainsFunc(sent, func(n Notification) bool {
		return n.Kind == DailyReminder && n.Day == today
	})
	reminderTime := today.at(p.ReminderAt, p.Location)
	delivered := sent[first].DeliveredAt
	if delivered.IsZero() || !DateAt(delivered, p.Location).before(today) || remindedToday || now.Before(reminderTime) {
		return nil
	}
	return []Notification{{TaskID: task.ID, Due: due, Kind: DailyReminder, Day: today}}
}

// earlyOwed returns the early notice of a collection task due later today,
// unless it is in sent. A computer that is off at the due time can still give
// it earlier in the day (OD-037).
func (p NotificationPolicy) earlyOwed(task Task, due time.Time, today Date, sent []Notification) []Notification {
	announced := slices.ContainsFunc(sent, func(n Notification) bool { return n.Kind == EarlyNotice })
	if task.Schedule != ScheduleCalendar || DateAt(due, p.Location) != today || announced {
		return nil
	}
	return []Notification{{TaskID: task.ID, Due: due, Kind: EarlyNotice, Day: today}}
}

// Quiet reports whether now falls in the quiet hours, which may run past
// midnight.
func (p NotificationPolicy) Quiet(now time.Time) bool {
	local := now.In(p.Location)
	minute := local.Hour()*60 + local.Minute()
	from := p.QuietFrom.Hour*60 + p.QuietFrom.Minute
	until := p.QuietUntil.Hour*60 + p.QuietUntil.Minute
	if from <= until {
		return minute >= from && minute < until
	}
	return minute >= from || minute < until
}
