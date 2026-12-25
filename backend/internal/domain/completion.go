package domain

import (
	"errors"
	"time"
)

// Where a completion came from. Step 1 records no person; attribution comes
// with Step 6 (OD-009).
const (
	SourcePanel    = "panel"    // a panel button
	SourceTelegram = "telegram" // a button under a Telegram message (FR-061)
)

// DefaultDuplicateWindow is the accepted window for duplicate done events
// (task state and MQTT contract).
const DefaultDuplicateWindow = 60 * time.Second

// DefaultUndoWindow is how long a completion can be undone (FR-021).
const DefaultUndoWindow = 10 * time.Minute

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
// a double press or a QoS 1 redelivery, is a duplicate. A completion can be
// undone while it is younger than UndoWindow (FR-021).
type CompletionPolicy struct {
	DuplicateWindow time.Duration
	UndoWindow      time.Duration
}

// NewCompletionPolicy returns a policy with the default windows.
func NewCompletionPolicy() CompletionPolicy {
	return CompletionPolicy{DuplicateWindow: DefaultDuplicateWindow, UndoWindow: DefaultUndoWindow}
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

// CanUndo reports whether an undo at now cancels latest, the latest effective
// completion of the task (nil if there is none).
func (p CompletionPolicy) CanUndo(latest *Completion, now time.Time) bool {
	return latest != nil && now.Sub(latest.CompletedAt) < p.UndoWindow
}
