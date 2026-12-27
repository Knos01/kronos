package icloud

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/agenda"
)

const (
	testUser     = "somebody@example.com"
	testPassword = "abcd-efgh-ijkl-mnop"
)

// service answers like iCloud: the principal, the calendar home, the
// calendars, and the events of the shared one.
type service struct {
	home     string // where the home is said to be
	events   map[string]string
	status   int // forced on every request, if set
	requests []string
}

func multistatus(responses string) string {
	return `<?xml version="1.0"?><d:multistatus xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:caldav">` + responses + `</d:multistatus>`
}

func response(href, properties string) string {
	return `<d:response><d:href>` + href + `</d:href><d:propstat><d:prop>` + properties + `</d:prop><d:status>HTTP/1.1 200 OK</d:status></d:propstat></d:response>`
}

func (s *service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.requests = append(s.requests, r.Method+" "+r.URL.Path+" "+r.Header.Get("Depth"))
	if user, password, _ := r.BasicAuth(); user != testUser || password != testPassword {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if s.status != 0 {
		w.Header().Set("Location", "/elsewhere")
		w.WriteHeader(s.status)
		return
	}
	body, _ := io.ReadAll(r.Body)
	name, isEvent := strings.CutPrefix(r.URL.Path, "/1/calendars/casa/")
	const calendarType = `<d:resourcetype><d:collection/><c:calendar/></d:resourcetype>`
	switch {
	case r.Method == "PROPFIND" && r.URL.Path == "/":
		s.answer(w, response("/", `<d:current-user-principal><d:href>/1/principal/</d:href></d:current-user-principal>`))
	case r.Method == "PROPFIND" && r.URL.Path == "/1/principal/":
		s.answer(w, response("/1/principal/", `<c:calendar-home-set><d:href>`+s.home+`</d:href></c:calendar-home-set>`))
	case r.Method == "PROPFIND" && r.URL.Path == "/1/calendars/":
		s.answer(w, response("/1/calendars/", `<d:resourcetype><d:collection/></d:resourcetype><d:displayname>Casa</d:displayname>`)+
			response("/1/calendars/work/", calendarType+`<d:displayname>Work</d:displayname>`)+
			response("/1/calendars/casa/", calendarType+`<d:displayname>Casa</d:displayname>`)+
			response("/1/calendars/twin1/", calendarType+`<d:displayname>Twin</d:displayname>`)+
			response("/1/calendars/twin2/", calendarType+`<d:displayname>Twin</d:displayname>`))
	case r.Method == "PROPFIND" && r.URL.Path == "/1/calendars/casa/":
		answer := response("/1/calendars/casa/", "")
		for name := range s.events {
			answer += response("/1/calendars/casa/"+name, "")
		}
		s.answer(w, answer)
	case r.Method == http.MethodPut && isEvent:
		if r.Header.Get("Content-Type") != "text/calendar; charset=utf-8" {
			w.WriteHeader(http.StatusUnsupportedMediaType)
			return
		}
		s.events[name] = string(body)
		w.WriteHeader(http.StatusCreated)
	case r.Method == http.MethodDelete && isEvent && s.events[name] != "":
		delete(s.events, name)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (s *service) answer(w http.ResponseWriter, responses string) {
	w.WriteHeader(http.StatusMultiStatus)
	io.WriteString(w, multistatus(responses))
}

func start(t *testing.T, name string) (*service, *Client) {
	t.Helper()
	s := &service{home: "/1/calendars/", events: map[string]string{}}
	server := httptest.NewServer(s)
	t.Cleanup(server.Close)
	client := NewClient(testUser, testPassword, name, func() time.Time { return time.Date(2027, 1, 2, 8, 0, 0, 0, time.UTC) })
	client.baseURL = server.URL + "/"
	return s, client
}

// assertPrivate: errors are logged.
func assertPrivate(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("no error")
	}
	if strings.Contains(err.Error(), testPassword) || strings.Contains(err.Error(), testUser) || strings.Contains(err.Error(), "/1/") {
		t.Errorf("the error shows private data: %v", err)
	}
}

func TestEventsAreWrittenListedAndDeleted(t *testing.T) {
	s, client := start(t, "Casa")
	ctx := context.Background()
	s.events["dentist.ics"] = "BEGIN:VCALENDAR"
	event := agenda.Event{TaskID: "glass", Title: "Portare fuori: vetro, carta; e\\o plastica\nsubito", Start: time.Date(2027, 1, 4, 19, 0, 0, 0, time.FixedZone("CET", 3600))}
	if err := client.Put(ctx, event); err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Kronos//Kronos//EN", "BEGIN:VEVENT", "UID:" + event.Name() + "-1798876800",
		"DTSTAMP:20270102T080000Z", "DTSTART:20270104T180000Z", "DTEND:20270104T183000Z",
		`SUMMARY:Portare fuori: vetro\, carta\; e\\o plastica\nsubito`, "TRANSP:TRANSPARENT",
		"BEGIN:VALARM", "ACTION:DISPLAY", "DESCRIPTION:Kronos", "TRIGGER:PT0S", "END:VALARM", "END:VEVENT", "END:VCALENDAR", "",
	}, "\r\n")
	if got := s.events[event.Name()+".ics"]; got != want {
		t.Errorf("event =\n%s\nwant\n%s", got, want)
	}
	names, err := client.Names(ctx)
	slices.Sort(names)
	if err != nil || !slices.Equal(names, []string{"dentist", event.Name()}) {
		t.Errorf("names = %q, %v", names, err)
	}
	for range 2 { // the second time it is already gone
		if err := client.Delete(ctx, event.Name()); err != nil {
			t.Error(err)
		}
	}
	if len(s.events) != 1 {
		t.Errorf("events = %v, want only the dentist", s.events)
	}
	// The calendar is looked up at the first use and again for a new listing.
	if found := strings.Count(strings.Join(s.requests, "\n"), "PROPFIND / "); found != 2 {
		t.Errorf("lookups = %d, want 2", found)
	}
}

// A name must never lead to the calendar itself or to something outside it.
func TestANameStaysInsideTheCalendar(t *testing.T) {
	s, client := start(t, "Casa")
	for _, name := range []string{"kronos-100%", "..", "../work/x", "", "a/b", "a?b"} {
		if err := client.Delete(context.Background(), name); err != nil {
			t.Errorf("Delete(%q) = %v", name, err)
		}
	}
	for _, request := range s.requests {
		if target, isDelete := strings.CutPrefix(request, "DELETE "); isDelete &&
			(!strings.HasPrefix(target, "/1/calendars/casa/") || !strings.HasSuffix(strings.TrimSpace(target), ".ics")) {
			t.Errorf("deleted %q", target)
		}
	}
}

// RFC 5545 limits a line to 75 bytes. A letter must not be cut in half.
func TestALongTitleIsFolded(t *testing.T) {
	s, client := start(t, "Casa")
	event := agenda.Event{TaskID: "a", Title: strings.Repeat("perché ", 30), Start: time.Unix(0, 0)}
	if err := client.Put(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	text := s.events[event.Name()+".ics"]
	for _, line := range strings.Split(text, "\r\n") {
		if len(line) > 75 || strings.ToValidUTF8(line, "?") != line {
			t.Errorf("line of %d bytes: %q", len(line), line)
		}
	}
	if !strings.Contains(strings.ReplaceAll(text, "\r\n ", ""), "SUMMARY:"+event.Title) {
		t.Errorf("event = %s", text)
	}
}

func TestTheCalendarMustExistOnce(t *testing.T) {
	for _, name := range []string{"Missing", "Twin"} {
		_, client := start(t, name)
		_, err := client.Names(context.Background())
		assertPrivate(t, err)
	}
}

func TestARefusedLoginIsRecognised(t *testing.T) {
	s, client := start(t, "Casa")
	s.status = http.StatusUnauthorized
	_, err := client.Names(context.Background())
	assertPrivate(t, err)
	if !errors.Is(err, agenda.ErrLogin) || errors.Is(err, agenda.ErrRefused) {
		t.Errorf("err = %v, want ErrLogin", err)
	}
}

func TestOtherFailuresAreNotALoginProblem(t *testing.T) {
	// CalDAV answers 403 also when it does not accept one event.
	for status, refused := range map[int]bool{
		http.StatusForbidden: true, http.StatusPreconditionFailed: true, http.StatusTooManyRequests: false,
		http.StatusFound: false, http.StatusInternalServerError: false, http.StatusOK: false,
	} {
		s, client := start(t, "Casa")
		s.status = status
		_, err := client.Names(context.Background())
		assertPrivate(t, err)
		if errors.Is(err, agenda.ErrLogin) || errors.Is(err, agenda.ErrRefused) != refused {
			t.Errorf("status %d = %v, want refused %v", status, err, refused)
		}
	}
}

// The answer names the server of the calendars. The password goes there, so it
// must belong to the same service.
func TestThePasswordStaysWithTheService(t *testing.T) {
	asked := 0
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { asked++ }))
	defer other.Close()
	s, client := start(t, "Casa")
	s.home = other.URL + "/1/calendars/"
	_, err := client.Names(context.Background())
	assertPrivate(t, err)
	if asked != 0 {
		t.Error("the other server was asked")
	}
	for target, want := range map[string]bool{
		"https://p42-caldav.icloud.com:443/1/": true,
		"https://caldav.icloud.com/1/":         true,
		"http://p42-caldav.icloud.com/1/":      false,
		"https://icloud.com.example.org/1/":    false,
		"https://evilicloud.com/1/":            false,
	} {
		if got := sameService(serviceURL, target); got != want {
			t.Errorf("sameService(%s) = %v, want %v", target, got, want)
		}
	}
}

func TestAnUnreachableServiceIsReported(t *testing.T) {
	_, client := start(t, "Casa")
	client.baseURL = "http://127.0.0.1:1/"
	_, err := client.Names(context.Background())
	assertPrivate(t, err)
}
