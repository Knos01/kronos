// Package icloud writes events to one iCloud calendar over CalDAV (FR-065).
package icloud

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/Knos01/kronos/backend/internal/agenda"
)

// serviceURL is where every iCloud account starts.
const serviceURL = "https://caldav.icloud.com/"

const (
	requestTimeout = 30 * time.Second
	maxAnswer      = 16 * 1024 * 1024 // a listing of a calendar with years of events
	extension      = ".ics"
)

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
func (c *Client) Names(ctx context.Context) ([]string, error) {
	c.calendar = nil // it can have been made again since the last listing
	calendar, err := c.find(ctx)
	if err != nil {
		return nil, err
	}
	entries, err := c.propfind(ctx, calendar, "1", "<d:getetag/>")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		target, err := calendar.Parse(entry.Href)
		if err != nil {
			return nil, errors.New("iCloud listed an event with an invalid address")
		}
		if name, isEvent := strings.CutSuffix(path.Base(target.Path), extension); isEvent {
			names = append(names, name)
		}
	}
	return names, nil
}

// Put writes event with an alert at its start.
func (c *Client) Put(ctx context.Context, event agenda.Event) error {
	calendar, err := c.find(ctx)
	if err != nil {
		return err
	}
	_, err = c.do(ctx, http.MethodPut, eventURL(calendar, event.Name()),
		http.Header{"Content-Type": {"text/calendar; charset=utf-8"}}, eventText(event, c.now()),
		http.StatusCreated, http.StatusNoContent, http.StatusOK)
	return err
}

// Delete removes the event called name, if it is there.
func (c *Client) Delete(ctx context.Context, name string) error {
	calendar, err := c.find(ctx)
	if err != nil {
		return err
	}
	_, err = c.do(ctx, http.MethodDelete, eventURL(calendar, name), nil, "",
		http.StatusNoContent, http.StatusOK, http.StatusNotFound)
	return err
}

// eventURL is the address of the event called name. The name is escaped, so it
// can never lead to the calendar itself or outside it.
func eventURL(calendar *url.URL, name string) *url.URL {
	return calendar.JoinPath(url.PathEscape(name + extension))
}

// find looks the calendar up by its name, the first time: from the service to
// the account, to its calendars.
func (c *Client) find(ctx context.Context) (*url.URL, error) {
	if c.calendar != nil {
		return c.calendar, nil
	}
	service, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, errors.New("the address of iCloud is invalid")
	}
	account, err := c.follow(ctx, service, "<d:current-user-principal/>", func(e entry) string { return e.Principal })
	if err != nil {
		return nil, err
	}
	home, err := c.follow(ctx, account, "<c:calendar-home-set/>", func(e entry) string { return e.Home })
	if err != nil {
		return nil, err
	}
	calendars, err := c.propfind(ctx, home, "1", "<d:displayname/><d:resourcetype/>")
	if err != nil {
		return nil, err
	}
	var found []string
	for _, calendar := range calendars {
		if calendar.IsCalendar != nil && calendar.DisplayName == c.name {
			found = append(found, calendar.Href)
		}
	}
	if len(found) != 1 {
		return nil, fmt.Errorf("iCloud has %d calendars with the name in KRONOS_ICLOUD_CALENDAR, want 1", len(found))
	}
	c.calendar, err = c.resolve(home, found[0])
	return c.calendar, err
}

// follow asks from for one property that holds an address.
func (c *Client) follow(ctx context.Context, from *url.URL, property string, address func(entry) string) (*url.URL, error) {
	entries, err := c.propfind(ctx, from, "0", property)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if address(entry) != "" {
			return c.resolve(from, address(entry))
		}
	}
	return nil, fmt.Errorf("iCloud did not answer with %s", property)
}

// resolve reads an address in an answer. It refuses one outside the service,
// because the password would go there.
func (c *Client) resolve(from *url.URL, address string) (*url.URL, error) {
	target, err := from.Parse(address)
	if err != nil || !sameService(c.baseURL, target.String()) {
		return nil, errors.New("iCloud answered with an address outside its service")
	}
	return target, nil
}

// sameService reports whether the password may go to target: the same host as
// service, or another one of its domain, such as p42-caldav.icloud.com.
func sameService(service, target string) bool {
	from, err := url.Parse(service)
	if err != nil {
		return false
	}
	to, err := url.Parse(target)
	if err != nil || to.Scheme != from.Scheme || port(to) != port(from) {
		return false
	}
	_, domain, _ := strings.Cut(from.Hostname(), ".")
	return to.Hostname() == from.Hostname() || strings.HasSuffix(to.Hostname(), "."+domain)
}

func port(address *url.URL) string {
	if address.Port() == "" && address.Scheme == "https" {
		return "443"
	}
	return address.Port()
}

// entry is one response of a PROPFIND, with the properties used here.
type entry struct {
	Href        string    `xml:"DAV: href"`
	Principal   string    `xml:"DAV: propstat>prop>current-user-principal>href"`
	Home        string    `xml:"propstat>prop>calendar-home-set>href"`
	DisplayName string    `xml:"DAV: propstat>prop>displayname"`
	IsCalendar  *struct{} `xml:"propstat>prop>resourcetype>calendar"`
}

func (c *Client) propfind(ctx context.Context, target *url.URL, depth, properties string) ([]entry, error) {
	answer, err := c.do(ctx, "PROPFIND", target, http.Header{"Depth": {depth}, "Content-Type": {"application/xml; charset=utf-8"}},
		`<?xml version="1.0" encoding="utf-8"?><d:propfind xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:caldav"><d:prop>`+properties+`</d:prop></d:propfind>`,
		http.StatusMultiStatus)
	if err != nil {
		return nil, err
	}
	var result struct {
		Entries []entry `xml:"DAV: response"`
	}
	if err := xml.Unmarshal(answer, &result); err != nil {
		return nil, errors.New("iCloud PROPFIND: unreadable answer")
	}
	return result.Entries, nil
}

// do sends one request and returns the answer if its status is one of wanted.
// Errors never hold the account, the password or an address, because they are
// logged.
func (c *Client) do(ctx context.Context, method string, target *url.URL, header http.Header, body string, wanted ...int) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, method, target.String(), strings.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("iCloud %s: invalid request", method)
	}
	if header != nil {
		request.Header = header
	}
	request.SetBasicAuth(c.username, c.password)
	// The transport, not an http.Client: a client follows redirects, which
	// could pass the password on to another server.
	response, err := http.DefaultTransport.RoundTrip(request)
	if err != nil {
		return nil, fmt.Errorf("iCloud %s: %w", method, err)
	}
	defer response.Body.Close()
	switch status := response.StatusCode; {
	case slices.Contains(wanted, status):
	case status == http.StatusUnauthorized:
		return nil, fmt.Errorf("iCloud %s: status %d: %w", method, status, agenda.ErrLogin)
	case status >= 400 && status < 500 && status != http.StatusTooManyRequests:
		return nil, fmt.Errorf("iCloud %s: status %d: %w", method, status, agenda.ErrRefused)
	default:
		return nil, fmt.Errorf("iCloud %s: status %d", method, status)
	}
	answer, err := io.ReadAll(io.LimitReader(response.Body, maxAnswer))
	if err != nil {
		return nil, fmt.Errorf("iCloud %s: read the answer: %w", method, err)
	}
	return answer, nil
}
