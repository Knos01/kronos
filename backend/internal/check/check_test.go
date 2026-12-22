package check

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const tasksYAML = `
tasks:
  - id: fountain
    name: Refill the fountain
    schedule: interval
    interval: 72h
    yellow_threshold: 90m
  - id: collect-paper
    name: Put out the paper
    schedule: calendar
    yellow_threshold: 7h
`

// Fictional: Tuesdays, with the collection of 5 January moved to Thursday.
const calendarYAML = `
time_zone: Europe/Rome
due_time: "19:00"
valid_from: 2027-01-01
valid_until: 2027-02-28
collections:
  collect-paper:
    weekdays: [tuesday]
    moves:
      - from: 2027-01-05
        to: 2027-01-07
`

// runCheck runs the command on the two files, written to a temporary folder.
func runCheck(t *testing.T, tasks, calendar string, now time.Time) (string, error) {
	t.Helper()
	dir := t.TempDir()
	environment := map[string]string{
		"KRONOS_TASKS_FILE":    filepath.Join(dir, "tasks.yaml"),
		"KRONOS_CALENDAR_FILE": filepath.Join(dir, "calendar.yaml"),
	}
	for name, content := range map[string]string{"KRONOS_TASKS_FILE": tasks, "KRONOS_CALENDAR_FILE": calendar} {
		if err := os.WriteFile(environment[name], []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	err := Run(func(name string) string { return environment[name] }, &out, now)
	return out.String(), err
}

func rome(t *testing.T, value string) time.Time {
	t.Helper()
	location, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatal(err)
	}
	instant, err := time.ParseInLocation("2006-01-02 15:04", value, location)
	if err != nil {
		t.Fatal(err)
	}
	return instant
}

func TestRunPrintsWhatTheBackendWouldDo(t *testing.T) {
	got, err := runCheck(t, tasksYAML, calendarYAML, rome(t, "2027-01-01 10:00"))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := `fountain: Refill the fountain
  every 72h, yellow 1h30m0s before

collect-paper: Put out the paper
  collection Thu 2027-01-07: yellow Wed 2027-01-06 12:00, red Wed 2027-01-06 19:00
  collection Tue 2027-01-12: yellow Mon 2027-01-11 12:00, red Mon 2027-01-11 19:00
  collection Tue 2027-01-19: yellow Mon 2027-01-18 12:00, red Mon 2027-01-18 19:00
  collection Tue 2027-01-26: yellow Mon 2027-01-25 12:00, red Mon 2027-01-25 19:00
  collection Tue 2027-02-02: yellow Mon 2027-02-01 12:00, red Mon 2027-02-01 19:00
  calendar valid until 2027-02-28 (Europe/Rome)

OK: 2 tasks
`
	if got != want {
		t.Errorf("report:\n%s\nwant:\n%s", got, want)
	}
}

func TestRunSaysWhenTheCalendarHasNoCollectionLeft(t *testing.T) {
	tests := []struct{ name, now, want string }{
		{"after the last collection", "2027-02-24 10:00", "no collection left\n  calendar valid until 2027-02-28 (Europe/Rome)\n"},
		{"after the last valid day", "2027-03-01 00:00", "no collection left\n  WARNING: the calendar ended on 2027-02-28 (Europe/Rome)\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := runCheck(t, tasksYAML, calendarYAML, rome(t, tt.now))
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			if !strings.Contains(got, tt.want) {
				t.Errorf("report:\n%s\nwant it to contain:\n%s", got, tt.want)
			}
		})
	}
}

func TestRunReportsEveryCalendarMistakeAtOnce(t *testing.T) {
	broken := strings.NewReplacer(`"19:00"`, "7pm", "tuesday", "tusday").Replace(calendarYAML)
	_, err := runCheck(t, tasksYAML, broken, rome(t, "2027-01-01 10:00"))
	if err == nil || !strings.Contains(err.Error(), "due_time") || !strings.Contains(err.Error(), "tusday") {
		t.Errorf("Run = %v, want both the due_time and the weekday mistake", err)
	}
}

// The calendar is checked against the tasks, so with a broken task file its
// mistakes would be misleading; the command says it was not checked.
func TestRunDoesNotJudgeTheCalendarWithABrokenTaskFile(t *testing.T) {
	broken := strings.ReplaceAll(tasksYAML, "schedule: calendar", "schedule: weekly")
	_, err := runCheck(t, broken, calendarYAML, rome(t, "2027-01-01 10:00"))
	if err == nil || !strings.Contains(err.Error(), "weekly") || !strings.Contains(err.Error(), "calendar was not checked") {
		t.Errorf("Run = %v, want the schedule mistake and a note that the calendar was not checked", err)
	}
}

func TestRunNeedsATaskFile(t *testing.T) {
	err := Run(func(string) string { return "" }, &bytes.Buffer{}, time.Now())
	if err == nil || !strings.Contains(err.Error(), "KRONOS_TASKS_FILE") {
		t.Errorf("Run without settings = %v, want an error naming KRONOS_TASKS_FILE", err)
	}
}
