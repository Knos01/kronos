package config

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// The calendar below is fictional; the real one is private configuration.
const paperCalendar = `
time_zone: Europe/Rome
due_time: "19:00"
valid_from: 2027-01-01
valid_until: 2027-01-19
collections:
  collect-paper:
    weekdays: [tuesday]
    moves:
      - from: 2027-01-05
        to: 2027-01-07
`

func calendarTasks() []domain.Task {
	return []domain.Task{
		{ID: "fountain", Schedule: domain.ScheduleInterval, Interval: 72 * time.Hour, YellowThreshold: 12 * time.Hour},
		{ID: "collect-paper", Schedule: domain.ScheduleCalendar, YellowThreshold: 7 * time.Hour},
	}
}

func TestLoadCalendarReadsTheRulesOfEachCollectionTask(t *testing.T) {
	calendar, err := LoadCalendar(writeFile(t, paperCalendar), calendarTasks())
	if err != nil {
		t.Fatalf("LoadCalendar: %v", err)
	}
	paper, ok := calendar["collect-paper"]
	if !ok || len(calendar) != 1 {
		t.Fatalf("calendar = %v, want only collect-paper", calendar)
	}
	if got := fmt.Sprint(paper.Days); got != "[2027-01-07 2027-01-12 2027-01-19]" {
		t.Errorf("days = %s, want [2027-01-07 2027-01-12 2027-01-19]", got)
	}
	if paper.DueAt != (domain.ClockTime{Hour: 19}) || paper.Location.String() != "Europe/Rome" || paper.ValidFrom.String() != "2027-01-01" || paper.ValidUntil.String() != "2027-01-19" {
		t.Errorf("due at %+v in %s from %s until %s, want 19:00 in Europe/Rome from 2027-01-01 until 2027-01-19", paper.DueAt, paper.Location, paper.ValidFrom, paper.ValidUntil)
	}
}

func TestLoadCalendarWithoutCalendarTasksNeedsNoFile(t *testing.T) {
	interval := calendarTasks()[:1]
	calendar, err := LoadCalendar("", interval)
	if err != nil || len(calendar) != 0 {
		t.Errorf("LoadCalendar without a file = %v, %v; want an empty calendar", calendar, err)
	}
}

func TestLoadCalendarIsRequiredForCalendarTasks(t *testing.T) {
	_, err := LoadCalendar("", calendarTasks())
	if err == nil || !strings.Contains(err.Error(), "KRONOS_CALENDAR_FILE") || !strings.Contains(err.Error(), "collect-paper") {
		t.Errorf("LoadCalendar without a file = %v, want an error naming KRONOS_CALENDAR_FILE and collect-paper", err)
	}
}

func TestLoadCalendarRejectsInvalidFiles(t *testing.T) {
	header := "time_zone: Europe/Rome\ndue_time: \"19:00\"\nvalid_from: 2027-01-01\nvalid_until: 2027-01-19\n"
	paper := "collections:\n  collect-paper:\n    weekdays: [tuesday]\n"
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{"an empty file", "", "is empty"},
		{"an unknown field", header + "colour: red\n" + paper, "colour"},
		{"a second YAML document", header + paper + "---\ncollections: {}\n", "one YAML document"},
		{"an unknown time zone", strings.Replace(header, "Europe/Rome", "Europe/Atlantis", 1) + paper, "time_zone"},
		// Local would follow the host, often UTC in a container.
		{"the host's time zone", strings.Replace(header, "Europe/Rome", "Local", 1) + paper, "time_zone"},
		{"a due time that is not HH:MM", strings.Replace(header, `"19:00"`, "7pm", 1) + paper, "due_time"},
		{"a due time past midnight", strings.Replace(header, `"19:00"`, `"24:00"`, 1) + paper, "due_time"},
		{"a missing validity start", strings.Replace(header, "valid_from: 2027-01-01\n", "", 1) + paper, "valid_from"},
		{"a date that does not exist", strings.Replace(header, "2027-01-19", "2027-02-30", 1) + paper, "valid_until"},
		{"an unknown weekday", header + "collections:\n  collect-paper:\n    weekdays: [tusday]\n", `"tusday"`},
		{"a collection for an unknown task", header + paper + "  collect-glass:\n    weekdays: [friday]\n", "collect-glass"},
		{"a collection for an interval task", header + paper + "  fountain:\n    weekdays: [friday]\n", "fountain"},
		{"a calendar task without a collection", header + "collections: {}\n", "collect-paper"},
		{"rules that contradict themselves", header + paper + "    moves:\n      - from: 2027-01-06\n        to: 2027-01-07\n", "collect-paper: move from 2027-01-06"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeFile(t, tt.content)
			_, err := LoadCalendar(path, calendarTasks())
			if err == nil {
				t.Fatalf("LoadCalendar succeeded, want an error mentioning %q", tt.wantErr)
			}
			if message := strings.ReplaceAll(err.Error(), path, "<file>"); !strings.Contains(message, tt.wantErr) {
				t.Errorf("error = %q, want it to mention %q", err, tt.wantErr)
			}
		})
	}
}

// TestTheExampleCalendarFileLoads keeps the committed examples valid together.
func TestTheExampleCalendarFileLoads(t *testing.T) {
	tasks, err := LoadTasks(filepath.Join("..", "..", "config", "tasks.example.yaml"))
	if err != nil {
		t.Fatalf("LoadTasks of the example: %v", err)
	}
	if _, err := LoadCalendar(filepath.Join("..", "..", "config", "calendar.example.yaml"), tasks); err != nil {
		t.Errorf("LoadCalendar of the example: %v", err)
	}
}

func TestLoadCalendarReportsEveryMistakeAtOnce(t *testing.T) {
	_, err := LoadCalendar(writeFile(t, `
time_zone: Europe/Atlantis
due_time: 7pm
valid_from: 2027-01-01
valid_until: 2027-01-31
collections:
  collect-paper:
    weekdays: [tusday, friday]
    dates: [2027-02-30]
    moves:
      - from: 2027-01-08
        to: tomorrow
  collect-glass:
    weekdays: [monday]
  collect-bulky:
    weekdays: [monday]
`), calendarTasks())
	if err == nil {
		t.Fatal("LoadCalendar succeeded, want an error")
	}
	for _, want := range []string{"time_zone", "due_time", "tusday", "2027-02-30", "tomorrow", "collect-bulky", "collect-glass"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %q:\n%v", want, err)
		}
	}
}

// calendarErrors returns the lines of the error, without the file name.
func calendarErrors(t *testing.T, content string) string {
	t.Helper()
	path := writeFile(t, content)
	_, err := LoadCalendar(path, calendarTasks())
	if err == nil {
		t.Fatal("LoadCalendar succeeded, want an error")
	}
	return strings.ReplaceAll(err.Error(), "calendar file "+path+": ", "")
}

// Each line says where it belongs, unknown collections come in a fixed
// order, and moves that were not checked are named as such.
func TestLoadCalendarListsMistakesLineByLine(t *testing.T) {
	const header = "time_zone: Europe/Rome\ndue_time: \"19:00\"\n"
	tests := []struct{ name, content, want string }{
		{"three kinds in one collection", header + `
valid_from: 2027-01-01
valid_until: 2027-01-31
collections:
  collect-paper:
    weekdays: [tusday]
    dates: [2027-02-02]
    moves:
      - from: 2027-01-06
        to: 2027-01-07
`, `collect-paper: weekday "tusday" must be one of monday ... sunday
collect-paper: 2027-02-02 is outside the validity period
collect-paper: moves not checked yet: fix the other mistakes first`},
		{"a reversed period, once", header + `
valid_from: 2027-01-31
valid_until: 2027-01-01
collections:
  collect-paper:
    dates: [2027-01-05]
`, "valid_until 2027-01-01 is before valid_from 2027-01-31"},
		{"an unreadable period", header + `
valid_from: 2027-01-01
valid_until: soon
collections:
  collect-paper:
    dates: [2027-01-05]
    moves:
      - from: 2027-01-05
        to: 2027-01-07
`, `valid_until: date "soon" is not YYYY-MM-DD
collect-paper: moves not checked yet: fix the other mistakes first`},
		{"unknown collections", header + `
valid_from: 2027-01-01
valid_until: 2027-01-31
collections:
  d: {}
  b: {}
  c: {}
  a: {}
  collect-paper:
    dates: [2027-01-05]
`, `collection "a" is not a calendar task in the task file
collection "b" is not a calendar task in the task file
collection "c" is not a calendar task in the task file
collection "d" is not a calendar task in the task file`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := calendarErrors(t, tt.content); got != tt.want {
				t.Errorf("error:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}
