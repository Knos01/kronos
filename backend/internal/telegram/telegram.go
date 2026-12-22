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
)

// apiURL is the public Bot API.
const apiURL = "https://api.telegram.org"

// Bot sends messages to one chat.
type Bot struct {
	baseURL string
	token   string // secret
	chatID  string // private
}

// NewBot returns a bot that writes to the chat chatID. It does not contact
// Telegram.
func NewBot(token, chatID string) *Bot {
	return &Bot{baseURL: apiURL, token: token, chatID: chatID}
}

// maxAnswer bounds how much of an answer is read; a real one is far shorter.
const maxAnswer = 64 * 1024

// Send delivers text to the chat, as plain text. ctx bounds the wait. Errors
// never hold the token or the chat ID, because they are logged.
func (b *Bot) Send(ctx context.Context, text string) error {
	form := url.Values{"chat_id": {b.chatID}, "text": {text}}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost,
		b.baseURL+"/bot"+b.token+"/sendMessage", strings.NewReader(form.Encode()))
	if err != nil {
		// The parse error quotes the URL, and with it the token.
		return errors.New("send Telegram message: the bot token is malformed")
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		// A url.Error quotes the URL too; only its cause is safe to report.
		var urlError *url.Error
		if errors.As(err, &urlError) {
			err = urlError.Err
		}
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
	if !answer.OK {
		return fmt.Errorf("send Telegram message: status %d: %s", response.StatusCode, answer.Description)
	}
	return nil
}
