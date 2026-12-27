package agenda

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// ErrLogin means that the calendar service refused the account or password.
var ErrLogin = errors.New("the calendar service refused the login")

// Tasks is what the syncer reads from the store.
type Tasks interface {
	Tasks(ctx context.Context) ([]domain.Task, error)
	LatestCompletion(ctx context.Context, taskID string) (*domain.Completion, error)
}

// Calendar is the shared calendar.
type Calendar interface {
	// Names returns the names of all events, also those of the household.
	Names(ctx context.Context) ([]string, error)
	Put(ctx context.Context, event Event) error
	// Delete succeeds if the event is already gone.
	Delete(ctx context.Context, name string) error
}

// Syncer writes the events that the tasks need and deletes the outdated ones.
type Syncer struct {
	tasks    Tasks
	shared   Calendar
	calendar domain.Calendar
	policy   domain.NotificationPolicy
	now      func() time.Time
	logger   *slog.Logger
	// written holds the names of our events in the shared calendar. It is nil
	// until they are read, and again after a failure.
	written map[string]bool
}

// NewSyncer returns a syncer that has not read the shared calendar yet.
func NewSyncer(tasks Tasks, shared Calendar, calendar domain.Calendar, policy domain.NotificationPolicy, now func() time.Time, logger *slog.Logger) *Syncer {
	return &Syncer{tasks: tasks, shared: shared, calendar: calendar, policy: policy, now: now, logger: logger}
}

// Run syncs at once and then at every interval, until ctx is cancelled.
func (s *Syncer) Run(ctx context.Context, every time.Duration) {}

// Sync brings the shared calendar up to date once.
func (s *Syncer) Sync(ctx context.Context) error { return nil }
