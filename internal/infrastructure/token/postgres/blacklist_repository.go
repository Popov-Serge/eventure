package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/Popov-Serge/eventure/internal/domain/token"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ token.Blacklist = (*BlacklistRepo)(nil)

type BlacklistRepo struct {
	pool *pgxpool.Pool
}

func NewBlacklistRepo(pool *pgxpool.Pool) *BlacklistRepo {
	return &BlacklistRepo{pool: pool}
}

func (r *BlacklistRepo) Add(ctx context.Context, jti string, expiresAt time.Time) error {
	const query = `
		INSERT INTO token_blacklist (jti, expires_at)
		VALUES ($1, $2)
		ON CONFLICT (jti) DO NOTHING
	`
	if _, err := r.pool.Exec(ctx, query, jti, expiresAt); err != nil {
		return fmt.Errorf("blacklist add: %w", err)
	}
	return nil
}

func (r *BlacklistRepo) Exists(ctx context.Context, jti string) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1 FROM token_blacklist
			WHERE jti = $1 AND expires_at > NOW()
		)
	`
	var exists bool
	if err := r.pool.QueryRow(ctx, query, jti).Scan(&exists); err != nil {
		return false, fmt.Errorf("blacklist exists: %w", err)
	}
	return exists, nil
}
