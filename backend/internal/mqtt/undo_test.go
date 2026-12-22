package mqtt

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

type undoUnderTest struct {
	handlerUnderTest // its done handler, store, clock and logs
	undo             *UndoHandler
	undone           *[]string // task IDs passed to the onUndone hook
}

func newUndoUnderTest(t *testing.T) undoUnderTest {
	t.Helper()
	h := newHandlerUnderTest(t)
	undone := &[]string{}
	undo := NewUndoHandler(h.completions, h.clock.Now, slog.New(slog.NewJSONHandler(h.logs, nil)),
		func(taskID string) { *undone = append(*undone, taskID) })
	return undoUnderTest{handlerUnderTest: h, undo: undo, undone: undone}
}

// done stores a completion now and forgets its log line.
func (h undoUnderTest) done(taskID string) {
	h.handler.Handle(context.Background(), "home/task/"+taskID+"/done")
	h.logs.Reset()
}

func (h undoUnderTest) press(topic string) { h.undo.Handle(context.Background(), topic) }

// The contract's example: done at 10:00, undo at 10:04.
func TestUndoCancelsTheLatestCompletion(t *testing.T) {
	h := newUndoUnderTest(t)
	h.done("fountain")
	first := h.clock.now
	h.clock.now = first.Add(2 * time.Minute)
	h.done("fountain")
	h.clock.now = first.Add(4 * time.Minute)
	h.press("home/task/fountain/undo")

	latest, _ := h.completions.LatestCompletion(context.Background(), "fountain")
	if latest == nil || !latest.CompletedAt.Equal(first) {
		t.Errorf("latest completion = %v, want the one before the undone press", latest)
	}
	if want := []time.Time{h.clock.now}; fmt.Sprint(h.completions.cancelledAt) != fmt.Sprint(want) {
		t.Errorf("cancelled at %v, want %v", h.completions.cancelledAt, want)
	}
	if fmt.Sprint(*h.undone) != "[fountain]" {
		t.Errorf("onUndone calls = %v, want [fountain]", *h.undone)
	}
	h.assertEvents(t, logEvent{Msg: "undo_event_applied", TaskID: "fountain"})
}

func TestUndoIsIgnoredWithoutARecentCompletion(t *testing.T) {
	tests := []struct {
		name string
		done string        // task done at the start, if any
		wait time.Duration // before the undo of fountain
	}{
		{name: "never done"},
		{name: "done 10 minutes ago", done: "fountain", wait: 10 * time.Minute},
		{name: "another task done", done: "trash", wait: time.Minute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newUndoUnderTest(t)
			if tt.done != "" {
				h.done(tt.done)
			}
			h.clock.now = h.clock.now.Add(tt.wait)
			h.press("home/task/fountain/undo")
			if len(h.completions.cancelledAt) != 0 || len(*h.undone) != 0 {
				t.Errorf("cancelled at %v, onUndone calls %v; want none", h.completions.cancelledAt, *h.undone)
			}
			h.assertEvents(t, logEvent{Msg: "undo_event_ignored", TaskID: "fountain", Reason: "no_recent_completion"})
		})
	}
}

// After an undo the button works at once: the cancelled completion does not
// make the next press a duplicate.
func TestDoneRightAfterAnUndoCounts(t *testing.T) {
	h := newUndoUnderTest(t)
	h.done("fountain")
	h.press("home/task/fountain/undo")
	h.clock.now = h.clock.now.Add(5 * time.Second)
	h.done("fountain")
	if latest, _ := h.completions.LatestCompletion(context.Background(), "fountain"); latest == nil || !latest.CompletedAt.Equal(h.clock.now) {
		t.Errorf("latest completion = %v, want the new press", latest)
	}
}

func TestUndoRejectsAMalformedTopic(t *testing.T) {
	h := newUndoUnderTest(t)
	h.press("home/task/Fountain/undo")
	if h.completions.readCalls != 0 {
		t.Errorf("%d reads for a malformed topic, want none", h.completions.readCalls)
	}
	h.assertEvents(t, logEvent{Msg: "undo_event_rejected", Reason: "malformed_topic"})
}

// A retained undo would cancel a new completion on every reconnect.
func TestSubscriberIgnoresARetainedUndo(t *testing.T) {
	publish(t, "home/task/retained-by-mistake/undo", true, "pressed")
	t.Cleanup(func() { publish(t, "home/task/retained-by-mistake/undo", true, "") })

	logs := &bytes.Buffer{}
	topics := make(chan string, 10)
	subscriber, err := Start(context.Background(), Config{BrokerURL: testBrokerURL, ClientID: newClientID("retained-undo")},
		func(_ context.Context, topic string) { topics <- topic }, slog.New(slog.NewJSONHandler(logs, nil)))
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	publishAsPanel(t, "home/task/fountain/undo")

	expectTopic(t, topics, "home/task/fountain/undo")
	subscriber.Close() // nothing writes to the log after this
	if !strings.Contains(logs.String(), `"msg":"undo_event_rejected","reason":"retained"`) {
		t.Errorf("logs = %s, want undo_event_rejected", logs)
	}
}

// Like a done, an undo waits at the broker while the backend is offline, and
// the two arrive in order.
func TestSubscriberGetsAnUndoQueuedWhileItWasOffline(t *testing.T) {
	clientID := newClientID("restart-undo")
	first, _ := startSubscriber(t, clientID)
	first.Close()

	publishAsPanel(t, "home/task/trash/done")
	publishAsPanel(t, "home/task/trash/undo")

	restarted, topics := startSubscriber(t, clientID)
	defer restarted.Close()
	expectTopic(t, topics, "home/task/trash/done")
	expectTopic(t, topics, "home/task/trash/undo")
}

func TestUndoLogsAStoreFailure(t *testing.T) {
	for _, failing := range []string{"read", "cancel"} {
		t.Run(failing, func(t *testing.T) {
			h := newUndoUnderTest(t)
			h.done("fountain")
			if failing == "read" {
				h.completions.failRead = errors.New("connection refused")
			} else {
				h.completions.failCancel = errors.New("connection refused")
			}
			h.press("home/task/fountain/undo")
			if len(*h.undone) != 0 {
				t.Errorf("onUndone calls = %v, want none", *h.undone)
			}
			h.assertEvents(t, logEvent{Msg: "undo_event_failed", TaskID: "fountain"})
		})
	}
}

func TestHandleEventsPicksTheHandlerByTopic(t *testing.T) {
	var calls bytes.Buffer
	record := func(name string) HandleFunc {
		return func(_ context.Context, topic string) { fmt.Fprintf(&calls, "%s %s\n", name, topic) }
	}
	handle := HandleEvents(record("done"), record("undo"))
	handle(context.Background(), "home/task/fountain/done")
	handle(context.Background(), "home/task/fountain/undo")
	if want := "done home/task/fountain/done\nundo home/task/fountain/undo\n"; calls.String() != want {
		t.Errorf("calls = %q, want %q", calls.String(), want)
	}
}

func TestSubscriberHandsAnUndoEventToTheHandler(t *testing.T) {
	subscriber, topics := startSubscriber(t, newClientID("undo"))
	defer subscriber.Close()

	publishAsPanel(t, "home/task/fountain/undo")

	expectTopic(t, topics, "home/task/fountain/undo")
}

var _ Undos = (*fakeCompletions)(nil)

func (f *fakeCompletions) CancelCompletion(_ context.Context, completion domain.Completion, at time.Time) error {
	if f.failCancel != nil {
		return f.failCancel
	}
	for i, saved := range f.saved {
		if saved == completion {
			f.saved = append(f.saved[:i:i], f.saved[i+1:]...)
			f.cancelledAt = append(f.cancelledAt, at)
			return nil
		}
	}
	return errors.New("no such completion")
}
