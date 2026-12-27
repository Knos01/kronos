package notify

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

func (f *pressFixture) collections(when string) Message {
	f.t.Helper()
	f.now = at(f.t, when)
	return NewCollectionReport(f.store, f.notifier.calendar, f.handler.now, rome(f.t), f.handler.logger).Message(context.Background())
}

// The fixture has paper and plastic on Thursday 7 January; paper also passes
// on the 14th here.
func TestCollectionsListsTheNextSevenDays(t *testing.T) {
	const thursday = "Giovedì 07/01:\n- Paper\n- Plastic"
	const nextThursday = "Giovedì 14/01:\n- Paper"
	for when, want := range map[string]string{
		"2026-12-31 23:59": "Nessuna raccolta nei prossimi 7 giorni.",
		"2027-01-01 00:00": "Raccolta nei prossimi 7 giorni\n\n" + thursday,
		"2027-01-07 23:59": "Raccolta nei prossimi 7 giorni\n\n" + thursday,
		"2027-01-08 00:00": "Raccolta nei prossimi 7 giorni\n\n" + nextThursday,
		"2027-01-15 00:00": "Nessuna raccolta nei prossimi 7 giorni.",
	} {
		f := newPressFixture(t)
		f.notifier.calendar["collect-paper"] = withCollection(t, f.notifier.calendar["collect-paper"], "2027-01-14")
		if got := f.collections(when); got.Text != want || len(got.Buttons) != 0 {
			t.Errorf("at %s = %+v, want %q", when, got, want)
		}
	}
}

func TestCollectionsListsTheDaysInOrder(t *testing.T) {
	f := newPressFixture(t)
	f.notifier.calendar["collect-plastic"] = withCollection(t, f.notifier.calendar["collect-plastic"], "2027-01-05")
	want := "Raccolta nei prossimi 7 giorni\n\nMartedì 05/01:\n- Plastic\n\nGiovedì 07/01:\n- Paper\n- Plastic"
	if got := f.collections("2027-01-04 08:00").Text; got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}

// Otherwise a week cut short by the end of the calendar looks like a quiet one.
func TestCollectionsSaysThatTheCalendarEnds(t *testing.T) {
	for when, want := range map[string]string{
		"2027-12-25 09:00": "", // the seventh day is the last valid one
		"2027-12-26 09:00": "Il calendario della raccolta finisce tra 5 giorni (ultimo giorno valido: 31/12/2027). Carica quello nuovo.",
		"2028-01-01 09:00": "Il calendario della raccolta è scaduto (ultimo giorno valido: 31/12/2027). Carica quello nuovo.",
	} {
		got := newPressFixture(t).collections(when).Text
		if want == "" && strings.Contains(got, "calendario") || !strings.HasSuffix(got, want) {
			t.Errorf("at %s = %q, want the ending %q", when, got, want)
		}
	}
}

// A new calendar can be loaded before its first day.
func TestCollectionsSaysThatTheCalendarHasNotStarted(t *testing.T) {
	const notice = "Il calendario della raccolta comincia il 05/01/2027: i giorni prima non sono coperti."
	for when, want := range map[string]string{
		"2026-12-20 09:00": "Nessuna raccolta nei prossimi 7 giorni.\n\n" + notice,
		"2027-01-04 23:59": "Raccolta nei prossimi 7 giorni\n\nGiovedì 07/01:\n- Paper\n- Plastic\n\n" + notice,
		"2027-01-05 00:00": "Raccolta nei prossimi 7 giorni\n\nGiovedì 07/01:\n- Paper\n- Plastic",
	} {
		f := newPressFixture(t)
		for id, schedule := range f.notifier.calendar {
			schedule.ValidFrom = domain.Date{Year: 2027, Month: time.January, Day: 5}
			f.notifier.calendar[id] = schedule
		}
		if got := f.collections(when).Text; got != want {
			t.Errorf("at %s = %q, want %q", when, got, want)
		}
	}
}

func TestDayHeadingNamesEveryWeekday(t *testing.T) {
	want := []string{"Lunedì 04/01", "Martedì 05/01", "Mercoledì 06/01", "Giovedì 07/01", "Venerdì 08/01", "Sabato 09/01", "Domenica 10/01"}
	for i, heading := range want {
		if got := dayHeading(domain.Date{Year: 2027, Month: time.January, Day: 4 + i}); got != heading {
			t.Errorf("heading = %q, want %q", got, heading)
		}
	}
}

func TestCollectionsWithoutACalendar(t *testing.T) {
	f := newPressFixture(t)
	f.notifier.calendar = domain.Calendar{}
	if got := f.collections("2027-01-05 09:00").Text; got != "Nessun calendario della raccolta caricato." {
		t.Errorf("text = %q", got)
	}
}

func TestCollectionsSaysWhenItCannotRead(t *testing.T) {
	f := newPressFixture(t)
	f.store.failTasks = true
	if got := f.collections("2027-01-05 09:00").Text; got != "Non riuscito, riprova tra poco." || !strings.Contains(f.logs.String(), `"msg":"collection_report_failed"`) {
		t.Errorf("text = %q, logs = %s", got, f.logs)
	}
}
