package domain

import "testing"

func TestValidTaskID(t *testing.T) {
	tests := []struct {
		id   string
		want bool
	}{
		{"fountain", true},
		{"collect-plastica-2", true},
		{"", false},
		{"Fountain", false},
		{"fountain_1", false},
		{"fountain/done", false},
		{"fountain ", false},
	}
	for _, tt := range tests {
		if got := ValidTaskID(tt.id); got != tt.want {
			t.Errorf("ValidTaskID(%q) = %v, want %v", tt.id, got, tt.want)
		}
	}
}
