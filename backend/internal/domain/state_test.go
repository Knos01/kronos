package domain

import (
	"testing"
	"time"
)

func TestStateAt(t *testing.T) {
	due := mustParse(t, "2026-11-20T12:00:00Z")
	yellowThreshold := 12 * time.Hour

	tests := []struct {
		name string
		now  string
		want TaskState
	}{
		{"up to date before the yellow threshold starts", "2026-11-19T23:59:59Z", UpToDate},
		{"due soon exactly when the yellow threshold starts", "2026-11-20T00:00:00Z", DueSoon},
		{"due soon just before the due time", "2026-11-20T11:59:59Z", DueSoon},
		{"overdue exactly at the due time", "2026-11-20T12:00:00Z", Overdue},
		{"stays overdue after the due time", "2026-11-25T12:00:00Z", Overdue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StateAt(mustParse(t, tt.now), due, yellowThreshold)
			if got != tt.want {
				t.Errorf("StateAt(%s) = %q, want %q", tt.now, got, tt.want)
			}
		})
	}
}

// TestStateValuesMatchTheContract pins the values published on MQTT
// (task state and MQTT contract): the firmware compares these strings.
func TestStateValuesMatchTheContract(t *testing.T) {
	for state, want := range map[TaskState]string{
		UpToDate: "up_to_date",
		DueSoon:  "due_soon",
		Overdue:  "overdue",
	} {
		if string(state) != want {
			t.Errorf("state value = %q, want %q", state, want)
		}
	}
}

func mustParse(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		t.Fatalf("bad test time %q: %v", value, err)
	}
	return parsed
}
