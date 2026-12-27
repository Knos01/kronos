// Package icloud writes events to one iCloud calendar over CalDAV (FR-065).
package icloud

import (
	"context"
	"net/url"
	"time"

	"github.com/Knos01/kronos/backend/internal/agenda"
)

// serviceURL is where every iCloud account starts.
const serviceURL = "https://caldav.icloud.com/"

// Client writes to the calendar called name of one account.
type Client struct {
	baseURL  string
	username string // private
	password string // secret, app-specific
	name     string
	now      func() time.Time

	calendar *url.URL // found at the first use
}

// NewClient returns a client. It does not contact iCloud.
func NewClient(username, password, name string, now func() time.Time) *Client {
	return &Client{baseURL: serviceURL, username: username, password: password, name: name, now: now}
}

// Names returns the names of the events in the calendar.
func (c *Client) Names(ctx context.Context) ([]string, error) { return nil, nil }

// Put writes event with an alert at its start.
func (c *Client) Put(ctx context.Context, event agenda.Event) error { return nil }

// Delete removes the event called name, if it is there.
func (c *Client) Delete(ctx context.Context, name string) error { return nil }

// sameService reports whether the password may go to target.
func sameService(service, target string) bool { return false }
