package notify

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// Button is a button under a message. The chat sends Data back when somebody
// presses it.
type Button struct {
	Label string
	Data  string
}

// Commands are the answers to the commands of the chat, by command, such as
// /stato.
type Commands map[string]func(ctx context.Context) Message

// maxButtonData is Telegram's limit for Button.Data, in bytes. It refuses the
// whole message if one button is over it.
const maxButtonData = 64

// donePrefix starts the data of a done button: done:{task ID}:{due time}. The
// due time, in Unix seconds, ties the button to one due period, so a button
// left in an old message cannot mark a later one as done.
const donePrefix = "done:"

func doneData(taskID string, due time.Time) string {
	return donePrefix + taskID + ":" + strconv.FormatInt(due.Unix(), 10)
}

// parseDoneData is the reverse of doneData.
func parseDoneData(data string) (taskID string, due int64, ok bool) {
	rest, isDone := strings.CutPrefix(data, donePrefix)
	taskID, dueText, hasDue := strings.Cut(rest, ":")
	due, err := strconv.ParseInt(dueText, 10, 64)
	return taskID, due, isDone && hasDue && err == nil
}

// doneButtons returns one button for each alert, in the order of the message.
func doneButtons(alerts []alert) []Button {
	var buttons []Button
	for _, group := range groupOrder {
		for _, alert := range alerts {
			if alert.group == group {
				buttons = appendDoneButton(buttons, alert.task, alert.due)
			}
		}
	}
	return buttons
}

// appendDoneButton adds the button that marks task done for the period that
// ends at due. A task whose ID is too long gets none.
func appendDoneButton(buttons []Button, task domain.Task, due time.Time) []Button {
	data := doneData(task.ID, due)
	if len(data) > maxButtonData {
		return buttons
	}
	return append(buttons, Button{Label: "Fatto: " + task.Name, Data: data})
}

// The answers to a press, shown to who pressed (OD-035: in Italian).
const (
	answerDone        = "Segnato come fatto: %s"
	answerAlreadyDone = "Già segnato come fatto il %s: %s"
	answerOutdated    = "Niente da segnare: questo messaggio non è più attuale."
	answerUnknown     = "Pulsante non riconosciuto."
	answerFailed      = "Non riuscito, riprova tra poco."
)

// Completions is what the button handler needs from the store.
type Completions interface {
	Tasks
	SaveCompletion(ctx context.Context, completion domain.Completion) error
}

// ButtonHandler turns a press of a done button into a stored completion
// (FR-061).
type ButtonHandler struct {
	completions Completions
	calendar    domain.Calendar
	policy      domain.CompletionPolicy
	now         func() time.Time
	household   *time.Location
	logger      *slog.Logger
	onStored    func(taskID string)
}

// NewButtonHandler returns a handler. The answers show times in household, the
// household's time zone. onStored is called after each stored completion, so
// the task's state can be republished; it must not block.
func NewButtonHandler(completions Completions, calendar domain.Calendar, now func() time.Time, household *time.Location, logger *slog.Logger, onStored func(taskID string)) *ButtonHandler {
	return &ButtonHandler{completions: completions, calendar: calendar, policy: domain.NewCompletionPolicy(), now: now, household: household, logger: logger, onStored: onStored}
}

// Press handles one press and returns the answer to show. Only the first
// press for a due period counts: the completion moves the due time, so the
// other buttons of that period no longer match it.
func (h *ButtonHandler) Press(ctx context.Context, data string) string {
	taskID, due, ok := parseDoneData(data)
	if !ok {
		h.logger.Warn("done_button_rejected", "reason", "malformed_data")
		return answerUnknown
	}
	task, err := h.task(ctx, taskID)
	if errors.Is(err, domain.ErrUnknownTask) {
		h.logger.Warn("done_button_rejected", "reason", "unknown_task")
		return answerUnknown
	}
	if err != nil {
		return h.failed(taskID, err)
	}
	latest, err := h.completions.LatestCompletion(ctx, taskID)
	if err != nil {
		return h.failed(taskID, err)
	}
	now := h.now()
	completion := domain.Completion{TaskID: taskID, CompletedAt: now, Source: domain.SourceTelegram}
	if h.policy.IsDuplicate(latest, completion) {
		return h.alreadyDone(task, latest)
	}
	current, ok := domain.DueTime(task, h.calendar, latest, now)
	if !ok || current.Unix() != due {
		// For a missed collection the completion can be of a later one: the
		// day shown tells which.
		if h.covers(task, latest, due) {
			return h.alreadyDone(task, latest)
		}
		h.logger.Info("done_button_ignored", "task_id", taskID, "reason", "outdated")
		return answerOutdated
	}
	if err := h.completions.SaveCompletion(ctx, completion); err != nil {
		return h.failed(taskID, err)
	}
	h.logger.Info("done_button_applied", "task_id", taskID)
	h.onStored(taskID)
	return fmt.Sprintf(answerDone, task.Name)
}

// covers reports whether latest did the task for the period that ends at due,
// or for a later one: right after it, the task was due later than that, or not
// any more. The time of the completion is not enough, because a task can be
// done before it is due. The rule uses today's interval and calendar: after a
// change of either, an old button can name an earlier completion.
func (h *ButtonHandler) covers(task domain.Task, latest *domain.Completion, due int64) bool {
	if latest == nil {
		return false
	}
	next, ok := domain.DueTime(task, h.calendar, latest, latest.CompletedAt)
	return !ok || next.Unix() > due
}

func (h *ButtonHandler) task(ctx context.Context, taskID string) (domain.Task, error) {
	tasks, err := h.completions.Tasks(ctx)
	if err != nil {
		return domain.Task{}, err
	}
	index := slices.IndexFunc(tasks, func(task domain.Task) bool { return task.ID == taskID })
	if index < 0 {
		return domain.Task{}, domain.ErrUnknownTask
	}
	return tasks[index], nil
}

func (h *ButtonHandler) alreadyDone(task domain.Task, latest *domain.Completion) string {
	h.logger.Info("done_button_ignored", "task_id", task.ID, "reason", "already_done")
	return fmt.Sprintf(answerAlreadyDone, dayAndTime(latest.CompletedAt, h.household), task.Name)
}

func (h *ButtonHandler) failed(taskID string, err error) string {
	h.logger.Error("done_button_failed", "task_id", taskID, "error", err)
	return answerFailed
}
