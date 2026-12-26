package telegram

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/notify"
)

// Made-up values: the real ones are secrets of the owner.
const (
	testToken = "123456:test-token"
	testChat  = "-1000000000001"
)

// startAPI is a local HTTP server that stands in for the Bot API. The real
// bot is checked by hand (OD-013).
func startAPI(t *testing.T, handler http.HandlerFunc) *Bot {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	bot := NewBot(testToken, testChat)
	bot.baseURL = server.URL
	return bot
}

func assertNoSecrets(t *testing.T, err error) {
	t.Helper()
	if strings.Contains(err.Error(), "test-token") || strings.Contains(err.Error(), testChat) {
		t.Errorf("error %q holds the token or the chat ID, and errors are logged", err)
	}
}

func TestSendPostsTheTextToTheChat(t *testing.T) {
	var method, path, chat, text string
	bot := startAPI(t, func(w http.ResponseWriter, r *http.Request) {
		method, path, chat, text = r.Method, r.URL.Path, r.FormValue("chat_id"), r.FormValue("text")
		io.WriteString(w, `{"ok":true,"result":{}}`)
	})
	const message = "Raccolta di domani:\n- Paper & cardboard"
	if err := bot.Send(context.Background(), notify.Message{Text: message}); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if method != "POST" || path != "/bot"+testToken+"/sendMessage" || chat != testChat || text != message {
		t.Errorf("got %s %s chat %q text %q", method, path, chat, text)
	}
}

func TestSendReportsWhatTelegramRefused(t *testing.T) {
	tests := []struct {
		name, body string
		status     int
		want       string
	}{
		{"a wrong token", `{"ok":false,"error_code":401,"description":"Unauthorized"}`, 401, "Unauthorized"},
		{"an unknown chat", `{"ok":false,"error_code":400,"description":"Bad Request: chat not found"}`, 400, "chat not found"},
		{"a refusal with status 200", `{"ok":false,"description":"refused"}`, 200, "refused"},
		{"an answer that is not JSON", `<html>bad gateway</html>`, 502, "502"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot := startAPI(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			})
			err := bot.Send(context.Background(), notify.Message{Text: "hello"})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Send = %v, want an error with %q", err, tt.want)
			}
			assertNoSecrets(t, err)
		})
	}
}

// The token is part of the URL, and Go's HTTP errors quote the URL.
func TestSendKeepsTheTokenOutOfNetworkErrors(t *testing.T) {
	t.Run("nothing listens", func(t *testing.T) {
		bot := NewBot(testToken, testChat)
		bot.baseURL = "http://127.0.0.1:1"
		err := bot.Send(context.Background(), notify.Message{Text: "hello"})
		if err == nil {
			t.Fatal("Send without a server succeeded")
		}
		assertNoSecrets(t, err)
	})
	t.Run("no answer in time", func(t *testing.T) {
		// The server gives up after 5 s, so a Send that ignores ctx fails
		// the check below instead of hanging the test.
		release := make(chan struct{})
		bot := startAPI(t, func(http.ResponseWriter, *http.Request) {
			select {
			case <-release:
			case <-time.After(5 * time.Second):
			}
		})
		defer close(release)
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		err := bot.Send(ctx, notify.Message{Text: "hello"})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Send = %v, want the expired time limit", err)
		}
		assertNoSecrets(t, err)
	})
	t.Run("a malformed token", func(t *testing.T) {
		bot := NewBot("test-token\n", testChat)
		err := bot.Send(context.Background(), notify.Message{Text: "hello"})
		if err == nil {
			t.Fatal("Send with a malformed token succeeded")
		}
		assertNoSecrets(t, err)
	})
}

// A redirect would hand the token (in the Referer header) and the chat ID to
// another server, or count its answer as a delivery. The Bot API has none.
func TestSendNeverFollowsARedirect(t *testing.T) {
	called := false
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		io.WriteString(w, `{"ok":true}`)
	}))
	defer other.Close()
	tests := []struct {
		name     string
		status   int
		location func(r *http.Request) string
	}{
		{"302 to another server", 302, func(*http.Request) string { return other.URL }},
		{"307 to another server", 307, func(*http.Request) string { return other.URL }},
		{"307 to an address that cannot be parsed", 307, func(r *http.Request) string { return "http://[bad" + r.URL.Path }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bot := startAPI(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Location", tt.location(r))
				w.WriteHeader(tt.status)
				io.WriteString(w, `{"ok":true}`)
			})
			err := bot.Send(context.Background(), notify.Message{Text: "hello"})
			if err == nil {
				t.Fatal("Send counted a redirect as a delivery")
			}
			assertNoSecrets(t, err)
		})
	}
	if called {
		t.Error("Send called the server it was redirected to")
	}
}
