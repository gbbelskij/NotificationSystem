package storage

import (
	"context"
	"fmt"
	"notification/internal/domain"

	"github.com/jackc/pgx/v5"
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

func (s *Storage) SaveUser(ctx context.Context, email string, password_hash string, tg_chat_id string) error {
	const op = "repository.storage.SaveUser"

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		_, err := s.conn.Exec(
			ctx,
			`INSERT INTO users(email, password_hash, telegram_chat_id) VALUES($1, $2, $3)`,
			email, password_hash, tg_chat_id,
		)
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}

		return nil
	}
}

func (s *Storage) GetUser(ctx context.Context, email string) (domain.User, error) {
	const op = "repository.storage.GetUser"

	select {
	case <-ctx.Done():
		return domain.User{}, ctx.Err()
	default:
		fmt.Println(email)
		row, err := s.conn.Query(
			ctx,
			`SELECT * FROM users WHERE email = $1`,
			email,
		)
		if err != nil {
			return domain.User{}, fmt.Errorf("%s: %w", op, err)
		}
		defer row.Close()

		parsed_user, err := pgx.CollectOneRow(row, pgx.RowToStructByName[domain.User])
		if err != nil {
			return domain.User{}, fmt.Errorf("%s: %w", op, err)
		}

		return parsed_user, nil
	}
}
