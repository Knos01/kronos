package notify

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// The fakes below stand in for the store, which has its own tests against
// real PostgreSQL, and for Telegram.

type fakeStore struct {
	tasks       []domain.Task
	latest      map[string]*domain.Completion
	rows        []domain.Notification
	failReadsOf string // task whose completions cannot be read
	failMarks   bool
	failTasks   bool // the tasks cannot be read
	hang        bool // reads of completions wait until ctx ends

	renewals     map[domain.RenewalNotice]time.Time
	failRenewals bool // sent renewal warnings cannot be read
	hangRenewals bool // reads of sent renewal warnings wait until ctx ends
	// readsBounded is whether the last read of the tasks had a deadline.
	readsBounded bool
}

func (f *fakeStore) Tasks(ctx context.Context) ([]domain.Task, error) {
	_, f.readsBounded = ctx.Deadline()
	if f.failTasks {
		return nil, errors.New("database unavailable")
	}
	return f.tasks, nil
}

func (f *fakeStore) LatestCompletion(ctx context.Context, taskID string) (*domain.Completion, error) {
	if f.hang {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if taskID == f.failReadsOf {
		return nil, errors.New("database unavailable")
	}
	return f.latest[taskID], nil
}

func (f *fakeStore) RecordNotification(_ context.Context, n domain.Notification, _ time.Time) (bool, error) {
	// The table's two unique keys: the message, and one first message for
	// each red period.
	refused := func(r domain.Notification) bool {
		return r.Same(n) || n.Kind == domain.FirstOverdue && r.Kind == n.Kind && r.TaskID == n.TaskID && r.Due.Equal(n.Due)
	}
	if slices.ContainsFunc(f.rows, refused) {
		return false, nil
	}
	f.rows = append(f.rows, n)
	return true, nil
}

func (f *fakeStore) Notifications(_ context.Context, taskID string, due time.Time) ([]domain.Notification, error) {
	var found []domain.Notification
	for _, r := range f.rows {
		if r.TaskID == taskID && r.Due.Equal(due) {
			found = append(found, r)
		}
	}
	return found, nil
}

func (f *fakeStore) MarkDelivered(ctx context.Context, n domain.Notification, at time.Time) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if f.failMarks {
		return errors.New("database unavailable")
	}
	for i := range f.rows {
		if f.rows[i].Same(n) {
			f.rows[i].DeliveredAt = at
			return nil
		}
	}
	return errors.New("not in the log")
}

func (f *fakeStore) Undelivered(context.Context) ([]domain.Notification, error) {
	var found []domain.Notification
	for _, r := range f.rows {
		if r.DeliveredAt.IsZero() {
			found = append(found, r)
		}
	}
	return found, nil
}

func (f *fakeStore) RecordRenewal(ctx context.Context, notice domain.RenewalNotice, sentAt time.Time) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if f.failMarks {
		return errors.New("database unavailable")
	}
	f.renewals[notice] = sentAt
	return nil
}

func (f *fakeStore) SentRenewals(ctx context.Context, validUntil domain.Date) ([]domain.RenewalNotice, error) {
	if f.hangRenewals {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if f.failRenewals {
		return nil, errors.New("database unavailable")
	}
	var sent []domain.RenewalNotice
	for notice := range f.renewals {
		if notice.ValidUntil == validUntil {
			sent = append(sent, notice)
		}
	}
	return sent, nil
}

type fakeSender struct {
	attempts int
	sent     []string
	buttons  []Button // of the latest message
	fail     error
	onSend   func()
	// unrecorded is set when a message is sent with nothing waiting in the log.
	unrecorded bool
}

type senderFunc func(ctx context.Context, message Message) error

func (s senderFunc) Send(ctx context.Context, message Message) error { return s(ctx, message) }

type fixture struct {
	t        *testing.T
	store    *fakeStore
	sender   *fakeSender
	now      time.Time
	notifier *Notifier
	logs     *bytes.Buffer
}

func rome(t *testing.T) *time.Location {
	t.Helper()
	location, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatal(err)
	}
	return location
}

func at(t *testing.T, value string) time.Time {
	t.Helper()
	instant, err := time.ParseInLocation("2006-01-02 15:04", value, rome(t))
	if err != nil {
		t.Fatal(err)
	}
	return instant
}

// newFixture has two interval tasks, due 24 hours after their creation, and
// two collection tasks with one collection, on 7 January.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	day, err := domain.ParseDate("2027-01-07")
	if err != nil {
		t.Fatal(err)
	}
	schedule := domain.CollectionSchedule{Days: []domain.Date{day}, DueAt: domain.ClockTime{Hour: 19}, Location: rome(t), ValidUntil: domain.Date{Year: 2027, Month: time.December, Day: 31}}
	store := &fakeStore{
		tasks: []domain.Task{
			{ID: "collect-paper", Name: "Paper", Schedule: domain.ScheduleCalendar, YellowThreshold: 7 * time.Hour},
			{ID: "collect-plastic", Name: "Plastic", Schedule: domain.ScheduleCalendar, YellowThreshold: 7 * time.Hour},
			{ID: "fountain", Name: "Refill the fountain", Schedule: domain.ScheduleInterval, Interval: 24 * time.Hour, CreatedAt: at(t, "2027-01-04 15:00")},
			{ID: "litter", Name: "Clean the litter box", Schedule: domain.ScheduleInterval, Interval: 24 * time.Hour, CreatedAt: at(t, "2027-01-05 19:00")},
		},
		latest:   map[string]*domain.Completion{},
		renewals: map[domain.RenewalNotice]time.Time{},
	}
	f := &fixture{t: t, store: store, sender: &fakeSender{}, logs: &bytes.Buffer{}}
	f.restart(domain.Calendar{"collect-paper": schedule, "collect-plastic": schedule})
	return f
}

// restart builds a new notifier over the same log, like a backend restart.
func (f *fixture) restart(calendar domain.Calendar) {
	send := senderFunc(func(_ context.Context, message Message) error {
		f.sender.attempts++
		if waiting, _ := f.store.Undelivered(context.Background()); len(waiting) == 0 {
			f.sender.unrecorded = true
		}
		if f.sender.fail != nil {
			return f.sender.fail
		}
		f.sender.sent = append(f.sender.sent, message.Text)
		f.sender.buttons = message.Buttons
		if f.sender.onSend != nil {
			f.sender.onSend()
		}
		return nil
	})
	f.notifier = NewNotifier(f.store, f.store, send, calendar, domain.HouseholdPolicy(rome(f.t)),
		func() time.Time { return f.now }, slog.New(slog.NewJSONHandler(f.logs, nil)))
}

// tick moves the clock and returns the messages sent by one tick.
func (f *fixture) tick(when string) []string {
	f.t.Helper()
	f.now = at(f.t, when)
	f.sender.sent = nil
	f.notifier.Tick(context.Background())
	return f.sender.sent
}

func (f *fixture) complete(taskID, when string) {
	f.store.latest[taskID] = &domain.Completion{TaskID: taskID, CompletedAt: at(f.t, when), Source: domain.SourcePanel}
}

func assertSent(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("sent %q, want %q", got, want)
	}
}

func TestTickSendsOneMessageWhenATaskTurnsRed(t *testing.T) {
	f := newFixture(t)
	assertSent(t, f.tick("2027-01-05 14:59"))
	assertSent(t, f.tick("2027-01-05 15:00"), "Da fare:\n- Refill the fountain")
	assertSent(t, f.tick("2027-01-05 15:01"))
	if f.sender.unrecorded {
		t.Error("a message was sent before it was in the log")
	}
	if waiting, _ := f.store.Undelivered(context.Background()); len(waiting) != 0 {
		t.Errorf("undelivered = %v, want none after the send", waiting)
	}
}

// OD-032: at 19:00 the collections of tomorrow come first, then the task
// that just turned red, then the reminder for one still red.
func TestTickGroupsEverythingDueInOneMessage(t *testing.T) {
	f := newFixture(t)
	f.tick("2027-01-05 15:00")
	assertSent(t, f.tick("2027-01-06 19:00"),
		"Raccolta di domani:\n- Paper\n- Plastic\n\nDa fare:\n- Clean the litter box\n\nAncora da fare:\n- Refill the fountain")
	assertSent(t, f.tick("2027-01-06 19:01"))
}

// A backend that was down in the evening still announces the collection on
// its morning, and must not call it tomorrow.
func TestTickAnnouncesACollectionOnItsOwnDay(t *testing.T) {
	f := newFixture(t)
	f.store.tasks = f.store.tasks[:1]
	assertSent(t, f.tick("2027-01-07 07:59"))
	assertSent(t, f.tick("2027-01-07 08:00"), lateHeading+":\n- Paper")
	// OD-034: no reminder for a collection.
	assertSent(t, f.tick("2027-01-07 19:00"))
}

func TestTickRetriesAFailedMessageWithBackoff(t *testing.T) {
	f := newFixture(t)
	f.sender.fail = errors.New("telegram unreachable")
	for minute := range 60 {
		f.now = at(t, "2027-01-05 15:00").Add(time.Duration(minute) * time.Minute)
		f.notifier.Tick(context.Background())
	}
	// Attempts at minutes 0, 1, 3, 7, 15, 30 and 45: the wait doubles up to
	// 15 minutes.
	if f.sender.attempts != 7 {
		t.Errorf("%d attempts in one hour, want 7", f.sender.attempts)
	}
	f.sender.fail = nil
	assertSent(t, f.tick("2027-01-05 16:00"), "Da fare:\n- Refill the fountain")
	assertSent(t, f.tick("2027-01-05 16:01"))
	if !strings.Contains(f.logs.String(), `"msg":"notification_send_failed"`) {
		t.Errorf("logs = %s, want notification_send_failed", f.logs)
	}

	// After a success the next failure waits one minute again.
	f.store.tasks = f.store.tasks[2:]
	f.sender.fail = errors.New("telegram unreachable")
	f.tick("2027-01-06 19:00")
	f.sender.fail = nil
	assertSent(t, f.tick("2027-01-06 19:01"), "Da fare:\n- Clean the litter box\n\nAncora da fare:\n- Refill the fountain")
}

// J-007: a message recorded but not delivered before a crash is sent once.
func TestTickSendsAfterARestartWhatWasNotDelivered(t *testing.T) {
	f := newFixture(t)
	f.sender.fail = errors.New("telegram unreachable")
	f.tick("2027-01-05 15:00")
	f.sender.fail = nil
	f.restart(nil)
	assertSent(t, f.tick("2027-01-05 15:01"), "Da fare:\n- Refill the fountain")
	assertSent(t, f.tick("2027-01-05 15:02"))
}

func TestTickSendsAnUndeliveredFirstMessageAfterTheQuietHours(t *testing.T) {
	f := newFixture(t)
	f.store.tasks = f.store.tasks[2:3] // the fountain only
	f.sender.fail = errors.New("telegram unreachable")
	f.tick("2027-01-05 21:59")
	f.sender.fail = nil
	assertSent(t, f.tick("2027-01-05 22:15"))
	assertSent(t, f.tick("2027-01-06 08:00"), "Da fare:\n- Refill the fountain")
	// The first message came this morning, so no reminder tonight (OD-034).
	assertSent(t, f.tick("2027-01-06 19:00"))
	assertSent(t, f.tick("2027-01-07 19:00"), "Ancora da fare:\n- Refill the fountain")
}

func TestTickDropsAnUndeliveredMessageThatNoLongerHolds(t *testing.T) {
	t.Run("the task was done", func(t *testing.T) {
		f := newFixture(t)
		f.sender.fail = errors.New("telegram unreachable")
		f.tick("2027-01-05 15:00")
		f.sender.fail = nil
		f.complete("fountain", "2027-01-05 15:30")
		assertSent(t, f.tick("2027-01-05 16:00"))
	})
	t.Run("a reminder of an earlier day", func(t *testing.T) {
		f := newFixture(t)
		f.store.tasks = f.store.tasks[2:3] // the fountain only
		f.tick("2027-01-05 15:00")
		f.sender.fail = errors.New("telegram unreachable")
		f.tick("2027-01-06 19:00")
		f.sender.fail = nil
		assertSent(t, f.tick("2027-01-07 08:00"))
		assertSent(t, f.tick("2027-01-07 19:00"), "Ancora da fare:\n- Refill the fountain")
	})
}

// A first message still undelivered at the reminder time is sent as the
// first message, with no reminder next to it.
func TestTickNamesATaskOnce(t *testing.T) {
	f := newFixture(t)
	f.store.tasks = f.store.tasks[2:3]
	f.sender.fail = errors.New("telegram unreachable")
	f.tick("2027-01-05 15:00")
	f.sender.fail = nil
	assertSent(t, f.tick("2027-01-06 19:00"), "Da fare:\n- Refill the fountain")
	assertSent(t, f.tick("2027-01-06 19:01"))
}

// The message went out but the log could not be updated: it must not be
// sent again every minute, and is marked when the database answers again.
func TestTickDoesNotRepeatAMessageItCouldNotMark(t *testing.T) {
	f := newFixture(t)
	f.store.failMarks = true
	assertSent(t, f.tick("2027-01-05 15:00"), "Da fare:\n- Refill the fountain")
	assertSent(t, f.tick("2027-01-05 15:01"))
	f.store.failMarks = false
	assertSent(t, f.tick("2027-01-05 15:02"))
	if waiting, _ := f.store.Undelivered(context.Background()); len(waiting) != 0 {
		t.Errorf("undelivered = %v, want the message marked", waiting)
	}
}

// A shutdown right after the send must not lose the delivery mark, or the
// message would come again at the next start.
func TestTickMarksAMessageSentDuringShutdown(t *testing.T) {
	f := newFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	f.sender.onSend = cancel
	f.now = at(t, "2027-01-05 15:00")
	f.notifier.Tick(ctx)
	if len(f.store.rows) != 1 || f.store.rows[0].DeliveredAt.IsZero() {
		t.Errorf("log = %+v, want one delivered message", f.store.rows)
	}
}

func TestTickSkipsOnlyTheTaskItCannotRead(t *testing.T) {
	f := newFixture(t)
	f.store.failReadsOf = "collect-paper"
	assertSent(t, f.tick("2027-01-05 15:00"), "Da fare:\n- Refill the fountain")
	if !strings.Contains(f.logs.String(), `"msg":"notification_check_failed"`) {
		t.Errorf("logs = %s, want notification_check_failed", f.logs)
	}
}

// Messages that could not be marked are kept when later ones are sent, and
// each is marked with the time it was really sent.
func TestTickKeepsEarlierUnmarkedMessages(t *testing.T) {
	f := newFixture(t)
	f.store.tasks = f.store.tasks[2:]
	f.store.failMarks = true
	f.tick("2027-01-05 15:00")
	f.tick("2027-01-06 19:00")
	f.store.failMarks = false
	assertSent(t, f.tick("2027-01-06 19:01"))
	for i, want := range []string{"2027-01-05 15:00", "2027-01-06 19:00"} {
		if got := f.store.rows[i].DeliveredAt; !got.Equal(at(t, want)) {
			t.Errorf("row %d delivered at %s, want %s", i, got, want)
		}
	}
}

// Every call out has a time limit, so a hung service cannot stop the loop.
func TestTickBoundsTheSendAndTheReads(t *testing.T) {
	f := newFixture(t)
	f.now = at(t, "2027-01-05 15:00")
	f.notifier.sender = senderFunc(func(ctx context.Context, _ Message) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("Send has no deadline")
		}
		return nil
	})
	f.notifier.Tick(context.Background())
	if !f.store.readsBounded {
		t.Error("the task read has no deadline")
	}
}

func TestRunTicksAtOnceThenAtEveryIntervalUntilCancelled(t *testing.T) {
	f := newFixture(t)
	f.now = at(t, "2027-01-05 15:00")
	f.sender.fail = errors.New("telegram unreachable")
	attempts := make(chan struct{}, 10)
	f.notifier.now = func() time.Time {
		f.now = f.now.Add(time.Hour) // past every retry wait
		return f.now
	}
	f.notifier.sender = senderFunc(func(context.Context, Message) error {
		select {
		case attempts <- struct{}{}:
		default:
		}
		return errors.New("telegram unreachable")
	})
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		f.notifier.Run(ctx, 10*time.Millisecond)
		close(stopped)
	}()
	for _, tick := range []string{"first", "second"} {
		select {
		case <-attempts:
		case <-time.After(5 * time.Second):
			t.Fatalf("no %s tick within 5 s", tick)
		}
	}
	cancel()
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop within 5 s of cancel")
	}
}

// A database that hangs must show in the log at every tick; only a shutdown
// is silent.
func TestTickLogsAReadThatHangsButNotAShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // the 30 s limit passes at once
		f := newFixture(t)
		f.store.hang = true
		f.now = at(t, "2027-01-05 15:00")
		f.notifier.Tick(context.Background())
		if !strings.Contains(f.logs.String(), `"msg":"notification_check_failed"`) {
			t.Errorf("logs = %q, want notification_check_failed", f.logs)
		}

		f.logs.Reset()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		f.notifier.Tick(ctx)
		if f.logs.Len() != 0 {
			t.Errorf("logs during a shutdown = %s, want none", f.logs)
		}
	})
}

// FR-021: an undone completion brings back the same red period, so the first
// message is not repeated, and the reminders go on.
func TestAnUndoneCompletionDoesNotAnnounceTheTaskAgain(t *testing.T) {
	f := newFixture(t)
	f.store.tasks = f.store.tasks[2:3]
	if got := f.tick("2027-01-05 15:00"); len(got) != 1 {
		t.Fatalf("messages when the task turns red = %q, want one", got)
	}
	f.complete("fountain", "2027-01-05 16:00")
	f.tick("2027-01-05 16:01")
	delete(f.store.latest, "fountain") // the undo
	if got := f.tick("2027-01-05 16:05"); len(got) != 0 {
		t.Errorf("messages after the undo = %q, want none", got)
	}
	if got := f.tick("2027-01-06 19:00"); len(got) != 1 {
		t.Errorf("messages the next evening = %q, want the reminder", got)
	}
}

const (
	lateHeading    = "Avviso in ritardo: da portare fuori ieri sera, la raccolta è oggi"
	tonightHeading = "Stasera da portare fuori"
)

// OD-037: a computer switched on in the morning and off before 19:00 still
// tells what to bring out, once, also when it is restarted in between.
func TestTickAnnouncesACollectionEarlyOnce(t *testing.T) {
	f := newFixture(t)
	f.store.tasks = f.store.tasks[:2]
	calendar := f.notifier.calendar
	assertSent(t, f.tick("2027-01-05 21:00"))
	assertSent(t, f.tick("2027-01-06 09:50"), tonightHeading+":\n- Paper\n- Plastic")
	if len(f.sender.buttons) != 2 {
		t.Errorf("buttons = %v, want one for each collection", f.sender.buttons)
	}
	f.restart(calendar)
	assertSent(t, f.tick("2027-01-06 12:00"))
	assertSent(t, f.tick("2027-01-06 19:00"), "Raccolta di domani:\n- Paper\n- Plastic")
}

func TestTheEarlyNoticeComesBeforeTheOtherTasks(t *testing.T) {
	f := newFixture(t)
	assertSent(t, f.tick("2027-01-06 09:50"), tonightHeading+":\n- Paper\n- Plastic\n\nDa fare:\n- Refill the fountain")
}

func TestACollectionBroughtOutAfterItsEarlyNoticeIsNotAnnouncedAgain(t *testing.T) {
	f := newFixture(t)
	f.store.tasks = f.store.tasks[:1]
	assertSent(t, f.tick("2027-01-06 09:50"), tonightHeading+":\n- Paper")
	f.complete("collect-paper", "2027-01-06 17:00")
	assertSent(t, f.tick("2027-01-06 19:00"))
	assertSent(t, f.tick("2027-01-07 08:00"))
}

// An early notice that could not be sent is tried again until the due time;
// from then on the first message takes its place.
func TestTickRetriesAnEarlyNoticeOnlyBeforeTheDueTime(t *testing.T) {
	for _, c := range []struct{ when, want string }{
		{"2027-01-06 18:59", tonightHeading + ":\n- Paper"},
		{"2027-01-06 19:00", "Raccolta di domani:\n- Paper"},
		{"2027-01-07 08:00", lateHeading + ":\n- Paper"},
	} {
		t.Run(c.when, func(t *testing.T) {
			f := newFixture(t)
			f.store.tasks = f.store.tasks[:1]
			f.sender.fail = errors.New("telegram unreachable")
			f.tick("2027-01-06 09:50")
			f.sender.fail = nil
			assertSent(t, f.tick(c.when), c.want)
			early := f.store.rows[0]
			sentEarly := strings.HasPrefix(c.want, tonightHeading)
			if early.Kind != domain.EarlyNotice || early.DeliveredAt.IsZero() == sentEarly {
				t.Errorf("early notice in the log = %+v, want delivered %t", early, sentEarly)
			}
		})
	}
}
