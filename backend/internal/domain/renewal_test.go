package domain

import (
	"slices"
	"testing"
)

// FR-060: the household is warned 30 days and 7 days before the calendar's
// last valid day, once each, outside the quiet hours, and not once a new
// calendar is loaded.
func TestRenewalOwed(t *testing.T) {
	lastDay := date(t, "2027-12-31")
	at30 := RenewalNotice{ValidUntil: lastDay, DaysBefore: 30}
	at7 := RenewalNotice{ValidUntil: lastDay, DaysBefore: 7}
	cases := []struct {
		name string
		now  string
		sent []RenewalNotice
		want []RenewalNotice
	}{
		{"nothing the day before the 30th day before", "2027-11-30 21:59", nil, nil},
		{"not in the quiet hours of the 30th day before", "2027-12-01 07:59", nil, nil},
		{"the first warning 30 days before", "2027-12-01 08:00", nil, []RenewalNotice{at30}},
		{"once", "2027-12-01 12:00", []RenewalNotice{at30}, nil},
		{"nothing between the warnings", "2027-12-23 19:00", []RenewalNotice{at30}, nil},
		{"the second warning 7 days before", "2027-12-24 08:00", []RenewalNotice{at30}, []RenewalNotice{at7}},
		{"once too", "2027-12-31 12:00", []RenewalNotice{at30, at7}, nil},
		{"a late start sends only the latest warning", "2027-12-26 10:00", nil, []RenewalNotice{at7}},
		{"a start between the two catches up the first", "2027-12-10 10:00", nil, []RenewalNotice{at30}},
		{"a start on the last valid day still warns", "2027-12-31 10:00", nil, []RenewalNotice{at7}},
		{"nothing after the last valid day", "2028-01-01 10:00", nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := policy(t).RenewalOwed(lastDay, romeTime(t, c.now), c.sent)
			if !slices.Equal(got, c.want) {
				t.Errorf("RenewalOwed at %s = %v, want %v", c.now, got, c.want)
			}
		})
	}
}

// A warning that falls on the autumn clock change still comes at 08:00 local
// time on its day.
func TestRenewalOwedAcrossTheClockChange(t *testing.T) {
	lastDay := date(t, "2027-11-30") // 30 days before is 2027-10-31
	if got := policy(t).RenewalOwed(lastDay, romeTime(t, "2027-10-31 07:59"), nil); got != nil {
		t.Errorf("RenewalOwed at 07:59 = %v, want nothing", got)
	}
	want := []RenewalNotice{{ValidUntil: lastDay, DaysBefore: 30}}
	if got := policy(t).RenewalOwed(lastDay, romeTime(t, "2027-10-31 08:00"), nil); !slices.Equal(got, want) {
		t.Errorf("RenewalOwed at 08:00 = %v, want %v", got, want)
	}
}

// Warnings sent for the old calendar do not count for the next one, and the
// next one warns only when its own end comes near.
func TestRenewalOwedStopsWhenTheNextCalendarIsLoaded(t *testing.T) {
	old := []RenewalNotice{{ValidUntil: date(t, "2027-12-31"), DaysBefore: 30}}
	if got := policy(t).RenewalOwed(date(t, "2028-12-31"), romeTime(t, "2027-12-24 10:00"), old); got != nil {
		t.Errorf("RenewalOwed with the next calendar = %v, want nothing", got)
	}
}

func TestCalendarValidUntilIsTheEarliestEnd(t *testing.T) {
	if last, ok := (Calendar{}).ValidUntil(); ok {
		t.Errorf("ValidUntil of an empty calendar = %v, want none", last)
	}
	calendar := Calendar{
		"paper":   {ValidUntil: date(t, "2028-01-31")},
		"plastic": {ValidUntil: date(t, "2027-12-31")},
		"glass":   {ValidUntil: date(t, "2028-06-30")},
	}
	if last, ok := calendar.ValidUntil(); !ok || last != date(t, "2027-12-31") {
		t.Errorf("ValidUntil = %v, %v; want 2027-12-31", last, ok)
	}
}

func TestDaysUntilCountsCalendarDays(t *testing.T) {
	// Across the autumn clock change, whose day has 25 hours.
	if got := date(t, "2027-10-30").DaysUntil(date(t, "2027-11-01")); got != 2 {
		t.Errorf("DaysUntil = %d, want 2", got)
	}
	if got := date(t, "2027-12-31").DaysUntil(date(t, "2027-12-31")); got != 0 {
		t.Errorf("DaysUntil the same day = %d, want 0", got)
	}
}
