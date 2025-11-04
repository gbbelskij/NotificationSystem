package storage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	conn *pgxpool.Pool
}

func New(ctx context.Context, connectStr string) (*Storage, error) {
	const op = "repository.New"

	conn, err := pgxpool.New(ctx, connectStr)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &Storage{conn: conn}, nil
}

func (s *Storage) Close() error {
	if s.conn != nil {
		s.conn.Close()
		return nil
	}
	return fmt.Errorf("connection is nil")
}
