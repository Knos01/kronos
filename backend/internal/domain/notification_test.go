package domain

import (
	"fmt"
	"testing"
	"time"
)

// policy is OD-008: a message when a task turns red, then one reminder a day
// at 19:00 while it stays red, and nothing from 22:00 to 08:00.
func policy(t *testing.T) NotificationPolicy {
	t.Helper()
	rome, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatalf("load Europe/Rome: %v", err)
	}
	return NotificationPolicy{
		Location:   rome,
		ReminderAt: ClockTime{Hour: 19},
		QuietFrom:  ClockTime{Hour: 22},
		QuietUntil: ClockTime{Hour: 8},
	}
}

func overdue(t *testing.T, day string) Notification {
	t.Helper()
	return Notification{TaskID: "fountain", Kind: FirstOverdue, Day: date(t, day)}
}

func reminder(t *testing.T, day string) Notification {
	t.Helper()
	return Notification{TaskID: "fountain", Kind: DailyReminder, Day: date(t, day)}
}

func TestNotificationPolicyOwed(t *testing.T) {
	due := "2027-01-10 15:00" // the fountain turned red at 15:00
	cases := []struct {
		name string
		now  string
		sent []Notification
		want []Notification
	}{
		{"nothing before the due time", "2027-01-10 14:59", nil, nil},
		{"one message when the task turns red", "2027-01-10 15:00", nil, []Notification{overdue(t, "2027-01-10")}},
		{"not twice", "2027-01-10 15:01", []Notification{overdue(t, "2027-01-10")}, nil},
		{"no reminder on the day of the first message", "2027-01-10 19:00", []Notification{overdue(t, "2027-01-10")}, nil},
		{"no reminder the next day before 19:00", "2027-01-11 18:59", []Notification{overdue(t, "2027-01-10")}, nil},
		{"a reminder the next day at 19:00", "2027-01-11 19:00", []Notification{overdue(t, "2027-01-10")}, []Notification{reminder(t, "2027-01-11")}},
		{"one reminder a day", "2027-01-11 21:00", []Notification{overdue(t, "2027-01-10"), reminder(t, "2027-01-11")}, nil},
		{"and again the day after", "2027-01-12 19:00", []Notification{overdue(t, "2027-01-10"), reminder(t, "2027-01-11")}, []Notification{reminder(t, "2027-01-12")}},
		{"a missed reminder is not sent the next morning", "2027-01-12 08:00", []Notification{overdue(t, "2027-01-10")}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := policy(t).Owed("fountain", romeTime(t, due), romeTime(t, c.now), c.sent)
			assertNotifications(t, got, c.want)
		})
	}
}

// A task that turns red during the quiet hours is announced at 08:00.
func TestNotificationPolicyWaitsForTheEndOfTheQuietHours(t *testing.T) {
	due := romeTime(t, "2027-01-10 23:00")
	cases := []struct {
		now  string
		want []Notification
	}{
		{"2027-01-10 23:00", nil},
		{"2027-01-11 07:59", nil},
		{"2027-01-11 08:00", []Notification{overdue(t, "2027-01-11")}},
	}
	for _, c := range cases {
		got := policy(t).Owed("fountain", due, romeTime(t, c.now), nil)
		if fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("Owed at %s = %v, want %v", c.now, got, c.want)
		}
	}
}

// A collection task turns red at 19:00, the reminder time: the first message
// counts for that day, so no reminder joins it.
func TestNotificationPolicyDoesNotRemindOnTheDayItTurnedRed(t *testing.T) {
	due := romeTime(t, "2027-01-06 19:00")
	got := policy(t).Owed("fountain", due, romeTime(t, "2027-01-06 19:00"), nil)
	assertNotifications(t, got, []Notification{overdue(t, "2027-01-06")})
}

// The reminder day follows the wall clock across the spring clock change.
func TestNotificationPolicyRemindsAt19AcrossTheClockChange(t *testing.T) {
	due := romeTime(t, "2027-03-27 10:00")
	sent := []Notification{overdue(t, "2027-03-27")}
	if got := policy(t).Owed("fountain", due, romeTime(t, "2027-03-28 18:59"), sent); len(got) != 0 {
		t.Errorf("Owed at 18:59 = %v, want none", got)
	}
	got := policy(t).Owed("fountain", due, romeTime(t, "2027-03-28 19:00"), sent)
	assertNotifications(t, got, []Notification{reminder(t, "2027-03-28")})
}

func assertNotifications(t *testing.T, got, want []Notification) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("Owed = %v, want %v", got, want)
	}
}
