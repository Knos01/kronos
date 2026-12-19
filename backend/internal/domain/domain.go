package domain

import "time"

type TaskState string

const (
	UpToDate TaskState = "green"
	DueSoon  TaskState = "yellow"
	Overdue  TaskState = "red"
)

func StateAt(now, due time.Time, yellowThreshold time.Duration) TaskState { return "" }

type IntervalSchedule struct{ Interval time.Duration }

func (s IntervalSchedule) DueTime(lastCompletedAt, createdAt time.Time) time.Time { return time.Time{} }

const SourcePanel = "panel"

type Completion struct {
	TaskID      string
	CompletedAt time.Time
	Source      string
}

type CompletionPolicy struct{ DuplicateWindow time.Duration }

func NewCompletionPolicy() CompletionPolicy { return CompletionPolicy{} }

func (p CompletionPolicy) IsDuplicate(latest *Completion, next Completion) bool { return false }
