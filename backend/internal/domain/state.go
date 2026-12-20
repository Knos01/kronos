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
// stored. A calendar task follows its schedule in calendar; it has no state
// without one, or after the calendar's last collection (FR-060).
func CurrentState(task Task, calendar Calendar, latest *Completion, now time.Time) (TaskState, bool) {
	if task.Schedule == ScheduleCalendar {
		schedule, ok := calendar[task.ID]
		if !ok {
			return "", false
		}
		due, ok := schedule.DueTime(latest, now)
		if !ok {
			return "", false
		}
		return StateAt(now, due, task.YellowThreshold), true
	}
	var lastCompletedAt time.Time
	if latest != nil {
		lastCompletedAt = latest.CompletedAt
	}
	due := IntervalSchedule{Interval: task.Interval}.DueTime(lastCompletedAt, task.CreatedAt)
	return StateAt(now, due, task.YellowThreshold), true
}
