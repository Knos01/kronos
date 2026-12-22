package mqtt

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// Undos is what the undo handler needs from the store.
type Undos interface {
	LatestCompletion(ctx context.Context, taskID string) (*domain.Completion, error)
	CancelCompletion(ctx context.Context, completion domain.Completion, at time.Time) error
}

// UndoHandler cancels a task's latest completion, if it is recent enough
// (FR-021).
type UndoHandler struct {
	completions Undos
	policy      domain.CompletionPolicy
	now         func() time.Time
	logger      *slog.Logger
	onUndone    func(taskID string)
}

// NewUndoHandler returns a handler with the contract's 10-minute limit. now
// gives the receive time. onUndone is called after each cancelled completion,
// so the task's state can be republished; it must not block, because it runs
// on the MQTT client's delivery goroutine.
func NewUndoHandler(completions Undos, now func() time.Time, logger *slog.Logger, onUndone func(taskID string)) *UndoHandler {
	return &UndoHandler{
		completions: completions,
		policy:      domain.NewCompletionPolicy(),
		now:         now,
		logger:      logger,
		onUndone:    onUndone,
	}
}

// Handle processes the undo event received on topic. Like DoneHandler.Handle
// it reports every outcome in the log. An unknown task has no completion, so
// its undo is ignored.
func (h *UndoHandler) Handle(ctx context.Context, topic string) {
	taskID, ok := TaskIDFromUndoTopic(topic)
	if !ok {
		h.logger.Warn("undo_event_rejected", "reason", "malformed_topic", "topic", topic)
		return
	}
	now := h.now()
	latest, err := h.completions.LatestCompletion(ctx, taskID)
	if err != nil {
		h.logger.Error("undo_event_failed", "task_id", taskID, "error", err)
		return
	}
	if !h.policy.CanUndo(latest, now) {
		h.logger.Info("undo_event_ignored", "task_id", taskID, "reason", "no_recent_completion")
		return
	}
	if err := h.completions.CancelCompletion(ctx, *latest, now); err != nil {
		h.logger.Error("undo_event_failed", "task_id", taskID, "error", err)
		return
	}
	h.logger.Info("undo_event_applied", "task_id", taskID)
	h.onUndone(taskID)
}

// HandleEvents passes undo events to undo and every other event to done.
func HandleEvents(done, undo HandleFunc) HandleFunc {
	return func(ctx context.Context, topic string) {
		if strings.HasSuffix(topic, undoSuffix) {
			undo(ctx, topic)
			return
		}
		done(ctx, topic)
	}
}
