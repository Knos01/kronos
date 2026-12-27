package domain

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

// Date is a calendar day with no time zone, as the municipal collection
// calendar writes it. Build it with ParseDate, which rejects days that do not
// exist.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

const dateLayout = "2006-01-02"

// ParseDate reads a date written as YYYY-MM-DD and rejects days that do not
// exist, such as 2027-02-30.
func ParseDate(value string) (Date, error) {
	parsed, err := time.Parse(dateLayout, value)
	if err != nil {
		return Date{}, fmt.Errorf("date %q is not YYYY-MM-DD", value)
	}
	return dateOf(parsed), nil
}

func dateOf(t time.Time) Date {
	return Date{Year: t.Year(), Month: t.Month(), Day: t.Day()}
}

// DateAt is the calendar day in location at instant.
func DateAt(instant time.Time, location *time.Location) Date { return dateOf(instant.In(location)) }

// String writes the date as YYYY-MM-DD.
func (d Date) String() string { return d.midnightUTC().Format(dateLayout) }

// midnightUTC is used for date arithmetic only; it is not a real instant of
// the day.
func (d Date) midnightUTC() time.Time {
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC)
}

// Weekday is the day of the week.
func (d Date) Weekday() time.Weekday { return d.midnightUTC().Weekday() }

func (d Date) addDays(days int) Date { return dateOf(d.midnightUTC().AddDate(0, 0, days)) }

// DaysUntil returns how many days after d other is.
func (d Date) DaysUntil(other Date) int {
	return int(other.midnightUTC().Sub(d.midnightUTC()) / (24 * time.Hour))
}

func (d Date) before(other Date) bool { return d.midnightUTC().Before(other.midnightUTC()) }

// at is the instant when the wall clock in location shows clock on this day.
func (d Date) at(clock ClockTime, location *time.Location) time.Time {
	return time.Date(d.Year, d.Month, d.Day, clock.Hour, clock.Minute, 0, 0, location)
}

// Move is a collection moved to another day, for example because of a public
// holiday (FR-010).
type Move struct{ From, To Date }

// CollectionRules describe one waste type in the municipal calendar (FR-008):
// a weekly pattern and explicit dates, both inside the validity period
// (FR-060), then the holiday moves.
type CollectionRules struct {
	ValidFrom, ValidUntil Date
	Weekdays              []time.Weekday
	Dates                 []Date
	Moves                 []Move
}

// Days returns the collection days in order, with the moves applied. It
// rejects rules that contradict themselves, so a mistake in the calendar file
// stops the backend at start-up instead of producing a wrong reminder. The
// error lists every bad date, or every bad move once the dates are right. Every
// move is checked against the days before any move, so the order of the moves
// never changes the result: a move starts on a regular collection day and
// lands on a day without one, and no day is moved twice or receives two moves.
func (r CollectionRules) Days() ([]Date, error) {
	if r.ValidUntil.before(r.ValidFrom) {
		return nil, fmt.Errorf("the validity period ends before it starts (%s to %s)", r.ValidFrom, r.ValidUntil)
	}
	days := map[Date]bool{}
	for day := r.ValidFrom; !r.ValidUntil.before(day); day = day.addDays(1) {
		if slices.Contains(r.Weekdays, day.Weekday()) {
			days[day] = true
		}
	}
	// A move from a rejected date would be reported as a second mistake.
	if err := r.CheckDates(); err != nil {
		return nil, err
	}
	for _, day := range r.Dates {
		days[day] = true
	}
	var problems []error
	targets := map[Date]bool{}
	for _, move := range r.Moves {
		targets[move.To] = true
	}
	movedFrom := map[Date]bool{}
	movedTo := map[Date]bool{}
	for _, move := range r.Moves {
		var problem error
		switch {
		case !days[move.From] && targets[move.From] && move.From != move.To:
			problem = fmt.Errorf("move from %s: moves cannot be chained", move.From)
		case !days[move.From]:
			problem = fmt.Errorf("move from %s: not a collection day", move.From)
		case movedFrom[move.From]:
			problem = fmt.Errorf("%s is moved twice", move.From)
		case !r.valid(move.To):
			problem = fmt.Errorf("move from %s: %s is outside the validity period", move.From, move.To)
		case days[move.To]:
			problem = fmt.Errorf("move from %s: %s is already a collection day", move.From, move.To)
		case movedTo[move.To]:
			problem = fmt.Errorf("two moves to %s", move.To)
		}
		if problem != nil {
			problems = append(problems, problem)
			continue
		}
		movedFrom[move.From] = true
		movedTo[move.To] = true
	}
	if len(problems) > 0 {
		return nil, errors.Join(problems...)
	}
	for day := range movedFrom {
		delete(days, day)
	}
	for day := range movedTo {
		days[day] = true
	}
	if len(days) == 0 {
		return nil, fmt.Errorf("no collection day between %s and %s", r.ValidFrom, r.ValidUntil)
	}
	sorted := make([]Date, 0, len(days))
	for day := range days {
		sorted = append(sorted, day)
	}
	slices.SortFunc(sorted, func(a, b Date) int { return a.midnightUTC().Compare(b.midnightUTC()) })
	return sorted, nil
}

// CheckDates reports every explicit date outside the validity period.
func (r CollectionRules) CheckDates() error {
	var problems []error
	for _, day := range r.Dates {
		if !r.valid(day) {
			problems = append(problems, fmt.Errorf("%s is outside the validity period", day))
		}
	}
	return errors.Join(problems...)
}

func (r CollectionRules) valid(day Date) bool {
	return !day.before(r.ValidFrom) && !r.ValidUntil.before(day)
}

// Calendar holds the collection schedule of each calendar task, by task ID.
type Calendar map[string]CollectionSchedule

// ValidUntil returns the last valid day of the calendar (FR-060): the
// earliest one, if its schedules differ. It returns false for a calendar
// without schedules.
func (c Calendar) ValidUntil() (Date, bool) {
	var earliest Date
	found := false
	for _, schedule := range c {
		if !found || schedule.ValidUntil.before(earliest) {
			earliest, found = schedule.ValidUntil, true
		}
	}
	return earliest, found
}

// ValidFrom returns the first valid day of the calendar: the latest one, if
// its schedules differ. It returns false for a calendar without schedules.
func (c Calendar) ValidFrom() (Date, bool) {
	var latest Date
	found := false
	for _, schedule := range c {
		if !found || latest.before(schedule.ValidFrom) {
			latest, found = schedule.ValidFrom, true
		}
	}
	return latest, found
}

// ClockTime is a wall-clock time of day.
type ClockTime struct{ Hour, Minute int }

// CollectionSchedule is a collection task: it is due at DueAt on the evening
// before each collection day (FR-009, OD-005). Times are local wall-clock
// times in Location, also across a clock change (AD-009).
type CollectionSchedule struct {
	Days     []Date // in order, as CollectionRules.Days returns them
	DueAt    ClockTime
	Location *time.Location
	// ValidFrom and ValidUntil are the calendar's first and last valid day
	// (FR-060).
	ValidFrom, ValidUntil Date
}

// DueTime returns the due time of the collection the household is working
// towards at now. A completion counts for the first collection whose day had
// not ended when it was made; once a collection day ends, the task moves to
// the next collection, done or not. A completion from before the calendar
// counts for none of its collections. It returns false when no collection is
// left: the calendar has ended (FR-060), or its last collection is done.
func (s CollectionSchedule) DueTime(latest *Completion, now time.Time) (time.Time, bool) {
	covered := -1
	if latest != nil && !s.beforeCalendar(latest.CompletedAt) {
		covered = s.firstNotEndedAt(latest.CompletedAt)
	}
	next := max(s.firstNotEndedAt(now), covered+1)
	if next >= len(s.Days) {
		return time.Time{}, false
	}
	return s.DueFor(s.Days[next]), true
}

// beforeCalendar reports whether a completion belongs to the previous
// calendar: it was made before the first valid day. A collection on that first
// day is prepared the day before, so that day counts too.
func (s CollectionSchedule) beforeCalendar(completedAt time.Time) bool {
	start := s.ValidFrom
	if len(s.Days) > 0 && s.Days[0] == s.ValidFrom {
		start = start.addDays(-1)
	}
	return completedAt.Before(start.at(ClockTime{}, s.Location))
}

// DueFor is the due time of the collection on day: DueAt on the evening
// before.
func (s CollectionSchedule) DueFor(day Date) time.Time {
	return day.addDays(-1).at(s.DueAt, s.Location)
}

// ValidAt reports whether instant falls on or before the calendar's last
// valid day, in the schedule's location.
func (s CollectionSchedule) ValidAt(instant time.Time) bool {
	return instant.Before(s.ValidUntil.addDays(1).at(ClockTime{}, s.Location))
}

// firstNotEndedAt is the index of the first collection day that has not ended
// at instant, or len(s.Days) if all have.
func (s CollectionSchedule) firstNotEndedAt(instant time.Time) int {
	for i, day := range s.Days {
		end := day.addDays(1).at(ClockTime{}, s.Location)
		if instant.Before(end) {
			return i
		}
	}
	return len(s.Days)
}

// Upcoming returns up to count collection days that have not ended at now,
// in order.
func (s CollectionSchedule) Upcoming(now time.Time, count int) []Date {
	left := s.Days[s.firstNotEndedAt(now):]
	return left[:min(count, len(left))]
}
