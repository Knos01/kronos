// Package agenda keeps the household's shared phone calendar in step with the
// tasks (FR-065): one event for each task, at the time when its message would
// come, so the phone itself reminds and shows it.
package agenda

import (
	"fmt"
	"hash/crc32"
	"regexp"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// collectionsAhead is how far ahead collections are written. The phones keep
// them, so they remind also while the backend is off.
const collectionsAhead = 14 * 24 * time.Hour

// namePrefix marks the events that belong to Kronos. Everything else in the
// calendar is the household's and is never touched.
const namePrefix = "kronos-"

// Event is an entry of the shared calendar. It never changes: a task that
// moves gets a new event, and the old one is deleted.
type Event struct {
	TaskID string
	Title  string
	Start  time.Time
}

// Name identifies the event in the calendar. It follows from the content, so
// after a restart the names alone tell what is missing.
func (e Event) Name() string {
	return fmt.Sprintf("%s%s-%d-%08x", namePrefix, e.TaskID, e.Start.Unix(), crc32.ChecksumIEEE([]byte(e.Title)))
}

// ourName is exactly what Name writes, so a similar name is left alone.
var ourName = regexp.MustCompile(`^` + namePrefix + `[a-z0-9-]+-[0-9]+-[0-9a-f]{8}$`)

func isOurs(name string) bool { return ourName.MatchString(name) }

// eventsFor returns the events that task needs at now.
func eventsFor(task domain.Task, calendar domain.Calendar, policy domain.NotificationPolicy, latest *domain.Completion, now time.Time) []Event {
	due, ok := domain.DueTime(task, calendar, latest, now)
	if !ok {
		return nil
	}
	if task.Schedule == domain.ScheduleInterval {
		return []Event{{TaskID: task.ID, Title: task.Name, Start: policy.RemindsAt(due, now)}}
	}
	var events []Event
	schedule := calendar[task.ID]
	for _, day := range schedule.Days {
		start := schedule.DueFor(day)
		if !start.Before(due) && !start.After(now.Add(collectionsAhead)) {
			events = append(events, Event{TaskID: task.ID, Title: task.Name, Start: start})
		}
	}
	return events
}
