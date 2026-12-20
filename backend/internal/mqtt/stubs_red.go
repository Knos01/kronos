package mqtt

import (
	"context"
	"log/slog"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// RED stubs: replaced by the implementation in the next commit.

func TaskIDFromDoneTopic(topic string) (string, bool) { return "", false }

type Completions interface {
	LatestCompletion(ctx context.Context, taskID string) (*domain.Completion, error)
	SaveCompletion(ctx context.Context, completion domain.Completion) error
}

type DoneHandler struct{}

func NewDoneHandler(completions Completions, now func() time.Time, logger *slog.Logger) *DoneHandler {
	return &DoneHandler{}
}

func (h *DoneHandler) Handle(ctx context.Context, topic string) {}

type Config struct{ BrokerURL, ClientID, Username, Password string }

type HandleFunc func(ctx context.Context, topic string)

type Subscriber struct{}

func Start(ctx context.Context, config Config, handle HandleFunc, logger *slog.Logger) (*Subscriber, error) {
	return &Subscriber{}, nil
}

func (s *Subscriber) Close() {}
