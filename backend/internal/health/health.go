// Package health says whether the running backend can do its work: a small
// HTTP endpoint that answers, and the client that asks it (OD-030).
package health

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// path is the only one that is answered.
const path = "/healthz"

// checkTimeout bounds all checks of one request together.
const checkTimeout = 2 * time.Second

// askTimeout is longer, so a slow check is reported by its name.
const askTimeout = 4 * time.Second

// Check is one thing the backend cannot work without.
type Check struct {
	Name string // shown to who asks, such as database
	// Probe returns nil when it works. It must respect ctx.
	Probe func(ctx context.Context) error
}

// NewHandler returns the handler of GET /healthz. It answers 200 when every
// check passes, and otherwise 503 with the names of the failed ones. The
// errors stay out of the answer, because they can hold addresses and users.
func NewHandler(checks ...Check) http.Handler {
	return newHandler(checkTimeout, checks...)
}

func newHandler(timeout time.Duration, checks ...Check) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		var failed []string
		for _, check := range checks {
			if check.Probe(ctx) != nil {
				failed = append(failed, check.Name)
			}
		}
		if len(failed) > 0 {
			http.Error(w, "failed: "+strings.Join(failed, ", "), http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintln(w, "ok")
	})
	return mux
}

// Serve answers on listener until ctx is cancelled, and then returns nil.
func Serve(ctx context.Context, listener net.Listener, handler http.Handler) error {
	server := &http.Server{Handler: handler, ReadHeaderTimeout: askTimeout}
	// Close, not Shutdown: an answer cut off by the stop does no harm.
	stopClosing := context.AfterFunc(ctx, func() { server.Close() })
	defer stopClosing()
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve the health check: %w", err)
	}
	return nil
}

// Ask asks the backend that answers on address, such as 127.0.0.1:8081. It
// returns nil only if the backend says that everything works.
func Ask(ctx context.Context, address string) error {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+address+path, nil)
	if err != nil {
		return fmt.Errorf("ask the backend: %w", err)
	}
	// Its own client: a proxy from the environment must not get the request.
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("ask the backend: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		const enough = 1024
		body, _ := io.ReadAll(io.LimitReader(response.Body, enough))
		return fmt.Errorf("the backend is unhealthy: %s", strings.TrimSpace(string(body)))
	}
	return nil
}
