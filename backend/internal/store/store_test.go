package store

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// testDatabaseURL points at one real PostgreSQL shared by the tests in this
// package (OD-013: integration claims need the real service).
var testDatabaseURL string

// TestMain starts PostgreSQL 17.12, the version in infra/compose.yaml.
// It needs Docker; without it the tests fail rather than skip.
func TestMain(m *testing.M) {
	ctx := context.Background()
	container, err := postgres.Run(ctx, "postgres:17.12",
		postgres.WithDatabase("kronos_test"),
		postgres.WithUsername("kronos"),
		postgres.WithPassword("test-only-password"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		println("start PostgreSQL container:", err.Error())
		os.Exit(1)
	}
	testDatabaseURL, err = container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		println("PostgreSQL connection string:", err.Error())
		os.Exit(1)
	}

	code := m.Run()

	if err := testcontainers.TerminateContainer(container); err != nil {
		println("stop PostgreSQL container:", err.Error())
	}
	os.Exit(code)
}

// openStore applies the migrations and returns a store over empty tables
// with two tasks, so every test starts from the same state.
func openStore(t *testing.T) *Store {
	t.Helper()
	ctx := context.Background()

	if err := Migrate(ctx, testDatabaseURL); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	store, err := Open(ctx, testDatabaseURL)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(store.Close)

	_, err = store.pool.Exec(ctx, `
		TRUNCATE completion, task;
		INSERT INTO task (id, name, interval_seconds, yellow_threshold_seconds, created_at) VALUES
			('fountain', 'Refill the fountain', 259200, 14400, '2026-11-20T08:00:00Z'),
			('trash', 'Take out the trash', NULL, 14400, '2026-11-20T08:00:00Z');`)
	if err != nil {
		t.Fatalf("seed tasks: %v", err)
	}
	return store
}

func completionAt(t *testing.T, taskID, at string) domain.Completion {
	t.Helper()
	completedAt, err := time.Parse(time.RFC3339, at)
	if err != nil {
		t.Fatalf("bad test time %q: %v", at, err)
	}
	return domain.Completion{TaskID: taskID, CompletedAt: completedAt, Source: domain.SourcePanel}
}

func TestLatestCompletionOfATaskNeverDoneIsNil(t *testing.T) {
	store := openStore(t)

	latest, err := store.LatestCompletion(context.Background(), "fountain")
	if err != nil {
		t.Fatalf("LatestCompletion: %v", err)
	}
	if latest != nil {
		t.Errorf("latest = %+v, want nil", *latest)
	}
}

func TestLatestCompletionIsTheMostRecentOne(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	older := completionAt(t, "fountain", "2026-11-21T09:00:00Z")
	newer := completionAt(t, "fountain", "2026-11-22T09:00:00Z")

	// Saved newest first, so the result cannot depend on insertion order.
	for _, completion := range []domain.Completion{newer, older} {
		if err := store.SaveCompletion(ctx, completion); err != nil {
			t.Fatalf("SaveCompletion: %v", err)
		}
	}

	latest, err := store.LatestCompletion(ctx, "fountain")
	if err != nil {
		t.Fatalf("LatestCompletion: %v", err)
	}
	if latest == nil || !latest.CompletedAt.Equal(newer.CompletedAt) || latest.TaskID != "fountain" || latest.Source != domain.SourcePanel {
		t.Errorf("latest = %+v, want %+v", latest, newer)
	}
}

func TestLatestCompletionIgnoresOtherTasks(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()

	if err := store.SaveCompletion(ctx, completionAt(t, "trash", "2026-11-22T09:00:00Z")); err != nil {
		t.Fatalf("SaveCompletion: %v", err)
	}

	latest, err := store.LatestCompletion(ctx, "fountain")
	if err != nil {
		t.Fatalf("LatestCompletion: %v", err)
	}
	if latest != nil {
		t.Errorf("latest = %+v, want nil", *latest)
	}
}

func TestSaveCompletionRejectsAnUnknownTask(t *testing.T) {
	store := openStore(t)

	err := store.SaveCompletion(context.Background(), completionAt(t, "no-such-task", "2026-11-22T09:00:00Z"))
	// The MQTT handler tells an unknown task from a database failure by this error.
	if !errors.Is(err, domain.ErrUnknownTask) {
		t.Errorf("SaveCompletion of an unknown task: error = %v, want domain.ErrUnknownTask", err)
	}
}

// TestMigrateTwiceIsHarmless runs Migrate on an already migrated database:
// migrations already applied must be skipped.
func TestMigrateTwiceIsHarmless(t *testing.T) {
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		if err := Migrate(ctx, testDatabaseURL); err != nil {
			t.Fatalf("Migrate run %d: %v", i+1, err)
		}
	}
}

// TestCompletionTimeRoundTripsAsUTCMicroseconds pins what callers get back:
// PostgreSQL keeps microseconds, and the store returns UTC whatever the
// host's time zone (AD-017 rejects relying on the system time zone).
func TestCompletionTimeRoundTripsAsUTCMicroseconds(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	rome, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatalf("load Europe/Rome: %v", err)
	}
	saved := domain.Completion{
		TaskID:      "fountain",
		CompletedAt: time.Date(2026, 10, 25, 2, 30, 0, 123456789, rome),
		Source:      domain.SourcePanel,
	}

	if err := store.SaveCompletion(ctx, saved); err != nil {
		t.Fatalf("SaveCompletion: %v", err)
	}
	latest, err := store.LatestCompletion(ctx, "fountain")
	if err != nil {
		t.Fatalf("LatestCompletion: %v", err)
	}

	want := saved.CompletedAt.UTC().Truncate(time.Microsecond)
	if latest == nil {
		t.Fatal("latest = nil, want a completion")
	}
	if latest.CompletedAt != want {
		t.Errorf("CompletedAt = %v (%s), want %v (UTC)", latest.CompletedAt, latest.CompletedAt.Location(), want)
	}
}
