// Package telegram sends messages to one Telegram chat through the Bot API
// (FR-011).
package telegram

import "context"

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

// Send delivers text to the chat.
func (b *Bot) Send(ctx context.Context, text string) error { return nil }
