package domain

import (
	"testing"
	"time"
)

func TestBeforeQuietStopsTheClockAtNight(t *testing.T) {
	location, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatal(err)
	}
	for now, want := range map[string]string{
		"2027-01-05 21:59": "2027-01-05 21:59",
		"2027-01-05 22:00": "2027-01-05 22:00",
		"2027-01-05 23:30": "2027-01-05 22:00",
		"2027-01-06 07:59": "2027-01-05 22:00",
		"2027-01-06 08:00": "2027-01-06 08:00",
		"2027-03-28 07:00": "2027-03-27 22:00", // the clock changes that night
	} {
		instant, err := time.ParseInLocation("2006-01-02 15:04", now, location)
		if err != nil {
			t.Fatal(err)
		}
		if got := HouseholdPolicy(location).BeforeQuiet(instant).In(location).Format("2006-01-02 15:04"); got != want {
			t.Errorf("at %s = %s, want %s", now, got, want)
		}
	}
}
