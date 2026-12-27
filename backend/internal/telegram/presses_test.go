package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/notify"
)

// pressAPI is a Bot API that hands out updates from the offset asked for, as
// the real one does, and records the answers to presses.
type pressAPI struct {
	mu       sync.Mutex
	updates  []string // the update with ID i+1
	failures int      // how many getUpdates calls fail first
	polls    []string // offset, timeout and allowed_updates of each getUpdates
	answers  []string // callback ID and text of each answer
	sent     []string // chat, text and buttons of each message sent
	failSend bool
	menus    []string // scope and commands of each menu
	failMenu bool
}

func (a *pressAPI) serve(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch strings.TrimPrefix(r.URL.Path, "/bot"+testToken) {
	case "/getUpdates":
		a.polls = append(a.polls, r.FormValue("offset")+" "+r.FormValue("timeout")+" "+r.FormValue("allowed_updates"))
		if a.failures > 0 {
			a.failures--
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		var offset int
		fmt.Sscan(r.FormValue("offset"), &offset)
		waiting := a.updates[min(max(offset-1, 0), len(a.updates)):]
		if len(waiting) == 0 {
			time.Sleep(5 * time.Millisecond) // instead of the long wait
		}
		fmt.Fprintf(w, `{"ok":true,"result":[%s]}`, strings.Join(waiting, ","))
	case "/answerCallbackQuery":
		a.answers = append(a.answers, r.FormValue("callback_query_id")+" "+r.FormValue("text"))
		io.WriteString(w, `{"ok":true,"result":true}`)
	case "/sendMessage":
		if a.failSend {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		a.sent = append(a.sent, r.FormValue("chat_id")+" "+r.FormValue("text")+" "+r.FormValue("reply_markup"))
		io.WriteString(w, `{"ok":true,"result":{}}`)
	case "/setMyCommands":
		if a.failMenu {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		a.menus = append(a.menus, r.FormValue("scope")+" "+r.FormValue("commands"))
		io.WriteString(w, `{"ok":true,"result":true}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

var statusAnswer = notify.Message{Text: "the status", Buttons: []notify.Button{{Label: "Done", Data: "done:a:1"}}}

// testCommands answers /stato with buttons and /raccolta without. /hidden has
// no description, so it is not listed.
var testCommands = notify.Commands{
	{Name: "/stato", Description: "every \"task\"", Answer: func(context.Context) notify.Message { return statusAnswer }},
	{Name: "/raccolta", Description: "the bins", Answer: func(context.Context) notify.Message { return notify.Message{Text: "the collections"} }},
	{Name: "/hidden", Answer: func(context.Context) notify.Message { return notify.Message{Text: "found"} }},
}

func textUpdate(id int, chat, text string) string {
	return fmt.Sprintf(`{"update_id":%d,"message":{"message_id":8,"from":{"id":1,"first_name":"Somebody"},"chat":{"id":%s},"text":%q}}`, id, chat, text)
}

func pressUpdate(id int, chat, data string) string {
	return fmt.Sprintf(`{"update_id":%d,"callback_query":{"id":"q%d","from":{"id":1,"first_name":"Somebody"},"message":{"message_id":7,"chat":{"id":%s}},"data":%q}}`, id, id, chat, data)
}

// listen runs Listen until the API has seen want answers and one more poll,
// and returns the data passed on and the log.
func listen(t *testing.T, api *pressAPI, want int) ([]string, string) {
	t.Helper()
	bot := startAPI(t, api.serve)
	bot.firstRetry = time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var logs bytes.Buffer
	var pressed []string
	done := make(chan struct{})
	go func() {
		defer close(done)
		bot.Listen(ctx, func(_ context.Context, data string) string {
			pressed = append(pressed, data)
			return "answer to " + data
		}, testCommands, slog.New(slog.NewJSONHandler(&logs, nil)))
	}()
	last := fmt.Sprint(len(api.updates) + 1)
	deadline := time.Now().Add(5 * time.Second)
	for {
		api.mu.Lock()
		finished := len(api.answers) >= want && len(api.polls) > 0 && strings.HasPrefix(api.polls[len(api.polls)-1], last+" ")
		api.mu.Unlock()
		if finished {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("answers = %q, polls = %q after 5 s", api.answers, api.polls)
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Listen did not stop with its context")
	}
	return pressed, logs.String()
}

func TestSendPutsEachButtonOnItsOwnRow(t *testing.T) {
	var markup string
	bot := startAPI(t, func(w http.ResponseWriter, r *http.Request) {
		markup = r.FormValue("reply_markup")
		io.WriteString(w, `{"ok":true,"result":{}}`)
	})
	message := notify.Message{Text: "hello", Buttons: []notify.Button{{Label: "Fatto: \"Carta\"", Data: "done:a:1"}, {Label: "Fatto: Vetro", Data: "done:b:2"}}}
	if err := bot.Send(context.Background(), message); err != nil {
		t.Fatal(err)
	}
	want := `{"inline_keyboard":[[{"text":"Fatto: \"Carta\"","callback_data":"done:a:1"}],[{"text":"Fatto: Vetro","callback_data":"done:b:2"}]]}`
	if markup != want {
		t.Errorf("reply_markup = %s, want %s", markup, want)
	}
	if err := bot.Send(context.Background(), notify.Message{Text: "hello"}); err != nil || markup != "" {
		t.Errorf("reply_markup without buttons = %q, %v, want none", markup, err)
	}
}

func TestListenPassesPressesOnAndAnswersThem(t *testing.T) {
	api := &pressAPI{updates: []string{pressUpdate(1, testChat, "one"), pressUpdate(2, testChat, "two")}}
	pressed, _ := listen(t, api, 2)
	if !slices.Equal(pressed, []string{"one", "two"}) {
		t.Errorf("pressed = %q, want each once, in order", pressed)
	}
	if want := []string{"q1 answer to one", "q2 answer to two"}; !slices.Equal(api.answers, want) {
		t.Errorf("answers = %q, want %q", api.answers, want)
	}
	// It asks only for what it handles, and waits on the server, not in a busy loop.
	if want := `0 50 ["callback_query","message"]`; api.polls[0] != want {
		t.Errorf("first poll = %q, want %q", api.polls[0], want)
	}
}

// Anybody can find a bot by its name and write to it.
func TestListenIgnoresOtherChats(t *testing.T) {
	api := &pressAPI{updates: []string{
		pressUpdate(1, "42", "stranger"),
		`{"update_id":2,"callback_query":{"id":"q2","data":"no message"}}`,
		`{"update_id":3}`,
		pressUpdate(4, testChat, "ours"),
	}}
	pressed, logs := listen(t, api, 1)
	if !slices.Equal(pressed, []string{"ours"}) || len(api.answers) != 1 {
		t.Errorf("pressed = %q, answers = %q, want only ours", pressed, api.answers)
	}
	if strings.Count(logs, `"msg":"telegram_press_rejected"`) != 2 {
		t.Errorf("logs = %s, want two telegram_press_rejected", logs)
	}
}

func TestListenTriesAgainAfterAFailure(t *testing.T) {
	api := &pressAPI{failures: 3, updates: []string{pressUpdate(1, testChat, "late")}}
	pressed, logs := listen(t, api, 1)
	if !slices.Equal(pressed, []string{"late"}) {
		t.Errorf("pressed = %q, want late", pressed)
	}
	if strings.Count(logs, `"msg":"telegram_poll_failed"`) != 3 {
		t.Errorf("logs = %s, want three telegram_poll_failed", logs)
	}
	assertNoSecrets(t, fmt.Errorf("%s", logs))
}

// The waits after failures are 30, 60 and 120 ms. Only the lower bound is
// checked, so a slow machine cannot fail the test.
func TestListenWaitsLongerAfterEachFailure(t *testing.T) {
	api := &pressAPI{failures: 3, updates: []string{pressUpdate(1, testChat, "late")}}
	bot := startAPI(t, api.serve)
	bot.firstRetry = 30 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	start := time.Now()
	var waited time.Duration
	bot.Listen(ctx, func(context.Context, string) string {
		waited = time.Since(start)
		cancel()
		return ""
	}, nil, slog.New(slog.DiscardHandler))
	if waited < 210*time.Millisecond {
		t.Errorf("the press came after %s, want at least 210ms", waited)
	}
}

// A press that waited while the backend was down is too old for an answer.
// It still counts, and the ones after it too.
func TestListenGoesOnWhenAnAnswerIsRefused(t *testing.T) {
	api := &pressAPI{updates: []string{pressUpdate(1, testChat, "old"), pressUpdate(2, testChat, "new")}}
	refuse := &pressAPI{updates: api.updates}
	bot := startAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("callback_query_id") == "q1" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "description": "Bad Request: query is too old"})
			return
		}
		refuse.serve(w, r)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var logs bytes.Buffer
	var pressed []string
	bot.Listen(ctx, func(_ context.Context, data string) string {
		pressed = append(pressed, data)
		if data == "new" {
			cancel()
		}
		return ""
	}, nil, slog.New(slog.NewJSONHandler(&logs, nil)))
	if !slices.Equal(pressed, []string{"old", "new"}) {
		t.Errorf("pressed = %q, want both", pressed)
	}
	if !strings.Contains(logs.String(), `"msg":"telegram_answer_failed"`) {
		t.Errorf("logs = %s, want telegram_answer_failed", logs.String())
	}
}

// A press in progress at shutdown is finished, not cut off. The next one is
// left at Telegram for the next start.
func TestListenLetsAPressFinishAtShutdown(t *testing.T) {
	api := &pressAPI{updates: []string{pressUpdate(1, testChat, "one"), pressUpdate(2, testChat, "two")}}
	bot := startAPI(t, api.serve)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stop := time.AfterFunc(5*time.Second, cancel)
	defer stop.Stop()
	var pressErr error
	handled, bounded := false, false
	bot.Listen(ctx, func(pressCtx context.Context, _ string) string {
		cancel()
		_, bounded = pressCtx.Deadline()
		handled, pressErr = true, pressCtx.Err()
		return "done"
	}, nil, slog.New(slog.DiscardHandler))
	if !handled || pressErr != nil || !bounded {
		t.Errorf("handled = %v, context error = %v, bounded = %v", handled, pressErr, bounded)
	}
	if !slices.Equal(api.answers, []string{"q1 done"}) {
		t.Errorf("answers = %q, want the press answered", api.answers)
	}
}

func TestListenAnswersTheCommands(t *testing.T) {
	api := &pressAPI{updates: []string{
		textUpdate(1, testChat, "/stato"),
		textUpdate(2, testChat, "/Stato@kronos_test_bot please"),
		textUpdate(3, testChat, "/start"),
		textUpdate(4, testChat, "what about /stato"),
		textUpdate(5, testChat, ""),
		textUpdate(6, "42", "/stato"),
		textUpdate(7, "42", "private words"),
		textUpdate(8, testChat, "/raccolta"),
	}}
	pressed, logs := listen(t, api, 0)
	answer := testChat + ` the status {"inline_keyboard":[[{"text":"Done","callback_data":"done:a:1"}]]}`
	if want := []string{answer, answer, testChat + " the collections "}; !slices.Equal(api.sent, want) {
		t.Errorf("sent = %q, want %q", api.sent, want)
	}
	if len(pressed) != 0 || len(api.answers) != 0 {
		t.Errorf("pressed = %q, answers = %q, want none", pressed, api.answers)
	}
	if strings.Count(logs, `"msg":"telegram_command_rejected"`) != 1 || strings.Contains(logs, "private words") {
		t.Errorf("logs = %s, want one telegram_command_rejected and no message text", logs)
	}
}

// A database or a Telegram that hangs must not stop the listener for good.
func TestACommandHasATimeLimit(t *testing.T) {
	previous := pressTimeout
	pressTimeout = 20 * time.Millisecond
	t.Cleanup(func() { pressTimeout = previous })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	bot := startAPI(t, func(_ http.ResponseWriter, r *http.Request) {
		r.ParseForm() // the server notices a closed connection only after the body
		<-r.Context().Done()
	})
	bounded := false
	var command update
	if err := json.Unmarshal([]byte(textUpdate(1, testChat, "/stato")), &command); err != nil {
		t.Fatal(err)
	}
	bot.handle(ctx, command, nil, notify.Commands{{Name: "/stato", Answer: func(readCtx context.Context) notify.Message {
		<-readCtx.Done()
		bounded = ctx.Err() == nil
		return statusAnswer
	}}}, slog.New(slog.DiscardHandler))
	if !bounded || ctx.Err() != nil {
		t.Errorf("read bounded = %v, send bounded = %v", bounded, ctx.Err() == nil)
	}
}

// Telegram shows the menu when somebody types a slash, only in this chat.
func TestListenPublishesTheMenuOfCommands(t *testing.T) {
	api := &pressAPI{updates: []string{textUpdate(1, testChat, "hello")}}
	_, logs := listen(t, api, 0)
	want := `{"chat_id":"` + testChat + `","type":"chat"} [{"command":"stato","description":"every \"task\""},{"command":"raccolta","description":"the bins"}]`
	if !slices.Equal(api.menus, []string{want}) {
		t.Errorf("menus = %q, want %q", api.menus, want)
	}
	if strings.Contains(logs, "failed") {
		t.Errorf("logs = %s", logs)
	}
}

// Without the menu the commands still work.
func TestListenGoesOnWithoutTheMenu(t *testing.T) {
	api := &pressAPI{failMenu: true, updates: []string{textUpdate(1, testChat, "/hidden")}}
	_, logs := listen(t, api, 0)
	if !slices.Equal(api.sent, []string{testChat + " found "}) || !strings.Contains(logs, `"msg":"telegram_menu_failed"`) {
		t.Errorf("sent = %q, logs = %s", api.sent, logs)
	}
	assertNoSecrets(t, fmt.Errorf("%s", logs))
}

func TestListenGoesOnWhenAnAnswerToACommandIsNotSent(t *testing.T) {
	api := &pressAPI{failSend: true, updates: []string{textUpdate(1, testChat, "/stato"), pressUpdate(2, testChat, "next")}}
	pressed, logs := listen(t, api, 1)
	if !slices.Equal(pressed, []string{"next"}) || !strings.Contains(logs, `"msg":"telegram_command_failed"`) {
		t.Errorf("pressed = %q, logs = %s", pressed, logs)
	}
	assertNoSecrets(t, fmt.Errorf("%s", logs))
}
