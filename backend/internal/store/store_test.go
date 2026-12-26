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
		TRUNCATE renewal_notice, notification, completion, task;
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

// taskRow is a task as stored, read back with plain SQL.
type taskRow struct {
	name                   string
	intervalSeconds        *int64
	yellowThresholdSeconds int64
	createdAt              time.Time
}

func readTask(t *testing.T, store *Store, id string) (taskRow, bool) {
	t.Helper()
	var row taskRow
	err := store.pool.QueryRow(context.Background(),
		`SELECT name, interval_seconds, yellow_threshold_seconds, created_at FROM task WHERE id = $1`, id,
	).Scan(&row.name, &row.intervalSeconds, &row.yellowThresholdSeconds, &row.createdAt)
	if err != nil {
		return taskRow{}, false
	}
	return row, true
}

func TestSyncTasksAddsNewTasks(t *testing.T) {
	store := openStore(t)
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	tasks := []domain.Task{
		{ID: "kibble", Name: "Refill the kibble", Schedule: domain.ScheduleInterval, Interval: 48 * time.Hour, YellowThreshold: 6 * time.Hour},
		{ID: "collect-paper", Name: "Put out the paper", Schedule: domain.ScheduleCalendar, YellowThreshold: 7 * time.Hour},
	}

	if err := store.SyncTasks(context.Background(), tasks, now); err != nil {
		t.Fatalf("SyncTasks: %v", err)
	}

	kibble, ok := readTask(t, store, "kibble")
	if !ok || kibble.name != "Refill the kibble" || kibble.intervalSeconds == nil || *kibble.intervalSeconds != 172800 ||
		kibble.yellowThresholdSeconds != 21600 || !kibble.createdAt.Equal(now) {
		t.Errorf("kibble = %+v (found %v), want the synced values created at %s", kibble, ok, now)
	}
	paper, ok := readTask(t, store, "collect-paper")
	if !ok || paper.intervalSeconds != nil || paper.yellowThresholdSeconds != 25200 {
		t.Errorf("collect-paper = %+v (found %v), want no interval and a 7 h threshold", paper, ok)
	}
	if err := store.SaveCompletion(context.Background(), completionAt(t, "kibble", "2026-12-20T10:00:00Z")); err != nil {
		t.Errorf("SaveCompletion of a synced task: %v", err)
	}
}

// TestSyncTasksUpdatesExistingTasksAndKeepsTheirHistory checks a changed
// task file: the task keeps its creation time and completions, and a task
// left out of the file stays in the database, because its completions
// reference it.
func TestSyncTasksUpdatesExistingTasksAndKeepsTheirHistory(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	if err := store.SaveCompletion(ctx, completionAt(t, "fountain", "2026-12-19T09:00:00Z")); err != nil {
		t.Fatalf("SaveCompletion: %v", err)
	}
	before, _ := readTask(t, store, "fountain")
	changed := []domain.Task{
		{ID: "fountain", Name: "Refill the water fountain", Schedule: domain.ScheduleInterval, Interval: 96 * time.Hour, YellowThreshold: 8 * time.Hour},
	}

	if err := store.SyncTasks(ctx, changed, time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("SyncTasks: %v", err)
	}

	after, _ := readTask(t, store, "fountain")
	if after.name != "Refill the water fountain" || after.intervalSeconds == nil || *after.intervalSeconds != 345600 || after.yellowThresholdSeconds != 28800 {
		t.Errorf("fountain = %+v, want the new name, interval and threshold", after)
	}
	if !after.createdAt.Equal(before.createdAt) {
		t.Errorf("created_at = %s, want it unchanged at %s", after.createdAt, before.createdAt)
	}
	if latest, err := store.LatestCompletion(ctx, "fountain"); err != nil || latest == nil {
		t.Errorf("LatestCompletion = %v, %v; want the earlier completion kept", latest, err)
	}
	if _, ok := readTask(t, store, "trash"); !ok {
		t.Error("trash was removed, want tasks left out of the file kept")
	}
}

func TestTasksReadsEveryTaskInIDOrder(t *testing.T) {
	store := openStore(t)

	tasks, err := store.Tasks(context.Background())
	if err != nil {
		t.Fatalf("Tasks: %v", err)
	}

	created := time.Date(2026, 11, 20, 8, 0, 0, 0, time.UTC)
	want := []domain.Task{
		{ID: "fountain", Name: "Refill the fountain", Schedule: domain.ScheduleInterval, Interval: 72 * time.Hour, YellowThreshold: 4 * time.Hour, CreatedAt: created},
		{ID: "trash", Name: "Take out the trash", Schedule: domain.ScheduleCalendar, YellowThreshold: 4 * time.Hour, CreatedAt: created},
	}
	if len(tasks) != len(want) {
		t.Fatalf("Tasks = %+v, want %+v", tasks, want)
	}
	for i := range want {
		if tasks[i] != want[i] {
			t.Errorf("task %d = %+v, want %+v", i, tasks[i], want[i])
		}
	}
}

// FR-021: an undone completion no longer counts, but stays in the table.
func TestCancelCompletionRestoresTheOneBefore(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	first := completionAt(t, "fountain", "2027-01-10T09:00:00.123456789Z")
	mistake := completionAt(t, "fountain", "2027-01-10T10:00:00.987654321Z")
	for _, completion := range []domain.Completion{first, mistake} {
		if err := store.SaveCompletion(ctx, completion); err != nil {
			t.Fatal(err)
		}
	}
	at := first.CompletedAt.Add(64 * time.Minute)
	for _, want := range []*domain.Completion{&first, nil} { // cancel both, the latest first
		latest, err := store.LatestCompletion(ctx, "fountain")
		if err != nil || latest == nil {
			t.Fatalf("LatestCompletion = %v, %v", latest, err)
		}
		if err := store.CancelCompletion(ctx, *latest, at); err != nil {
			t.Fatalf("CancelCompletion: %v", err)
		}
		if err := store.CancelCompletion(ctx, *latest, at); err == nil {
			t.Error("a second CancelCompletion of the same completion succeeded, want an error")
		}
		latest, err = store.LatestCompletion(ctx, "fountain")
		if err != nil || (latest == nil) != (want == nil) || want != nil && !latest.CompletedAt.Equal(want.CompletedAt.Truncate(time.Microsecond)) {
			t.Errorf("LatestCompletion after the undo = %v, %v; want %v", latest, err, want)
		}
	}
	var kept int
	err := store.pool.QueryRow(ctx, "SELECT count(*) FROM completion WHERE cancelled_at = $1", at.Truncate(time.Microsecond)).Scan(&kept)
	if err != nil || kept != 2 {
		t.Errorf("cancelled completions kept = %d, %v; want 2", kept, err)
	}
}

// Two tasks done at the same instant: only the undone one is cancelled.
func TestCancelCompletionLeavesOtherTasksAlone(t *testing.T) {
	store := openStore(t)
	ctx := context.Background()
	fountain := completionAt(t, "fountain", "2027-01-10T09:00:00Z")
	trash := completionAt(t, "trash", "2027-01-10T09:00:00Z")
	for _, completion := range []domain.Completion{fountain, trash} {
		if err := store.SaveCompletion(ctx, completion); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.CancelCompletion(ctx, fountain, fountain.CompletedAt.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if latest, err := store.LatestCompletion(ctx, "trash"); err != nil || latest == nil {
		t.Errorf("LatestCompletion of the other task = %v, %v; want its completion", latest, err)
	}
}

func TestPingTellsWhetherTheDatabaseAnswers(t *testing.T) {
	store, err := Open(context.Background(), testDatabaseURL)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := store.Ping(context.Background()); err != nil {
		t.Errorf("Ping = %v, want nil", err)
	}
	store.Close()
	if err := store.Ping(context.Background()); err == nil {
		t.Error("Ping without a connection = nil, want an error")
	}
}
