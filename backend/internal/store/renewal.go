package store

import (
	"context"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// RecordRenewal is a stub.
func (s *Store) RecordRenewal(ctx context.Context, notice domain.RenewalNotice, sentAt time.Time) error {
	return nil
}

// SentRenewals is a stub.
func (s *Store) SentRenewals(ctx context.Context, validUntil domain.Date) ([]domain.RenewalNotice, error) {
	return nil, nil
}
