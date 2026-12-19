package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"
)

// TestRunLogsStartAndStopEvents checks that the backend announces itself when
// it starts and when it stops, as JSON log lines with stable event names.
func TestRunLogsStartAndStopEvents(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // ask for shutdown at once, as a SIGTERM would

	if err := run(ctx, logger); err != nil {
		t.Fatalf("run returned an error: %v", err)
	}

	got := eventNames(t, output.Bytes())
	want := []string{"backend_started", "backend_stopped"}
	if len(got) != len(want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event %d = %q, want %q", i, got[i], want[i])
		}
	}
}

// eventNames decodes each JSON log line and returns its message field,
// which holds the event name.
func eventNames(t *testing.T, logs []byte) []string {
	t.Helper()
	var names []string
	scanner := bufio.NewScanner(bytes.NewReader(logs))
	for scanner.Scan() {
		var line struct {
			Msg string `json:"msg"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &line); err != nil {
			t.Fatalf("log line is not JSON: %q: %v", scanner.Text(), err)
		}
		names = append(names, line.Msg)
	}
	return names
}
