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

// CurrentState RED stub.
func CurrentState(task Task, latest *Completion, now time.Time) (TaskState, bool) { return "", false }
