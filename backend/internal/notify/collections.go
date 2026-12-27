package notify

import (
	"context"
	"log/slog"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// CollectionReport writes the answer to the /raccolta command (FR-063).
type CollectionReport struct {
	tasks     Tasks
	calendar  domain.Calendar
	now       func() time.Time
	household *time.Location
	logger    *slog.Logger
}

// NewCollectionReport returns a report that counts days in household, the
// household's time zone.
func NewCollectionReport(tasks Tasks, calendar domain.Calendar, now func() time.Time, household *time.Location, logger *slog.Logger) *CollectionReport {
	return &CollectionReport{tasks: tasks, calendar: calendar, now: now, household: household, logger: logger}
}

// Message lists the collections of the next days.
func (r *CollectionReport) Message(ctx context.Context) Message { return Message{} }
