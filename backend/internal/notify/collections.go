package notify

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// collectionDays is how many days the report covers, today included.
const collectionDays = 7

// CollectionReport writes the answer to the /raccolta command (FR-063): what
// is collected on each of the next days.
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

// Message lists the collections of the next days, today included, and says so
// when the calendar does not cover all of them.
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
	dateByDay := map[int]domain.Date{}
	for _, task := range tasks {
		// At most one collection a day, so this many cover the period.
		for _, date := range r.calendar[task.ID].Upcoming(now, collectionDays) {
			day := today.DaysUntil(date)
			namesByDay[day] = append(namesByDay[day], "- "+task.Name)
			dateByDay[day] = date
		}
	}

	paragraphs := []string{fmt.Sprintf("Raccolta nei prossimi %d giorni", collectionDays)}
	for day := range collectionDays {
		if names := namesByDay[day]; len(names) > 0 {
			paragraphs = append(paragraphs, dayHeading(dateByDay[day])+":\n"+strings.Join(names, "\n"))
		}
	}
	if len(paragraphs) == 1 {
		paragraphs[0] = fmt.Sprintf("Nessuna raccolta nei prossimi %d giorni.", collectionDays)
	}
	if validFrom, ok := r.calendar.ValidFrom(); ok && today.DaysUntil(validFrom) > 0 {
		paragraphs = append(paragraphs, fmt.Sprintf("Il calendario della raccolta comincia il %02d/%02d/%d: i giorni prima non sono coperti.",
			validFrom.Day, validFrom.Month, validFrom.Year))
	}
	if today.DaysUntil(validUntil) < collectionDays-1 {
		paragraphs = append(paragraphs, renewalWarning(validUntil, today))
	}
	return Message{Text: strings.Join(paragraphs, "\n\n")}
}

// weekdayNames are indexed by time.Weekday. Go writes them only in English.
var weekdayNames = [...]string{"Domenica", "Lunedì", "Martedì", "Mercoledì", "Giovedì", "Venerdì", "Sabato"}

func eveningHeading(_, _, _ domain.Date) string { return "" }

// dayHeading writes a day as the household reads it, such as "Giovedì 07/01".
func dayHeading(date domain.Date) string {
	return fmt.Sprintf("%s %02d/%02d", weekdayNames[date.Weekday()], date.Day, date.Month)
}
