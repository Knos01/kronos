package mqtt

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// fakeCompletions stands in for the PostgreSQL store, which has its own tests
// against the real database. It knows the tasks "fountain" and "trash".
type fakeCompletions struct {
	saved     []domain.Completion
	readCalls int
	failRead  error

	cancelledAt []time.Time // when CancelCompletion was called
	failCancel  error
}

func (f *fakeCompletions) LatestCompletion(_ context.Context, taskID string) (*domain.Completion, error) {
	f.readCalls++
	if f.failRead != nil {
		return nil, f.failRead
	}
	var latest *domain.Completion
	for i := range f.saved {
		if f.saved[i].TaskID == taskID {
			latest = &f.saved[i]
		}
	}
	return latest, nil
}

func (f *fakeCompletions) SaveCompletion(_ context.Context, completion domain.Completion) error {
	if completion.TaskID != "fountain" && completion.TaskID != "trash" {
		// Wrapped, as the real store does, so the handler must use errors.Is.
		return fmt.Errorf("save completion of %q: %w", completion.TaskID, domain.ErrUnknownTask)
	}
	f.saved = append(f.saved, completion)
	return nil
}

// fakeClock is the receive time the handler stamps on each completion.
type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

type handlerUnderTest struct {
	handler     *DoneHandler
	completions *fakeCompletions
	clock       *fakeClock
	logs        *bytes.Buffer
	stored      *[]string // task IDs passed to the onStored hook
}

func newHandlerUnderTest(t *testing.T) handlerUnderTest {
	t.Helper()
	start, err := time.Parse(time.RFC3339, "2026-12-20T09:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	completions := &fakeCompletions{}
	clock := &fakeClock{now: start}
	logs := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	stored := &[]string{}
	onStored := func(taskID string) { *stored = append(*stored, taskID) }
	return handlerUnderTest{
		handler:     NewDoneHandler(completions, clock.Now, logger, onStored),
		completions: completions,
		clock:       clock,
		logs:        logs,
		stored:      stored,
	}
}

// logEvent is the part of a JSON log line the tests check.
type logEvent struct {
	Msg    string `json:"msg"`
	TaskID string `json:"task_id"`
	Reason string `json:"reason"`
}

func (h handlerUnderTest) events(t *testing.T) []logEvent {
	t.Helper()
	var events []logEvent
	for _, line := range strings.Split(strings.TrimSpace(h.logs.String()), "\n") {
		if line == "" {
			continue
		}
		var event logEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatalf("log line is not JSON: %q", line)
		}
		events = append(events, event)
	}
	return events
}

func (h handlerUnderTest) assertEvents(t *testing.T, want ...logEvent) {
	t.Helper()
	got := h.events(t)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("log events = %+v, want %+v", got, want)
	}
}

func TestDoneHandlerStoresTheFirstDoneAtItsReceiveTime(t *testing.T) {
	h := newHandlerUnderTest(t)

	h.handler.Handle(context.Background(), "home/task/fountain/done")

	want := domain.Completion{TaskID: "fountain", CompletedAt: h.clock.now, Source: domain.SourcePanel}
	if len(h.completions.saved) != 1 || h.completions.saved[0] != want {
		t.Fatalf("saved = %+v, want [%+v]", h.completions.saved, want)
	}
	h.assertEvents(t, logEvent{Msg: "done_event_received", TaskID: "fountain"})
}

func TestDoneHandlerIgnoresADoublePress(t *testing.T) {
	h := newHandlerUnderTest(t)

	h.handler.Handle(context.Background(), "home/task/fountain/done")
	h.clock.now = h.clock.now.Add(700 * time.Millisecond)
	h.handler.Handle(context.Background(), "home/task/fountain/done")

	if len(h.completions.saved) != 1 {
		t.Fatalf("saved %d completions, want 1", len(h.completions.saved))
	}
	h.assertEvents(t,
		logEvent{Msg: "done_event_received", TaskID: "fountain"},
		logEvent{Msg: "done_event_duplicate", TaskID: "fountain"},
	)
}

func TestDoneHandlerStoresADoneAfterTheDuplicateWindow(t *testing.T) {
	h := newHandlerUnderTest(t)

	h.handler.Handle(context.Background(), "home/task/fountain/done")
	h.clock.now = h.clock.now.Add(domain.DefaultDuplicateWindow)
	h.handler.Handle(context.Background(), "home/task/fountain/done")

	if len(h.completions.saved) != 2 {
		t.Fatalf("saved %d completions, want 2", len(h.completions.saved))
	}
}

func TestDoneHandlerKeepsTasksApart(t *testing.T) {
	h := newHandlerUnderTest(t)

	h.handler.Handle(context.Background(), "home/task/fountain/done")
	h.handler.Handle(context.Background(), "home/task/trash/done")

	if len(h.completions.saved) != 2 {
		t.Fatalf("saved %d completions, want 2: a done for another task is no duplicate", len(h.completions.saved))
	}
}

func TestDoneHandlerRejectsAnUnknownTask(t *testing.T) {
	h := newHandlerUnderTest(t)

	h.handler.Handle(context.Background(), "home/task/no-such-task/done")

	if len(h.completions.saved) != 0 {
		t.Fatalf("saved = %+v, want nothing", h.completions.saved)
	}
	h.assertEvents(t, logEvent{Msg: "done_event_rejected", TaskID: "no-such-task", Reason: "unknown_task"})
}

func TestDoneHandlerRejectsAMalformedTopicWithoutReadingTheStore(t *testing.T) {
	h := newHandlerUnderTest(t)

	h.handler.Handle(context.Background(), "home/task/Fountain/done")

	if h.completions.readCalls != 0 || len(h.completions.saved) != 0 {
		t.Fatalf("store used for a malformed topic: %d reads, %d saved", h.completions.readCalls, len(h.completions.saved))
	}
	h.assertEvents(t, logEvent{Msg: "done_event_rejected", Reason: "malformed_topic"})
}

func TestDoneHandlerLogsAStoreFailure(t *testing.T) {
	h := newHandlerUnderTest(t)
	h.completions.failRead = errors.New("connection refused")

	h.handler.Handle(context.Background(), "home/task/fountain/done")

	if len(h.completions.saved) != 0 {
		t.Fatalf("saved = %+v, want nothing", h.completions.saved)
	}
	h.assertEvents(t, logEvent{Msg: "done_event_failed", TaskID: "fountain"})
}

// TestDoneHandlerReportsOnlyStoredCompletions: the hook triggers the state
// publish, which only an effective completion may cause (contract).
func TestDoneHandlerReportsOnlyStoredCompletions(t *testing.T) {
	h := newHandlerUnderTest(t)

	h.handler.Handle(context.Background(), "home/task/fountain/done")
	h.handler.Handle(context.Background(), "home/task/fountain/done") // duplicate
	h.handler.Handle(context.Background(), "home/task/no-such-task/done")
	h.handler.Handle(context.Background(), "home/task/Fountain/done")

	if fmt.Sprint(*h.stored) != "[fountain]" {
		t.Errorf("onStored calls = %v, want [fountain]", *h.stored)
	}
}

func TestDoneHandlerAcceptsNoHook(t *testing.T) {
	completions := &fakeCompletions{}
	handler := NewDoneHandler(completions, time.Now, slog.New(slog.NewJSONHandler(io.Discard, nil)), nil)

	handler.Handle(context.Background(), "home/task/fountain/done")

	if len(completions.saved) != 1 {
		t.Errorf("saved %d completions, want 1", len(completions.saved))
	}
}
