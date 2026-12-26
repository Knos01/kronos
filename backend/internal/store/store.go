// Package store keeps tasks and completions in PostgreSQL, with hand-written
// SQL over pgx and goose migrations embedded in the binary (AD-017).
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/Knos01/kronos/backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver that goose uses
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Migrate brings the database schema up to date. It is safe to run on every
// start: migrations already applied are skipped.
func Migrate(ctx context.Context, databaseURL string) error {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("open database for migrations: %w", err)
	}
	defer db.Close()

	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("read embedded migrations: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, files)
	if err != nil {
		return fmt.Errorf("prepare migrations: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}

// Store reads and writes the backend's data. It is safe for concurrent use.
type Store struct {
	pool *pgxpool.Pool
}

// Open connects to PostgreSQL and checks that the database answers.
func Open(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("reach database: %w", err)
	}
	return &Store{pool: pool}, nil
}

// Close releases the connections.
func (s *Store) Close() {
	s.pool.Close()
}

// Ping checks that the database answers.
func (s *Store) Ping(ctx context.Context) error {
	if err := s.pool.Ping(ctx); err != nil {
		return fmt.Errorf("reach database: %w", err)
	}
	return nil
}

// LatestCompletion returns the most recent effective completion of the task,
// in UTC, or nil if there is none. Undone completions do not count (FR-021).
func (s *Store) LatestCompletion(ctx context.Context, taskID string) (*domain.Completion, error) {
	const query = `
		SELECT task_id, completed_at, source
		FROM completion
		WHERE task_id = $1 AND cancelled_at IS NULL
		ORDER BY completed_at DESC
		LIMIT 1`

	var completion domain.Completion
	err := s.pool.QueryRow(ctx, query, taskID).Scan(&completion.TaskID, &completion.CompletedAt, &completion.Source)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read latest completion of %q: %w", taskID, err)
	}
	// pgx returns the host's local time zone; callers get UTC everywhere.
	completion.CompletedAt = completion.CompletedAt.UTC()
	return &completion, nil
}

// foreignKeyViolation is the PostgreSQL error code for a reference to a
// missing row, here a completion of a task that does not exist.
const foreignKeyViolation = "23503"

// SaveCompletion stores an effective completion. The task must exist, or the
// error wraps domain.ErrUnknownTask.
// PostgreSQL keeps microseconds, so the time is stored in UTC truncated to
// the microsecond, and LatestCompletion returns exactly that value.
func (s *Store) SaveCompletion(ctx context.Context, completion domain.Completion) error {
	const statement = `
		INSERT INTO completion (task_id, completed_at, source)
		VALUES ($1, $2, $3)`

	completedAt := completion.CompletedAt.UTC().Truncate(time.Microsecond)
	_, err := s.pool.Exec(ctx, statement, completion.TaskID, completedAt, completion.Source)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
		return fmt.Errorf("save completion of %q: %w", completion.TaskID, domain.ErrUnknownTask)
	}
	if err != nil {
		return fmt.Errorf("save completion of %q: %w", completion.TaskID, err)
	}
	return nil
}

// CancelCompletion marks a completion that LatestCompletion returned as undone
// at at. The row stays. It fails if there is no such effective completion.
func (s *Store) CancelCompletion(ctx context.Context, completion domain.Completion, at time.Time) error {
	const statement = `
		UPDATE completion SET cancelled_at = $3
		WHERE task_id = $1 AND completed_at = $2 AND cancelled_at IS NULL`
	tag, err := s.pool.Exec(ctx, statement, completion.TaskID, utc(completion.CompletedAt), utc(at))
	if err != nil {
		return fmt.Errorf("cancel completion of %q: %w", completion.TaskID, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("cancel completion of %q: no effective completion at %s", completion.TaskID, completion.CompletedAt)
	}
	return nil
}

// SyncTasks makes the task table match the task file, in one transaction.
// New tasks are created at now; existing ones get the file's name, interval
// and yellow threshold and keep their creation time. Tasks missing from the
// file stay, because their completions reference them.
func (s *Store) SyncTasks(ctx context.Context, tasks []domain.Task, now time.Time) error {
	const statement = `
		INSERT INTO task (id, name, interval_seconds, yellow_threshold_seconds, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			interval_seconds = EXCLUDED.interval_seconds,
			yellow_threshold_seconds = EXCLUDED.yellow_threshold_seconds`

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("start task sync: %w", err)
	}
	defer tx.Rollback(ctx) // does nothing after a commit

	for _, task := range tasks {
		_, err := tx.Exec(ctx, statement, task.ID, task.Name, intervalSeconds(task),
			int64(task.YellowThreshold/time.Second), now.UTC())
		if err != nil {
			return fmt.Errorf("sync task %q: %w", task.ID, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit task sync: %w", err)
	}
	return nil
}

// intervalSeconds returns the stored interval: whole seconds for an interval
// task, and nil (SQL NULL) for a calendar task.
func intervalSeconds(task domain.Task) *int64 {
	if task.Schedule != domain.ScheduleInterval {
		return nil
	}
	seconds := int64(task.Interval / time.Second)
	return &seconds
}

// Tasks returns every task in ID order, with times in UTC. A task without an
// interval is a calendar task.
func (s *Store) Tasks(ctx context.Context) ([]domain.Task, error) {
	const query = `
		SELECT id, name, interval_seconds, yellow_threshold_seconds, created_at
		FROM task
		ORDER BY id`
	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("read tasks: %w", err)
	}
	defer rows.Close()

	var tasks []domain.Task
	for rows.Next() {
		var task domain.Task
		var intervalSeconds *int64
		var yellowThresholdSeconds int64
		if err := rows.Scan(&task.ID, &task.Name, &intervalSeconds, &yellowThresholdSeconds, &task.CreatedAt); err != nil {
			return nil, fmt.Errorf("read tasks: %w", err)
		}
		task.Schedule = domain.ScheduleCalendar
		if intervalSeconds != nil {
			task.Schedule = domain.ScheduleInterval
			task.Interval = time.Duration(*intervalSeconds) * time.Second
		}
		task.YellowThreshold = time.Duration(yellowThresholdSeconds) * time.Second
		task.CreatedAt = task.CreatedAt.UTC()
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read tasks: %w", err)
	}
	return tasks, nil
}
