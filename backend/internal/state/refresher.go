// Package state keeps the retained task states on the broker in step with
// the stored facts. It recomputes every task's state and publishes only the
// states that changed since the last publish (AD-009: the state is derived,
// and the last published one is kept in memory only).
package state

import (
	"context"
	"log/slog"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// Tasks reads the task list.
type Tasks interface {
	Tasks(ctx context.Context) ([]domain.Task, error)
}

// Completions reads a task's latest effective completion.
type Completions interface {
	LatestCompletion(ctx context.Context, taskID string) (*domain.Completion, error)
}

// Publisher keeps a task's retained state on the broker.
type Publisher interface {
	PublishState(taskID string, state domain.TaskState) error
	// ClearState removes the retained state, so the task shows as unknown.
	ClearState(taskID string) error
}

// noState is kept in Refresher.published for a task whose retained state was
// cleared.
const noState domain.TaskState = ""

// changeBuffer is how many completion notices wait for the refresh loop.
// More are dropped: they all ask for the same refresh, and the periodic
// refresh catches up anyway.
const changeBuffer = 16

// readTimeout bounds each database read of a refresh. It is not one limit for
// the whole refresh, because slow publishes would use it up. If every read
// hangs, a refresh takes this long for each task, and completions wait for it.
const readTimeout = 10 * time.Second

// Refresher recomputes and publishes task states. RefreshAll and Run must
// not run at the same time; TaskChanged may be called from any goroutine.
type Refresher struct {
	tasks       Tasks
	completions Completions
	calendar    domain.Calendar
	now         func() time.Time
	logger      *slog.Logger
	published   map[string]domain.TaskState
	expired     map[string]bool // calendar tasks already logged as expired
	changed     chan struct{}
	reconnected chan struct{}
}

// NewRefresher returns a refresher that has published nothing yet, so its
// first refresh publishes every state.
func NewRefresher(tasks Tasks, completions Completions, calendar domain.Calendar, now func() time.Time, logger *slog.Logger) *Refresher {
	return &Refresher{
		tasks:       tasks,
		completions: completions,
		calendar:    calendar,
		now:         now,
		logger:      logger,
		published:   make(map[string]domain.TaskState),
		expired:     make(map[string]bool),
		changed:     make(chan struct{}, changeBuffer),
		reconnected: make(chan struct{}, 1),
	}
}

// TaskChanged asks the running loop for a refresh, for example after a
// stored completion. It never blocks.
func (r *Refresher) TaskChanged(taskID string) {
	select {
	case r.changed <- struct{}{}:
	default: // a refresh is already pending
	}
}

// Run refreshes at once, then after every TaskChanged and every interval
// (which catches the clock moving a task to due soon or overdue), and
// republishes everything after Reconnected, until ctx is cancelled.
func (r *Refresher) Run(ctx context.Context, publisher Publisher, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	r.RefreshAll(ctx, publisher)
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.changed:
		case <-ticker.C:
		case <-r.reconnected:
			clear(r.published) // forget what was sent, so everything is sent
		}
		// select picks at random when a nudge and the shutdown are both
		// ready; a refresh with a cancelled ctx would only log failures.
		if ctx.Err() != nil {
			return
		}
		r.RefreshAll(ctx, publisher)
	}
}

// RefreshAll recomputes every task's state and publishes the changed ones.
// Failures are logged; a state that was not published is tried again on the
// next refresh.
func (r *Refresher) RefreshAll(ctx context.Context, publisher Publisher) {
	readCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	tasks, err := r.tasks.Tasks(readCtx)
	if err != nil {
		r.logFailure(ctx, "state_refresh_failed", "", err)
		return
	}
	now := r.now()
	for _, task := range tasks {
		r.refresh(ctx, publisher, task, now)
	}
}

func (r *Refresher) refresh(ctx context.Context, publisher Publisher, task domain.Task, now time.Time) {
	readCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	latest, err := r.completions.LatestCompletion(readCtx, task.ID)
	if err != nil {
		r.logFailure(ctx, "state_refresh_failed", task.ID, err)
		return
	}
	state, ok := domain.CurrentState(task, r.calendar, latest, now)
	if !ok {
		// A calendar task past its calendar's last valid day, or one that is
		// still in the database but no longer in the files.
		// Its last colour must not stay on the panel (OD-033); the log
		// tells the household to load the next calendar (FR-060).
		if !r.expired[task.ID] {
			r.expired[task.ID] = true
			r.logger.Warn("calendar_expired", "task_id", task.ID)
		}
		r.clear(publisher, task.ID)
		return
	}
	if r.published[task.ID] == state {
		return // nothing changed
	}
	if err := publisher.PublishState(task.ID, state); err != nil {
		r.logger.Error("state_publish_failed", "task_id", task.ID, "state", string(state), "error", err)
		return
	}
	r.published[task.ID] = state
	r.logger.Info("state_published", "task_id", task.ID, "state", string(state))
}

// clear removes the task's retained state, once. After a restart it does so
// again, because the broker may still hold a state from before.
func (r *Refresher) clear(publisher Publisher, taskID string) {
	if state, sent := r.published[taskID]; sent && state == noState {
		return
	}
	if err := publisher.ClearState(taskID); err != nil {
		r.logger.Error("state_clear_failed", "task_id", taskID, "error", err)
		return
	}
	r.published[taskID] = noState
	r.logger.Info("state_cleared", "task_id", taskID)
}

// logFailure logs a failed read, unless the backend is shutting down: then
// the failure is only the cancelled context, not a problem to report.
func (r *Refresher) logFailure(ctx context.Context, event, taskID string, err error) {
	if ctx.Err() != nil {
		return
	}
	if taskID == "" {
		r.logger.Error(event, "error", err)
		return
	}
	r.logger.Error(event, "task_id", taskID, "error", err)
}

// Reconnected asks the running loop to publish every state again, changed or
// not, because the broker may have lost its retained states while the
// connection was down (for example a broker restart without persistence). It
// never blocks.
func (r *Refresher) Reconnected() {
	select {
	case r.reconnected <- struct{}{}:
	default: // a full republish is already pending
	}
}
