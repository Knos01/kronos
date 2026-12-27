// Command kronos is the Kronos backend. It reads its settings and task file,
// brings the database schema up to date, stores or undoes the completions
// that panels report over MQTT, keeps each task's retained state on the broker current,
// tells the household on Telegram about red tasks and a calendar that ends
// soon, stores the tasks marked done with the buttons there, answers the
// commands /stato, /raccolta and /aiuto (AD-017), and keeps the household's
// shared phone calendar up to date (AD-020).
//
// `kronos check` only checks the task file and the collection calendar, and
// prints the next collections (OD-031). `kronos healthcheck` asks the backend
// that runs in the same container whether it works (OD-030).
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	// The time zone rules are built in, so a minimal container needs no
	// time zone files for Europe/Rome.
	_ "time/tzdata"

	"github.com/Knos01/kronos/backend/internal/agenda"
	"github.com/Knos01/kronos/backend/internal/check"
	"github.com/Knos01/kronos/backend/internal/config"
	"github.com/Knos01/kronos/backend/internal/domain"
	"github.com/Knos01/kronos/backend/internal/googlecalendar"
	"github.com/Knos01/kronos/backend/internal/health"
	"github.com/Knos01/kronos/backend/internal/mqtt"
	"github.com/Knos01/kronos/backend/internal/notify"
	"github.com/Knos01/kronos/backend/internal/state"
	"github.com/Knos01/kronos/backend/internal/store"
	"github.com/Knos01/kronos/backend/internal/telegram"
)

// stateRefreshInterval is how often every state is recomputed, so a task
// turns yellow or red at most this long after the clock reaches the time.
const stateRefreshInterval = time.Minute

// notificationInterval is how often the notifier checks what is owed.
const notificationInterval = time.Minute

// sharedCalendarInterval is how often the shared calendar is compared with
// the tasks. It is asked only when something changes.
const sharedCalendarInterval = time.Minute

// householdTimeZone gives the reminder time and the quiet hours (FR-013).
const householdTimeZone = "Europe/Rome"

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
	case len(arguments) == 1 && arguments[0] == "healthcheck":
		if err := askHealth(os.Getenv("KRONOS_HEALTH_ADDRESS")); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	default:
		fmt.Fprintln(stderr, "usage: kronos [check | healthcheck]")
		return 2
	}
}

func askHealth(address string) error {
	if address == "" {
		return errors.New("KRONOS_HEALTH_ADDRESS is not set")
	}
	return health.Ask(context.Background(), address)
}

// runBackend runs the backend until it is told to stop, and returns the exit
// code.
func runBackend(stdout io.Writer) int {
	logger := slog.New(slog.NewJSONHandler(stdout, nil))

	// Stop on Ctrl+C locally and on SIGTERM from a service manager or container.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	settings, err := config.FromEnv(os.Getenv)
	var outside services
	if err == nil {
		outside, err = newServices(settings)
	}
	if err == nil {
		err = run(ctx, logger, settings, outside)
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
	now func() time.Time
	// Both are nil when Telegram is not configured.
	sender   notify.Sender
	listener chatListener
	// shared is nil without a shared phone calendar.
	shared agenda.Calendar
}

// chatListener reports what the household does in the chat, until ctx is
// cancelled: press returns the answer to show to who pressed a button, and
// commands the message to send for each command.
type chatListener interface {
	Listen(ctx context.Context, press func(ctx context.Context, data string) string, commands notify.Commands, logger *slog.Logger)
}

// newServices returns the real clock and, when they are configured, the
// Telegram bot and the shared calendar.
func newServices(settings config.Config) (services, error) {
	configured := services{now: time.Now}
	if settings.TelegramToken != "" {
		bot := telegram.NewBot(settings.TelegramToken, settings.TelegramChatID)
		configured.sender, configured.listener = bot, bot
	}
	if settings.GoogleKeyFile != "" {
		key, err := os.ReadFile(settings.GoogleKeyFile)
		if err != nil {
			return services{}, fmt.Errorf("read KRONOS_GOOGLE_KEY_FILE: %w", err)
		}
		client, err := googlecalendar.NewClient(key, settings.GoogleCalendarID, time.Now)
		if err != nil {
			return services{}, err
		}
		configured.shared = client
	}
	return configured, nil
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

	household, err := time.LoadLocation(householdTimeZone)
	if err != nil {
		return fmt.Errorf("load the household's time zone: %w", err)
	}

	// Also before the database, so an address in use stops the start. Until
	// everything runs, nothing answers and the backend counts as unhealthy.
	var healthListener net.Listener
	if settings.HealthAddress != "" {
		healthListener, err = net.Listen("tcp", settings.HealthAddress)
		if err != nil {
			return fmt.Errorf("open KRONOS_HEALTH_ADDRESS: %w", err)
		}
		defer healthListener.Close()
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
	done := mqtt.NewDoneHandler(db, services.now, logger, states.TaskChanged)
	undo := mqtt.NewUndoHandler(db, services.now, logger, states.TaskChanged)
	// One event at a time, whether it comes from the panel or from the chat:
	// each one reads the latest completion and then writes.
	var events sync.Mutex
	handlePanel := mqtt.HandleEvents(done.Handle, undo.Handle)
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
	}, func(ctx context.Context, topic string) {
		events.Lock()
		defer events.Unlock()
		handlePanel(ctx, topic)
	}, logger)
	if err != nil {
		return fmt.Errorf("start MQTT subscriber: %w", err)
	}
	// The state loop publishes through the subscriber's connection. All loops
	// stop with ctx, and run waits for them before closing what they use.
	var loops sync.WaitGroup
	loops.Go(func() { states.Run(ctx, subscriber, stateRefreshInterval) })
	if services.sender != nil {
		notifier := notify.NewNotifier(db, db, services.sender, calendar, domain.HouseholdPolicy(household), services.now, logger)
		loops.Go(func() { notifier.Run(ctx, notificationInterval) })
	} else {
		logger.Warn("notifications_disabled", "reason", "Telegram is not configured")
	}

	if services.listener != nil {
		buttons := notify.NewButtonHandler(db, calendar, services.now, household, logger, states.TaskChanged)
		press := func(ctx context.Context, data string) string {
			events.Lock()
			defer events.Unlock()
			return buttons.Press(ctx, data)
		}
		commands := notify.Commands{
			{
				Name:        "/stato",
				Description: "tutti i compiti: cosa c'è da fare e cosa è a posto",
				Answer:      notify.NewStatusReport(db, calendar, services.now, household, logger).Message,
			},
			{
				Name:        "/raccolta",
				Description: "cosa portare fuori, e quale sera",
				Answer:      notify.NewCollectionReport(db, calendar, services.now, household, logger).Message,
			},
		}.WithHelp()
		loops.Go(func() { services.listener.Listen(ctx, press, commands, logger) })
	}

	if services.shared != nil {
		syncer := agenda.NewSyncer(db, services.shared, calendar, domain.HouseholdPolicy(household), services.now, logger)
		loops.Go(func() { syncer.Run(ctx, sharedCalendarInterval) })
	}

	if healthListener != nil {
		handler := health.NewHandler(
			health.Check{Name: "database", Probe: db.Ping},
			health.Check{Name: "broker", Probe: brokerProbe(subscriber)},
		)
		loops.Go(func() {
			if err := health.Serve(ctx, healthListener, handler); err != nil {
				logger.Error("health_check_stopped", "error", err)
			}
		})
	}

	logger.Info("backend_ready", "tasks", len(tasks))
	<-ctx.Done()
	loops.Wait()
	// Closed here, not deferred: no event is handled after backend_stopped,
	// and none reaches the store after the deferred db.Close.
	subscriber.Close()
	logger.Info("backend_stopped")
	return nil
}

// brokerProbe fails while the connection to the broker is down.
func brokerProbe(subscriber *mqtt.Subscriber) func(context.Context) error {
	return func(context.Context) error {
		if !subscriber.Connected() {
			return errors.New("not connected to the MQTT broker")
		}
		return nil
	}
}
