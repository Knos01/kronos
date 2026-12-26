package notify

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// buttonStore adds the saving of completions to the notifier's fake store.
type buttonStore struct {
	*fakeStore
	failSaves bool
}

func (s *buttonStore) SaveCompletion(_ context.Context, completion domain.Completion) error {
	if s.failSaves {
		return errors.New("database unavailable")
	}
	s.latest[completion.TaskID] = &completion
	return nil
}

// pressFixture is the notifier's fixture plus a button handler over the same
// store, calendar and clock.
type pressFixture struct {
	*fixture
	saves   *buttonStore
	handler *ButtonHandler
	changed []string
}

func newPressFixture(t *testing.T) *pressFixture {
	f := &pressFixture{fixture: newFixture(t)}
	f.saves = &buttonStore{fakeStore: f.store}
	f.handler = NewButtonHandler(f.saves, f.notifier.calendar, func() time.Time { return f.now },
		rome(t), slog.New(slog.NewJSONHandler(f.logs, nil)), func(taskID string) { f.changed = append(f.changed, taskID) })
	return f
}

// button returns the data of the latest message's button for the task.
func (f *pressFixture) button(name string) string {
	f.t.Helper()
	index := slices.IndexFunc(f.sender.buttons, func(b Button) bool { return b.Label == "Fatto: "+name })
	if index < 0 {
		f.t.Fatalf("buttons = %v, want one for %s", f.sender.buttons, name)
	}
	return f.sender.buttons[index].Data
}

func (f *pressFixture) press(when, data, want string) {
	f.t.Helper()
	f.now = at(f.t, when)
	if got := f.handler.Press(context.Background(), data); got != want {
		f.t.Errorf("answer at %s = %q, want %q", when, got, want)
	}
}

const nothingToMark = "Niente da segnare: questo messaggio non è più attuale."

func TestAMessageHasAButtonForEachTaskInTheOrderOfTheText(t *testing.T) {
	f := newFixture(t)
	f.tick("2027-01-05 15:00")
	f.tick("2027-01-06 19:00")
	var labels []string
	for _, button := range f.sender.buttons {
		labels = append(labels, button.Label)
	}
	want := []string{"Fatto: Paper", "Fatto: Plastic", "Fatto: Clean the litter box", "Fatto: Refill the fountain"}
	if !slices.Equal(labels, want) {
		t.Errorf("buttons = %q, want %q", labels, want)
	}
}

// Telegram refuses the whole message if the data of one button is longer than
// 64 bytes, and the message matters more than the button.
func TestATaskWithAVeryLongIDGetsNoButton(t *testing.T) {
	// The rest of the data takes 16 bytes, so 48 is the longest ID that fits.
	for length, want := range map[int]int{48: 1, 49: 0} {
		f := newFixture(t)
		f.store.tasks = f.store.tasks[2:3]
		f.store.tasks[0].ID = strings.Repeat("a", length)
		assertSent(t, f.tick("2027-01-05 15:00"), "Da fare:\n- Refill the fountain")
		if len(f.sender.buttons) != want {
			t.Errorf("%d buttons for an ID of %d bytes, want %d", len(f.sender.buttons), length, want)
		}
	}
}

func TestAPressMarksTheTaskDone(t *testing.T) {
	f := newPressFixture(t)
	f.tick("2027-01-05 15:00")
	f.press("2027-01-05 18:30", f.button("Refill the fountain"), "Segnato come fatto: Refill the fountain")
	got := f.store.latest["fountain"]
	if got == nil || got.Source != domain.SourceTelegram || !got.CompletedAt.Equal(at(t, "2027-01-05 18:30")) {
		t.Errorf("completion = %+v, want one from telegram at 18:30", got)
	}
	if !slices.Equal(f.changed, []string{"fountain"}) {
		t.Errorf("changed = %v, want the fountain once", f.changed)
	}
	if !strings.Contains(f.logs.String(), `"msg":"done_button_applied","task_id":"fountain"`) {
		t.Errorf("logs = %s", f.logs)
	}
}

// Both household members press, or Telegram delivers a press twice. The answer
// says that the first press worked, and when.
func TestASecondPressChangesNothing(t *testing.T) {
	f := newPressFixture(t)
	f.tick("2027-01-05 15:00")
	data := f.button("Refill the fountain")
	f.press("2027-01-05 18:30", data, "Segnato come fatto: Refill the fountain")
	const alreadyDone = "Già segnato come fatto il 05/01 alle 18:30: Refill the fountain"
	f.press("2027-01-05 18:35", data, alreadyDone)
	if !strings.Contains(f.logs.String(), `"task_id":"fountain","reason":"already_done"`) {
		t.Errorf("logs = %s", f.logs)
	}
	// Also when the task is red again: that has its own message.
	f.press("2027-01-06 18:31", data, alreadyDone)
	if got := f.store.latest["fountain"].CompletedAt; !got.Equal(at(t, "2027-01-05 18:30")) {
		t.Errorf("completed at %s, want the first press", got)
	}
	if len(f.changed) != 1 {
		t.Errorf("changed = %v, want one change", f.changed)
	}
}

func TestTheButtonOfAReminderAlsoWorks(t *testing.T) {
	f := newPressFixture(t)
	f.tick("2027-01-05 15:00")
	first := f.button("Refill the fountain")
	f.tick("2027-01-06 19:00")
	if reminder := f.button("Refill the fountain"); reminder != first {
		t.Errorf("reminder button = %q, first %q: want the same red period", reminder, first)
	}
	f.press("2027-01-06 20:00", first, "Segnato come fatto: Refill the fountain")
}

// A press the day after must not count for the next collection.
func TestAButtonOfACollectionEndsWithItsDay(t *testing.T) {
	f := newPressFixture(t)
	f.notifier.calendar["collect-paper"] = withCollection(t, f.notifier.calendar["collect-paper"], "2027-01-14")
	f.tick("2027-01-06 19:00")
	data := f.button("Paper")
	f.press("2027-01-08 00:00", data, nothingToMark)
	if f.store.latest["collect-paper"] != nil {
		t.Error("the press counted for the next collection")
	}
	f.press("2027-01-07 23:59", data, "Segnato come fatto: Paper")
}

// The completion may come from the panel, and the store returns times in UTC.
func TestAPressAfterThePanelSaysWhenTheTaskWasDone(t *testing.T) {
	f := newPressFixture(t)
	f.tick("2027-01-06 19:00")
	data := f.button("Paper")
	f.store.latest["collect-paper"] = &domain.Completion{TaskID: "collect-paper", CompletedAt: at(t, "2027-01-07 00:30").UTC(), Source: domain.SourcePanel}
	f.press("2027-01-07 08:00", data, "Già segnato come fatto il 07/01 alle 00:30: Paper")
}

// Red starts at the due time itself, so a completion then counts.
func TestACompletionAtTheDueTimeIsAlreadyDone(t *testing.T) {
	f := newPressFixture(t)
	f.tick("2027-01-05 15:00")
	data := f.button("Refill the fountain")
	f.press("2027-01-05 15:00", data, "Segnato come fatto: Refill the fountain")
	f.press("2027-01-05 15:01", data, "Già segnato come fatto il 05/01 alle 15:00: Refill the fountain")
}

// A completion from before the red period says nothing about this message.
func TestAMissedCollectionIsNotCalledDone(t *testing.T) {
	f := newPressFixture(t)
	f.notifier.calendar["collect-paper"] = withCollection(t, f.notifier.calendar["collect-paper"], "2026-12-31")
	f.store.latest["collect-paper"] = &domain.Completion{TaskID: "collect-paper", CompletedAt: at(t, "2026-12-30 20:00"), Source: domain.SourcePanel}
	f.tick("2027-01-06 19:00")
	f.press("2027-01-08 09:00", f.button("Paper"), nothingToMark)
}

func withCollection(t *testing.T, schedule domain.CollectionSchedule, day string) domain.CollectionSchedule {
	t.Helper()
	added, err := domain.ParseDate(day)
	if err != nil {
		t.Fatal(err)
	}
	schedule.Days = append(slices.Clone(schedule.Days), added)
	slices.SortFunc(schedule.Days, func(a, b domain.Date) int { return strings.Compare(a.String(), b.String()) })
	return schedule
}

func TestAnUnknownButtonIsRejected(t *testing.T) {
	f := newPressFixture(t)
	due := at(t, "2027-01-05 15:00").Unix()
	for _, data := range []string{"", "done", "done:fountain", "done:fountain:soon", "undo:fountain:1",
		fmt.Sprintf("done:unknown:%d", due), fmt.Sprintf("done:Fountain:%d", due), fmt.Sprintf("done:fountain:%d:1", due)} {
		f.logs.Reset()
		f.press("2027-01-05 15:00", data, "Pulsante non riconosciuto.")
		if !strings.Contains(f.logs.String(), `"msg":"done_button_rejected"`) {
			t.Errorf("press of %q logged %s", data, f.logs)
		}
	}
	if len(f.store.latest) != 0 {
		t.Errorf("completions = %v, want none", f.store.latest)
	}
}

func TestAFailedPressAsksToTryAgain(t *testing.T) {
	const tryAgain = "Non riuscito, riprova tra poco."
	fail := map[string]func(*pressFixture, bool){
		"the read fails": func(f *pressFixture, on bool) {
			f.store.failReadsOf = map[bool]string{true: "fountain"}[on]
		},
		"the save fails": func(f *pressFixture, on bool) { f.saves.failSaves = on },
	}
	for name, set := range fail {
		t.Run(name, func(t *testing.T) {
			f := newPressFixture(t)
			f.tick("2027-01-05 15:00")
			data := f.button("Refill the fountain")
			set(f, true)
			f.press("2027-01-05 15:01", data, tryAgain)
			if !bytes.Contains(f.logs.Bytes(), []byte(`"msg":"done_button_failed"`)) || len(f.changed) != 0 {
				t.Errorf("logs = %s, changed = %v", f.logs, f.changed)
			}
			set(f, false)
			f.press("2027-01-05 15:02", data, "Segnato come fatto: Refill the fountain")
		})
	}
}
