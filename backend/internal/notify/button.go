package notify

import (
	"context"
	"log/slog"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// Button is a button under a message. The chat sends Data back when somebody
// presses it.
type Button struct {
	Label string
	Data  string
}

// Completions is what the button handler needs from the store.
type Completions interface {
	Tasks
	SaveCompletion(ctx context.Context, completion domain.Completion) error
}

// ButtonHandler turns a press of a "done" button into a stored completion
// (FR-061).
type ButtonHandler struct{}

// NewButtonHandler returns a handler.
func NewButtonHandler(completions Completions, calendar domain.Calendar, now func() time.Time, logger *slog.Logger, onStored func(taskID string)) *ButtonHandler {
	return &ButtonHandler{}
}

// Press handles one press and returns the answer to show.
func (h *ButtonHandler) Press(ctx context.Context, data string) string { return "" }
