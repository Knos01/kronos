package notify

import (
	"context"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

const (
	warning30 = "Il calendario della raccolta finisce tra 30 giorni (ultimo giorno valido: 31/12/2027). Carica quello nuovo."
	warning7  = "Il calendario della raccolta finisce tra 7 giorni (ultimo giorno valido: 31/12/2027). Carica quello nuovo."
)

// newRenewalFixture has only collection tasks without a collection left, and
// a calendar valid until 2027-12-31.
func newRenewalFixture(t *testing.T) *fixture {
	f := newFixture(t)
	f.store.tasks = f.store.tasks[:2]
	return f
}

func (f *fixture) expect(when string, want ...string) {
	f.t.Helper()
	if got := f.tick(when); !slices.Equal(got, want) {
		f.t.Errorf("messages at %s = %q, want %q", when, got, want)
	}
}

// FR-060: once 30 days and once 7 days before the last valid day, also when
// the backend restarts in between.
func TestRenewalWarningsAreSentOnceEach(t *testing.T) {
	f := newRenewalFixture(t)
	calendar := f.notifier.calendar
	f.expect("2027-11-30 21:59")
	f.expect("2027-12-01 07:59")
	f.expect("2027-12-01 08:00", warning30)
	f.expect("2027-12-01 08:01")
	f.restart(calendar)
	f.expect("2027-12-02 12:00")
	f.expect("2027-12-24 08:00", warning7)
	f.restart(calendar)
	f.expect("2027-12-31 12:00")
	f.expect("2028-01-01 12:00")
	if !strings.Contains(f.logs.String(), `"msg":"renewal_warning_sent"`) {
		t.Errorf("logs = %s, want renewal_warning_sent", f.logs)
	}
}

func TestNoRenewalWarningAfterTheNextCalendarIsLoaded(t *testing.T) {
	f := newRenewalFixture(t)
	f.expect("2027-12-01 08:00", warning30)
	schedule := f.notifier.calendar["collect-paper"]
	schedule.ValidUntil = domain.Date{Year: 2028, Month: time.December, Day: 31}
	f.restart(domain.Calendar{"collect-paper": schedule})
	f.expect("2027-12-24 08:00")
}

func TestNoRenewalWarningWithoutACalendar(t *testing.T) {
	f := newRenewalFixture(t)
	f.restart(domain.Calendar{})
	f.expect("2027-12-24 08:00")
}

// A late warning says how many days are really left.
func TestRenewalWarningCountsTheDaysLeft(t *testing.T) {
	for when, want := range map[string]string{
		"2027-12-10 10:00": "tra 21 giorni",
		"2027-12-30 10:00": "domani",
		"2027-12-31 10:00": "oggi",
	} {
		f := newRenewalFixture(t)
		f.expect(when, "Il calendario della raccolta finisce "+want+" (ultimo giorno valido: 31/12/2027). Carica quello nuovo.")
	}
}

func TestRenewalWarningWritesTheDateWithTwoDigits(t *testing.T) {
	f := newRenewalFixture(t)
	schedule := f.notifier.calendar["collect-paper"]
	schedule.ValidUntil = domain.Date{Year: 2028, Month: time.February, Day: 5}
	f.restart(domain.Calendar{"collect-paper": schedule})
	f.expect("2028-02-04 10:00", "Il calendario della raccolta finisce domani (ultimo giorno valido: 05/02/2028). Carica quello nuovo.")
}

// OD-032: everything due at the same time is one message, tasks first.
func TestRenewalWarningJoinsTheGroupedMessage(t *testing.T) {
	f := newFixture(t)
	f.store.tasks = f.store.tasks[2:3]
	f.store.tasks[0].CreatedAt = at(t, "2027-11-30 08:00")
	f.expect("2027-12-01 08:00", "Da fare:\n- Refill the fountain\n\n"+warning30)
}

// A failed send is retried with the usual wait, and records nothing.
func TestRenewalWarningIsRetriedAfterAFailedSend(t *testing.T) {
	f := newRenewalFixture(t)
	f.sender.fail = context.DeadlineExceeded
	f.expect("2027-12-01 08:00")
	if len(f.store.renewals) != 0 {
		t.Errorf("recorded = %v after a failed send, want none", f.store.renewals)
	}
	f.sender.fail = nil
	f.expect("2027-12-01 08:01", warning30)
}

// A warning sent but not recorded is not sent again, and is recorded with its
// real time once the database works.
func TestUnrecordedRenewalWarningIsNotRepeated(t *testing.T) {
	f := newRenewalFixture(t)
	f.store.failMarks = true
	f.sender.onSend = func() { f.now = f.now.Add(20 * time.Second) } // a slow send
	f.expect("2027-12-01 08:00", warning30)
	f.expect("2027-12-01 08:01")
	f.store.failMarks = false
	f.expect("2027-12-01 08:02")
	for notice, sentAt := range f.store.renewals {
		if notice.DaysBefore != 30 || !sentAt.Equal(at(t, "2027-12-01 08:00").Add(20*time.Second)) {
			t.Errorf("recorded %v at %v, want the 30-day warning at 08:00:20", notice, sentAt)
		}
	}
	if len(f.store.renewals) != 1 {
		t.Errorf("recorded = %v, want one warning", f.store.renewals)
	}
	if len(f.notifier.unrecorded) != 0 {
		t.Errorf("unrecorded = %v once recorded, want none: it would be written at every tick", f.notifier.unrecorded)
	}
}

// The record is written even when the backend stops during the send.
func TestRenewalWarningSentDuringAShutdownIsRecorded(t *testing.T) {
	f := newRenewalFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	f.sender.onSend = cancel
	f.now = at(t, "2027-12-01 08:00")
	f.notifier.Tick(ctx)
	if len(f.store.renewals) != 1 {
		t.Errorf("recorded = %v, want the warning", f.store.renewals)
	}
}

// Red tasks matter more: an unreadable record of warnings is logged, and the
// tasks are announced anyway.
func TestUnreadableRenewalsDoNotStopTheTasks(t *testing.T) {
	f := newFixture(t)
	f.store.failRenewals = true
	f.store.tasks = f.store.tasks[2:3]
	f.store.tasks[0].CreatedAt = at(t, "2027-11-30 08:00")
	f.expect("2027-12-01 08:00", "Da fare:\n- Refill the fountain")
	if !strings.Contains(f.logs.String(), `"msg":"renewal_check_failed"`) {
		t.Errorf("logs = %s, want renewal_check_failed", f.logs)
	}
}

// The same holds when the read hangs: it ends with the time limit of the
// checks, and the message still goes out.
func TestHungRenewalReadDoesNotStopTheTasks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // the 30 s limit passes at once
		f := newFixture(t)
		f.store.hangRenewals = true
		f.store.tasks = f.store.tasks[2:3]
		f.store.tasks[0].CreatedAt = at(t, "2027-11-30 08:00")
		f.expect("2027-12-01 08:00", "Da fare:\n- Refill the fountain")
		if !strings.Contains(f.logs.String(), `"msg":"renewal_check_failed"`) {
			t.Errorf("logs = %s, want renewal_check_failed", f.logs)
		}
	})
}
