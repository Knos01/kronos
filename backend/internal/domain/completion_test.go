package domain

import (
	"testing"
	"time"
)

func TestCompletionPolicyIsDuplicate(t *testing.T) {
	firstPress := Completion{TaskID: "fountain", CompletedAt: mustParse(t, "2026-11-25T09:00:00Z"), Source: SourcePanel}
	pressAfter := func(delay time.Duration) Completion {
		return Completion{TaskID: "fountain", CompletedAt: firstPress.CompletedAt.Add(delay), Source: SourcePanel}
	}
	policy := NewCompletionPolicy()

	tests := []struct {
		name   string
		latest *Completion
		next   Completion
		want   bool
	}{
		{"the first completion of a task is recorded", nil, pressAfter(0), false},
		{"a double press under one second is a duplicate", &firstPress, pressAfter(700 * time.Millisecond), true},
		{"a press just inside the window is a duplicate", &firstPress, pressAfter(59 * time.Second), true},
		{"a press exactly at the end of the window is recorded", &firstPress, pressAfter(60 * time.Second), false},
		{"a press long after the latest completion is recorded", &firstPress, pressAfter(72 * time.Hour), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := policy.IsDuplicate(tt.latest, tt.next); got != tt.want {
				t.Errorf("IsDuplicate = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCompletionPolicyUsesTheConfiguredWindow(t *testing.T) {
	latest := Completion{TaskID: "fountain", CompletedAt: mustParse(t, "2026-11-25T09:00:00Z"), Source: SourcePanel}
	next := Completion{TaskID: "fountain", CompletedAt: latest.CompletedAt.Add(10 * time.Second), Source: SourcePanel}

	inside := Completion{TaskID: "fountain", CompletedAt: latest.CompletedAt.Add(3 * time.Second), Source: SourcePanel}

	shortWindow := CompletionPolicy{DuplicateWindow: 5 * time.Second}
	if !shortWindow.IsDuplicate(&latest, inside) {
		t.Error("a press 3 s later is recorded with a 5 s window, want a duplicate")
	}
	if shortWindow.IsDuplicate(&latest, next) {
		t.Error("a press 10 s later is a duplicate with a 5 s window, want recorded")
	}
}

// FR-021: only a completion less than 10 minutes old can be undone.
func TestCompletionPolicyCanUndo(t *testing.T) {
	done := time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)
	policy := NewCompletionPolicy()
	if policy.CanUndo(nil, done) {
		t.Error("CanUndo without a completion = true, want false")
	}
	for age, want := range map[time.Duration]bool{
		0:                  true,
		10*time.Minute - 1: true,
		10 * time.Minute:   false,
		24 * time.Hour:     false,
	} {
		if got := policy.CanUndo(&Completion{CompletedAt: done}, done.Add(age)); got != want {
			t.Errorf("CanUndo after %v = %v, want %v", age, got, want)
		}
	}
}
