// Command kronos is the Kronos backend. For now it only starts, logs that it
// is running, and stops cleanly; MQTT, storage and the chore rules are added
// by later pull requests (AD-017).
package main

import (
	"context"
	"github.com/Knos01/kronos/backend/internal/config"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Stop on Ctrl+C locally and on SIGTERM from a service manager or container.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, logger, config.Config{}); err != nil {
		logger.Error("backend_failed", "error", err)
		os.Exit(1)
	}
}

// run holds the backend's lifetime: it returns when ctx is cancelled.
// It is separate from main so tests can drive it with their own context and logger.
func run(ctx context.Context, logger *slog.Logger, settings config.Config) error {
	logger.Info("backend_started")
	<-ctx.Done()
	logger.Info("backend_stopped")
	return nil
}
