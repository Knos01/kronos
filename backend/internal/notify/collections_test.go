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

const (
	eveningsTitle = "Da portare fuori nei prossimi 7 giorni"
	noEvenings    = "Niente da portare fuori nei prossimi 7 giorni."
)

// The fixture has paper and plastic on Thursday 7 January, so they go out on
// Wednesday evening; paper also passes on the 14th here.
func TestCollectionsListsTheNextSevenEvenings(t *testing.T) {
	const both = ":\n- Paper\n- Plastic"
	for when, want := range map[string]string{
		"2026-12-30 23:59": noEvenings,
		"2026-12-31 00:00": eveningsTitle + "\n\nMercoledì sera 06/01 (passa giovedì 07/01)" + both,
		"2027-01-05 23:59": eveningsTitle + "\n\nDomani sera (passa giovedì 07/01)" + both,
		"2027-01-06 00:00": eveningsTitle + "\n\nStasera (passa giovedì 07/01)" + both,
		"2027-01-06 23:59": eveningsTitle + "\n\nStasera (passa giovedì 07/01)" + both,
		// Forgotten in the evening, it can still go out.
		"2027-01-07 00:00": eveningsTitle + "\n\nPassa oggi (da portare fuori subito, se non è già fatto)" + both + "\n\nMercoledì sera 13/01 (passa giovedì 14/01):\n- Paper",
		"2027-01-08 00:00": eveningsTitle + "\n\nMercoledì sera 13/01 (passa giovedì 14/01):\n- Paper",
		"2027-01-15 00:00": noEvenings,
	} {
		f := newPressFixture(t)
		f.notifier.calendar["collect-paper"] = withCollection(t, f.notifier.calendar["collect-paper"], "2027-01-14")
		if got := f.collections(when); got.Text != want || len(got.Buttons) != 0 {
			t.Errorf("at %s = %+v, want %q", when, got, want)
		}
	}
}

// Collected every day: today's collection and one for each of the 7 evenings.
func TestCollectionsListsEveryEveningOfADailyCollection(t *testing.T) {
	f := newPressFixture(t)
	schedule := f.notifier.calendar["collect-paper"]
	schedule.Days = nil
	for day := range 20 {
		schedule.Days = append(schedule.Days, domain.Date{Year: 2027, Month: time.January, Day: 1 + day})
	}
	f.notifier.calendar = domain.Calendar{"collect-paper": schedule}
	got := f.collections("2027-01-04 08:00").Text
	if strings.Count(got, "- Paper") != 8 || !strings.Contains(got, "Domenica sera 10/01 (passa lunedì 11/01)") {
		t.Errorf("text = %q, want 8 collections, up to Sunday evening", got)
	}
}

func TestCollectionsListsTheEveningsInOrder(t *testing.T) {
	f := newPressFixture(t)
	f.notifier.calendar["collect-plastic"] = withCollection(t, f.notifier.calendar["collect-plastic"], "2027-01-05")
	want := eveningsTitle + "\n\nStasera (passa martedì 05/01):\n- Plastic\n\nMercoledì sera 06/01 (passa giovedì 07/01):\n- Paper\n- Plastic"
	if got := f.collections("2027-01-04 08:00").Text; got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}

// Otherwise a week cut short by the end of the calendar looks like a quiet one.
func TestCollectionsSaysThatTheCalendarEnds(t *testing.T) {
	for when, want := range map[string]string{
		"2027-12-24 09:00": "", // the seventh evening is before the last valid day
		"2027-12-25 09:00": "Il calendario della raccolta finisce tra 6 giorni (ultimo giorno valido: 31/12/2027). Carica quello nuovo.",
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
		"2026-12-20 09:00": noEvenings + "\n\n" + notice,
		"2027-01-04 23:59": eveningsTitle + "\n\nMercoledì sera 06/01 (passa giovedì 07/01):\n- Paper\n- Plastic\n\n" + notice,
		"2027-01-05 00:00": eveningsTitle + "\n\nDomani sera (passa giovedì 07/01):\n- Paper\n- Plastic",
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

func TestEveningHeadingNamesEveryWeekday(t *testing.T) {
	today := domain.Date{Year: 2027, Month: time.January, Day: 1}
	want := []string{
		"Domenica sera 03/01 (passa lunedì 04/01)", "Lunedì sera 04/01 (passa martedì 05/01)",
		"Martedì sera 05/01 (passa mercoledì 06/01)", "Mercoledì sera 06/01 (passa giovedì 07/01)",
		"Giovedì sera 07/01 (passa venerdì 08/01)", "Venerdì sera 08/01 (passa sabato 09/01)",
		"Sabato sera 09/01 (passa domenica 10/01)",
	}
	for i, heading := range want {
		evening := domain.Date{Year: 2027, Month: time.January, Day: 3 + i}
		collection := domain.Date{Year: 2027, Month: time.January, Day: 4 + i}
		if got := eveningHeading(today, evening, collection); got != heading {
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
