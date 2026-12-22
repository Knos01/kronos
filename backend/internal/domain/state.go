package domain

import "time"

// TaskState is the colour of a task at an instant (FR-003). The values are
// the ones published on MQTT (task state and MQTT contract).
type TaskState string

// The three task states, green, yellow and red on the panel.
const (
	UpToDate TaskState = "up_to_date"
	DueSoon  TaskState = "due_soon"
	Overdue  TaskState = "overdue"
)

// StateAt derives the state of a task from its due time (FR-004). Both
// boundaries are inclusive: the task is due soon from due minus the yellow
// threshold, and overdue from the due time itself.
func StateAt(now, due time.Time, yellowThreshold time.Duration) TaskState {
	switch {
	case !now.Before(due):
		return Overdue
	case !now.Before(due.Add(-yellowThreshold)):
		return DueSoon
	default:
		return UpToDate
	}
}

// CurrentState derives the state of task at now from its latest effective
// completion (nil if it was never done), as AD-009 asks: the state is never
// stored. A calendar task follows its schedule in calendar. With no
// collection left it is up to date until the calendar's last valid day, and
// has no state after it (FR-060) or without a schedule.
func CurrentState(task Task, calendar Calendar, latest *Completion, now time.Time) (TaskState, bool) {
	due, ok := DueTime(task, calendar, latest, now)
	if ok {
		return StateAt(now, due, task.YellowThreshold), true
	}
	if schedule, ok := calendar[task.ID]; ok && schedule.ValidAt(now) {
		return UpToDate, true
	}
	return "", false
}

// DueTime returns the due time the household is working towards at now, given
// the task's latest effective completion (nil if it was never done). It
// returns false for a calendar task with no schedule or no collection left.
func DueTime(task Task, calendar Calendar, latest *Completion, now time.Time) (time.Time, bool) {
	if task.Schedule == ScheduleCalendar {
		schedule, ok := calendar[task.ID]
		if !ok {
			return time.Time{}, false
		}
		return schedule.DueTime(latest, now)
	}
	var lastCompletedAt time.Time
	if latest != nil {
		lastCompletedAt = latest.CompletedAt
	}
	return IntervalSchedule{Interval: task.Interval}.DueTime(lastCompletedAt, task.CreatedAt), true
}
