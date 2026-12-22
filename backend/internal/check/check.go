// Package check is the `kronos check` command (OD-031): it reads the task
// file and the collection calendar as the backend would, and prints what the
// backend would do with them. It needs no database and no broker, so a new
// yearly calendar can be checked on any machine before it goes live.
package check

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/Knos01/kronos/backend/internal/config"
	"github.com/Knos01/kronos/backend/internal/domain"
)

// upcomingCollections is how many collections are printed for each task.
const upcomingCollections = 5

// dayTime prints an instant with its weekday, to compare with the municipal
// calendar at a glance.
const dayTime = "Mon 2006-01-02 15:04"

// Run checks the files named by KRONOS_TASKS_FILE and KRONOS_CALENDAR_FILE,
// read with getenv, and writes the report to out. The error lists every
// mistake found in the files.
func Run(getenv func(string) string, out io.Writer, now time.Time) error {
	tasksPath := getenv("KRONOS_TASKS_FILE")
	if tasksPath == "" {
		return errors.New("missing environment variable: KRONOS_TASKS_FILE")
	}
	tasks, err := config.LoadTasks(tasksPath)
	if err != nil {
		return fmt.Errorf("%w\nthe calendar was not checked: it depends on the task file", err)
	}
	calendar, err := config.LoadCalendar(getenv("KRONOS_CALENDAR_FILE"), tasks)
	if err != nil {
		return err
	}

	var report strings.Builder
	for _, task := range tasks {
		fmt.Fprintf(&report, "%s: %s\n", task.ID, task.Name)
		if task.Schedule == domain.ScheduleCalendar {
			writeCollections(&report, task, calendar[task.ID], now)
		} else {
			fmt.Fprintf(&report, "  every %s, yellow %s before\n", hours(task.Interval), hours(task.YellowThreshold))
		}
		report.WriteString("\n")
	}
	fmt.Fprintf(&report, "OK: %d tasks\n", len(tasks))
	_, err = io.WriteString(out, report.String())
	return err
}

// writeCollections prints the next collections of a calendar task with the
// times it turns yellow and red, and the calendar's last valid day (FR-060).
func writeCollections(report *strings.Builder, task domain.Task, schedule domain.CollectionSchedule, now time.Time) {
	days := schedule.Upcoming(now, upcomingCollections)
	for _, day := range days {
		due := schedule.DueFor(day)
		yellow := due.Add(-task.YellowThreshold)
		fmt.Fprintf(report, "  collection %.3s %s: yellow %s, red %s\n", day.Weekday(), day, yellow.Format(dayTime), due.Format(dayTime))
	}
	if len(days) == 0 {
		report.WriteString("  no collection left\n")
	}
	if schedule.ValidAt(now) {
		fmt.Fprintf(report, "  calendar valid until %s (%s)\n", schedule.ValidUntil, schedule.Location)
	} else {
		fmt.Fprintf(report, "  WARNING: the calendar ended on %s (%s)\n", schedule.ValidUntil, schedule.Location)
	}
}

// hours prints whole hours the way the task file writes them, 72h and not
// 72h0m0s.
func hours(d time.Duration) string {
	if d%time.Hour == 0 {
		return fmt.Sprintf("%dh", d/time.Hour)
	}
	return d.String()
}
