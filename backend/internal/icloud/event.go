package icloud

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Knos01/kronos/backend/internal/agenda"
)

// eventLength is only how long the event looks in the calendar.
const eventLength = 30 * time.Minute

// maxLine is the longest line that RFC 5545 allows, in bytes.
const maxLine = 75

// utcTime is a time in UTC, so the event needs no time zone rules.
const utcTime = "20060102T150405Z"

var textEscaper = strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r", "", "\n", `\n`)

// eventText writes event in the iCalendar format (RFC 5545), with an alert at
// its start. It does not mark the person as busy.
func eventText(event agenda.Event, now time.Time) string {
	lines := []string{
		"BEGIN:VCALENDAR",
		"VERSION:2.0",
		"PRODID:-//Kronos//Kronos//EN",
		"BEGIN:VEVENT",
		// New each time: iCloud can refuse a UID that it has seen before.
		"UID:" + event.Name() + "-" + strconv.FormatInt(now.Unix(), 10),
		"DTSTAMP:" + now.UTC().Format(utcTime),
		"DTSTART:" + event.Start.UTC().Format(utcTime),
		"DTEND:" + event.Start.Add(eventLength).UTC().Format(utcTime),
		"SUMMARY:" + textEscaper.Replace(event.Title),
		"TRANSP:TRANSPARENT",
		"BEGIN:VALARM",
		"ACTION:DISPLAY",
		"DESCRIPTION:Kronos",
		"TRIGGER:PT0S",
		"END:VALARM",
		"END:VEVENT",
		"END:VCALENDAR",
	}
	var text strings.Builder
	for _, line := range lines {
		text.WriteString(fold(line) + "\r\n")
	}
	return text.String()
}

// fold splits a long line: each further part starts with a space, which the
// reader removes.
func fold(line string) string {
	var folded strings.Builder
	length := 0
	for _, letter := range line {
		if length+utf8.RuneLen(letter) > maxLine {
			folded.WriteString("\r\n ")
			length = 1
		}
		folded.WriteRune(letter)
		length += utf8.RuneLen(letter)
	}
	return folded.String()
}
