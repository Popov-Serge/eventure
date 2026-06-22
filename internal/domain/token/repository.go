package token

import (
	"context"
	"time"
)

// RefreshTokenRepository хранит refresh-токены (в виде хешей).
type RefreshTokenRepository interface {
	Save(ctx context.Context, t *RefreshToken) error
	FindByHash(ctx context.Context, tokenHash string) (*RefreshToken, error)
	Revoke(ctx context.Context, id string) error
	RevokeAllForUser(ctx context.Context, userID string) error
}

// Blacklist хранит отозванные access-токены (по jti) до момента их истечения.
// Используется для logout: access-токен короткоживущий, но до его exp нужно
// гарантировать, что он больше не примется.
type Blacklist interface {
	Add(ctx context.Context, jti string, expiresAt time.Time) error
	Exists(ctx context.Context, jti string) (bool, error)
}
