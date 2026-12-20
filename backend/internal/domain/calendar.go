package domain

import "time"

// RED stubs.

type Date struct {
	Year  int
	Month time.Month
	Day   int
}

func ParseDate(value string) (Date, error) { return Date{}, nil }

func (d Date) String() string { return "" }

type Move struct{ From, To Date }

type CollectionRules struct {
	ValidFrom, ValidUntil Date
	Weekdays              []time.Weekday
	Dates                 []Date
	Moves                 []Move
}

func (r CollectionRules) Days() ([]Date, error) { return nil, nil }

type ClockTime struct{ Hour, Minute int }

type CollectionSchedule struct {
	Days     []Date
	DueAt    ClockTime
	Location *time.Location
}

func (s CollectionSchedule) DueTime(latest *Completion, now time.Time) (time.Time, bool) {
	return time.Time{}, false
}
