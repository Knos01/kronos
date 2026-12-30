package store

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
)

func instant(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("bad test time %q: %v", value, err)
	}
	return parsed
}

func notification(t *testing.T, due time.Time, kind domain.NotificationKind, day string) domain.Notification {
	t.Helper()
	parsed, err := domain.ParseDate(day)
	if err != nil {
		t.Fatal(err)
	}
	return domain.Notification{TaskID: "fountain", Due: due, Kind: kind, Day: parsed}
}

func sameNotifications(got, want []domain.Notification) bool {
	return slices.EqualFunc(got, want, domain.Notification.Same)
}

// The log is written before a message is sent: a second record of the same
// message is refused, so it is sent at most once more after a crash.
func TestRecordNotificationOnlyOnce(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	due := instant(t, "2027-01-10T14:00:00Z")
	first := notification(t, due, domain.FirstOverdue, "2027-01-10")

	recorded, err := store.RecordNotification(ctx, first, instant(t, "2027-01-10T14:00:05Z"))
	if err != nil || !recorded {
		t.Fatalf("first RecordNotification = %v, %v; want true", recorded, err)
	}
	recorded, err = store.RecordNotification(ctx, first, instant(t, "2027-01-10T14:01:00Z"))
	if err != nil || recorded {
		t.Errorf("second RecordNotification = %v, %v; want false", recorded, err)
	}
}

func TestNotificationsAreKeptPerRedPeriod(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	due := instant(t, "2027-01-10T14:00:00Z")
	later := instant(t, "2027-01-20T14:00:00Z") // after a completion, a new red period
	for _, record := range []struct {
		n  domain.Notification
		at string
	}{
		{notification(t, due, domain.FirstOverdue, "2027-01-10"), "2027-01-10T14:00:05Z"},
		{notification(t, due, domain.DailyReminder, "2027-01-11"), "2027-01-11T18:00:05Z"},
		{notification(t, later, domain.FirstOverdue, "2027-01-20"), "2027-01-20T14:00:05Z"},
	} {
		if _, err := store.RecordNotification(ctx, record.n, instant(t, record.at)); err != nil {
			t.Fatalf("RecordNotification: %v", err)
		}
	}

	got, err := store.Notifications(ctx, "fountain", due)
	if err != nil {
		t.Fatalf("Notifications: %v", err)
	}
	want := []domain.Notification{notification(t, due, domain.FirstOverdue, "2027-01-10"), notification(t, due, domain.DailyReminder, "2027-01-11")}
	if !sameNotifications(got, want) {
		t.Errorf("Notifications = %v, want %v", got, want)
	}
}

// After a crash between the record and the send, the undelivered messages
// are found again at start-up (at-least-once, arc42 runtime view).
func TestUndeliveredUntilMarkedDelivered(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	due := instant(t, "2027-01-10T14:00:00Z")
	first := notification(t, due, domain.FirstOverdue, "2027-01-10")
	if _, err := store.RecordNotification(ctx, first, instant(t, "2027-01-10T14:00:05Z")); err != nil {
		t.Fatalf("RecordNotification: %v", err)
	}

	pending, err := store.Undelivered(ctx)
	if err != nil || !sameNotifications(pending, []domain.Notification{first}) || !pending[0].DeliveredAt.IsZero() {
		t.Fatalf("Undelivered = %+v, %v; want the first message", pending, err)
	}

	if err := store.MarkDelivered(ctx, first, instant(t, "2027-01-10T14:00:06Z")); err != nil {
		t.Fatalf("MarkDelivered: %v", err)
	}
	if pending, err := store.Undelivered(ctx); err != nil || len(pending) != 0 {
		t.Errorf("Undelivered after delivery = %+v, %v; want none", pending, err)
	}
}

func TestRecordNotificationRejectsAnUnknownTask(t *testing.T) {
	store := openStore(t)
	n := notification(t, instant(t, "2027-01-10T14:00:00Z"), domain.FirstOverdue, "2027-01-10")
	n.TaskID = "nope"
	_, err := store.RecordNotification(context.Background(), n, instant(t, "2027-01-10T14:00:05Z"))
	if !errors.Is(err, domain.ErrUnknownTask) {
		t.Errorf("RecordNotification of an unknown task = %v, want ErrUnknownTask", err)
	}
}

// The rows read back are what the policy counts as sent: a due time finer
// than PostgreSQL's microseconds must still match the red period asked for.
func TestNotificationsFeedThePolicy(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	rome, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatal(err)
	}
	policy := domain.NotificationPolicy{Location: rome, ReminderAt: domain.ClockTime{Hour: 19}, QuietFrom: domain.ClockTime{Hour: 22}, QuietUntil: domain.ClockTime{Hour: 8}}
	due := instant(t, "2027-01-10T14:00:00Z").Add(1500 * time.Nanosecond)
	first := notification(t, due, domain.FirstOverdue, "2027-01-10")
	if _, err := store.RecordNotification(ctx, first, due); err != nil {
		t.Fatalf("RecordNotification: %v", err)
	}
	delivered := due.Add(5 * time.Second)
	if err := store.MarkDelivered(ctx, first, delivered); err != nil {
		t.Fatalf("MarkDelivered: %v", err)
	}

	sent, err := store.Notifications(ctx, "fountain", due)
	if err != nil {
		t.Fatalf("Notifications: %v", err)
	}
	if len(sent) != 1 || !sent[0].DeliveredAt.Equal(delivered.Truncate(time.Microsecond)) {
		t.Errorf("Notifications = %+v, want one delivered at %s", sent, delivered)
	}
	got := policy.Owed(domain.Task{ID: "fountain", Schedule: domain.ScheduleInterval}, due, instant(t, "2027-01-11T18:30:00Z"), sent) // 19:30 in Rome
	want := []domain.Notification{notification(t, due, domain.DailyReminder, "2027-01-11")}
	if !sameNotifications(got, want) {
		t.Errorf("Owed after reading the log = %v, want %v", got, want)
	}
}

// The key itself: a reminder each day, the same message for two tasks, and
// the same instant written in another time zone.
func TestNotificationKeyIsTaskPeriodKindAndDay(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	due := instant(t, "2027-01-10T14:00:00Z")
	now := instant(t, "2027-01-11T18:00:05Z")
	trash := notification(t, due, domain.DailyReminder, "2027-01-11")
	trash.TaskID = "trash"
	earlyNotice := notification(t, instant(t, "2027-01-12T18:00:00Z"), domain.EarlyNotice, "2027-01-12")
	sameInstantInRome := notification(t, due.In(time.FixedZone("CET", 3600)), domain.DailyReminder, "2027-01-11")

	for _, c := range []struct {
		name string
		n    domain.Notification
		want bool
	}{
		{"a reminder", notification(t, due, domain.DailyReminder, "2027-01-11"), true},
		{"the next day's reminder", notification(t, due, domain.DailyReminder, "2027-01-12"), true},
		{"the same reminder for another task", trash, true},
		{"an early notice", earlyNotice, true},
		{"the same early notice", earlyNotice, false},
		{"the same instant in another zone", sameInstantInRome, false},
	} {
		recorded, err := store.RecordNotification(ctx, c.n, now)
		if err != nil || recorded != c.want {
			t.Errorf("%s: RecordNotification = %v, %v; want %v", c.name, recorded, err, c.want)
		}
	}
	got, err := store.Notifications(ctx, "fountain", due)
	if err != nil || len(got) != 2 {
		t.Errorf("Notifications of fountain = %v, %v; want its two reminders only", got, err)
	}
}

// The database also refuses a second first message for one red period, on
// another day, so the policy's rule holds even if a caller gets it wrong.
func TestRecordNotificationRefusesASecondFirstMessage(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	due := instant(t, "2027-01-10T14:00:00Z")
	if _, err := store.RecordNotification(ctx, notification(t, due, domain.FirstOverdue, "2027-01-10"), due); err != nil {
		t.Fatalf("RecordNotification: %v", err)
	}
	recorded, err := store.RecordNotification(ctx, notification(t, due, domain.FirstOverdue, "2027-01-11"), due.Add(24*time.Hour))
	if err != nil || recorded {
		t.Errorf("second first message = %v, %v; want false", recorded, err)
	}
}

// Marking a message that is not in the log is a caller bug: the real row
// would stay undelivered and be found again at every start.
func TestMarkDeliveredOfAMessageNotInTheLogFails(t *testing.T) {
	store := openStore(t)
	n := notification(t, instant(t, "2027-01-10T14:00:00Z"), domain.FirstOverdue, "2027-01-10")
	err := store.MarkDelivered(context.Background(), n, instant(t, "2027-01-10T14:00:06Z"))
	if !errors.Is(err, ErrNotInLog) {
		t.Errorf("MarkDelivered of a message not in the log = %v, want ErrNotInLog", err)
	}
}

func TestUndeliveredListsEveryTaskOldestFirst(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	due := instant(t, "2027-01-10T14:00:00Z")
	fountain := notification(t, due, domain.FirstOverdue, "2027-01-10")
	trash := notification(t, due, domain.FirstOverdue, "2027-01-10")
	trash.TaskID = "trash"
	for _, record := range []struct {
		n  domain.Notification
		at string
	}{{trash, "2027-01-10T14:00:05Z"}, {fountain, "2027-01-10T14:00:07Z"}} {
		if _, err := store.RecordNotification(ctx, record.n, instant(t, record.at)); err != nil {
			t.Fatalf("RecordNotification: %v", err)
		}
	}
	got, err := store.Undelivered(ctx)
	if err != nil || !sameNotifications(got, []domain.Notification{trash, fountain}) {
		t.Errorf("Undelivered = %v, %v; want trash, then fountain", got, err)
	}
}
