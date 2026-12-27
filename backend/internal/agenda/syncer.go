package agenda

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// ErrLogin means that the calendar service refused the account or password.
var ErrLogin = errors.New("the calendar service refused the login")

// ErrRefused means that the service refused one request, such as an event that
// it does not accept, and that others can still succeed.
var ErrRefused = errors.New("the calendar service refused the request")

// readTimeout bounds the database reads of one sync.
const readTimeout = 10 * time.Second

// maxWait bounds the wait after failures, in intervals.
const maxWait = 60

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
//
// After a failure it waits longer each time. It stops for good when the login
// is refused, because repeated attempts can lock the account.
func (s *Syncer) Run(ctx context.Context, every time.Duration) {
	wait := every
	for {
		err := s.Sync(ctx)
		switch {
		case ctx.Err() != nil:
			return
		case errors.Is(err, ErrLogin):
			s.logger.Error("shared_calendar_stopped", "error", err)
			return
		case err != nil:
			s.logger.Warn("shared_calendar_failed", "error", err)
		}
		wait = nextWait(wait, every, err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// nextWait doubles the wait after a failure, up to maxWait intervals.
func nextWait(wait, every time.Duration, err error) time.Duration {
	if err == nil {
		return every
	}
	return min(2*wait, maxWait*every)
}

// Sync brings the shared calendar up to date once.
func (s *Syncer) Sync(ctx context.Context) error {
	wanted, err := s.wanted(ctx)
	if err != nil {
		return err
	}
	if err := s.apply(ctx, wanted); err != nil {
		s.written = nil
		return err
	}
	return nil
}

// wanted returns the events that all tasks need now, by name.
func (s *Syncer) wanted(ctx context.Context) (map[string]Event, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	tasks, err := s.tasks.Tasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the tasks: %w", err)
	}
	// At night the clock stands still: an event moves only for a completion,
	// not because a new day began, since a phone can announce the change.
	now := s.policy.BeforeQuiet(s.now())
	wanted := map[string]Event{}
	for _, task := range tasks {
		latest, err := s.tasks.LatestCompletion(ctx, task.ID)
		if err != nil {
			return nil, fmt.Errorf("read the latest completion: %w", err)
		}
		for _, event := range eventsFor(task, s.calendar, s.policy, latest, now) {
			wanted[event.Name()] = event
		}
	}
	return wanted, nil
}

// apply writes the missing events before it deletes the outdated ones, so a
// failure in between never leaves a task without an event. It goes on after a
// refused request, and returns that error at the end.
func (s *Syncer) apply(ctx context.Context, wanted map[string]Event) error {
	if s.written == nil {
		names, err := s.shared.Names(ctx)
		if err != nil {
			return err
		}
		s.written = map[string]bool{}
		for _, name := range names {
			if isOurs(name) {
				s.written[name] = true
			}
		}
	}
	var refused error
	added, deleted := 0, 0
	for name, event := range wanted {
		if s.written[name] {
			continue
		}
		if err := s.shared.Put(ctx, event); errors.Is(err, ErrRefused) {
			refused = err
			continue
		} else if err != nil {
			return err
		}
		s.written[name] = true
		added++
	}
	for name := range s.written {
		if _, ok := wanted[name]; ok {
			continue
		}
		if err := s.shared.Delete(ctx, name); errors.Is(err, ErrRefused) {
			refused = err
			continue
		} else if err != nil {
			return err
		}
		delete(s.written, name)
		deleted++
	}
	if added+deleted > 0 {
		s.logger.Info("shared_calendar_updated", "added", added, "deleted", deleted)
	}
	return refused
}
