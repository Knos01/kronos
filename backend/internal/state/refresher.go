package state

import (
	"context"
	"log/slog"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// RED stubs.

type Tasks interface {
	Tasks(ctx context.Context) ([]domain.Task, error)
}

type Completions interface {
	LatestCompletion(ctx context.Context, taskID string) (*domain.Completion, error)
}

type Publisher interface {
	PublishState(taskID string, state domain.TaskState) error
}

type Refresher struct{}

func NewRefresher(tasks Tasks, completions Completions, now func() time.Time, logger *slog.Logger) *Refresher {
	return &Refresher{}
}

func (r *Refresher) RefreshAll(ctx context.Context, publisher Publisher) {}

func (r *Refresher) TaskChanged(taskID string) {}

func (r *Refresher) Run(ctx context.Context, publisher Publisher, every time.Duration) {
	<-ctx.Done()
}
