package domain

import (
	"testing"
	"time"
)

func TestStateAt(t *testing.T) {
	due := mustParse(t, "2026-11-20T12:00:00Z")
	yellowThreshold := 12 * time.Hour

	tests := []struct {
		name string
		now  string
		want TaskState
	}{
		{"up to date before the yellow threshold starts", "2026-11-19T23:59:59Z", UpToDate},
		{"due soon exactly when the yellow threshold starts", "2026-11-20T00:00:00Z", DueSoon},
		{"due soon just before the due time", "2026-11-20T11:59:59Z", DueSoon},
		{"overdue exactly at the due time", "2026-11-20T12:00:00Z", Overdue},
		{"stays overdue after the due time", "2026-11-25T12:00:00Z", Overdue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StateAt(mustParse(t, tt.now), due, yellowThreshold)
			if got != tt.want {
				t.Errorf("StateAt(%s) = %q, want %q", tt.now, got, tt.want)
			}
		})
	}
}

// TestStateValuesMatchTheContract pins the values published on MQTT
// (task state and MQTT contract): the firmware compares these strings.
func TestStateValuesMatchTheContract(t *testing.T) {
	for state, want := range map[TaskState]string{
		UpToDate: "up_to_date",
		DueSoon:  "due_soon",
		Overdue:  "overdue",
	} {
		if string(state) != want {
			t.Errorf("state value = %q, want %q", state, want)
		}
	}
}

func mustParse(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		t.Fatalf("bad test time %q: %v", value, err)
	}
	return parsed
}

func TestCurrentState(t *testing.T) {
	fountain := Task{
		ID: "fountain", Name: "Refill the fountain", Schedule: ScheduleInterval,
		Interval: 72 * time.Hour, YellowThreshold: 12 * time.Hour,
		CreatedAt: mustParse(t, "2026-12-01T08:00:00Z"),
	}
	doneAt := mustParse(t, "2026-12-10T09:00:00Z")
	done := &Completion{TaskID: "fountain", CompletedAt: doneAt, Source: SourcePanel}

	tests := []struct {
		name   string
		latest *Completion
		now    string
		want   TaskState
	}{
		{"never done counts from creation: up to date", nil, "2026-12-03T19:59:59Z", UpToDate},
		{"never done counts from creation: due soon", nil, "2026-12-03T20:00:00Z", DueSoon},
		{"never done counts from creation: overdue", nil, "2026-12-04T08:00:00Z", Overdue},
		{"just done is up to date", done, "2026-12-10T09:00:00Z", UpToDate},
		{"done counts from the completion: due soon", done, "2026-12-12T21:00:00Z", DueSoon},
		{"done counts from the completion: overdue", done, "2026-12-13T09:00:00Z", Overdue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := CurrentState(fountain, tt.latest, mustParse(t, tt.now))
			if !ok || got != tt.want {
				t.Errorf("CurrentState at %s = (%q, %v), want (%q, true)", tt.now, got, ok, tt.want)
			}
		})
	}
}

// TestCurrentStateOfACalendarTaskIsUnknown: calendar due times come with the
// collection calendar (increment 1.4); until then no state is computed.
func TestCurrentStateOfACalendarTaskIsUnknown(t *testing.T) {
	paper := Task{ID: "collect-paper", Schedule: ScheduleCalendar, YellowThreshold: 7 * time.Hour}
	if state, ok := CurrentState(paper, nil, mustParse(t, "2026-12-10T09:00:00Z")); ok {
		t.Errorf("CurrentState of a calendar task = (%q, true), want ok = false", state)
	}
}
