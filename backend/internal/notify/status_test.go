package notify

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// status moves the clock and returns the report over the fixture's store and
// calendar. Its buttons become the ones that button finds.
func (f *pressFixture) status(when string) Message {
	f.t.Helper()
	f.now = at(f.t, when)
	report := NewStatusReport(f.store, f.notifier.calendar, f.handler.now, rome(f.t), f.handler.logger)
	message := report.Message(context.Background())
	f.sender.buttons = message.Buttons
	return message
}

func labels(buttons []Button) []string {
	var labels []string
	for _, button := range buttons {
		labels = append(labels, button.Label)
	}
	return labels
}

func TestStatusListsEveryTaskByStateAndDueTime(t *testing.T) {
	f := newPressFixture(t)
	f.store.tasks = append(f.store.tasks, domain.Task{ID: "bowls", Name: "Clean the bowls", Schedule: domain.ScheduleInterval, Interval: f.store.tasks[2].Interval * 3, CreatedAt: at(t, "2027-01-06 08:00")})
	f.complete("litter", "2027-01-06 10:30")
	got := f.status("2027-01-06 12:00")
	want := `Da fare:
- Refill the fountain: scadenza 05/01 alle 15:00, mai fatto

In scadenza:
- Paper: scadenza 06/01 alle 19:00, mai fatto
- Plastic: scadenza 06/01 alle 19:00, mai fatto

A posto:
- Clean the litter box: scadenza 07/01 alle 10:30, ultima volta 06/01 alle 10:30
- Clean the bowls: scadenza 09/01 alle 08:00, mai fatto`
	if got.Text != want {
		t.Errorf("text =\n%s\nwant\n%s", got.Text, want)
	}
	wantLabels := []string{"Fatto: Refill the fountain", "Fatto: Paper", "Fatto: Plastic", "Fatto: Clean the litter box", "Fatto: Clean the bowls"}
	if !slices.Equal(labels(got.Buttons), wantLabels) {
		t.Errorf("buttons = %q, want %q", labels(got.Buttons), wantLabels)
	}
}

// A press days before a collection would silence its reminder, and there is
// no undo in the chat.
func TestStatusHasNoButtonForACollectionThatIsNotNear(t *testing.T) {
	f := newPressFixture(t)
	f.store.tasks = f.store.tasks[:1]
	if got := f.status("2027-01-06 11:59"); len(got.Buttons) != 0 || !strings.HasPrefix(got.Text, "A posto:\n- Paper") {
		t.Errorf("before yellow = %+v, want no button", got)
	}
	if got := f.status("2027-01-06 12:00"); len(got.Buttons) != 1 {
		t.Errorf("from yellow = %+v, want a button", got)
	}
}

func TestStatusOfACollectionTaskWithoutADueTime(t *testing.T) {
	f := newPressFixture(t)
	f.store.tasks = f.store.tasks[:1]
	f.complete("collect-paper", "2027-01-06 20:00")
	for when, want := range map[string]string{
		"2027-01-08 09:00": "A posto:\n- Paper: nessun'altra raccolta in calendario, ultima volta 06/01 alle 20:00",
		"2028-01-01 09:00": "Senza un calendario valido:\n- Paper: ultima volta 06/01 alle 20:00",
	} {
		if got := f.status(when); got.Text != want || len(got.Buttons) != 0 {
			t.Errorf("at %s = %+v, want %q and no button", when, got, want)
		}
	}
}

func TestStatusPutsATaskWithoutADueTimeLast(t *testing.T) {
	f := newPressFixture(t)
	f.complete("collect-paper", "2027-01-06 20:00")
	f.complete("fountain", "2027-01-08 08:00")
	f.store.tasks = []domain.Task{f.store.tasks[0], f.store.tasks[2]}
	got := f.status("2027-01-08 09:00").Text
	if fountain, paper := strings.Index(got, "Refill"), strings.Index(got, "Paper"); fountain < 0 || paper < fountain {
		t.Errorf("text = %q, want the task with a due time first", got)
	}
}

// Somebody presses the panel, and then the button in the chat for the same
// work: the second one is a duplicate, as it is between two panel presses.
func TestAPressRightAfterThePanelIsADuplicate(t *testing.T) {
	f := newPressFixture(t)
	f.complete("fountain", "2027-01-06 10:00")
	f.status("2027-01-06 10:00")
	data := f.button("Refill the fountain")
	f.press("2027-01-06 10:00", data, "Già segnato come fatto il 06/01 alle 10:00: Refill the fountain")
	if got := f.store.latest["fountain"].Source; got != domain.SourcePanel || len(f.changed) != 0 {
		t.Errorf("source = %s, changed = %v, want only the panel's completion", got, f.changed)
	}
	f.press("2027-01-06 10:01", data, "Segnato come fatto: Refill the fountain")
}

func TestStatusSaysWhenItCannotRead(t *testing.T) {
	f := newPressFixture(t)
	f.store.failReadsOf = "fountain"
	if got := f.status("2027-01-06 12:00"); got.Text != "Non riuscito, riprova tra poco." || len(got.Buttons) != 0 {
		t.Errorf("message = %+v", got)
	}
	if !strings.Contains(f.logs.String(), `"msg":"status_report_failed"`) {
		t.Errorf("logs = %s", f.logs)
	}
}

// The task was done before it was due, so the time of the completion alone
// does not tell that the button was used.
func TestASecondPressBeforeTheDueTimeIsAlreadyDone(t *testing.T) {
	for name, task := range map[string]string{"interval": "Clean the litter box", "collection": "Paper"} {
		t.Run(name, func(t *testing.T) {
			f := newPressFixture(t)
			f.status("2027-01-06 13:00")
			data := f.button(task)
			f.press("2027-01-06 13:01", data, "Segnato come fatto: "+task)
			f.press("2027-01-06 13:02", data, "Già segnato come fatto il 06/01 alle 13:01: "+task)
			if len(f.changed) != 1 {
				t.Errorf("changed = %v, want one change", f.changed)
			}
		})
	}
}
