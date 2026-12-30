// Package notify tells the household about red tasks, about what to bring out
// tonight and about a collection calendar that ends soon. It asks the
// notification policy what is owed and sends everything due at the same time as
// one message (OD-008, OD-032).
package notify

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// Tasks reads the tasks and their latest effective completion.
type Tasks interface {
	Tasks(ctx context.Context) ([]domain.Task, error)
	LatestCompletion(ctx context.Context, taskID string) (*domain.Completion, error)
}

// Log is the notification log: a message is recorded before it is sent and
// marked delivered after.
type Log interface {
	RecordNotification(ctx context.Context, n domain.Notification, now time.Time) (bool, error)
	Notifications(ctx context.Context, taskID string, due time.Time) ([]domain.Notification, error)
	MarkDelivered(ctx context.Context, n domain.Notification, at time.Time) error
	Undelivered(ctx context.Context) ([]domain.Notification, error)

	// Renewal warnings are recorded only after the send: the policy owes
	// one until it is recorded, so nothing needs to be found again.
	RecordRenewal(ctx context.Context, notice domain.RenewalNotice, sentAt time.Time) error
	SentRenewals(ctx context.Context, validUntil domain.Date) ([]domain.RenewalNotice, error)
}

// Message is one message to the household's chat: plain text, with buttons
// under it.
type Message struct {
	Text    string
	Buttons []Button
}

// Sender delivers one message to the household's chat.
type Sender interface {
	Send(ctx context.Context, message Message) error
}

// checkTimeout bounds the reads and records of one Tick, sendTimeout one
// delivery, and markTimeout the log update after it.
const (
	checkTimeout = 30 * time.Second
	sendTimeout  = 30 * time.Second
	markTimeout  = 10 * time.Second
)

// After a failed delivery the next attempt waits firstRetry, then twice as
// long each time, up to maxRetry (J-003).
const (
	firstRetry = time.Minute
	maxRetry   = 15 * time.Minute
)

// Notifier sends the notifications the policy owes and the calendar
// renewal warnings (FR-060). Its methods must not
// run at the same time.
type Notifier struct {
	tasks    Tasks
	log      Log
	sender   Sender
	calendar domain.Calendar
	policy   domain.NotificationPolicy
	now      func() time.Time
	logger   *slog.Logger

	// unmarked holds messages that were sent but could not be marked
	// delivered, so they are not sent again while the backend runs.
	unmarked []domain.Notification
	// unrecorded does the same for renewal warnings, with their send time.
	unrecorded map[domain.RenewalNotice]time.Time

	retryWait time.Duration // zero after a successful delivery
	retryAt   time.Time
}

// NewNotifier returns a notifier; nothing is sent before Run or Tick.
func NewNotifier(tasks Tasks, log Log, sender Sender, calendar domain.Calendar, policy domain.NotificationPolicy, now func() time.Time, logger *slog.Logger) *Notifier {
	return &Notifier{tasks: tasks, log: log, sender: sender, calendar: calendar, policy: policy, now: now, logger: logger,
		unrecorded: map[domain.RenewalNotice]time.Time{}}
}

// Run calls Tick at once and then at every interval, until ctx is cancelled.
func (n *Notifier) Run(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for ctx.Err() == nil {
		n.Tick(ctx)
		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
}

// Tick sends everything owed now as one message. Each task's row is in the
// log before the send. What a failed delivery or a crash left undelivered is
// sent by a later Tick, as long as it still holds.
func (n *Notifier) Tick(ctx context.Context) {
	n.markDelivered(ctx, n.unmarked)
	n.recordRenewals(ctx)
	now := n.now()
	if n.policy.Quiet(now) || now.Before(n.retryAt) {
		return
	}
	checkCtx, cancelCheck := context.WithTimeout(ctx, checkTimeout)
	defer cancelCheck()
	alerts, err := n.owed(checkCtx, now)
	if err != nil {
		n.logFailure(ctx, "notification_check_failed", "", err)
		return
	}
	renewals := n.owedRenewals(checkCtx, now)
	if len(alerts) == 0 && len(renewals) == 0 {
		return
	}

	sendCtx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	message := Message{Text: messageText(alerts, renewals, domain.DateAt(now, n.policy.Location)), Buttons: doneButtons(alerts)}
	if err := n.sender.Send(sendCtx, message); err != nil {
		n.retryWait = min(max(2*n.retryWait, firstRetry), maxRetry)
		n.retryAt = now.Add(n.retryWait)
		n.logFailure(ctx, "notification_send_failed", "", err)
		return
	}
	n.retryWait, n.retryAt = 0, time.Time{}
	sentAt := n.now()
	var sent []domain.Notification
	for _, alert := range alerts {
		for _, notification := range alert.notifications {
			notification.DeliveredAt = sentAt
			sent = append(sent, notification)
		}
		n.logger.Info("notification_sent", "task_id", alert.task.ID, "group", string(alert.group))
	}
	n.markDelivered(ctx, append(n.unmarked, sent...))
	for _, notice := range renewals {
		n.unrecorded[notice] = sentAt
		n.logger.Info("renewal_warning_sent", "valid_until", notice.ValidUntil.String(), "days_before", notice.DaysBefore)
	}
	n.recordRenewals(ctx)
}

// owed returns an alert for each task the household must hear about now, in
// task order. A task that cannot be checked is logged and skipped.
func (n *Notifier) owed(ctx context.Context, now time.Time) ([]alert, error) {
	tasks, err := n.tasks.Tasks(ctx)
	if err != nil {
		return nil, err
	}
	undelivered, err := n.log.Undelivered(ctx)
	if err != nil {
		return nil, err
	}
	var alerts []alert
	for _, task := range tasks {
		due, notifications, err := n.owedFor(ctx, task, undelivered, now)
		if err != nil {
			n.logFailure(ctx, "notification_check_failed", task.ID, err)
			continue
		}
		if len(notifications) > 0 {
			alerts = append(alerts, alert{task: task, due: due, notifications: notifications, group: n.groupOf(task, due, notifications, now)})
		}
	}
	return alerts, nil
}

// owedFor returns the messages to send about task: those recorded earlier but
// not delivered, and those the policy owes now, which it records.
func (n *Notifier) owedFor(ctx context.Context, task domain.Task, undelivered []domain.Notification, now time.Time) (time.Time, []domain.Notification, error) {
	latest, err := n.tasks.LatestCompletion(ctx, task.ID)
	if err != nil {
		return time.Time{}, nil, err
	}
	due, ok := domain.DueTime(task, n.calendar, latest, now)
	if !ok {
		return time.Time{}, nil, nil // no collection left
	}

	var notifications []domain.Notification
	today := domain.DateAt(now, n.policy.Location)
	for _, waiting := range undelivered {
		if waiting.TaskID == task.ID && waiting.Due.Equal(due) && stillHolds(waiting, today, now) && !slices.ContainsFunc(n.unmarked, waiting.Same) {
			notifications = append(notifications, waiting)
		}
	}

	recorded, err := n.log.Notifications(ctx, task.ID, due)
	if err != nil {
		return time.Time{}, nil, err
	}
	// What was sent but not marked yet counts as delivered.
	for i, notification := range recorded {
		if known := slices.IndexFunc(n.unmarked, notification.Same); known >= 0 {
			recorded[i] = n.unmarked[known]
		}
	}
	for _, owed := range n.policy.Owed(task, due, now, recorded) {
		added, err := n.log.RecordNotification(ctx, owed, now)
		if err != nil {
			return time.Time{}, nil, err
		}
		if added {
			notifications = append(notifications, owed)
		}
	}
	return due, notifications, nil
}

// stillHolds reports whether a message recorded earlier but not delivered is
// still worth sending in its period: the first message as long as the period
// lasts, a reminder only on its own day, and an early notice only before the
// due time, when the first message takes its place.
func stillHolds(waiting domain.Notification, today domain.Date, now time.Time) bool {
	switch waiting.Kind {
	case domain.FirstOverdue:
		return true
	case domain.EarlyNotice:
		return now.Before(waiting.Due)
	default:
		return waiting.Day == today
	}
}

// owedRenewals returns the renewal warnings to send now. If the sent ones
// cannot be read, it logs the failure and returns none, so that red tasks are
// still announced.
func (n *Notifier) owedRenewals(ctx context.Context, now time.Time) []domain.RenewalNotice {
	validUntil, ok := n.calendar.ValidUntil()
	if !ok {
		return nil
	}
	sent, err := n.log.SentRenewals(ctx, validUntil)
	if err != nil {
		n.logFailure(ctx, "renewal_check_failed", "", err)
		return nil
	}
	return n.policy.RenewalOwed(validUntil, now, slices.AppendSeq(sent, maps.Keys(n.unrecorded)))
}

// recordRenewals records the warnings sent, and keeps those it could not
// record for the next Tick. Like markDelivered, it also runs while the
// backend is stopping.
func (n *Notifier) recordRenewals(ctx context.Context) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), markTimeout)
	defer cancel()
	for notice, sentAt := range n.unrecorded {
		if err := n.log.RecordRenewal(ctx, notice, sentAt); err != nil {
			n.logger.Error("renewal_record_failed", "days_before", notice.DaysBefore, "error", err)
			continue
		}
		delete(n.unrecorded, notice)
	}
}

// markDelivered marks sent messages in the log with their delivery time, and
// keeps those it could not mark for the next Tick. It also runs while the
// backend is stopping, so a message already sent is not sent again at the
// next start.
func (n *Notifier) markDelivered(ctx context.Context, sent []domain.Notification) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), markTimeout)
	defer cancel()
	var unmarked []domain.Notification
	for _, notification := range sent {
		if err := n.log.MarkDelivered(ctx, notification, notification.DeliveredAt); err != nil {
			unmarked = append(unmarked, notification)
			n.logger.Error("notification_mark_failed", "task_id", notification.TaskID, "error", err)
		}
	}
	n.unmarked = unmarked
}

// logFailure logs a failure, unless the backend is stopping: then it is only
// the cancelled context. An expired time limit is a failure to report.
func (n *Notifier) logFailure(ctx context.Context, event, taskID string, err error) {
	if errors.Is(ctx.Err(), context.Canceled) {
		return
	}
	if taskID == "" {
		n.logger.Error(event, "error", err)
		return
	}
	n.logger.Error(event, "task_id", taskID, "error", err)
}
