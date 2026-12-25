package telegram

import (
	"context"
	"log/slog"
)

// Listen passes the data of each button pressed in the chat to press.
func (b *Bot) Listen(ctx context.Context, press func(ctx context.Context, data string) string, logger *slog.Logger) {
}
