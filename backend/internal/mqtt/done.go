package mqtt

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// Completions is what the done handler needs from the store.
type Completions interface {
	LatestCompletion(ctx context.Context, taskID string) (*domain.Completion, error)
	SaveCompletion(ctx context.Context, completion domain.Completion) error
}

// DoneHandler turns a done event into a stored completion, unless it only
// repeats the latest one (FR-014).
type DoneHandler struct {
	completions Completions
	policy      domain.CompletionPolicy
	now         func() time.Time
	logger      *slog.Logger
	onStored    func(taskID string)
}

// NewDoneHandler returns a handler with the contract's 60-second duplicate
// window. now gives the receive time: devices send no clock, so the backend
// timestamps each event when it arrives. onStored, if not nil, is called
// after each stored completion, so the task's state can be republished; it
// must not block, because it runs on the MQTT client's delivery goroutine.
func NewDoneHandler(completions Completions, now func() time.Time, logger *slog.Logger, onStored func(taskID string)) *DoneHandler {
	return &DoneHandler{
		completions: completions,
		policy:      domain.NewCompletionPolicy(),
		now:         now,
		logger:      logger,
		onStored:    onStored,
	}
}

// Handle processes the done event received on topic. It reports every
// outcome in the log: Paho acknowledges the message when Handle returns,
// whatever the outcome, so an error here cannot reach the broker.
func (h *DoneHandler) Handle(ctx context.Context, topic string) {
	taskID, ok := TaskIDFromDoneTopic(topic)
	if !ok {
		h.logger.Warn("done_event_rejected", "reason", "malformed_topic", "topic", topic)
		return
	}
	completion := domain.Completion{TaskID: taskID, CompletedAt: h.now(), Source: domain.SourcePanel}

	latest, err := h.completions.LatestCompletion(ctx, taskID)
	if err != nil {
		h.logger.Error("done_event_failed", "task_id", taskID, "error", err)
		return
	}
	if h.policy.IsDuplicate(latest, completion) {
		h.logger.Info("done_event_duplicate", "task_id", taskID)
		return
	}

	err = h.completions.SaveCompletion(ctx, completion)
	switch {
	case errors.Is(err, domain.ErrUnknownTask):
		h.logger.Warn("done_event_rejected", "task_id", taskID, "reason", "unknown_task")
	case err != nil:
		h.logger.Error("done_event_failed", "task_id", taskID, "error", err)
	default:
		h.logger.Info("done_event_received", "task_id", taskID)
		if h.onStored != nil {
			h.onStored(taskID)
		}
	}
}
