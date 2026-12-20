package store

import (
	"context"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// RED stubs.

type PendingNotification struct {
	Notification domain.Notification
	Due          time.Time
}

func (s *Store) RecordNotification(ctx context.Context, n domain.Notification, due, now time.Time) (bool, error) {
	return false, nil
}

func (s *Store) Notifications(ctx context.Context, taskID string, due time.Time) ([]domain.Notification, error) {
	return nil, nil
}

func (s *Store) MarkDelivered(ctx context.Context, n domain.Notification, due, at time.Time) error {
	return nil
}

func (s *Store) Undelivered(ctx context.Context) ([]PendingNotification, error) { return nil, nil }
