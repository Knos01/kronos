package mqtt

import "testing"

func TestTaskIDFromDoneTopic(t *testing.T) {
	tests := []struct {
		name   string
		topic  string
		wantID string
		wantOK bool
	}{
		{"a done topic gives its task ID", "home/task/fountain/done", "fountain", true},
		{"task IDs may contain digits and hyphens", "home/task/collect-plastica-2/done", "collect-plastica-2", true},
		{"upper-case letters are not a task ID", "home/task/Fountain/done", "", false},
		{"underscores are not a task ID", "home/task/fountain_1/done", "", false},
		{"an empty task ID is malformed", "home/task//done", "", false},
		{"an undo topic is not a done topic", "home/task/fountain/undo", "", false},
		{"a state topic is not a done topic", "home/task/fountain/state", "", false},
		{"an extra level is malformed", "home/task/fountain/extra/done", "", false},
		{"another prefix is malformed", "office/task/fountain/done", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotID, gotOK := TaskIDFromDoneTopic(tt.topic)
			if gotID != tt.wantID || gotOK != tt.wantOK {
				t.Errorf("TaskIDFromDoneTopic(%q) = (%q, %v), want (%q, %v)", tt.topic, gotID, gotOK, tt.wantID, tt.wantOK)
			}
		})
	}
}
