package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
	"go.yaml.in/yaml/v3"
)

// calendarFile is the YAML layout of the collection calendar; see
// config/calendar.example.yaml. Dates are read as text and parsed by the
// domain, so YAML never turns them into instants.
type calendarFile struct {
	TimeZone    string                     `yaml:"time_zone"`
	DueTime     string                     `yaml:"due_time"`
	ValidFrom   string                     `yaml:"valid_from"`
	ValidUntil  string                     `yaml:"valid_until"`
	Collections map[string]collectionEntry `yaml:"collections"`
}

type collectionEntry struct {
	Weekdays []string    `yaml:"weekdays"`
	Dates    []string    `yaml:"dates"`
	Moves    []moveEntry `yaml:"moves"`
}

type moveEntry struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
}

// LoadCalendar reads the collection calendar (FR-008) and checks it against
// the tasks: every calendar task needs a collection, and every collection
// must belong to a calendar task. An empty path is fine only when no task
// uses the calendar. Any mistake stops the backend at start-up.
func LoadCalendar(path string, tasks []domain.Task) (domain.Calendar, error) {
	var calendarTasks []string
	for _, task := range tasks {
		if task.Schedule == domain.ScheduleCalendar {
			calendarTasks = append(calendarTasks, task.ID)
		}
	}
	if path == "" {
		if len(calendarTasks) > 0 {
			return nil, fmt.Errorf("KRONOS_CALENDAR_FILE is required: tasks %s use the calendar", strings.Join(calendarTasks, ", "))
		}
		return domain.Calendar{}, nil
	}

	var file calendarFile
	if err := decodeStrictYAML(path, "calendar file", &file); err != nil {
		return nil, err
	}
	calendar, err := file.toCalendar(calendarTasks)
	if err != nil {
		return nil, fmt.Errorf("calendar file %s: %w", path, err)
	}
	return calendar, nil
}

func (f calendarFile) toCalendar(calendarTasks []string) (domain.Calendar, error) {
	location, err := time.LoadLocation(f.TimeZone)
	// Local would follow the host, often UTC in a container.
	if f.TimeZone == "" || f.TimeZone == "Local" || err != nil {
		return nil, fmt.Errorf("time_zone %q is not a known time zone such as Europe/Rome", f.TimeZone)
	}
	dueAt, err := parseClockTime(f.DueTime)
	if err != nil {
		return nil, fmt.Errorf("due_time: %w", err)
	}
	validFrom, err := domain.ParseDate(f.ValidFrom)
	if err != nil {
		return nil, fmt.Errorf("valid_from: %w", err)
	}
	validUntil, err := domain.ParseDate(f.ValidUntil)
	if err != nil {
		return nil, fmt.Errorf("valid_until: %w", err)
	}

	for taskID := range f.Collections {
		if !slices.Contains(calendarTasks, taskID) {
			return nil, fmt.Errorf("collection %q is not a calendar task in the task file", taskID)
		}
	}
	calendar := domain.Calendar{}
	for _, taskID := range calendarTasks {
		entry, ok := f.Collections[taskID]
		if !ok {
			return nil, fmt.Errorf("calendar task %q has no collection", taskID)
		}
		rules, err := entry.toRules(validFrom, validUntil)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", taskID, err)
		}
		days, err := rules.Days()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", taskID, err)
		}
		calendar[taskID] = domain.CollectionSchedule{Days: days, DueAt: dueAt, Location: location, ValidUntil: validUntil}
	}
	return calendar, nil
}

func (e collectionEntry) toRules(validFrom, validUntil domain.Date) (domain.CollectionRules, error) {
	rules := domain.CollectionRules{ValidFrom: validFrom, ValidUntil: validUntil}
	for _, name := range e.Weekdays {
		weekday, ok := weekdays[strings.ToLower(name)]
		if !ok {
			return rules, fmt.Errorf("weekday %q must be one of monday ... sunday", name)
		}
		rules.Weekdays = append(rules.Weekdays, weekday)
	}
	for _, value := range e.Dates {
		day, err := domain.ParseDate(value)
		if err != nil {
			return rules, fmt.Errorf("dates: %w", err)
		}
		rules.Dates = append(rules.Dates, day)
	}
	for _, move := range e.Moves {
		from, err := domain.ParseDate(move.From)
		if err != nil {
			return rules, fmt.Errorf("moves: from: %w", err)
		}
		to, err := domain.ParseDate(move.To)
		if err != nil {
			return rules, fmt.Errorf("moves: to: %w", err)
		}
		rules.Moves = append(rules.Moves, domain.Move{From: from, To: to})
	}
	return rules, nil
}

var weekdays = map[string]time.Weekday{
	"monday": time.Monday, "tuesday": time.Tuesday, "wednesday": time.Wednesday,
	"thursday": time.Thursday, "friday": time.Friday, "saturday": time.Saturday,
	"sunday": time.Sunday,
}

// parseClockTime reads a time of day written as HH:MM, from 00:00 to 23:59.
func parseClockTime(value string) (domain.ClockTime, error) {
	parsed, err := time.Parse("15:04", value)
	if err != nil {
		return domain.ClockTime{}, fmt.Errorf("%q is not a time such as 19:00", value)
	}
	return domain.ClockTime{Hour: parsed.Hour(), Minute: parsed.Minute()}, nil
}

// decodeStrictYAML reads one YAML document from path into target. Unknown
// fields, an empty file and a second document are errors, so a typo never
// passes silently.
func decodeStrictYAML(path, what string, target any) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", what, err)
	}
	if len(bytes.TrimSpace(content)) == 0 {
		return fmt.Errorf("%s %s is empty", what, path)
	}
	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true) // a misspelt field is an error, not ignored
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("parse %s %s: %w", what, path, err)
	}
	// A second document after "---" would otherwise be ignored silently.
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s %s must hold one YAML document", what, path)
	}
	return nil
}
