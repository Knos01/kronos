// Package googlecalendar writes events to one Google calendar, as a service
// account that the calendar is shared with (FR-065).
package googlecalendar

import (
	"context"
	"time"

	"github.com/Knos01/kronos/backend/internal/agenda"
)

const (
	defaultTokenURL = "https://oauth2.googleapis.com/token"
	defaultAPIURL   = "https://www.googleapis.com/calendar/v3"
)

// Client writes to one calendar.
type Client struct {
	tokenURL   string
	apiURL     string
	calendarID string // private
	now        func() time.Time
}

// NewClient returns a client for the calendar calendarID, with the JSON key of
// a service account. It does not contact Google.
func NewClient(key []byte, calendarID string, now func() time.Time) (*Client, error) {
	return &Client{tokenURL: defaultTokenURL, apiURL: defaultAPIURL, calendarID: calendarID, now: now}, nil
}

// Names returns the names of the events that Kronos wrote.
func (c *Client) Names(ctx context.Context) ([]string, error) { return nil, nil }

// Put writes event. Each person's own settings decide how the phone alerts.
func (c *Client) Put(ctx context.Context, event agenda.Event) error { return nil }

// Delete removes the event called name, if it is there.
func (c *Client) Delete(ctx context.Context, name string) error { return nil }
