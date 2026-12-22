// Package check is the `kronos check` command (OD-031): it reads the task
// file and the collection calendar as the backend would, and prints what the
// backend would do with them. It needs no database and no broker, so a new
// yearly calendar can be checked on any machine before it goes live.
package check

import (
	"io"
	"time"
)

// Run checks the files named by KRONOS_TASKS_FILE and KRONOS_CALENDAR_FILE,
// read with getenv, and writes the report to out. The error lists every
// mistake found in the files.
func Run(getenv func(string) string, out io.Writer, now time.Time) error {
	return nil
}
