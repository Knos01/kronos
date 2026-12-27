package notify

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// StatusReport writes the answer to the /stato command (FR-062): every task
// with its due time and its latest completion.
type StatusReport struct {
	tasks     Tasks
	calendar  domain.Calendar
	now       func() time.Time
	household *time.Location
	logger    *slog.Logger
}

// NewStatusReport returns a report that shows times in household, the
// household's time zone.
func NewStatusReport(tasks Tasks, calendar domain.Calendar, now func() time.Time, household *time.Location, logger *slog.Logger) *StatusReport {
	return &StatusReport{tasks: tasks, calendar: calendar, now: now, household: household, logger: logger}
}

// statusHeadings are the paragraphs of the report, in order. The empty state
// is a collection task whose calendar has ended or no longer lists it.
var statusHeadings = []struct {
	state domain.TaskState
	title string
}{
	{domain.Overdue, "Da fare"},
	{domain.DueSoon, "In scadenza"},
	{domain.UpToDate, "A posto"},
	{"", "Senza un calendario valido"},
}

// taskStatus is one line of the report.
type taskStatus struct {
	task   domain.Task
	state  domain.TaskState
	due    time.Time // zero if no collection is left
	latest *domain.Completion
}

// Message returns the report, with the most urgent task first.
func (r *StatusReport) Message(ctx context.Context) Message {
	statuses, err := r.read(ctx)
	if err != nil {
		r.logger.Error("status_report_failed", "error", err)
		return Message{Text: answerFailed}
	}
	var paragraphs []string
	var buttons []Button
	for _, heading := range statusHeadings {
		var lines []string
		for _, status := range statuses {
			if status.state != heading.state {
				continue
			}
			lines = append(lines, r.line(status))
			if status.canBeDone() {
				buttons = appendDoneButton(buttons, status.task, status.due)
			}
		}
		if len(lines) > 0 {
			paragraphs = append(paragraphs, heading.title+":\n"+strings.Join(lines, "\n"))
		}
	}
	return Message{Text: strings.Join(paragraphs, "\n\n"), Buttons: buttons}
}

// read returns the status of every task by due time, those without one last.
func (r *StatusReport) read(ctx context.Context) ([]taskStatus, error) {
	tasks, err := r.tasks.Tasks(ctx)
	if err != nil {
		return nil, err
	}
	now := r.now()
	var statuses []taskStatus
	for _, task := range tasks {
		latest, err := r.tasks.LatestCompletion(ctx, task.ID)
		if err != nil {
			return nil, err
		}
		state, _ := domain.CurrentState(task, r.calendar, latest, now)
		due, _ := domain.DueTime(task, r.calendar, latest, now)
		statuses = append(statuses, taskStatus{task: task, state: state, due: due, latest: latest})
	}
	slices.SortStableFunc(statuses, func(a, b taskStatus) int {
		if a.due.IsZero() != b.due.IsZero() {
			return b.due.Compare(a.due)
		}
		return a.due.Compare(b.due)
	})
	return statuses, nil
}

// canBeDone reports whether the task gets a button. A chore can be done
// early, but a press days before a collection would only silence its
// reminder, and the chat has no undo.
func (s taskStatus) canBeDone() bool {
	if s.due.IsZero() {
		return false
	}
	return s.task.Schedule == domain.ScheduleInterval || s.state != domain.UpToDate
}

func (r *StatusReport) line(status taskStatus) string {
	var details []string
	switch {
	case !status.due.IsZero():
		details = append(details, "scadenza "+dayAndTime(status.due, r.household))
	case status.state != "":
		details = append(details, "nessun'altra raccolta in calendario")
	}
	if status.latest == nil {
		details = append(details, "mai fatto")
	} else {
		details = append(details, "ultima volta "+dayAndTime(status.latest.CompletedAt, r.household))
	}
	return "- " + status.task.Name + ": " + strings.Join(details, ", ")
}

// dayAndTime writes an instant as the household reads it, such as
// "05/01 alle 18:30".
func dayAndTime(instant time.Time, household *time.Location) string {
	return instant.In(household).Format("02/01 alle 15:04")
}
