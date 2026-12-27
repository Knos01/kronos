package domain

import (
	"slices"
	"time"
)

// NotificationKind tells the first message about a red task from the daily
// reminders that follow it (OD-008).
type NotificationKind string

// The two kinds of notification.
const (
	FirstOverdue  NotificationKind = "overdue"
	DailyReminder NotificationKind = "reminder"
)

// Notification is one message owed or sent about a red task. Its task, the
// due time of its red period, its kind and its local day identify it, so the
// notification log can refuse a second one.
type Notification struct {
	TaskID string
	Due    time.Time // when the red period began; a completion starts a new one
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
// QuietUntil. Times are wall-clock times in Location.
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
// red period count, so the caller may pass more. It is empty before the due
// time and during the quiet hours. At most one first message is owed per red
// period, and at most one reminder per day: only from the day after the first
// message was delivered, and never for a collection task (OD-034). A reminder
// that was not sent on its day is not sent later.
func (p NotificationPolicy) Owed(task Task, due, now time.Time, sent []Notification) []Notification {
	if now.Before(due) || p.Quiet(now) {
		return nil
	}
	sent = slices.DeleteFunc(slices.Clone(sent), func(n Notification) bool {
		return n.TaskID != task.ID || !n.Due.Equal(due)
	})
	today := DateAt(now, p.Location)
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

// RemindsAt returns when the household is reminded of an interval task that is
// due at due, seen from now: at the due time or when the quiet hours after it
// end and, from the next day on, at ReminderAt of the present day.
func (p NotificationPolicy) RemindsAt(due, now time.Time) time.Time {
	first := due
	if p.Quiet(due) {
		first = DateAt(due, p.Location).at(p.QuietUntil, p.Location)
		if first.Before(due) {
			first = DateAt(due, p.Location).addDays(1).at(p.QuietUntil, p.Location)
		}
	}
	today := DateAt(now, p.Location)
	if DateAt(first, p.Location).before(today) {
		return today.at(p.ReminderAt, p.Location)
	}
	return first
}

// BeforeQuiet returns now or, during the quiet hours, when they began.
func (p NotificationPolicy) BeforeQuiet(now time.Time) time.Time {
	if !p.Quiet(now) {
		return now
	}
	today := DateAt(now, p.Location)
	if began := today.at(p.QuietFrom, p.Location); !began.After(now) {
		return began
	}
	return today.addDays(-1).at(p.QuietFrom, p.Location)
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
