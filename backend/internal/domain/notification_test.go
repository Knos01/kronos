package domain

import (
	"slices"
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
	return HouseholdPolicy(rome)
}

var (
	fountain     = Task{ID: "fountain", Schedule: ScheduleInterval}
	collectPaper = Task{ID: "collect-paper", Schedule: ScheduleCalendar}
)

// overdue and reminder build the fountain's messages for the red period
// that is due at due, delivered at noon of their day.
func overdue(t *testing.T, due time.Time, day string) Notification {
	t.Helper()
	return Notification{TaskID: "fountain", Due: due, Kind: FirstOverdue, Day: date(t, day), DeliveredAt: romeTime(t, day+" 12:00")}
}

func reminder(t *testing.T, due time.Time, day string) Notification {
	t.Helper()
	return Notification{TaskID: "fountain", Due: due, Kind: DailyReminder, Day: date(t, day), DeliveredAt: romeTime(t, day+" 12:00")}
}

func TestNotificationPolicyOwed(t *testing.T) {
	due := romeTime(t, "2027-01-10 15:00") // the fountain turned red at 15:00
	overdue := func(day string) Notification { return overdue(t, due, day) }
	reminder := func(day string) Notification { return reminder(t, due, day) }
	cases := []struct {
		name string
		now  string
		sent []Notification
		want []Notification
	}{
		{"nothing before the due time", "2027-01-10 14:59", nil, nil},
		{"one message when the task turns red", "2027-01-10 15:00", nil, []Notification{overdue("2027-01-10")}},
		{"not twice", "2027-01-10 15:01", []Notification{overdue("2027-01-10")}, nil},
		{"no reminder on the day of the first message", "2027-01-10 19:00", []Notification{overdue("2027-01-10")}, nil},
		{"no reminder the next day before 19:00", "2027-01-11 18:59", []Notification{overdue("2027-01-10")}, nil},
		{"a reminder the next day at 19:00", "2027-01-11 19:00", []Notification{overdue("2027-01-10")}, []Notification{reminder("2027-01-11")}},
		{"one reminder a day", "2027-01-11 21:00", []Notification{overdue("2027-01-10"), reminder("2027-01-11")}, nil},
		{"and again the day after", "2027-01-12 19:00", []Notification{overdue("2027-01-10"), reminder("2027-01-11")}, []Notification{reminder("2027-01-12")}},
		{"a missed reminder is not sent the next morning", "2027-01-12 08:00", []Notification{overdue("2027-01-10")}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := policy(t).Owed(fountain, due, romeTime(t, c.now), c.sent)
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
		{"2027-01-11 08:00", []Notification{overdue(t, due, "2027-01-11")}},
	}
	for _, c := range cases {
		t.Run(c.now, func(t *testing.T) {
			assertNotifications(t, policy(t).Owed(fountain, due, romeTime(t, c.now), nil), c.want)
		})
	}
}

// The quiet hours start at 22:00 sharp.
func TestNotificationPolicyQuietHoursStartAt22(t *testing.T) {
	assertNotifications(t, policy(t).Owed(fountain, romeTime(t, "2027-01-10 21:59"), romeTime(t, "2027-01-10 21:59"), nil),
		[]Notification{overdue(t, romeTime(t, "2027-01-10 21:59"), "2027-01-10")})
	assertNotifications(t, policy(t).Owed(fountain, romeTime(t, "2027-01-10 22:00"), romeTime(t, "2027-01-10 22:00"), nil), nil)
}

// Only the messages of this task and this red period count as sent: those of
// an earlier period, or of another task, must not hide a message owed now.
func TestNotificationPolicyCountsOnlyThisRedPeriod(t *testing.T) {
	earlier := romeTime(t, "2027-01-10 15:00")
	due := romeTime(t, "2027-01-20 10:00") // red again after a completion
	other := Notification{TaskID: "collect-plastic", Due: due, Kind: FirstOverdue, Day: date(t, "2027-01-20")}
	sent := []Notification{overdue(t, earlier, "2027-01-10"), reminder(t, earlier, "2027-01-11"), other}

	got := policy(t).Owed(fountain, due, romeTime(t, "2027-01-20 10:00"), sent)
	assertNotifications(t, got, []Notification{overdue(t, due, "2027-01-20")})
}

// FR-012 and QA-005: a task left red for days gets one first message, then at
// most one message a day, never in the quiet hours, with reminders at 19:00
// local time, also across both clock changes. The clock steps one minute at
// a time and every owed message is recorded as sent.
func TestNotificationPolicyBoundOverSeveralDays(t *testing.T) {
	for _, dueAt := range []string{
		"2027-03-27 15:00", // the spring clock change follows that night
		"2027-10-30 15:00", // the autumn clock change follows that night
		"2027-01-10 19:00", "2027-01-10 21:59", "2027-01-10 23:00", "2027-01-10 07:59",
	} {
		t.Run(dueAt, func(t *testing.T) {
			p := policy(t)
			due := romeTime(t, dueAt)
			var sent []Notification
			perDay := map[Date]int{}
			for now := due.Add(-time.Hour); now.Before(due.Add(5 * 24 * time.Hour)); now = now.Add(time.Minute) {
				for _, n := range p.Owed(fountain, due, now, sent) {
					local := now.In(p.Location)
					if local.Hour() >= 22 || local.Hour() < 8 {
						t.Errorf("%s owed at %s, in the quiet hours", n.Kind, local)
					}
					if n.Kind == DailyReminder && (local.Hour() != 19 || local.Minute() != 0) {
						t.Errorf("reminder owed at %s, want 19:00", local)
					}
					perDay[n.Day]++
					n.DeliveredAt = now
					sent = append(sent, n)
				}
			}
			if first := slices.IndexFunc(sent, func(n Notification) bool { return n.Kind == FirstOverdue }); first != 0 {
				t.Errorf("sent = %v, want the first message first", sent)
			}
			firsts := 0
			for _, n := range sent {
				if n.Kind == FirstOverdue {
					firsts++
				}
			}
			if firsts != 1 {
				t.Errorf("%d first messages, want exactly one", firsts)
			}
			for day, count := range perDay {
				if count > 1 {
					t.Errorf("%d messages on %s, want at most one", count, day)
				}
			}
			if len(sent) < 5 {
				t.Errorf("sent %d messages in 5 days, want the first and a reminder each later day", len(sent))
			}
		})
	}
}

// A collection task turns red at 19:00, the reminder time: the first message
// is that day's message, so no reminder joins it.
func TestNotificationPolicyDoesNotRemindOnTheDayItTurnedRed(t *testing.T) {
	due := romeTime(t, "2027-01-06 19:00")
	got := policy(t).Owed(collectPaper, due, romeTime(t, "2027-01-06 19:00"), nil)
	assertNotifications(t, got, []Notification{{TaskID: "collect-paper", Due: due, Kind: FirstOverdue, Day: date(t, "2027-01-06")}})
}

// The reminder day follows the wall clock across the spring clock change.
func TestNotificationPolicyRemindsAt19AcrossTheClockChange(t *testing.T) {
	due := romeTime(t, "2027-03-27 10:00")
	sent := []Notification{overdue(t, due, "2027-03-27")}
	if got := policy(t).Owed(fountain, due, romeTime(t, "2027-03-28 18:59"), sent); len(got) != 0 {
		t.Errorf("Owed at 18:59 = %v, want none", got)
	}
	got := policy(t).Owed(fountain, due, romeTime(t, "2027-03-28 19:00"), sent)
	assertNotifications(t, got, []Notification{reminder(t, due, "2027-03-28")})
}

func assertNotifications(t *testing.T, got, want []Notification) {
	t.Helper()
	if !slices.EqualFunc(got, want, Notification.Same) {
		t.Errorf("Owed = %v, want %v", got, want)
	}
}

// OD-034: a missed collection is not made up, so a collection task gets its
// first message only.
func TestNotificationPolicyNeverRemindsAboutACollection(t *testing.T) {
	due := romeTime(t, "2027-01-06 19:00")
	sent := []Notification{{TaskID: "collect-paper", Due: due, Kind: FirstOverdue, Day: date(t, "2027-01-06"), DeliveredAt: due}}
	assertNotifications(t, policy(t).Owed(collectPaper, due, romeTime(t, "2027-01-07 19:00"), sent), nil)
}

// OD-034 counts from the day the household got the first message. One
// recorded in the evening but delivered the next morning, after an outage,
// has no reminder that same evening, and one not delivered yet has none.
func TestNotificationPolicyCountsReminderDaysFromTheDelivery(t *testing.T) {
	due := romeTime(t, "2027-01-10 21:00")
	first := overdue(t, due, "2027-01-10")
	first.DeliveredAt = time.Time{}
	assertNotifications(t, policy(t).Owed(fountain, due, romeTime(t, "2027-01-11 19:00"), []Notification{first}), nil)
	first.DeliveredAt = romeTime(t, "2027-01-11 08:00")
	assertNotifications(t, policy(t).Owed(fountain, due, romeTime(t, "2027-01-11 19:00"), []Notification{first}), nil)
	assertNotifications(t, policy(t).Owed(fountain, due, romeTime(t, "2027-01-12 19:00"), []Notification{first}), []Notification{reminder(t, due, "2027-01-12")})
}

// OD-037: on the day a collection has to be brought out, one early notice
// comes from 08:00 on, as soon as the backend runs, and before the due time.
func TestNotificationPolicyAnnouncesACollectionEarlyOnItsDueDay(t *testing.T) {
	due := romeTime(t, "2027-01-06 19:00")
	early := Notification{TaskID: "collect-paper", Due: due, Kind: EarlyNotice, Day: date(t, "2027-01-06")}
	first := Notification{TaskID: "collect-paper", Due: due, Kind: FirstOverdue, Day: date(t, "2027-01-06")}
	fountainDue := Task{ID: "fountain", Schedule: ScheduleInterval}
	cases := []struct {
		name string
		task Task
		now  string
		sent []Notification
		want []Notification
	}{
		{"not the day before", collectPaper, "2027-01-05 21:59", nil, nil},
		{"not in the quiet hours", collectPaper, "2027-01-06 07:59", nil, nil},
		{"from the end of the quiet hours", collectPaper, "2027-01-06 08:00", nil, []Notification{early}},
		{"until the due time", collectPaper, "2027-01-06 18:59", nil, []Notification{early}},
		{"not twice", collectPaper, "2027-01-06 12:00", []Notification{early}, nil},
		{"the first message still comes at the due time", collectPaper, "2027-01-06 19:00", []Notification{early}, []Notification{first}},
		{"no early notice once it is due", collectPaper, "2027-01-06 19:00", nil, []Notification{first}},
		{"never for an interval task", fountainDue, "2027-01-06 12:00", nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assertNotifications(t, policy(t).Owed(c.task, due, romeTime(t, c.now), c.sent), c.want)
		})
	}
}
