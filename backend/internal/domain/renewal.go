package domain

import (
	"slices"
	"time"
)

// renewalStages are the days before the calendar's last valid day on which
// the household is asked to load the next calendar (FR-060), latest first.
var renewalStages = []int{7, 30}

// RenewalNotice is one warning that the collection calendar ends soon. Its
// last valid day is part of it, so a new calendar starts with no warnings
// sent.
type RenewalNotice struct {
	ValidUntil Date
	DaysBefore int
}

// RenewalOwed returns the renewal warning owed at now for a calendar whose
// last valid day is validUntil, given the warnings already sent. Only the
// latest stage reached is owed: a backend that starts 10 days before the end
// sends the 30-day warning, and one that starts 5 days before sends only the
// 7-day warning. Nothing is owed in the quiet hours or after the last valid
// day.
func (p NotificationPolicy) RenewalOwed(validUntil Date, now time.Time, sent []RenewalNotice) []RenewalNotice {
	today := dateOf(now.In(p.Location))
	if validUntil.before(today) || p.Quiet(now) {
		return nil
	}
	for _, days := range renewalStages {
		if today.before(validUntil.addDays(-days)) {
			continue
		}
		notice := RenewalNotice{ValidUntil: validUntil, DaysBefore: days}
		if slices.Contains(sent, notice) {
			return nil
		}
		return []RenewalNotice{notice}
	}
	return nil
}

// ValidUntil is a stub.
func (c Calendar) ValidUntil() (Date, bool) { return Date{}, false }

// DaysUntil is a stub.
func (d Date) DaysUntil(other Date) int { return 0 }
