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

// PendingNotification is a recorded message that was not marked delivered,
// with the due time of the red period it is about.
type PendingNotification struct {
	Notification domain.Notification
	Due          time.Time
}

// RecordNotification writes a message to the log before it is sent. It
// returns false when the same message (task, red period, kind and day) is
// already in the log, so the caller does not send it again. The task must
// exist, or the error wraps domain.ErrUnknownTask.
func (s *Store) RecordNotification(ctx context.Context, n domain.Notification, due, now time.Time) (bool, error) {
	const statement = `
		INSERT INTO notification (task_id, due_at, kind, day, created_at)
		VALUES ($1, $2, $3, $4::date, $5)
		ON CONFLICT (task_id, due_at, kind, day) DO NOTHING`
	tag, err := s.pool.Exec(ctx, statement, n.TaskID, utc(due), string(n.Kind), n.Day.String(), utc(now))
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
func (s *Store) Notifications(ctx context.Context, taskID string, due time.Time) ([]domain.Notification, error) {
	const query = `
		SELECT task_id, kind, day::text, due_at
		FROM notification
		WHERE task_id = $1 AND due_at = $2
		ORDER BY created_at, id`
	pending, err := s.readNotifications(ctx, query, taskID, utc(due))
	if err != nil {
		return nil, err
	}
	notifications := make([]domain.Notification, 0, len(pending))
	for _, p := range pending {
		notifications = append(notifications, p.Notification)
	}
	return notifications, nil
}

// MarkDelivered records that the message was sent.
func (s *Store) MarkDelivered(ctx context.Context, n domain.Notification, due, at time.Time) error {
	const statement = `
		UPDATE notification SET delivered_at = $5
		WHERE task_id = $1 AND due_at = $2 AND kind = $3 AND day = $4::date`
	if _, err := s.pool.Exec(ctx, statement, n.TaskID, utc(due), string(n.Kind), n.Day.String(), utc(at)); err != nil {
		return fmt.Errorf("mark notification of %q delivered: %w", n.TaskID, err)
	}
	return nil
}

// Undelivered returns the recorded messages not marked delivered, oldest
// first, so they can be sent again after a restart.
func (s *Store) Undelivered(ctx context.Context) ([]PendingNotification, error) {
	const query = `
		SELECT task_id, kind, day::text, due_at
		FROM notification
		WHERE delivered_at IS NULL
		ORDER BY created_at, id`
	return s.readNotifications(ctx, query)
}

func (s *Store) readNotifications(ctx context.Context, query string, args ...any) ([]PendingNotification, error) {
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("read notifications: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (PendingNotification, error) {
		var p PendingNotification
		var kind, day string
		if err := row.Scan(&p.Notification.TaskID, &kind, &day, &p.Due); err != nil {
			return p, fmt.Errorf("read notifications: %w", err)
		}
		parsed, err := domain.ParseDate(day)
		if err != nil {
			return p, fmt.Errorf("read notifications: %w", err)
		}
		p.Notification.Kind = domain.NotificationKind(kind)
		p.Notification.Day = parsed
		p.Due = p.Due.UTC()
		return p, nil
	})
}

// utc stores instants the way SaveCompletion does: in UTC, to the
// microsecond that PostgreSQL keeps.
func utc(t time.Time) time.Time { return t.UTC().Truncate(time.Microsecond) }
