package store

import (
	"context"
	"slices"
	"testing"

	"github.com/Knos01/kronos/backend/internal/domain"
)

func day(t *testing.T, value string) domain.Date {
	t.Helper()
	parsed, err := domain.ParseDate(value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

// Sent warnings are remembered per calendar, across a restart of the backend.
func TestSentRenewalsAreKeptPerCalendar(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	at30 := domain.RenewalNotice{ValidUntil: day(t, "2027-12-31"), DaysBefore: 30}
	at7 := domain.RenewalNotice{ValidUntil: day(t, "2027-12-31"), DaysBefore: 7}
	next := domain.RenewalNotice{ValidUntil: day(t, "2028-12-31"), DaysBefore: 30}
	for _, record := range []struct {
		notice domain.RenewalNotice
		sentAt string
	}{{at30, "2027-12-01T07:00:00Z"}, {at7, "2027-12-24T07:00:00Z"}, {next, "2028-12-01T07:00:00Z"}} {
		if err := store.RecordRenewal(ctx, record.notice, instant(t, record.sentAt)); err != nil {
			t.Fatalf("RecordRenewal(%v): %v", record.notice, err)
		}
	}
	got, err := store.SentRenewals(ctx, at30.ValidUntil)
	if want := []domain.RenewalNotice{at30, at7}; err != nil || !slices.Equal(got, want) {
		t.Errorf("SentRenewals = %v, %v; want %v", got, err, want)
	}
}

// A repeated record, after a write whose answer was lost, keeps the first
// time instead of failing forever.
func TestRecordRenewalTwiceKeepsTheFirstTime(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	notice := domain.RenewalNotice{ValidUntil: day(t, "2027-12-31"), DaysBefore: 7}
	first := instant(t, "2027-12-24T07:00:00Z")
	for _, sentAt := range []string{"2027-12-24T07:00:00Z", "2027-12-24T07:01:00Z"} {
		if err := store.RecordRenewal(ctx, notice, instant(t, sentAt)); err != nil {
			t.Fatalf("RecordRenewal at %s: %v", sentAt, err)
		}
	}
	var matching int
	err := store.pool.QueryRow(ctx, "SELECT count(*) FROM renewal_notice WHERE sent_at = $1", first).Scan(&matching)
	if err != nil || matching != 1 {
		t.Errorf("rows with the first time = %d, %v; want 1", matching, err)
	}
}
