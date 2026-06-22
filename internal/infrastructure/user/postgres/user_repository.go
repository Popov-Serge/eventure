package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Popov-Serge/eventure/internal/domain/user"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// проверка на этапе компиляции, что репозиторий реализует доменный интерфейс.
var _ user.Repository = (*PostgresUserRepo)(nil)

type PostgresUserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *PostgresUserRepo {
	return &PostgresUserRepo{
		pool: pool,
	}
}

func (r *PostgresUserRepo) Save(
	ctx context.Context,
	u *user.User,
) error {
	const query = `
		INSERT INTO users (id, phone, password_hash, role, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		u.UUID(),
		u.Phone(),
		u.PasswordHash(),
		u.Role().String(),
		u.CreatedAt(),
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return user.ErrPhoneAlreadyExists
		}
		return fmt.Errorf("save user: %w", err)
	}

	return nil
}

func (r *PostgresUserRepo) FindByPhone(
	ctx context.Context,
	phone string,
) (*user.User, error) {
	const query = `
		SELECT id, phone, password_hash, role, created_at
		FROM users
		WHERE phone = $1
	`
	return r.queryOne(ctx, query, phone)
}

func (r *PostgresUserRepo) FindByID(
	ctx context.Context,
	id string,
) (*user.User, error) {
	const query = `
		SELECT id, phone, password_hash, role, created_at
		FROM users
		WHERE id = $1
	`
	return r.queryOne(ctx, query, id)
}

func (r *PostgresUserRepo) queryOne(
	ctx context.Context,
	query string,
	arg any,
) (*user.User, error) {
	var (
		id           string
		userPhone    string
		passwordHash string
		role         string
		createdAt    time.Time
	)

	err := r.pool.QueryRow(ctx, query, arg).Scan(
		&id,
		&userPhone,
		&passwordHash,
		&role,
		&createdAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, user.ErrUserNotFound
		}
		return nil, fmt.Errorf("find user: %w", err)
	}

	return user.Reconstruct(id, userPhone, passwordHash, user.Role(role), createdAt), nil
}
