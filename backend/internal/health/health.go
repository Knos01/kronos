// Package health says whether the running backend can do its work: a small
// HTTP endpoint that answers, and the client that asks it (OD-030).
package health

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// Check is one thing the backend cannot work without.
type Check struct {
	Name string // shown to who asks, such as database
	// Probe returns nil when it works. It must respect ctx.
	Probe func(ctx context.Context) error
}

// NewHandler returns the handler of GET /healthz.
func NewHandler(checks ...Check) http.Handler {
	return newHandler(0, checks...)
}

func newHandler(timeout time.Duration, checks ...Check) http.Handler {
	return http.NotFoundHandler()
}

// Serve answers on listener until ctx is cancelled.
func Serve(ctx context.Context, listener net.Listener, handler http.Handler) error {
	return errors.New("not implemented")
}

// Ask asks the backend that answers on address, such as 127.0.0.1:8081.
func Ask(ctx context.Context, address string) error {
	return errors.New("not implemented")
}
