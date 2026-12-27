// Package telegram sends messages to one Telegram chat through the Bot API
// (FR-011), and receives the buttons pressed under them (FR-061) and the
// commands of the household (FR-062–FR-064).
package telegram

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Knos01/kronos/backend/internal/notify"
)

// apiURL is the public Bot API.
const apiURL = "https://api.telegram.org"

// Bot writes to one chat and listens to its buttons and commands.
type Bot struct {
	baseURL string
	token   string // secret
	chatID  string // private

	firstRetry time.Duration // after a failed poll; shorter in tests
}

// NewBot returns a bot that writes to the chat chatID. It does not contact
// Telegram.
func NewBot(token, chatID string) *Bot {
	return &Bot{baseURL: apiURL, token: token, chatID: chatID, firstRetry: time.Second}
}

// maxAnswer bounds how much of an answer is read; a real one is far shorter.
const maxAnswer = 1024 * 1024

// Send delivers the message to the chat, as plain text, with each button on
// its own row. ctx bounds the wait.
func (b *Bot) Send(ctx context.Context, message notify.Message) error {
	form := url.Values{"chat_id": {b.chatID}, "text": {message.Text}}
	if len(message.Buttons) > 0 {
		markup, err := keyboard(message.Buttons)
		if err != nil {
			return err
		}
		form.Set("reply_markup", markup)
	}
	return b.call(ctx, "sendMessage", form, nil)
}

// publishMenu tells Telegram which commands to show in the chat when somebody
// types a slash. Telegram keeps the menu until the next one.
func (b *Bot) publishMenu(ctx context.Context, commands notify.Commands) error {
	type entry struct {
		Command     string `json:"command"`
		Description string `json:"description"`
	}
	var entries []entry
	for _, command := range commands.Listed() {
		entries = append(entries, entry{Command: strings.TrimPrefix(command.Name, "/"), Description: command.Description})
	}
	menu, err := json.Marshal(entries)
	if err != nil {
		return fmt.Errorf("write Telegram menu: %w", err)
	}
	// Only this chat: anybody else who finds the bot sees no commands.
	scope, err := json.Marshal(map[string]string{"type": "chat", "chat_id": b.chatID})
	if err != nil {
		return fmt.Errorf("write Telegram menu: %w", err)
	}
	return b.call(ctx, "setMyCommands", url.Values{"scope": {string(scope)}, "commands": {string(menu)}}, nil)
}

// keyboard writes the buttons as the Bot API's inline keyboard.
func keyboard(buttons []notify.Button) (string, error) {
	type key struct {
		Text string `json:"text"`
		Data string `json:"callback_data"`
	}
	var rows [][]key
	for _, button := range buttons {
		rows = append(rows, []key{{Text: button.Label, Data: button.Data}})
	}
	markup, err := json.Marshal(map[string]any{"inline_keyboard": rows})
	if err != nil {
		return "", fmt.Errorf("write Telegram buttons: %w", err)
	}
	return string(markup), nil
}

// call runs one Bot API method and decodes its result into result, unless
// that is nil. Errors never hold the token or the chat ID, because they are
// logged.
func (b *Bot) call(ctx context.Context, method string, form url.Values, result any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost,
		b.baseURL+"/bot"+b.token+"/"+method, strings.NewReader(form.Encode()))
	if err != nil {
		// The parse error quotes the URL, and with it the token.
		return fmt.Errorf("Telegram %s: the bot token is malformed", method)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// The transport, not an http.Client: a client follows redirects, which
	// would pass the token on to another server, and its errors quote the URL.
	response, err := http.DefaultTransport.RoundTrip(request)
	if err != nil {
		return fmt.Errorf("Telegram %s: %w", method, err)
	}
	defer response.Body.Close()

	var answer struct {
		OK          bool            `json:"ok"`
		Description string          `json:"description"`
		Result      json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxAnswer)).Decode(&answer); err != nil {
		return fmt.Errorf("Telegram %s: unreadable answer with status %d", method, response.StatusCode)
	}
	if !answer.OK || response.StatusCode != http.StatusOK {
		return fmt.Errorf("Telegram %s: status %d: %s", method, response.StatusCode, answer.Description)
	}
	if result == nil {
		return nil
	}
	if err := json.Unmarshal(answer.Result, result); err != nil {
		return fmt.Errorf("Telegram %s: unexpected result: %w", method, err)
	}
	return nil
}
