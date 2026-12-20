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
	if err != nil || !sameNotifications(pending, []domain.Notification{first}) {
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
