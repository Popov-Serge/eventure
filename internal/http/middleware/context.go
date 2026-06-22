package middleware

import (
	"context"

	"github.com/Popov-Serge/eventure/internal/application/auth"
	"github.com/Popov-Serge/eventure/internal/domain/user"
)

type ctxKey int

const (
	userKey ctxKey = iota
	claimsKey
)

func withUser(ctx context.Context, u *user.User) context.Context {
	return context.WithValue(ctx, userKey, u)
}

func withClaims(ctx context.Context, c auth.AccessClaims) context.Context {
	return context.WithValue(ctx, claimsKey, c)
}

// UserFrom возвращает загруженного middleware пользователя.
func UserFrom(ctx context.Context) (*user.User, bool) {
	u, ok := ctx.Value(userKey).(*user.User)
	return u, ok
}

// ClaimsFrom возвращает разобранные claims access-токена.
func ClaimsFrom(ctx context.Context) (auth.AccessClaims, bool) {
	c, ok := ctx.Value(claimsKey).(auth.AccessClaims)
	return c, ok
}
