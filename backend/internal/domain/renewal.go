package domain

import "time"

// RenewalNotice RED stub.
type RenewalNotice struct {
	ValidUntil Date
	DaysBefore int
}

// RenewalOwed RED stub.
func (p NotificationPolicy) RenewalOwed(validUntil Date, now time.Time, sent []RenewalNotice) []RenewalNotice {
	return nil
}
