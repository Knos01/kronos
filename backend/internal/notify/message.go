package notify

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// alert is one task in the message, with the log rows it delivers.
type alert struct {
	task          domain.Task
	due           time.Time
	notifications []domain.Notification
	group         group
}

// group is the heading a task is listed under.
type group string

// The groups, in the order of the message (OD-032). The household reads the
// messages in Italian (OD-035).
const (
	collectionLate     group = "Avviso in ritardo: da portare fuori ieri sera, la raccolta è oggi"
	collectionTonight  group = "Stasera da portare fuori"
	collectionTomorrow group = "Raccolta di domani"
	newlyOverdue       group = "Da fare"
	stillOverdue       group = "Ancora da fare"
)

var groupOrder = []group{collectionLate, collectionTonight, collectionTomorrow, newlyOverdue, stillOverdue}

// groupOf picks the heading for a task. A collection task is due on the
// evening before its collection (OD-005): before that it is an early notice
// (OD-037), and on any later day the collection is today and the message late.
func (n *Notifier) groupOf(task domain.Task, due time.Time, notifications []domain.Notification, now time.Time) group {
	if task.Schedule == domain.ScheduleCalendar {
		location := n.calendar[task.ID].Location
		if now.Before(due) {
			return collectionTonight
		}
		if domain.DateAt(due, location) == domain.DateAt(now, location) {
			return collectionTomorrow
		}
		return collectionLate
	}
	isFirst := func(notification domain.Notification) bool { return notification.Kind == domain.FirstOverdue }
	if slices.ContainsFunc(notifications, isFirst) {
		return newlyOverdue
	}
	return stillOverdue
}

// messageText writes one text for everything owed: the alerts, grouped under
// headings, with the task names from the task file (FR-055), then the renewal
// warnings.
func messageText(alerts []alert, renewals []domain.RenewalNotice, today domain.Date) string {
	var paragraphs []string
	for _, group := range groupOrder {
		var lines []string
		for _, alert := range alerts {
			if alert.group == group {
				lines = append(lines, "- "+alert.task.Name)
			}
		}
		if len(lines) > 0 {
			paragraphs = append(paragraphs, string(group)+":\n"+strings.Join(lines, "\n"))
		}
	}
	for _, notice := range renewals {
		paragraphs = append(paragraphs, renewalWarning(notice.ValidUntil, today))
	}
	return strings.Join(paragraphs, "\n\n")
}

// renewalWarning counts the days really left, because a warning can be late.
func renewalWarning(validUntil, today domain.Date) string {
	var when string
	switch days := today.DaysUntil(validUntil); {
	case days < 0:
		when = "è scaduto"
	case days == 0:
		when = "finisce oggi"
	case days == 1:
		when = "finisce domani"
	default:
		when = fmt.Sprintf("finisce tra %d giorni", days)
	}
	lastDay := fmt.Sprintf("%02d/%02d/%d", validUntil.Day, validUntil.Month, validUntil.Year)
	return fmt.Sprintf("Il calendario della raccolta %s (ultimo giorno valido: %s). Carica quello nuovo.", when, lastDay)
}
