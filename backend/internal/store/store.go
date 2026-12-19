package store

import (
	"context"

	"github.com/Knos01/kronos/backend/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct{ pool *pgxpool.Pool }

func Migrate(ctx context.Context, databaseURL string) error { return nil }

func Open(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	return &Store{pool: pool}, err
}

func (s *Store) Close() { s.pool.Close() }

func (s *Store) LatestCompletion(ctx context.Context, taskID string) (*domain.Completion, error) {
	return nil, nil
}

func (s *Store) SaveCompletion(ctx context.Context, completion domain.Completion) error { return nil }
