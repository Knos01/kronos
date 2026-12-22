package state

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

var created = time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)

// The fakes below stand in for the store and the broker client, which have
// their own tests against real PostgreSQL and Mosquitto.

type fakeStore struct {
	mu        sync.Mutex
	tasks     []domain.Task
	latest    map[string]*domain.Completion
	failTasks error
	hang      string // "tasks", or the task whose completions hang until ctx ends
}

func (f *fakeStore) Tasks(ctx context.Context) ([]domain.Task, error) {
	if f.hang == "tasks" {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.tasks, f.failTasks
}

func (f *fakeStore) LatestCompletion(ctx context.Context, taskID string) (*domain.Completion, error) {
	if f.hang == taskID {
		<-ctx.Done()
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.latest[taskID], nil
}

func (f *fakeStore) complete(taskID string, at time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.latest[taskID] = &domain.Completion{TaskID: taskID, CompletedAt: at, Source: domain.SourcePanel}
}

type fakePublisher struct {
	mu        sync.Mutex
	published []string    // "task=state"
	cleared   []string    // task IDs
	clears    chan string // if set, gets each cleared task ID
	fail      error
	delay     time.Duration // how long each publish takes
	notify    chan struct{}
}

func (f *fakePublisher) PublishState(taskID string, state domain.TaskState) error {
	time.Sleep(f.delay)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return f.fail
	}
	f.published = append(f.published, taskID+"="+string(state))
	if f.notify != nil {
		f.notify <- struct{}{}
	}
	return nil
}

func (f *fakePublisher) ClearState(taskID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return f.fail
	}
	f.cleared = append(f.cleared, taskID)
	if f.clears != nil {
		f.clears <- taskID
	}
	return nil
}

func (f *fakePublisher) take() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	got := f.published
	f.published = nil
	return got
}

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) set(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
}

type refresherUnderTest struct {
	refresher *Refresher
	store     *fakeStore
	publisher *fakePublisher
	clock     *fakeClock
	logs      *bytes.Buffer
}

// newRefresherUnderTest has an interval task (72 h, yellow 12 h before) and
// a calendar task, both created on 1 December at 08:00 UTC.
func newRefresherUnderTest(t *testing.T) refresherUnderTest {
	t.Helper()
	store := &fakeStore{
		tasks: []domain.Task{
			{ID: "fountain", Schedule: domain.ScheduleInterval, Interval: 72 * time.Hour, YellowThreshold: 12 * time.Hour, CreatedAt: created},
			{ID: "collect-paper", Schedule: domain.ScheduleCalendar, YellowThreshold: 7 * time.Hour, CreatedAt: created},
		},
		latest: map[string]*domain.Completion{},
	}
	clock := &fakeClock{now: created.Add(time.Hour)}
	logs := &bytes.Buffer{}
	refresher := NewRefresher(store, store, nil, clock.Now, slog.New(slog.NewJSONHandler(logs, nil)))
	return refresherUnderTest{refresher: refresher, store: store, publisher: &fakePublisher{}, clock: clock, logs: logs}
}

func assertPublished(t *testing.T, got []string, want ...string) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("published %v, want %v", got, want)
	}
}

func TestRefreshAllPublishesEveryIntervalTaskOnce(t *testing.T) {
	r := newRefresherUnderTest(t)

	r.refresher.RefreshAll(context.Background(), r.publisher)
	assertPublished(t, r.publisher.take(), "fountain=up_to_date")

	r.refresher.RefreshAll(context.Background(), r.publisher)
	assertPublished(t, r.publisher.take()) // unchanged: nothing
}

func TestRefreshAllPublishesOnlyChangedStates(t *testing.T) {
	r := newRefresherUnderTest(t)
	r.refresher.RefreshAll(context.Background(), r.publisher)
	r.publisher.take()

	r.clock.set(created.Add(60 * time.Hour)) // yellow threshold reached
	r.refresher.RefreshAll(context.Background(), r.publisher)
	assertPublished(t, r.publisher.take(), "fountain=due_soon")

	r.clock.set(created.Add(72 * time.Hour)) // due time reached
	r.refresher.RefreshAll(context.Background(), r.publisher)
	assertPublished(t, r.publisher.take(), "fountain=overdue")

	r.store.complete("fountain", r.clock.Now())
	r.refresher.RefreshAll(context.Background(), r.publisher)
	assertPublished(t, r.publisher.take(), "fountain=up_to_date")
}

// TestRefreshAllPublishesACalendarTask: with its collection schedule, a
// calendar task gets a state like an interval task.
func TestRefreshAllPublishesACalendarTask(t *testing.T) {
	r := newRefresherUnderTest(t)
	calendar := domain.Calendar{"collect-paper": {
		Days:     []domain.Date{{Year: 2026, Month: time.December, Day: 3}},
		DueAt:    domain.ClockTime{Hour: 19},
		Location: time.UTC,
	}}
	refresher := NewRefresher(r.store, r.store, calendar, r.clock.Now, slog.New(slog.NewJSONHandler(r.logs, nil)))

	refresher.RefreshAll(context.Background(), r.publisher)
	assertPublished(t, r.publisher.take(), "fountain=up_to_date", "collect-paper=up_to_date")

	r.clock.set(time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)) // 7 h before 19:00 the day before
	refresher.RefreshAll(context.Background(), r.publisher)
	assertPublished(t, r.publisher.take(), "collect-paper=due_soon")
}

// TestRefreshAllLogsAnExpiredCalendarOnce: after the calendar's last valid
// day a calendar task has no state; the household needs a new calendar, so
// the refresher says so once.
func TestRefreshAllLogsAnExpiredCalendarOnce(t *testing.T) {
	r := newRefresherUnderTest(t)
	calendar := domain.Calendar{"collect-paper": {
		Days:       []domain.Date{{Year: 2026, Month: time.November, Day: 3}},
		DueAt:      domain.ClockTime{Hour: 19},
		Location:   time.UTC,
		ValidUntil: domain.Date{Year: 2026, Month: time.November, Day: 30},
	}}
	refresher := NewRefresher(r.store, r.store, calendar, r.clock.Now, slog.New(slog.NewJSONHandler(r.logs, nil)))

	refresher.RefreshAll(context.Background(), r.publisher)
	refresher.RefreshAll(context.Background(), r.publisher)

	if got := strings.Count(r.logs.String(), `"msg":"calendar_expired"`); got != 1 {
		t.Errorf("calendar_expired logged %d times, want once; logs = %s", got, r.logs)
	}
}

// TestRefreshAllClearsTheStateWhenTheCalendarEnds (OD-033): the last colour
// must not stay on the panel once the calendar has ended.
func TestRefreshAllClearsTheStateWhenTheCalendarEnds(t *testing.T) {
	r := newRefresherUnderTest(t)
	r.store.tasks = r.store.tasks[1:] // the calendar task only
	calendar := domain.Calendar{"collect-paper": {
		Days:       []domain.Date{{Year: 2026, Month: time.December, Day: 3}},
		DueAt:      domain.ClockTime{Hour: 19},
		Location:   time.UTC,
		ValidUntil: domain.Date{Year: 2026, Month: time.December, Day: 3},
	}}
	refresher := NewRefresher(r.store, r.store, calendar, r.clock.Now, slog.New(slog.NewJSONHandler(r.logs, nil)))

	r.clock.set(time.Date(2026, 12, 3, 23, 59, 0, 0, time.UTC))
	refresher.RefreshAll(context.Background(), r.publisher)
	assertPublished(t, r.publisher.take(), "collect-paper=overdue")
	assertPublished(t, r.publisher.cleared)

	r.clock.set(time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))
	r.publisher.fail = errors.New("not connected")
	refresher.RefreshAll(context.Background(), r.publisher)
	r.publisher.fail = nil
	refresher.RefreshAll(context.Background(), r.publisher) // tried again
	refresher.RefreshAll(context.Background(), r.publisher) // once is enough
	assertPublished(t, r.publisher.take())
	assertPublished(t, r.publisher.cleared, "collect-paper")
}

// TestTheStateIsClearedAgainAfterARestartAndAReconnect: the broker may hold a
// colour from before, so a refresher that starts after the calendar's end
// clears it, and a reconnect clears it once more. Then a new calendar, loaded
// by a restart, publishes a colour again.
func TestTheStateIsClearedAgainAfterARestartAndAReconnect(t *testing.T) {
	r := newRefresherUnderTest(t)
	r.store.tasks = r.store.tasks[1:] // the calendar task only
	schedule := func(day domain.Date) domain.Calendar {
		return domain.Calendar{"collect-paper": {Days: []domain.Date{day}, DueAt: domain.ClockTime{Hour: 19}, Location: time.UTC, ValidUntil: day}}
	}
	logger := slog.New(slog.NewJSONHandler(r.logs, nil))
	refresher := NewRefresher(r.store, r.store, schedule(domain.Date{Year: 2026, Month: time.November, Day: 3}), r.clock.Now, logger)
	r.publisher.clears = make(chan string, 10)
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		refresher.Run(ctx, r.publisher, time.Hour) // the tick never fires here
		close(stopped)
	}()
	waitForClear := func(when string) {
		t.Helper()
		select {
		case <-r.publisher.clears:
		case <-time.After(5 * time.Second):
			t.Errorf("no clear within 5 s of %s", when)
		}
	}
	waitForClear("the start")
	refresher.Reconnected()
	waitForClear("the reconnect")
	cancel()
	<-stopped

	refresher = NewRefresher(r.store, r.store, schedule(domain.Date{Year: 2026, Month: time.December, Day: 10}), r.clock.Now, logger)
	refresher.RefreshAll(context.Background(), r.publisher)
	assertPublished(t, r.publisher.take(), "collect-paper=up_to_date")
}

// TestRefreshAllRetriesAFailedPublish: a state the broker did not take is
// not remembered as published, so the next refresh sends it again.
func TestRefreshAllRetriesAFailedPublish(t *testing.T) {
	r := newRefresherUnderTest(t)
	r.publisher.fail = errors.New("not connected")

	r.refresher.RefreshAll(context.Background(), r.publisher)
	if !strings.Contains(r.logs.String(), `"msg":"state_publish_failed"`) {
		t.Errorf("logs = %s, want state_publish_failed", r.logs)
	}

	r.publisher.fail = nil
	r.refresher.RefreshAll(context.Background(), r.publisher)
	assertPublished(t, r.publisher.take(), "fountain=up_to_date")
}

func TestRefreshAllLogsAStoreFailure(t *testing.T) {
	r := newRefresherUnderTest(t)
	r.store.failTasks = errors.New("connection refused")

	r.refresher.RefreshAll(context.Background(), r.publisher)

	assertPublished(t, r.publisher.take())
	if !strings.Contains(r.logs.String(), `"msg":"state_refresh_failed"`) {
		t.Errorf("logs = %s, want state_refresh_failed", r.logs)
	}
}

func waitForPublish(t *testing.T, publisher *fakePublisher) {
	t.Helper()
	select {
	case <-publisher.notify:
	case <-time.After(5 * time.Second):
		t.Fatal("no publish within 5 s")
	}
}

// TestRunPublishesAtStartAndAfterACompletion drives the loop the backend
// runs: a refresh at start, then one for each stored completion, without
// waiting for the periodic tick.
func TestRunPublishesAtStartAndAfterACompletion(t *testing.T) {
	r := newRefresherUnderTest(t)
	r.clock.set(created.Add(80 * time.Hour)) // overdue
	r.publisher.notify = make(chan struct{}, 10)
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		r.refresher.Run(ctx, r.publisher, time.Hour) // the tick never fires here
		close(stopped)
	}()

	waitForPublish(t, r.publisher)
	assertPublished(t, r.publisher.take(), "fountain=overdue")

	r.store.complete("fountain", r.clock.Now())
	r.refresher.TaskChanged("fountain")
	waitForPublish(t, r.publisher)
	assertPublished(t, r.publisher.take(), "fountain=up_to_date")

	cancel()
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop within 5 s of cancel")
	}
}

// TestRunRepublishesEveryStateAfterAReconnect: the broker may have lost its
// retained states while the backend was away, so after a reconnect every
// state is sent again, changed or not.
func TestRunRepublishesEveryStateAfterAReconnect(t *testing.T) {
	r := newRefresherUnderTest(t)
	r.publisher.notify = make(chan struct{}, 10)
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		r.refresher.Run(ctx, r.publisher, time.Hour) // the tick never fires here
		close(stopped)
	}()
	defer func() { cancel(); <-stopped }()

	waitForPublish(t, r.publisher)
	assertPublished(t, r.publisher.take(), "fountain=up_to_date")

	r.refresher.Reconnected()
	waitForPublish(t, r.publisher)
	assertPublished(t, r.publisher.take(), "fountain=up_to_date")
}

func TestRunRefreshesOnEveryTick(t *testing.T) {
	r := newRefresherUnderTest(t)
	r.publisher.notify = make(chan struct{}, 10)
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		r.refresher.Run(ctx, r.publisher, 20*time.Millisecond)
		close(stopped)
	}()
	defer func() { cancel(); <-stopped }()

	waitForPublish(t, r.publisher)
	r.publisher.take()
	r.clock.set(created.Add(60 * time.Hour)) // only the clock moves
	waitForPublish(t, r.publisher)
	assertPublished(t, r.publisher.take(), "fountain=due_soon")
}

// TestTaskChangedNeverBlocks: the MQTT handler calls it, and a blocked
// handler would stop all MQTT traffic.
func TestTaskChangedNeverBlocks(t *testing.T) {
	r := newRefresherUnderTest(t)
	done := make(chan struct{})
	go func() {
		for i := 0; i < 1000; i++ { // far more than the buffer, with no Run
			r.refresher.TaskChanged("fountain")
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("TaskChanged blocked")
	}
}

// A database that hangs must not stop the loop without a trace: the read
// ends, the failure is logged, and the next refresh works again.
func TestRefreshAllGivesUpOnAReadThatHangs(t *testing.T) {
	for _, tt := range []struct {
		hang string
		want []string // published although the read hangs
	}{
		{hang: "tasks"},
		{hang: "fountain", want: []string{"litter=up_to_date"}},
	} {
		t.Run(tt.hang, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) { // the limit passes at once
				r := newRefresherUnderTest(t)
				r.store.tasks[1] = domain.Task{ID: "litter", Schedule: domain.ScheduleInterval, Interval: 72 * time.Hour, CreatedAt: created}
				r.store.hang = tt.hang
				// Without a limit the read would end here, and only the
				// elapsed time would tell.
				ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
				defer cancel()
				start := time.Now()
				r.refresher.RefreshAll(ctx, r.publisher)
				if elapsed := time.Since(start); elapsed > time.Minute {
					t.Errorf("RefreshAll took %v, want about readTimeout for one hung read", elapsed)
				}
				assertPublished(t, r.publisher.take(), tt.want...)
				if !strings.Contains(r.logs.String(), `"msg":"state_refresh_failed"`) {
					t.Errorf("logs = %q, want state_refresh_failed", r.logs)
				}

				r.store.hang = ""
				r.refresher.RefreshAll(ctx, r.publisher)
				if got := r.publisher.take(); len(got) != 2-len(tt.want) {
					t.Errorf("published %v once the database answers, want the missing states", got)
				}
			})
		})
	}
}

// The limit is for each read: a slow broker does not use up the time of the
// tasks that come after.
func TestSlowPublishesDoNotShortenTheReads(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRefresherUnderTest(t)
		r.store.tasks[1] = domain.Task{ID: "litter", Schedule: domain.ScheduleInterval, Interval: 72 * time.Hour, CreatedAt: created}
		r.publisher.delay = 2 * readTimeout
		r.refresher.RefreshAll(context.Background(), r.publisher)
		assertPublished(t, r.publisher.take(), "fountain=up_to_date", "litter=up_to_date")
	})
}

// A shutdown during a read that hangs returns at once, not after the limit,
// and is no failure to report.
func TestAShutdownEndsAReadThatHangs(t *testing.T) {
	for _, hang := range []string{"tasks", "fountain"} {
		t.Run(hang, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				r := newRefresherUnderTest(t)
				r.store.tasks = r.store.tasks[:1]
				r.store.hang = hang
				ctx, cancel := context.WithCancel(context.Background())
				time.AfterFunc(time.Second, cancel)
				start := time.Now()
				r.refresher.RefreshAll(ctx, r.publisher)
				if elapsed := time.Since(start); elapsed != time.Second {
					t.Errorf("RefreshAll returned after %v, want at the shutdown, after 1s", elapsed)
				}
				assertPublished(t, r.publisher.take())
				if r.logs.Len() != 0 {
					t.Errorf("logs = %s, want none", r.logs)
				}
			})
		})
	}
}
