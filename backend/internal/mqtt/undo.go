package mqtt

import (
	"context"
	"log/slog"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// Undos is what the undo handler needs from the store.
type Undos interface {
	LatestCompletion(ctx context.Context, taskID string) (*domain.Completion, error)
	CancelCompletion(ctx context.Context, completion domain.Completion, at time.Time) error
}

// UndoHandler is a stub.
type UndoHandler struct{}

// NewUndoHandler is a stub.
func NewUndoHandler(completions Undos, now func() time.Time, logger *slog.Logger, onUndone func(taskID string)) *UndoHandler {
	return &UndoHandler{}
}

// Handle is a stub.
func (h *UndoHandler) Handle(ctx context.Context, topic string) {}

// HandleEvents is a stub.
func HandleEvents(done, undo HandleFunc) HandleFunc { return done }
