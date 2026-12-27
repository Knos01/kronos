package notify

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// collectionDays is how many evenings the report covers, today's included.
const collectionDays = 7

// CollectionReport writes the answer to the /raccolta command (FR-063): what
// to bring out on each of the next evenings, for the collection on the day
// after.
type CollectionReport struct {
	tasks     Tasks
	calendar  domain.Calendar
	now       func() time.Time
	household *time.Location
	logger    *slog.Logger
}

// NewCollectionReport returns a report that counts days in household, the
// household's time zone.
func NewCollectionReport(tasks Tasks, calendar domain.Calendar, now func() time.Time, household *time.Location, logger *slog.Logger) *CollectionReport {
	return &CollectionReport{tasks: tasks, calendar: calendar, now: now, household: household, logger: logger}
}

// Message lists what to bring out on the next evenings, and first what is
// collected today, in case it was forgotten. It says so when the calendar does
// not cover all of them.
func (r *CollectionReport) Message(ctx context.Context) Message {
	tasks, err := r.tasks.Tasks(ctx)
	if err != nil {
		r.logger.Error("collection_report_failed", "error", err)
		return Message{Text: answerFailed}
	}
	validUntil, ok := r.calendar.ValidUntil()
	if !ok {
		return Message{Text: "Nessun calendario della raccolta caricato."}
	}
	now := r.now()
	today := domain.DateAt(now, r.household)

	namesByDay := map[int][]string{} // by days from today
	headings := map[int]string{}
	for _, task := range tasks {
		schedule := r.calendar[task.ID]
		// At most one collection a day, so this many cover the period.
		for _, date := range schedule.Upcoming(now, collectionDays+1) {
			day := today.DaysUntil(date)
			namesByDay[day] = append(namesByDay[day], "- "+task.Name)
			headings[day] = eveningHeading(today, domain.DateAt(schedule.DueFor(date), schedule.Location), date)
		}
	}

	paragraphs := []string{fmt.Sprintf("Da portare fuori nei prossimi %d giorni", collectionDays)}
	for day := range collectionDays + 1 {
		if names := namesByDay[day]; len(names) > 0 {
			paragraphs = append(paragraphs, headings[day]+":\n"+strings.Join(names, "\n"))
		}
	}
	if len(paragraphs) == 1 {
		paragraphs[0] = fmt.Sprintf("Niente da portare fuori nei prossimi %d giorni.", collectionDays)
	}
	if validFrom, ok := r.calendar.ValidFrom(); ok && today.DaysUntil(validFrom) > 0 {
		paragraphs = append(paragraphs, fmt.Sprintf("Il calendario della raccolta comincia il %02d/%02d/%d: i giorni prima non sono coperti.",
			validFrom.Day, validFrom.Month, validFrom.Year))
	}
	if today.DaysUntil(validUntil) < collectionDays {
		paragraphs = append(paragraphs, renewalWarning(validUntil, today))
	}
	return Message{Text: strings.Join(paragraphs, "\n\n")}
}

// weekdayNames are indexed by time.Weekday. Go writes them only in English.
var weekdayNames = [...]string{"domenica", "lunedì", "martedì", "mercoledì", "giovedì", "venerdì", "sabato"}

// eveningHeading says when to bring out what is collected on collection, such
// as "Lunedì sera 04/01 (passa martedì 05/01)". Both days are named, because
// a weekday alone can be read as either.
func eveningHeading(today, evening, collection domain.Date) string {
	var when string
	switch days := today.DaysUntil(evening); {
	case days < 0:
		return "Passa oggi (da portare fuori subito, se non è già fatto)"
	case days == 0:
		when = "Stasera"
	case days == 1:
		when = "Domani sera"
	default:
		name := weekdayNames[evening.Weekday()]
		when = fmt.Sprintf("%s%s sera %02d/%02d", strings.ToUpper(name[:1]), name[1:], evening.Day, evening.Month)
	}
	return fmt.Sprintf("%s (passa %s %02d/%02d)", when, weekdayNames[collection.Weekday()], collection.Day, collection.Month)
}
