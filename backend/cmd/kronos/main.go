// Command kronos is the Kronos backend. It reads its settings and task file,
// brings the database schema up to date, stores the done events that panels
// publish over MQTT, and keeps each task's retained state on the broker
// current (AD-017). Notifications are added by later pull requests.
//
// `kronos check` only checks the task file and the collection calendar, and
// prints the next collections (OD-031).
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
	// The time zone rules are built in, so a minimal container needs no
	// time zone files for Europe/Rome.
	_ "time/tzdata"

	"github.com/Knos01/kronos/backend/internal/check"
	"github.com/Knos01/kronos/backend/internal/config"
	"github.com/Knos01/kronos/backend/internal/mqtt"
	"github.com/Knos01/kronos/backend/internal/notify"
	"github.com/Knos01/kronos/backend/internal/state"
	"github.com/Knos01/kronos/backend/internal/store"
	"github.com/Knos01/kronos/backend/internal/telegram"
)

// stateRefreshInterval is how often every state is recomputed, so a task
// turns yellow or red at most this long after the clock reaches the time.
const stateRefreshInterval = time.Minute

func main() {
	os.Exit(execute(os.Args[1:], os.Stdout, os.Stderr))
}

// execute runs the command that arguments name and returns the exit code. An
// unknown argument is refused, so a typo never starts the backend.
func execute(arguments []string, stdout, stderr io.Writer) int {
	switch {
	case len(arguments) == 0:
		return runBackend(stdout)
	case len(arguments) == 1 && arguments[0] == "check":
		if err := check.Run(os.Getenv, stdout, time.Now()); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	default:
		fmt.Fprintln(stderr, "usage: kronos [check]")
		return 2
	}
}

// runBackend runs the backend until it is told to stop, and returns the exit
// code.
func runBackend(stdout io.Writer) int {
	logger := slog.New(slog.NewJSONHandler(stdout, nil))

	// Stop on Ctrl+C locally and on SIGTERM from a service manager or container.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	settings, err := config.FromEnv(os.Getenv)
	if err == nil {
		err = run(ctx, logger, settings, services{now: time.Now, sender: newSender(settings)})
	}
	if err != nil {
		logger.Error("backend_failed", "error", err)
		return 1
	}
	return 0
}

// services are what run takes from outside the process, so tests can replace
// them.
type services struct {
	now    func() time.Time
	sender notify.Sender // nil when Telegram is not configured
}

// newSender returns the Telegram bot, or nil when it is not configured.
func newSender(settings config.Config) notify.Sender {
	if settings.TelegramToken == "" {
		return nil
	}
	return telegram.NewBot(settings.TelegramToken, settings.TelegramChatID)
}

// run holds the backend's lifetime: it returns when ctx is cancelled, or
// earlier with an error if start-up fails. It is separate from main so tests
// can drive it with their own context, logger, settings and services.
func run(ctx context.Context, logger *slog.Logger, settings config.Config, services services) error {
	logger.Info("backend_started")

	// The task and calendar files are checked first, so a mistake in them
	// stops the backend before it touches the database or the broker.
	tasks, err := config.LoadTasks(settings.TasksFile)
	if err != nil {
		return err
	}
	calendar, err := config.LoadCalendar(settings.CalendarFile, tasks)
	if err != nil {
		return err
	}

	if err := store.Migrate(ctx, settings.DatabaseURL); err != nil {
		return err
	}
	db, err := store.Open(ctx, settings.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.SyncTasks(ctx, tasks, services.now()); err != nil {
		return err
	}

	states := state.NewRefresher(db, db, calendar, services.now, logger)
	handler := mqtt.NewDoneHandler(db, services.now, logger, states.TaskChanged)
	// The subscriber gets a context that the shutdown signal does not cancel.
	// On Ctrl+C or SIGTERM ctx is cancelled before Close at the end of run;
	// an event handled in between would fail its database calls, yet Paho
	// would still acknowledge it, and the press would be lost. Each event
	// stays bounded by the subscriber's own handling timeout.
	subscriber, err := mqtt.Start(context.WithoutCancel(ctx), mqtt.Config{
		BrokerURL: settings.MQTTBroker,
		Username:  settings.MQTTUsername,
		Password:  settings.MQTTPassword,
		// The broker may have lost the retained states while the
		// connection was down.
		OnReconnect: states.Reconnected,
	}, handler.Handle, logger)
	if err != nil {
		return fmt.Errorf("start MQTT subscriber: %w", err)
	}
	// The state loop publishes through the subscriber's connection. It stops
	// with ctx, and run waits for it before closing the subscriber.
	refreshing := make(chan struct{})
	go func() {
		defer close(refreshing)
		states.Run(ctx, subscriber, stateRefreshInterval)
	}()

	logger.Info("backend_ready", "tasks", len(tasks))
	<-ctx.Done()
	<-refreshing
	// Closed here, not deferred: no event is handled after backend_stopped,
	// and none reaches the store after the deferred db.Close.
	subscriber.Close()
	logger.Info("backend_stopped")
	return nil
}
