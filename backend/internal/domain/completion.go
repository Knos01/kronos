package domain

import (
	"errors"
	"time"
)

// SourcePanel marks a completion that came from a panel button. Step 1 has
// no other source and records no person; attribution comes with Step 6.
const SourcePanel = "panel"

// DefaultDuplicateWindow is the accepted window for duplicate done events
// (task state and MQTT contract).
const DefaultDuplicateWindow = 60 * time.Second

// ErrUnknownTask means a completion names a task that does not exist. The
// task state and MQTT contract rejects such a done event and persists nothing.
var ErrUnknownTask = errors.New("unknown task")

// Completion is a fact: the task was done at this instant (FR-006).
type Completion struct {
	TaskID      string
	CompletedAt time.Time
	Source      string
}

// CompletionPolicy makes completion idempotent (FR-014): a done event that
// arrives within DuplicateWindow of the latest effective completion, such as
// a double press or a QoS 1 redelivery, is a duplicate.
type CompletionPolicy struct {
	DuplicateWindow time.Duration
}

// NewCompletionPolicy returns a policy with the default 60-second window.
func NewCompletionPolicy() CompletionPolicy {
	return CompletionPolicy{DuplicateWindow: DefaultDuplicateWindow}
}

// IsDuplicate reports whether next only repeats latest, the latest effective
// completion of the same task (nil if it was never done). Duplicates are not
// stored, so they never move the window.
func (p CompletionPolicy) IsDuplicate(latest *Completion, next Completion) bool {
	if latest == nil {
		return false
	}
	return next.CompletedAt.Sub(latest.CompletedAt) < p.DuplicateWindow
}

// CanUndo is a stub.
func (p CompletionPolicy) CanUndo(latest *Completion, now time.Time) bool { return false }
