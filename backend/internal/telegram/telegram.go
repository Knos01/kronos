// Package telegram sends messages to one Telegram chat through the Bot API
// (FR-011).
package telegram

import (
	"context"
	"encoding/json"
	"errors"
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

// Bot sends messages to one chat.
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
const maxAnswer = 64 * 1024

// Send delivers text to the chat, as plain text. ctx bounds the wait. Errors
// never hold the token or the chat ID, because they are logged.
func (b *Bot) Send(ctx context.Context, message notify.Message) error {
	form := url.Values{"chat_id": {b.chatID}, "text": {message.Text}}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost,
		b.baseURL+"/bot"+b.token+"/sendMessage", strings.NewReader(form.Encode()))
	if err != nil {
		// The parse error quotes the URL, and with it the token.
		return errors.New("send Telegram message: the bot token is malformed")
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// The transport, not an http.Client: a client follows redirects, which
	// would pass the token on to another server, and its errors quote the URL.
	response, err := http.DefaultTransport.RoundTrip(request)
	if err != nil {
		return fmt.Errorf("send Telegram message: %w", err)
	}
	defer response.Body.Close()

	var answer struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxAnswer)).Decode(&answer); err != nil {
		return fmt.Errorf("send Telegram message: unreadable answer with status %d", response.StatusCode)
	}
	if !answer.OK || response.StatusCode != http.StatusOK {
		return fmt.Errorf("send Telegram message: status %d: %s", response.StatusCode, answer.Description)
	}
	return nil
}
