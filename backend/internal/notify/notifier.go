// Package notify tells the household about red tasks. It asks the
// notification policy what is owed, writes it to the notification log, and
// sends everything due at the same time as one message (OD-008, OD-032).
package notify

import (
	"context"
	"log/slog"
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
}

// Sender delivers one message to the household's chat.
type Sender interface {
	Send(ctx context.Context, text string) error
}

// Notifier sends the notifications owed about red tasks.
type Notifier struct{}

// NewNotifier returns a notifier; nothing is sent before Run or Tick.
func NewNotifier(tasks Tasks, log Log, sender Sender, calendar domain.Calendar, policy domain.NotificationPolicy, now func() time.Time, logger *slog.Logger) *Notifier {
	return &Notifier{}
}

// Tick sends what is owed now.
func (n *Notifier) Tick(ctx context.Context) {}
