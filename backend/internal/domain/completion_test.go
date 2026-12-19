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
