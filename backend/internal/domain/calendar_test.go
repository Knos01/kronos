package domain

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func date(t *testing.T, value string) Date {
	t.Helper()
	parsed, err := ParseDate(value)
	if err != nil {
		t.Fatalf("bad test date %q: %v", value, err)
	}
	return parsed
}

func dates(t *testing.T, values ...string) []Date {
	t.Helper()
	var result []Date
	for _, value := range values {
		result = append(result, date(t, value))
	}
	return result
}

func TestParseDate(t *testing.T) {
	got, err := ParseDate("2027-01-05")
	if err != nil || got != (Date{Year: 2027, Month: time.January, Day: 5}) || got.String() != "2027-01-05" {
		t.Errorf("ParseDate(2027-01-05) = %v, %v", got, err)
	}
	for _, bad := range []string{"", "2027-1-5", "2027-02-30", "05/01/2027"} {
		if _, err := ParseDate(bad); err == nil {
			t.Errorf("ParseDate(%q) succeeded, want an error", bad)
		}
	}
}

// The rules below are fictional; the real calendar is private configuration.
// 1 January 2027 is a Friday, so the Tuesdays start on 5 January.
func TestCollectionRulesDays(t *testing.T) {
	t.Run("every matching weekday inside the validity period", func(t *testing.T) {
		rules := CollectionRules{
			ValidFrom:  date(t, "2027-01-05"),
			ValidUntil: date(t, "2027-01-26"),
			Weekdays:   []time.Weekday{time.Tuesday},
		}
		got, err := rules.Days()
		assertDays(t, got, err, dates(t, "2027-01-05", "2027-01-12", "2027-01-19", "2027-01-26"))
	})

	t.Run("explicit dates are added, in order and once", func(t *testing.T) {
		rules := CollectionRules{
			ValidFrom:  date(t, "2027-01-01"),
			ValidUntil: date(t, "2027-01-15"),
			Weekdays:   []time.Weekday{time.Tuesday},
			Dates:      dates(t, "2027-01-14", "2027-01-02", "2027-01-12"),
		}
		got, err := rules.Days()
		assertDays(t, got, err, dates(t, "2027-01-02", "2027-01-05", "2027-01-12", "2027-01-14"))
	})

	// FR-010: a collection moved because of a public holiday.
	t.Run("a holiday move replaces the regular day", func(t *testing.T) {
		rules := CollectionRules{
			ValidFrom:  date(t, "2027-01-01"),
			ValidUntil: date(t, "2027-01-15"),
			Weekdays:   []time.Weekday{time.Tuesday},
			Moves:      []Move{{From: date(t, "2027-01-05"), To: date(t, "2027-01-07")}},
		}
		got, err := rules.Days()
		assertDays(t, got, err, dates(t, "2027-01-07", "2027-01-12"))
	})
}

func TestCollectionRulesRejectsInconsistentRules(t *testing.T) {
	base := func() CollectionRules {
		return CollectionRules{
			ValidFrom:  date(t, "2027-01-01"),
			ValidUntil: date(t, "2027-01-31"),
			Weekdays:   []time.Weekday{time.Tuesday},
		}
	}
	cases := []struct {
		name   string
		change func(*CollectionRules)
		want   string
	}{
		{"validity ends before it starts", func(r *CollectionRules) { r.ValidUntil = date(t, "2026-12-31") }, "ends before it starts"},
		{"no collection day", func(r *CollectionRules) { r.Weekdays = nil }, "no collection day"},
		{"explicit date outside validity", func(r *CollectionRules) { r.Dates = dates(t, "2027-02-02") }, "2027-02-02 is outside"},
		{"move from a day without collection", func(r *CollectionRules) {
			r.Moves = []Move{{From: date(t, "2027-01-06"), To: date(t, "2027-01-07")}}
		}, "move from 2027-01-06: not a collection day"},
		{"move to a day outside validity", func(r *CollectionRules) {
			r.Moves = []Move{{From: date(t, "2027-01-26"), To: date(t, "2027-02-01")}}
		}, "2027-02-01 is outside"},
		{"move to a day that already has a collection", func(r *CollectionRules) {
			r.Moves = []Move{{From: date(t, "2027-01-05"), To: date(t, "2027-01-12")}}
		}, "2027-01-12 is already a collection day"},
		// The meaning of the moves must not depend on their order in the file.
		{"move onto a day that another move vacates", func(r *CollectionRules) {
			r.Moves = []Move{{From: date(t, "2027-01-12"), To: date(t, "2027-01-14")}, {From: date(t, "2027-01-05"), To: date(t, "2027-01-12")}}
		}, "2027-01-12 is already a collection day"},
		{"a chain of moves", func(r *CollectionRules) {
			r.Moves = []Move{{From: date(t, "2027-01-05"), To: date(t, "2027-01-07")}, {From: date(t, "2027-01-07"), To: date(t, "2027-01-08")}}
		}, "move from 2027-01-07: moves cannot be chained"},
		{"a move onto itself from a day without collection", func(r *CollectionRules) {
			r.Moves = []Move{{From: date(t, "2027-01-06"), To: date(t, "2027-01-06")}}
		}, "move from 2027-01-06: not a collection day"},
		{"the same day moved twice", func(r *CollectionRules) {
			r.Moves = []Move{{From: date(t, "2027-01-05"), To: date(t, "2027-01-07")}, {From: date(t, "2027-01-05"), To: date(t, "2027-01-08")}}
		}, "2027-01-05 is moved twice"},
		{"two moves to the same day", func(r *CollectionRules) {
			r.Moves = []Move{{From: date(t, "2027-01-05"), To: date(t, "2027-01-07")}, {From: date(t, "2027-01-12"), To: date(t, "2027-01-07")}}
		}, "two moves to 2027-01-07"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rules := base()
			c.change(&rules)
			_, err := rules.Days()
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Days() error = %v, want one containing %q", err, c.want)
			}
		})
	}
}

func assertDays(t *testing.T, got []Date, err error, want []Date) {
	t.Helper()
	if err != nil {
		t.Fatalf("Days() error = %v", err)
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("Days() = %v, want %v", got, want)
	}
}

// paperCollection is the paper collection of the example: moved from Tuesday
// 5 January to Thursday 7 January, then Tuesday 12 and 19 January, plus
// Monday 29 March, the day after the 2027 spring clock change. Due at 19:00
// the evening before, yellow from 12:00 (OD-005).
func paperCollection(t *testing.T) CollectionSchedule {
	t.Helper()
	rome, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatalf("load Europe/Rome: %v", err)
	}
	return CollectionSchedule{
		Days:      dates(t, "2027-01-07", "2027-01-12", "2027-01-19", "2027-03-29"),
		DueAt:     ClockTime{Hour: 19, Minute: 0},
		Location:  rome,
		ValidFrom: Date{Year: 2027, Month: time.January, Day: 1},
	}
}

func completedAt(t *testing.T, rome string) *Completion {
	t.Helper()
	return &Completion{TaskID: "collect-paper", CompletedAt: romeTime(t, rome), Source: SourcePanel}
}

func TestCollectionScheduleState(t *testing.T) {
	const yellow = 7 * time.Hour // from 12:00 to 19:00
	cases := []struct {
		name   string
		latest *Completion
		now    string // Europe/Rome
		want   TaskState
	}{
		{"before noon the day before the moved collection", nil, "2027-01-06 11:59", UpToDate},
		{"from noon the day before the moved collection", nil, "2027-01-06 12:00", DueSoon},
		{"from 19:00 the day before the moved collection", nil, "2027-01-06 19:00", Overdue},
		{"still red on the collection day itself", nil, "2027-01-07 23:59", Overdue},
		{"missed: rolls to the next collection when the day ends", nil, "2027-01-08 00:00", UpToDate},
		{"done the evening before counts for that collection", completedAt(t, "2027-01-06 20:00"), "2027-01-07 08:00", UpToDate},
		{"done on the collection morning counts for that collection", completedAt(t, "2027-01-07 07:00"), "2027-01-07 08:00", UpToDate},
		{"done early counts for the next collection only", completedAt(t, "2027-01-03 10:00"), "2027-01-11 19:00", Overdue},
		{"the next collection turns yellow as usual", completedAt(t, "2027-01-06 20:00"), "2027-01-11 12:00", DueSoon},
	}
	schedule := paperCollection(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			due, ok := schedule.DueTime(c.latest, romeTime(t, c.now))
			if !ok {
				t.Fatalf("DueTime at %s: no collection", c.now)
			}
			if got := StateAt(romeTime(t, c.now), due, yellow); got != c.want {
				t.Errorf("state at %s = %s (due %s), want %s", c.now, got, due.UTC(), c.want)
			}
		})
	}
}

// Calendar times keep local wall-clock time across a clock change (AD-009).
func TestCollectionDueTimeKeepsWallClockAcrossTheClockChange(t *testing.T) {
	due, ok := paperCollection(t).DueTime(nil, romeTime(t, "2027-03-20 09:00"))
	if !ok {
		t.Fatal("DueTime: no collection")
	}
	assertSameInstant(t, due, romeTime(t, "2027-03-28 19:00")) // 17:00 UTC, summer time
}

// When the last collection is already done, no due time is left either; what
// the task shows then is decided where the calendar is read.
func TestCollectionScheduleHasNoDueTimeWhenTheLastCollectionIsDone(t *testing.T) {
	if due, ok := paperCollection(t).DueTime(completedAt(t, "2027-03-28 20:00"), romeTime(t, "2027-03-29 08:00")); ok {
		t.Errorf("DueTime after the last collection was done = %s, want none", due.UTC())
	}
}

// FR-060: after the last collection of the calendar no date is computed.
func TestCollectionScheduleHasNoDueTimeAfterItsLastDay(t *testing.T) {
	if due, ok := paperCollection(t).DueTime(nil, romeTime(t, "2027-03-30 00:00")); ok {
		t.Errorf("DueTime after the last collection = %s, want none", due.UTC())
	}
}

// A new yearly calendar does not know the collections before it, so a
// completion of the old calendar's last one must not count for its first.
func TestACompletionFromBeforeTheCalendarDoesNotCount(t *testing.T) {
	cases := []struct {
		name, validFrom, completed, wantDue string
	}{
		{"done under the old calendar", "2027-01-05", "2027-01-04 23:59", "2027-01-06 19:00"},
		{"done on the first valid day", "2027-01-05", "2027-01-05 00:00", "2027-01-11 19:00"},
		{"done on the eve of a collection on the first valid day", "2027-01-07", "2027-01-06 00:00", "2027-01-11 19:00"},
		{"done before that eve", "2027-01-07", "2027-01-05 23:59", "2027-01-06 19:00"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			schedule := paperCollection(t)
			schedule.ValidFrom = date(t, c.validFrom)
			due, ok := schedule.DueTime(completedAt(t, c.completed), romeTime(t, "2027-01-06 12:00"))
			if !ok {
				t.Fatal("DueTime: no collection")
			}
			assertSameInstant(t, due, romeTime(t, c.wantDue))
		})
	}
}

func TestCollectionRulesReportsEveryBadMove(t *testing.T) {
	rules := CollectionRules{
		ValidFrom:  Date{2027, time.January, 1},
		ValidUntil: Date{2027, time.January, 31},
		Weekdays:   []time.Weekday{time.Tuesday},
		Moves: []Move{
			{From: Date{2027, time.January, 6}, To: Date{2027, time.January, 7}},   // not a collection day
			{From: Date{2027, time.January, 12}, To: Date{2027, time.January, 19}}, // already one
			{From: Date{2027, time.January, 26}, To: Date{2027, time.January, 27}}, // fine
		},
	}
	_, err := rules.Days()
	if err == nil || !strings.Contains(err.Error(), "2027-01-06") || !strings.Contains(err.Error(), "2027-01-12") || strings.Contains(err.Error(), "2027-01-26") {
		t.Errorf("Days = %v, want both bad moves and not the good one", err)
	}
}

func TestCollectionScheduleUpcoming(t *testing.T) {
	schedule := CollectionSchedule{
		Days:     []Date{{2027, time.January, 5}, {2027, time.January, 12}, {2027, time.January, 19}},
		DueAt:    ClockTime{Hour: 19},
		Location: time.UTC,
	}
	tests := []struct {
		name  string
		now   time.Time
		count int
		want  string
	}{
		{"on a collection day, that day is still included", time.Date(2027, 1, 5, 23, 59, 0, 0, time.UTC), 2, "[2027-01-05 2027-01-12]"},
		{"once the day ends, it starts from the next", time.Date(2027, 1, 6, 0, 0, 0, 0, time.UTC), 5, "[2027-01-12 2027-01-19]"},
		{"after the last one, none", time.Date(2027, 1, 20, 0, 0, 0, 0, time.UTC), 5, "[]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fmt.Sprint(schedule.Upcoming(tt.now, tt.count)); got != tt.want {
				t.Errorf("Upcoming = %s, want %s", got, tt.want)
			}
		})
	}
}

// Every bad date is reported, and the moves are left for when the dates are
// right: here the move starts from a rejected date.
func TestCollectionRulesReportsBadDatesBeforeMoves(t *testing.T) {
	rules := CollectionRules{
		ValidFrom:  Date{2027, time.January, 1},
		ValidUntil: Date{2027, time.January, 31},
		Dates:      []Date{{2027, time.February, 2}, {2027, time.February, 9}},
		Moves:      []Move{{From: Date{2027, time.February, 2}, To: Date{2027, time.January, 7}}},
	}
	_, err := rules.Days()
	if err == nil || !strings.Contains(err.Error(), "2027-02-02 is outside") || !strings.Contains(err.Error(), "2027-02-09 is outside") || strings.Contains(err.Error(), "move") {
		t.Errorf("Days = %v, want both dates and no move", err)
	}
}
