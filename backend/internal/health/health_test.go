package health

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func works(context.Context) error { return nil }

func fails(context.Context) error { return errors.New("password=secret refused") }

func hangs(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func get(handler http.Handler, method, path string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
	return recorder
}

func TestHealthzIsOKWhenEveryCheckPasses(t *testing.T) {
	answer := get(NewHandler(Check{"database", works}, Check{"broker", works}), http.MethodGet, "/healthz")
	if answer.Code != http.StatusOK || answer.Body.String() != "ok\n" {
		t.Errorf("answer = %d %q, want 200 ok", answer.Code, answer.Body)
	}
}

func TestHealthzNamesEveryFailedCheckAndNothingElse(t *testing.T) {
	handler := NewHandler(Check{"database", fails}, Check{"clock", works}, Check{"broker", fails})
	answer := get(handler, http.MethodGet, "/healthz")
	if answer.Code != http.StatusServiceUnavailable || answer.Body.String() != "failed: database, broker\n" {
		t.Errorf("answer = %d %q, want 503 with the names of the two failed checks", answer.Code, answer.Body)
	}
}

func TestHealthzDoesNotWaitForACheckThatHangs(t *testing.T) {
	handler := newHandler(20*time.Millisecond, Check{"database", hangs})
	start := time.Now()
	answer := get(handler, http.MethodGet, "/healthz")
	if answer.Code != http.StatusServiceUnavailable || time.Since(start) > 5*time.Second {
		t.Errorf("answer = %d after %s, want 503 soon", answer.Code, time.Since(start))
	}
}

func TestOnlyGetHealthzIsAnswered(t *testing.T) {
	handler := NewHandler(Check{"database", works})
	if answer := get(handler, http.MethodGet, "/"); answer.Code != http.StatusNotFound {
		t.Errorf("GET / = %d, want 404", answer.Code)
	}
	if answer := get(handler, http.MethodPost, "/healthz"); answer.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /healthz = %d, want 405", answer.Code)
	}
}

// serve runs Serve on a free port and returns its address and how to stop it.
func serve(t *testing.T, checks ...Check) (address string, stop func() error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, listener, NewHandler(checks...)) }()
	return listener.Addr().String(), func() error {
		cancel()
		select {
		case err := <-served:
			return err
		case <-time.After(5 * time.Second):
			return errors.New("Serve did not stop")
		}
	}
}

func TestAskTellsAHealthyBackendFromAnUnhealthyOne(t *testing.T) {
	healthy, _ := serve(t, Check{"database", works})
	if err := Ask(context.Background(), healthy); err != nil {
		t.Errorf("Ask a healthy backend = %v, want nil", err)
	}
	unhealthy, _ := serve(t, Check{"database", fails})
	if err := Ask(context.Background(), unhealthy); err == nil || !strings.Contains(err.Error(), "failed: database") {
		t.Errorf("Ask an unhealthy backend = %v, want the failed check", err)
	}
}

func TestServeStopsWithItsContextAndThenAskFails(t *testing.T) {
	address, stop := serve(t, Check{"database", works})
	if err := stop(); err != nil {
		t.Errorf("Serve = %v, want nil after a requested stop", err)
	}
	if err := Ask(context.Background(), address); err == nil {
		t.Error("Ask a stopped backend = nil, want an error")
	}
}
