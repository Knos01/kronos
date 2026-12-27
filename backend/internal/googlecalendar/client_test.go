package googlecalendar

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/agenda"
)

const (
	testAccount  = "kronos@project.iam.gserviceaccount.com"
	testCalendar = "private-id@group.calendar.google.com"
	testToken    = "secret-token"
)

var testKey = func() *rsa.PrivateKey {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return key
}()

// keyFile is the file that Google gives for a service account.
func keyFile(t *testing.T) []byte {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(testKey)
	if err != nil {
		t.Fatal(err)
	}
	file, err := json.Marshal(map[string]string{
		"type": "service_account", "client_email": testAccount, "private_key_id": "key-1",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
	})
	if err != nil {
		t.Fatal(err)
	}
	return file
}

// service answers like Google: the token, and the events of one calendar.
type service struct {
	t      *testing.T
	now    time.Time
	events []map[string]any
	logins int
	pages  int
	// status and reason are forced on every calendar request, if set.
	status int
	reason string
	// refuseLogin makes the token request fail.
	refuseLogin bool
}

func (s *service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/token" {
		s.login(w, r)
		return
	}
	id, ok := strings.CutPrefix(r.URL.EscapedPath(), "/calendars/private-id@group.calendar.google.com/events")
	if !ok || r.Header.Get("Authorization") != "Bearer "+testToken {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if s.status != 0 {
		w.Header().Set("Location", "/elsewhere")
		w.WriteHeader(s.status)
		fmt.Fprintf(w, `{"error":{"code":%d,"message":"private words","errors":[{"reason":%q}]}}`, s.status, s.reason)
		return
	}
	switch {
	case r.Method == http.MethodGet && id == "":
		s.list(w, r)
	case r.Method == http.MethodPost && id == "" && r.FormValue("sendUpdates") == "none":
		event := map[string]any{}
		if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
			s.t.Error(err)
		}
		event["id"] = fmt.Sprint("id", len(s.events))
		s.events = append(s.events, event)
		json.NewEncoder(w).Encode(event)
	case r.Method == http.MethodDelete && r.FormValue("sendUpdates") == "none":
		index := slices.IndexFunc(s.events, func(e map[string]any) bool { return "/"+e["id"].(string) == id })
		if index < 0 {
			w.WriteHeader(http.StatusGone)
			return
		}
		s.events = slices.Delete(s.events, index, index+1)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// login checks the signed request as Google does.
func (s *service) login(w http.ResponseWriter, r *http.Request) {
	s.logins++
	if s.refuseLogin {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"invalid_grant","error_description":"private words"}`)
		return
	}
	parts := strings.Split(r.FormValue("assertion"), ".")
	if r.FormValue("grant_type") != "urn:ietf:params:oauth:grant-type:jwt-bearer" || len(parts) != 3 {
		s.t.Errorf("token request = %v", r.Form)
		return
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	signature, _ := base64.RawURLEncoding.DecodeString(parts[2])
	if err := rsa.VerifyPKCS1v15(&testKey.PublicKey, crypto.SHA256, digest[:], signature); err != nil {
		s.t.Errorf("signature: %v", err)
	}
	header, _ := base64.RawURLEncoding.DecodeString(parts[0])
	if string(header) != `{"alg":"RS256","kid":"key-1","typ":"JWT"}` {
		s.t.Errorf("header = %s", header)
	}
	text, _ := base64.RawURLEncoding.DecodeString(parts[1])
	var claims struct {
		Iss, Scope, Aud string
		Iat, Exp        int64
	}
	if err := json.Unmarshal(text, &claims); err != nil || claims.Iss != testAccount ||
		claims.Scope != "https://www.googleapis.com/auth/calendar.events" || claims.Aud != defaultTokenURL ||
		claims.Iat != s.now.Unix() || claims.Exp != s.now.Unix()+3600 {
		s.t.Errorf("claims = %s, %v", text, err)
	}
	fmt.Fprintf(w, `{"access_token":%q,"expires_in":3600,"token_type":"Bearer"}`, testToken)
}

// list answers one event per page, and only the ones asked for.
func (s *service) list(w http.ResponseWriter, r *http.Request) {
	s.pages++
	property, value, _ := strings.Cut(r.FormValue("privateExtendedProperty"), "=")
	var found []map[string]any
	for _, event := range s.events {
		private, _ := event["extendedProperties"].(map[string]any)
		properties, _ := private["private"].(map[string]any)
		if properties[property] == value {
			found = append(found, event)
		}
	}
	page := 0
	fmt.Sscan(r.FormValue("pageToken"), &page)
	answer := map[string]any{"items": []any{}}
	if page < len(found) {
		answer["items"] = found[page : page+1]
	}
	if page+1 < len(found) {
		answer["nextPageToken"] = fmt.Sprint(page + 1)
	}
	json.NewEncoder(w).Encode(answer)
}

func start(t *testing.T) (*service, *Client) {
	t.Helper()
	s := &service{t: t, now: time.Date(2027, 1, 2, 8, 0, 0, 0, time.UTC)}
	// An appointment of the household.
	s.events = []map[string]any{{"id": "dentist", "summary": "Dentist"}}
	server := httptest.NewServer(s)
	t.Cleanup(server.Close)
	client, err := NewClient(keyFile(t), testCalendar, func() time.Time { return s.now })
	if err != nil {
		t.Fatal(err)
	}
	client.tokenURL, client.apiURL = server.URL+"/token", server.URL
	return s, client
}

func glassOn(day int) agenda.Event {
	return agenda.Event{TaskID: "glass", Title: `Fuori "il vetro"`, Start: time.Date(2027, 1, day, 19, 0, 0, 0, time.FixedZone("CET", 3600))}
}

// assertPrivate: errors are logged.
func assertPrivate(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("no error")
	}
	for _, private := range []string{testAccount, "private", testToken, "PRIVATE KEY"} {
		if strings.Contains(err.Error(), private) {
			t.Errorf("the error shows %q: %v", private, err)
		}
	}
}

func TestPutWritesTheEvent(t *testing.T) {
	s, client := start(t)
	if err := client.Put(context.Background(), glassOn(4)); err != nil {
		t.Fatal(err)
	}
	if len(s.events) != 2 {
		t.Fatalf("events = %v", s.events)
	}
	got, _ := json.Marshal(s.events[1])
	want := `{"end":{"dateTime":"2027-01-04T18:30:00Z"},"extendedProperties":{"private":{"kronosApp":"kronos","kronosName":"` + glassOn(4).Name() +
		`"}},"id":"id1","reminders":{"useDefault":true},"start":{"dateTime":"2027-01-04T18:00:00Z"},"summary":"Fuori \"il vetro\"","transparency":"transparent"}`
	if string(got) != want {
		t.Errorf("event =\n%s\nwant\n%s", got, want)
	}
}

func TestOnlyOurEventsAreListedAndDeleted(t *testing.T) {
	s, client := start(t)
	ctx := context.Background()
	for day := 4; day <= 6; day++ {
		if err := client.Put(ctx, glassOn(day)); err != nil {
			t.Fatal(err)
		}
	}
	// The answer to one write was lost, so the event is there twice.
	s.events = append(s.events, map[string]any{"id": "twice", "extendedProperties": s.events[1]["extendedProperties"]})
	names, err := client.Names(ctx)
	if want := []string{glassOn(4).Name(), glassOn(5).Name(), glassOn(6).Name()}; err != nil || !slices.Equal(names, want) || s.pages != 4 {
		t.Fatalf("names = %q, %v in %d pages, want %q in 4", names, err, s.pages, want)
	}
	for range 2 { // the second time it is already gone
		if err := client.Delete(ctx, glassOn(4).Name()); err != nil {
			t.Error(err)
		}
	}
	if err := client.Delete(ctx, "Dentist"); err != nil || len(s.events) != 3 || s.events[0]["id"] != "dentist" {
		t.Errorf("events = %v, %v, want the dentist and two of ours", s.events, err)
	}
	if s.logins != 1 {
		t.Errorf("logins = %d, want 1", s.logins)
	}
}

// A person can copy an event of Kronos and make an appointment of it. The copy
// can keep the hidden properties, but it has another creator.
func TestACopyMadeByAPersonIsLeftAlone(t *testing.T) {
	s, client := start(t)
	ctx := context.Background()
	if err := client.Put(ctx, glassOn(4)); err != nil {
		t.Fatal(err)
	}
	s.events[1]["creator"] = map[string]any{"email": testAccount}
	s.events = append(s.events, map[string]any{"id": "copy", "summary": "Dentist 2",
		"creator": map[string]any{"email": "somebody@example.com"}, "extendedProperties": s.events[1]["extendedProperties"]})
	if names, err := client.Names(ctx); err != nil || !slices.Equal(names, []string{glassOn(4).Name()}) {
		t.Errorf("names = %q, %v", names, err)
	}
	if err := client.Delete(ctx, glassOn(4).Name()); err != nil {
		t.Fatal(err)
	}
	if len(s.events) != 2 || s.events[1]["id"] != "copy" {
		t.Errorf("events = %v, want the dentist and the copy", s.events)
	}
}

// Somebody deleted the event on the phone.
func TestDeleteAcceptsAnEventThatIsGone(t *testing.T) {
	s, client := start(t)
	if err := client.Put(context.Background(), glassOn(4)); err != nil {
		t.Fatal(err)
	}
	s.events = nil
	if err := client.Delete(context.Background(), glassOn(4).Name()); err != nil {
		t.Error(err)
	}
}

func TestTheLoginIsRenewed(t *testing.T) {
	s, client := start(t)
	ctx := context.Background()
	client.Names(ctx)
	s.now = s.now.Add(56 * time.Minute)
	if _, err := client.Names(ctx); err != nil || s.logins != 2 {
		t.Errorf("after 56 minutes: %d logins, %v, want 2", s.logins, err)
	}
	s.status = http.StatusUnauthorized
	if _, err := client.Names(ctx); err == nil {
		t.Error("no error")
	}
	s.status = 0
	if _, err := client.Names(ctx); err != nil || s.logins != 3 {
		t.Errorf("after a refused token: %d logins, %v, want 3", s.logins, err)
	}
}

func TestFailuresAreNamedWithoutPrivateData(t *testing.T) {
	for _, test := range []struct {
		status  int
		reason  string
		refused bool
	}{
		{http.StatusNotFound, "notFound", true},
		{http.StatusForbidden, "accessNotConfigured", true},
		{http.StatusForbidden, "rateLimitExceeded", false},
		{http.StatusForbidden, "quotaExceeded", false},
		{http.StatusTooManyRequests, "rateLimitExceeded", false},
		{http.StatusInternalServerError, "backendError", false},
		{http.StatusFound, "moved", false},
	} {
		s, client := start(t)
		s.status, s.reason = test.status, test.reason
		err := client.Put(context.Background(), glassOn(4))
		assertPrivate(t, err)
		if errors.Is(err, agenda.ErrRefused) != test.refused || !strings.Contains(err.Error(), test.reason) {
			t.Errorf("status %d %s = %v, want refused %v", test.status, test.reason, err, test.refused)
		}
	}
	// A reason is a word, not a text that could hold anything.
	s, client := start(t)
	s.status, s.reason = http.StatusForbidden, "private-id@group.calendar.google.com"
	assertPrivate(t, client.Put(context.Background(), glassOn(4)))
}

func TestARefusedLoginIsNamed(t *testing.T) {
	s, client := start(t)
	s.refuseLogin = true
	_, err := client.Names(context.Background())
	assertPrivate(t, err)
	if !strings.Contains(err.Error(), "invalid_grant") {
		t.Errorf("err = %v, want the reason", err)
	}
}

func TestAnUnreachableServiceIsReported(t *testing.T) {
	_, client := start(t)
	client.tokenURL = "http://127.0.0.1:1/"
	_, err := client.Names(context.Background())
	assertPrivate(t, err)
}

func TestNewClientRefusesAWrongKeyFile(t *testing.T) {
	for _, key := range []string{"", "private words", `{}`, `{"client_email":"private","private_key":"private"}`, `{"private_key":"` + strings.ReplaceAll(string(keyFile(t)), `"`, "") + `"}`} {
		_, err := NewClient([]byte(key), testCalendar, time.Now)
		assertPrivate(t, err)
	}
}
