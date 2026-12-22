package store

import (
	"context"
	"fmt"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
	"github.com/jackc/pgx/v5"
)

// RecordRenewal remembers a renewal warning that was sent (FR-060). A second
// call keeps the first time.
func (s *Store) RecordRenewal(ctx context.Context, notice domain.RenewalNotice, sentAt time.Time) error {
	const statement = `
		INSERT INTO renewal_notice (valid_until, days_before, sent_at)
		VALUES ($1::date, $2, $3)
		ON CONFLICT DO NOTHING`
	if _, err := s.pool.Exec(ctx, statement, notice.ValidUntil.String(), notice.DaysBefore, utc(sentAt)); err != nil {
		return fmt.Errorf("record the %d-day renewal warning: %w", notice.DaysBefore, err)
	}
	return nil
}

// SentRenewals returns the warnings sent for the calendar whose last valid
// day is validUntil, the earliest stage first.
func (s *Store) SentRenewals(ctx context.Context, validUntil domain.Date) ([]domain.RenewalNotice, error) {
	const query = `
		SELECT days_before FROM renewal_notice
		WHERE valid_until = $1::date
		ORDER BY days_before DESC`
	rows, err := s.pool.Query(ctx, query, validUntil.String())
	if err != nil {
		return nil, fmt.Errorf("read renewal warnings: %w", err)
	}
	notices, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.RenewalNotice, error) {
		notice := domain.RenewalNotice{ValidUntil: validUntil}
		err := row.Scan(&notice.DaysBefore)
		return notice, err
	})
	if err != nil {
		return nil, fmt.Errorf("read renewal warnings: %w", err)
	}
	return notices, nil
}
