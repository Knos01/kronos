package telegram

import (
	"context"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Knos01/kronos/backend/internal/notify"
)

const (
	// pollWait is how long Telegram holds a request open while nothing
	// happens, so a press arrives at once without asking all the time.
	pollWait = 50 * time.Second
	// pollTimeout bounds the whole request, for a connection that died.
	pollTimeout = pollWait + 10*time.Second
	// pollLimit keeps an answer well under maxAnswer.
	pollLimit = 10
	// maxPollRetry bounds the wait after failed polls, which doubles each time.
	maxPollRetry = time.Minute
)

// pressTimeout bounds the handling of one press or command, and then its
// answer. It is a variable only so a test can shorten it.
var pressTimeout = 10 * time.Second

// statusCommand asks for the state of the tasks. In a group Telegram can add
// the bot's name to it, as in /stato@name.
const statusCommand = "/stato"

// chat is where a press or a message comes from.
type chat struct {
	ID int64 `json:"id"`
}

// update is the part of a Telegram update that a button press or a command
// uses.
type update struct {
	ID    int64 `json:"update_id"`
	Press *struct {
		ID      string `json:"id"`
		Data    string `json:"data"`
		Message struct {
			Chat chat `json:"chat"`
		} `json:"message"`
	} `json:"callback_query"`
	Message *struct {
		Chat chat   `json:"chat"`
		Text string `json:"text"`
	} `json:"message"`
}

// Listen passes the data of each button pressed in the chat to press, one at
// a time, and shows the text it returns to who pressed. It answers the /stato
// command with the message from status, and ignores every other message. Any
// other chat is refused. It returns when ctx is cancelled, after the press or
// command in progress.
//
// Telegram keeps the presses made while nobody listens for up to a day. One
// can arrive twice if the backend stops right after it, so press must accept
// a repetition. Only one program at a time can listen for a bot.
func (b *Bot) Listen(ctx context.Context, press func(ctx context.Context, data string) string, status func(ctx context.Context) notify.Message, logger *slog.Logger) {
	var next int64 // the first update not handled yet; it confirms the earlier ones
	retry := b.firstRetry
	for ctx.Err() == nil {
		updates, err := b.poll(ctx, next)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			logger.Warn("telegram_poll_failed", "error", err)
			select {
			case <-ctx.Done():
			case <-time.After(retry):
			}
			retry = min(2*retry, maxPollRetry)
			continue
		}
		retry = b.firstRetry
		for _, update := range updates {
			if ctx.Err() != nil {
				return // not confirmed, so the next start gets it
			}
			b.handle(context.WithoutCancel(ctx), update, press, status, logger)
			next = update.ID + 1
		}
	}
}

// poll waits for updates from the update next on.
func (b *Bot) poll(ctx context.Context, next int64) ([]update, error) {
	ctx, cancel := context.WithTimeout(ctx, pollTimeout)
	defer cancel()
	var updates []update
	err := b.call(ctx, "getUpdates", url.Values{
		"offset":          {strconv.FormatInt(next, 10)},
		"timeout":         {strconv.Itoa(int(pollWait / time.Second))},
		"limit":           {strconv.Itoa(pollLimit)},
		"allowed_updates": {`["callback_query","message"]`},
	}, &updates)
	return updates, err
}

func (b *Bot) handle(ctx context.Context, update update, press func(ctx context.Context, data string) string, status func(ctx context.Context) notify.Message, logger *slog.Logger) {
	switch {
	case update.Press != nil:
		b.handlePress(ctx, update, press, logger)
	case update.Message != nil && isStatusCommand(update.Message.Text):
		b.handleStatus(ctx, update, status, logger)
	}
}

// isStatusCommand accepts any bot name after the command: the household's
// group has one bot.
func isStatusCommand(text string) bool {
	words := strings.Fields(text)
	if len(words) == 0 {
		return false
	}
	command, _, _ := strings.Cut(words[0], "@")
	return strings.EqualFold(command, statusCommand)
}

func (b *Bot) isHousehold(chat chat) bool {
	return strconv.FormatInt(chat.ID, 10) == b.chatID
}

func (b *Bot) handleStatus(ctx context.Context, update update, status func(ctx context.Context) notify.Message, logger *slog.Logger) {
	if !b.isHousehold(update.Message.Chat) {
		logger.Warn("telegram_command_rejected", "reason", "other_chat")
		return
	}
	readCtx, cancelRead := context.WithTimeout(ctx, pressTimeout)
	defer cancelRead()
	message := status(readCtx)

	sendCtx, cancelSend := context.WithTimeout(ctx, pressTimeout)
	defer cancelSend()
	if err := b.Send(sendCtx, message); err != nil {
		// Not tried again: whoever asked can ask again.
		logger.Warn("telegram_status_failed", "error", err)
		return
	}
	logger.Info("telegram_status_sent")
}

func (b *Bot) handlePress(ctx context.Context, update update, press func(ctx context.Context, data string) string, logger *slog.Logger) {
	if !b.isHousehold(update.Press.Message.Chat) {
		logger.Warn("telegram_press_rejected", "reason", "other_chat")
		return
	}
	pressCtx, cancelPress := context.WithTimeout(ctx, pressTimeout)
	defer cancelPress()
	text := press(pressCtx, update.Press.Data)

	answerCtx, cancelAnswer := context.WithTimeout(ctx, pressTimeout)
	defer cancelAnswer()
	err := b.call(answerCtx, "answerCallbackQuery", url.Values{"callback_query_id": {update.Press.ID}, "text": {text}}, nil)
	if err != nil {
		// Only the answer is lost, for example because the press waited
		// while the backend was down.
		logger.Warn("telegram_answer_failed", "error", err)
	}
}
