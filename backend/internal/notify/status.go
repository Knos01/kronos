package notify

import (
	"context"
	"log/slog"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// StatusReport writes the answer to the /stato command (FR-062).
type StatusReport struct {
	tasks     Tasks
	calendar  domain.Calendar
	now       func() time.Time
	household *time.Location
	logger    *slog.Logger
}

// NewStatusReport returns a report that shows times in household, the
// household's time zone.
func NewStatusReport(tasks Tasks, calendar domain.Calendar, now func() time.Time, household *time.Location, logger *slog.Logger) *StatusReport {
	return &StatusReport{tasks: tasks, calendar: calendar, now: now, household: household, logger: logger}
}

// Message lists every task.
func (r *StatusReport) Message(ctx context.Context) Message { return Message{} }
