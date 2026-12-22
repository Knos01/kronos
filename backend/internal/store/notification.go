package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ErrNotInLog reports a message that MarkDelivered could not find in the log.
var ErrNotInLog = errors.New("notification not in the log")

// RecordNotification writes a message to the log before it is sent. It
// returns false when the same message (task, red period, kind and day) is
// already in the log, or when it is a second first message for the same red
// period, so the caller does not send it again. The task must
// exist, or the error wraps domain.ErrUnknownTask.
func (s *Store) RecordNotification(ctx context.Context, n domain.Notification, now time.Time) (bool, error) {
	const statement = `
		INSERT INTO notification (task_id, due_at, kind, day, created_at)
		VALUES ($1, $2, $3, $4::date, $5)
		ON CONFLICT DO NOTHING`
	tag, err := s.pool.Exec(ctx, statement, n.TaskID, utc(n.Due), string(n.Kind), n.Day.String(), utc(now))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
		return false, fmt.Errorf("record notification of %q: %w", n.TaskID, domain.ErrUnknownTask)
	}
	if err != nil {
		return false, fmt.Errorf("record notification of %q: %w", n.TaskID, err)
	}
	return tag.RowsAffected() == 1, nil
}

// Notifications returns the messages recorded for the red period of taskID
// that is due at due, oldest first: what the policy needs to know as "sent".
// They carry due itself, not the stored copy cut to microseconds, so
// domain.NotificationPolicy.Owed matches them to the same red period.
func (s *Store) Notifications(ctx context.Context, taskID string, due time.Time) ([]domain.Notification, error) {
	const query = `
		SELECT task_id, kind, to_char(day, 'YYYY-MM-DD'), due_at, delivered_at
		FROM notification
		WHERE task_id = $1 AND due_at = $2
		ORDER BY created_at, id`
	notifications, err := s.readNotifications(ctx, query, taskID, utc(due))
	for i := range notifications {
		notifications[i].Due = due
	}
	return notifications, err
}

// MarkDelivered records that the message was sent. A second call keeps the
// first delivery time. A message that is not in the log is a caller bug: the
// error wraps ErrNotInLog.
func (s *Store) MarkDelivered(ctx context.Context, n domain.Notification, at time.Time) error {
	const statement = `
		UPDATE notification SET delivered_at = COALESCE(delivered_at, $5)
		WHERE task_id = $1 AND due_at = $2 AND kind = $3 AND day = $4::date`
	tag, err := s.pool.Exec(ctx, statement, n.TaskID, utc(n.Due), string(n.Kind), n.Day.String(), utc(at))
	if err != nil {
		return fmt.Errorf("mark notification of %q delivered: %w", n.TaskID, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("mark %s notification of %q for %s delivered: %w", n.Kind, n.TaskID, n.Day, ErrNotInLog)
	}
	return nil
}

// Undelivered returns the recorded messages not marked delivered, of any age,
// oldest first. Which of them are still worth sending after a restart (for
// example only today's, for tasks still red) is the caller's decision.
func (s *Store) Undelivered(ctx context.Context) ([]domain.Notification, error) {
	const query = `
		SELECT task_id, kind, to_char(day, 'YYYY-MM-DD'), due_at, delivered_at
		FROM notification
		WHERE delivered_at IS NULL
		ORDER BY created_at, id`
	return s.readNotifications(ctx, query)
}

func (s *Store) readNotifications(ctx context.Context, query string, args ...any) ([]domain.Notification, error) {
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("read notifications: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Notification, error) {
		var n domain.Notification
		var kind, day string
		var deliveredAt *time.Time // NULL until delivered
		if err := row.Scan(&n.TaskID, &kind, &day, &n.Due, &deliveredAt); err != nil {
			return n, fmt.Errorf("read notifications: %w", err)
		}
		parsed, err := domain.ParseDate(day)
		if err != nil {
			return n, fmt.Errorf("read notifications: %w", err)
		}
		n.Kind = domain.NotificationKind(kind)
		n.Day = parsed
		n.Due = n.Due.UTC()
		if deliveredAt != nil {
			n.DeliveredAt = deliveredAt.UTC()
		}
		return n, nil
	})
}

// utc stores instants the way SaveCompletion does: in UTC, to the
// microsecond that PostgreSQL keeps.
func utc(t time.Time) time.Time { return t.UTC().Truncate(time.Microsecond) }
