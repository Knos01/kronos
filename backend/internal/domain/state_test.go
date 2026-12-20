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
			got, ok := CurrentState(fountain, nil, tt.latest, mustParse(t, tt.now))
			if !ok || got != tt.want {
				t.Errorf("CurrentState at %s = (%q, %v), want (%q, true)", tt.now, got, ok, tt.want)
			}
		})
	}
}

// TestCurrentStateOfACalendarTask follows the task's collection schedule.
func TestCurrentStateOfACalendarTask(t *testing.T) {
	paper := Task{ID: "collect-paper", Schedule: ScheduleCalendar, YellowThreshold: 7 * time.Hour}
	calendar := Calendar{"collect-paper": paperCollection(t)}

	got, ok := CurrentState(paper, calendar, nil, romeTime(t, "2027-01-06 12:00"))
	if !ok || got != DueSoon {
		t.Errorf("CurrentState at 2027-01-06 12:00 = (%q, %v), want (due_soon, true)", got, ok)
	}
	got, ok = CurrentState(paper, calendar, completedAt(t, "2027-01-06 20:00"), romeTime(t, "2027-01-07 08:00"))
	if !ok || got != UpToDate {
		t.Errorf("CurrentState after the completion = (%q, %v), want (up_to_date, true)", got, ok)
	}
}

// A calendar task has no state without its schedule, or after the last
// collection of the calendar (FR-060).
func TestCurrentStateOfACalendarTaskWithoutACollectionIsUnknown(t *testing.T) {
	paper := Task{ID: "collect-paper", Schedule: ScheduleCalendar, YellowThreshold: 7 * time.Hour}
	if state, ok := CurrentState(paper, nil, nil, romeTime(t, "2027-01-06 12:00")); ok {
		t.Errorf("CurrentState without a calendar = (%q, true), want ok = false", state)
	}
	schedule := paperCollection(t)
	schedule.ValidUntil = date(t, "2027-03-31")
	calendar := Calendar{"collect-paper": schedule}
	if state, ok := CurrentState(paper, calendar, nil, romeTime(t, "2027-04-01 00:00")); ok {
		t.Errorf("CurrentState after the calendar ended = (%q, true), want ok = false", state)
	}
}

// With the last collection done and the calendar still valid, nothing is
// owed until the next calendar: the task is up to date.
func TestCurrentStateAfterTheLastCollectionIsDoneIsUpToDate(t *testing.T) {
	paper := Task{ID: "collect-paper", Schedule: ScheduleCalendar, YellowThreshold: 7 * time.Hour}
	schedule := paperCollection(t)
	schedule.ValidUntil = date(t, "2027-03-31")
	calendar := Calendar{"collect-paper": schedule}

	got, ok := CurrentState(paper, calendar, completedAt(t, "2027-03-28 20:00"), romeTime(t, "2027-03-31 23:59"))
	if !ok || got != UpToDate {
		t.Errorf("CurrentState on the last valid day = (%q, %v), want (up_to_date, true)", got, ok)
	}
}
