package agenda

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

func rome(t *testing.T) *time.Location {
	t.Helper()
	location, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatal(err)
	}
	return location
}

func at(t *testing.T, when string) time.Time {
	t.Helper()
	instant, err := time.ParseInLocation("2006-01-02 15:04", when, rome(t))
	if err != nil {
		t.Fatal(err)
	}
	return instant
}

func done(t *testing.T, taskID, when string) *domain.Completion {
	t.Helper()
	return &domain.Completion{TaskID: taskID, CompletedAt: at(t, when)}
}

// Glass is collected on 5, 12, 19 and 26 January 2027, all Tuesdays.
func glass(t *testing.T) (domain.Task, domain.Calendar) {
	t.Helper()
	day := func(d int) domain.Date { return domain.Date{Year: 2027, Month: time.January, Day: d} }
	return domain.Task{ID: "glass", Name: "Bring out the glass", Schedule: domain.ScheduleCalendar},
		domain.Calendar{"glass": {
			Days: []domain.Date{day(5), day(12), day(19), day(26)}, DueAt: domain.ClockTime{Hour: 19},
			Location: rome(t), ValidFrom: day(1), ValidUntil: day(31),
		}}
}

// litter is due 72 hours after its latest completion.
func litter() domain.Task {
	return domain.Task{ID: "litter", Name: "Clean the litter box", Schedule: domain.ScheduleInterval, Interval: 72 * time.Hour}
}

func starts(t *testing.T, events []Event) []string {
	var times []string
	for _, event := range events {
		times = append(times, event.Start.In(rome(t)).Format("2006-01-02 15:04"))
	}
	return times
}

func TestCollectionsAreWrittenOnTheEveningBefore(t *testing.T) {
	task, calendar := glass(t)
	for _, test := range []struct {
		now    string
		latest *domain.Completion
		want   []string
	}{
		{"2027-01-04 08:00", nil, []string{"2027-01-04 19:00", "2027-01-11 19:00"}},
		{"2027-01-04 19:00", nil, []string{"2027-01-04 19:00", "2027-01-11 19:00", "2027-01-18 19:00"}},
		{"2027-01-04 18:00", done(t, "glass", "2027-01-04 17:00"), []string{"2027-01-11 19:00"}},
		// The collection day has not ended: it can still go out.
		{"2027-01-05 23:59", nil, []string{"2027-01-04 19:00", "2027-01-11 19:00", "2027-01-18 19:00"}},
		{"2027-01-06 00:00", nil, []string{"2027-01-11 19:00", "2027-01-18 19:00"}},
		{"2027-01-27 00:00", nil, nil},
	} {
		got := eventsFor(task, calendar, domain.HouseholdPolicy(rome(t)), test.latest, at(t, test.now))
		if !slices.Equal(starts(t, got), test.want) {
			t.Errorf("at %s = %v, want %v", test.now, starts(t, got), test.want)
		}
	}
}

// The event is where the message comes: at the due time, but not at night,
// and then every evening.
func TestAnIntervalTaskHasOneEvent(t *testing.T) {
	for _, test := range []struct{ latest, now, want string }{
		{"2027-01-01 10:30", "2027-01-01 10:31", "2027-01-04 10:30"},
		{"2027-01-01 23:15", "2027-01-02 09:00", "2027-01-05 08:00"},
		{"2027-01-01 02:00", "2027-01-02 09:00", "2027-01-04 08:00"},
		{"2027-01-01 10:30", "2027-01-04 23:59", "2027-01-04 10:30"},
		{"2027-01-01 10:30", "2027-01-05 00:00", "2027-01-05 19:00"},
		{"2027-01-01 10:30", "2027-01-05 23:59", "2027-01-05 19:00"},
		{"2027-01-01 10:30", "2027-01-09 09:00", "2027-01-09 19:00"},
		{"2027-03-26 10:30", "2027-03-30 09:00", "2027-03-30 19:00"}, // after the clock change
	} {
		got := eventsFor(litter(), nil, domain.HouseholdPolicy(rome(t)), done(t, "litter", test.latest), at(t, test.now))
		if !slices.Equal(starts(t, got), []string{test.want}) {
			t.Errorf("done %s, at %s = %v, want %s", test.latest, test.now, starts(t, got), test.want)
		}
	}
}

// shared is a calendar in memory that already holds an event of the household.
type shared struct {
	names  []string
	titles map[string]string
	reads  int
	writes int
	fail   error
	// refusePut makes the service refuse every new event.
	refusePut bool
}

func newShared(names ...string) *shared {
	return &shared{names: append(names, "dentist"), titles: map[string]string{}}
}

func (s *shared) Names(context.Context) ([]string, error) {
	s.reads++
	return slices.Clone(s.names), s.fail
}

func (s *shared) Put(_ context.Context, event Event) error {
	if s.fail != nil {
		return s.fail
	}
	if s.refusePut {
		return ErrRefused
	}
	s.writes++
	s.names = append(s.names, event.Name())
	s.titles[event.Name()] = event.Title
	return nil
}

func (s *shared) Delete(_ context.Context, name string) error {
	if s.fail != nil {
		return s.fail
	}
	s.writes++
	s.names = slices.DeleteFunc(s.names, func(n string) bool { return n == name })
	return nil
}

type store struct {
	tasks  []domain.Task
	latest map[string]*domain.Completion
	fail   error
}

func (s *store) Tasks(context.Context) ([]domain.Task, error) { return s.tasks, nil }

func (s *store) LatestCompletion(_ context.Context, taskID string) (*domain.Completion, error) {
	return s.latest[taskID], s.fail
}

type fixture struct {
	store  *store
	shared *shared
	syncer *Syncer
	now    time.Time
	logs   bytes.Buffer
}

func newFixture(t *testing.T, calendar *shared) *fixture {
	f := &fixture{shared: calendar, now: at(t, "2027-01-02 09:00"), store: &store{
		tasks: []domain.Task{litter()}, latest: map[string]*domain.Completion{"litter": done(t, "litter", "2027-01-01 10:30")}}}
	f.restart(t)
	return f
}

func (f *fixture) restart(t *testing.T) {
	f.syncer = NewSyncer(f.store, f.shared, nil, domain.HouseholdPolicy(rome(t)), func() time.Time { return f.now }, slog.New(slog.NewJSONHandler(&f.logs, nil)))
}

func eventName(t *testing.T, start string) string {
	return Event{TaskID: "litter", Title: litter().Name, Start: at(t, start)}.Name()
}

func (f *fixture) sync(t *testing.T, want ...string) {
	t.Helper()
	if err := f.syncer.Sync(context.Background()); err != nil {
		t.Errorf("Sync: %v", err)
	}
	if want = append([]string{"dentist"}, want...); !slices.Equal(f.shared.names, want) {
		t.Errorf("events = %q, want %q", f.shared.names, want)
	}
}

func TestSyncMovesTheEventOfACompletedTask(t *testing.T) {
	f := newFixture(t, newShared())
	f.sync(t, eventName(t, "2027-01-04 10:30"))
	f.store.latest["litter"] = done(t, "litter", "2027-01-02 09:00")
	f.sync(t, eventName(t, "2027-01-05 09:00"))
	if title := f.shared.titles[eventName(t, "2027-01-05 09:00")]; title != "Clean the litter box" {
		t.Errorf("title = %q", title)
	}
}

// A phone can announce every change of a shared calendar, so nothing is written
// again without a reason.
func TestSyncWritesNothingWhenNothingChanged(t *testing.T) {
	f := newFixture(t, newShared())
	f.sync(t, eventName(t, "2027-01-04 10:30"))
	f.sync(t, eventName(t, "2027-01-04 10:30"))
	f.restart(t)
	f.sync(t, eventName(t, "2027-01-04 10:30"))
	if f.shared.writes != 1 || f.shared.reads != 2 {
		t.Errorf("writes = %d, reads = %d, want 1 and one for each start", f.shared.writes, f.shared.reads)
	}
}

func TestSyncDeletesOutdatedEventsAfterARestart(t *testing.T) {
	newFixture(t, newShared("kronos-removed-task-1-0000abcd")).sync(t, eventName(t, "2027-01-04 10:30"))
}

func TestARenamedTaskGetsANewEvent(t *testing.T) {
	f := newFixture(t, newShared())
	f.sync(t, eventName(t, "2027-01-04 10:30"))
	f.store.tasks[0].Name = "Litter"
	f.sync(t, Event{TaskID: "litter", Title: "Litter", Start: at(t, "2027-01-04 10:30")}.Name())
}

// Without the facts, no event may disappear.
func TestSyncChangesNothingWhenTheStoreFails(t *testing.T) {
	f := newFixture(t, newShared())
	f.sync(t, eventName(t, "2027-01-04 10:30"))
	f.store.fail = errors.New("no database")
	if err := f.syncer.Sync(context.Background()); err == nil || len(f.shared.names) != 2 {
		t.Errorf("err = %v, events = %q", err, f.shared.names)
	}
}

// After a failure it is unknown what was written, so the names are read again.
func TestSyncReadsTheCalendarAgainAfterAFailure(t *testing.T) {
	f := newFixture(t, newShared())
	f.sync(t, eventName(t, "2027-01-04 10:30"))
	f.store.latest["litter"] = done(t, "litter", "2027-01-02 09:00")
	f.shared.fail = errors.New("unreachable")
	if err := f.syncer.Sync(context.Background()); err == nil {
		t.Error("Sync succeeded, want an error")
	}
	f.shared.fail = nil
	f.sync(t, eventName(t, "2027-01-05 09:00"))
	if f.shared.reads != 2 {
		t.Errorf("reads = %d, want 2", f.shared.reads)
	}
}

// Only names exactly as Kronos writes them are its own.
func TestSyncLeavesSimilarNamesAlone(t *testing.T) {
	names := []string{"kronos-100%", "kronos-party", "kronos-litter-1-0000abcd2", "my-kronos-litter-1-0000abcd", "kronos-../casa-1-0000abcd"}
	f := newFixture(t, newShared(names...))
	if err := f.syncer.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if !slices.Contains(f.shared.names, name) {
			t.Errorf("%q was deleted", name)
		}
	}
}

// At midnight the event of an overdue task would move and a past collection
// would go, and a phone can announce that.
func TestSyncMovesNothingByItselfAtNight(t *testing.T) {
	f := newFixture(t, newShared())
	task, calendar := glass(t)
	f.store.tasks = append(f.store.tasks, task)
	f.syncer.calendar = calendar
	f.now = at(t, "2027-01-05 21:59") // glass passes today, and litter is overdue
	if err := f.syncer.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	evening := f.shared.writes
	for _, when := range []string{"2027-01-05 22:00", "2027-01-06 00:00", "2027-01-06 07:59"} {
		f.now = at(t, when)
		if err := f.syncer.Sync(context.Background()); err != nil || f.shared.writes != evening {
			t.Errorf("at %s: %d writes, %v", when, f.shared.writes-evening, err)
		}
	}
	// A completion counts at once, also at night.
	f.store.latest["litter"] = done(t, "litter", "2027-01-06 07:50")
	if err := f.syncer.Sync(context.Background()); err != nil || f.shared.writes != evening+2 {
		t.Errorf("after a completion: %d writes, %v, want 2", f.shared.writes-evening, err)
	}
	f.now = at(t, "2027-01-06 08:00")
	if err := f.syncer.Sync(context.Background()); err != nil || f.shared.writes == evening+2 {
		t.Errorf("in the morning: no write, %v", err)
	}
}

func TestSyncBringsAnEventBackAfterAnUndo(t *testing.T) {
	f := newFixture(t, newShared())
	f.sync(t, eventName(t, "2027-01-04 10:30"))
	previous := f.store.latest["litter"]
	f.store.latest["litter"] = done(t, "litter", "2027-01-02 09:00")
	f.sync(t, eventName(t, "2027-01-05 09:00"))
	f.store.latest["litter"] = previous
	f.sync(t, eventName(t, "2027-01-04 10:30"))
}

// One event that the service never accepts must not keep outdated ones alive.
func TestSyncGoesOnAfterARefusedEvent(t *testing.T) {
	f := newFixture(t, newShared("kronos-removed-task-1-0000abcd"))
	f.shared.refusePut = true
	if err := f.syncer.Sync(context.Background()); !errors.Is(err, ErrRefused) {
		t.Errorf("err = %v, want ErrRefused", err)
	}
	if !slices.Equal(f.shared.names, []string{"dentist"}) {
		t.Errorf("events = %q, want the outdated one deleted", f.shared.names)
	}
}

func TestTheWaitDoublesUpToAnHourAndThenStartsAgain(t *testing.T) {
	wait := time.Minute
	for _, want := range []time.Duration{2, 4, 8, 16, 32, 60, 60} {
		if wait = nextWait(wait, time.Minute, errors.New("unreachable")); wait != want*time.Minute {
			t.Errorf("wait = %s, want %d min", wait, want)
		}
	}
	if wait = nextWait(wait, time.Minute, nil); wait != time.Minute {
		t.Errorf("wait after a success = %s, want 1 min", wait)
	}
}

func (f *fixture) run(t *testing.T, limit time.Duration) (stoppedAlone bool) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	f.syncer.Run(ctx, 5*time.Millisecond)
	return ctx.Err() == nil
}

// Repeated logins with a wrong password can lock the account.
func TestRunStopsWhenTheLoginIsRefused(t *testing.T) {
	f := newFixture(t, newShared())
	f.shared.fail = ErrLogin
	if !f.run(t, 5*time.Second) || f.shared.reads != 1 || !strings.Contains(f.logs.String(), `"msg":"shared_calendar_stopped"`) {
		t.Errorf("reads = %d, logs = %s, want one attempt and a stop", f.shared.reads, f.logs.String())
	}
}

// The waits are 10, 20, 40 and 80 ms after the first failure, so 100 ms hold
// at most 4 attempts, against 20 without them.
func TestRunWaitsLongerAfterEachFailure(t *testing.T) {
	f := newFixture(t, newShared())
	f.shared.fail = errors.New("unreachable")
	if f.run(t, 100*time.Millisecond) || f.shared.reads < 2 || f.shared.reads > 4 || !strings.Contains(f.logs.String(), `"msg":"shared_calendar_failed"`) {
		t.Errorf("reads = %d, logs = %s", f.shared.reads, f.logs.String())
	}
}
