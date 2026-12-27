// Package googlecalendar writes events to one Google calendar, as a service
// account that the calendar is shared with (FR-065).
package googlecalendar

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/Knos01/kronos/backend/internal/agenda"
)

const (
	defaultTokenURL = "https://oauth2.googleapis.com/token"
	defaultAPIURL   = "https://www.googleapis.com/calendar/v3"

	requestTimeout = 30 * time.Second
	maxAnswer      = 16 * 1024 * 1024
	// eventLength is only how long the event looks in the calendar.
	eventLength = 30 * time.Minute
)

// Every event of Kronos has two private properties: one that all of them
// share, to list them and nothing else, and its name.
const (
	appProperty  = "kronosApp"
	appValue     = "kronos"
	nameProperty = "kronosName"
)

// Client writes to one calendar. It is not safe for use by several goroutines.
type Client struct {
	tokenURL   string
	apiURL     string
	calendarID string // private
	account    account
	now        func() time.Time

	token        string // secret; empty before the login
	tokenExpires time.Time
	// ids holds Google's IDs of our events, by name. There can be two for a
	// name, if the answer to a write was lost.
	ids map[string][]string
}

// NewClient returns a client for the calendar calendarID, with the JSON key of
// a service account. It does not contact Google.
func NewClient(key []byte, calendarID string, now func() time.Time) (*Client, error) {
	account, err := parseKey(key)
	if err != nil {
		return nil, err
	}
	return &Client{tokenURL: defaultTokenURL, apiURL: defaultAPIURL, calendarID: calendarID, account: account, now: now, ids: map[string][]string{}}, nil
}

// event is the part of a Google event that is used here.
type event struct {
	ID           string     `json:"id,omitempty"`
	Summary      string     `json:"summary,omitempty"`
	Start        eventTime  `json:"start"`
	End          eventTime  `json:"end"`
	Transparency string     `json:"transparency,omitempty"`
	Extended     properties `json:"extendedProperties"`
	Reminders    reminders  `json:"reminders"`
	// Creator is set by Google, not by us.
	Creator *person `json:"creator,omitempty"`
}

type person struct {
	Email string `json:"email"`
}

type eventTime struct {
	DateTime string `json:"dateTime,omitempty"`
}

type properties struct {
	Private map[string]string `json:"private"`
}

type reminders struct {
	UseDefault bool `json:"useDefault"`
}

// Names returns the names of the events that Kronos wrote.
func (c *Client) Names(ctx context.Context) ([]string, error) {
	ids := map[string][]string{}
	var names []string
	query := url.Values{"privateExtendedProperty": {appProperty + "=" + appValue}, "maxResults": {"2500"}}
	for {
		var page struct {
			Items []event `json:"items"`
			Next  string  `json:"nextPageToken"`
		}
		if err := c.call(ctx, http.MethodGet, "", query, nil, &page); err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			name := item.Extended.Private[nameProperty]
			if name == "" || item.ID == "" || !c.created(item) {
				continue
			}
			if len(ids[name]) == 0 {
				names = append(names, name)
			}
			ids[name] = append(ids[name], item.ID)
		}
		if page.Next == "" {
			c.ids = ids
			return names, nil
		}
		query.Set("pageToken", page.Next)
	}
}

// created reports whether Kronos wrote the event. A copy that a person made
// can keep our properties. Without a creator it counts as ours; otherwise it
// would be written again at every start.
func (c *Client) created(listed event) bool {
	return listed.Creator == nil || listed.Creator.Email == "" || strings.EqualFold(listed.Creator.Email, c.account.email)
}

// Put writes event. Each person's own settings decide how the phone alerts:
// Google does not let one account set the reminders of another.
func (c *Client) Put(ctx context.Context, wanted agenda.Event) error {
	written := event{
		Summary:      wanted.Title,
		Start:        eventTime{wanted.Start.UTC().Format(time.RFC3339)},
		End:          eventTime{wanted.Start.Add(eventLength).UTC().Format(time.RFC3339)},
		Transparency: "transparent", // a chore does not make anybody busy
		Extended:     properties{Private: map[string]string{appProperty: appValue, nameProperty: wanted.Name()}},
		Reminders:    reminders{UseDefault: true},
	}
	var answer event
	if err := c.call(ctx, http.MethodPost, "", url.Values{"sendUpdates": {"none"}}, written, &answer); err != nil {
		return err
	}
	if answer.ID == "" {
		return errors.New("Google Calendar POST: the answer has no event ID")
	}
	c.ids[wanted.Name()] = append(c.ids[wanted.Name()], answer.ID)
	return nil
}

// Delete removes the event called name, if it is there. It can delete only
// events that Names or Put have seen.
func (c *Client) Delete(ctx context.Context, name string) error {
	for _, id := range c.ids[name] {
		err := c.call(ctx, http.MethodDelete, "/"+url.PathEscape(id), url.Values{"sendUpdates": {"none"}}, nil, nil)
		if err != nil {
			return err
		}
	}
	delete(c.ids, name)
	return nil
}

// call sends one request about the calendar's events and decodes the answer
// into result, unless that is nil. An event to delete can already be gone.
func (c *Client) call(ctx context.Context, method, path string, query url.Values, body, result any) error {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	if err := c.login(ctx); err != nil {
		return err
	}
	var content io.Reader
	if body != nil {
		text, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("Google Calendar %s: write the request: %w", method, err)
		}
		content = bytes.NewReader(text)
	}
	target := c.apiURL + "/calendars/" + url.PathEscape(c.calendarID) + "/events" + path + "?" + query.Encode()
	request, err := http.NewRequestWithContext(ctx, method, target, content)
	if err != nil {
		return fmt.Errorf("Google Calendar %s: invalid request", method) // the error quotes the address
	}
	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Content-Type", "application/json; charset=utf-8")
	status, answer, err := send(request)
	if err != nil {
		return fmt.Errorf("Google Calendar %s: %w", method, err)
	}
	if method == http.MethodDelete && (status == http.StatusNotFound || status == http.StatusGone) {
		return nil
	}
	if status != http.StatusOK && status != http.StatusNoContent {
		return c.failure(method, status, answer)
	}
	if result == nil {
		return nil
	}
	if err := json.Unmarshal(answer, result); err != nil {
		return fmt.Errorf("Google Calendar %s: unreadable answer", method)
	}
	return nil
}

// failure names the status and Google's reason, such as notFound for a
// calendar that is not shared with the account.
func (c *Client) failure(method string, status int, answer []byte) error {
	if status == http.StatusUnauthorized {
		c.token = "" // the next call logs in again
	}
	var details struct {
		Error struct {
			Errors []struct {
				Reason string `json:"reason"`
			} `json:"errors"`
		} `json:"error"`
	}
	reason := ""
	if json.Unmarshal(answer, &details) == nil && len(details.Error.Errors) > 0 {
		reason = word(details.Error.Errors[0].Reason)
	}
	err := fmt.Errorf("Google Calendar %s: status %d %s", method, status, reason)
	// Too many requests, which Google also answers with 403, and a refused
	// login concern every request, not only this one.
	overLimit := status == http.StatusTooManyRequests || strings.HasSuffix(reason, "Exceeded")
	if status >= 400 && status < 500 && status != http.StatusUnauthorized && !overLimit {
		return fmt.Errorf("%w: %w", err, agenda.ErrRefused)
	}
	return err
}

var plainWord = regexp.MustCompile(`^[A-Za-z_]{1,40}$`)

// word returns text if it is one plain word, because errors are logged and
// must not hold private data.
func word(text string) string {
	if !plainWord.MatchString(text) {
		return "(no reason)"
	}
	return text
}

// send runs request and returns the status and the answer.
func send(request *http.Request) (int, []byte, error) {
	// The transport, not an http.Client: a client follows redirects, and its
	// errors quote the address, which holds the calendar's ID.
	response, err := http.DefaultTransport.RoundTrip(request)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()
	answer, err := io.ReadAll(io.LimitReader(response.Body, maxAnswer))
	return response.StatusCode, answer, err
}
