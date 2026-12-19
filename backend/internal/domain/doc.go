// Package domain holds the chore rules: task state, due times and completion.
// It does no I/O and never reads the clock; callers pass the current time,
// so the rules are tested with fixed instants (AD-009).
package domain
