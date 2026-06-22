package auth

import (
	"context"
	"time"

	"github.com/Popov-Serge/eventure/internal/domain/token"
	"github.com/Popov-Serge/eventure/internal/domain/user"
	"github.com/google/uuid"
)

// issueTokenPair выпускает access (JWT) + refresh и сохраняет refresh-токен.
// Общая логика для login и refresh.
func issueTokenPair(
	ctx context.Context,
	ts TokenService,
	refreshRepo token.RefreshTokenRepository,
	u *user.User,
) (TokenPair, error) {
	access, err := ts.GenerateAccess(u.UUID(), u.Role())
	if err != nil {
		return TokenPair{}, err
	}

	plaintext, hash, err := ts.GenerateRefresh()
	if err != nil {
		return TokenPair{}, err
	}

	refresh := token.NewRefreshToken(
		uuid.NewString(),
		u.UUID(),
		hash,
		time.Now().Add(ts.RefreshTTL()),
	)
	if err := refreshRepo.Save(ctx, refresh); err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		AccessToken:  access.Value,
		RefreshToken: plaintext,
		TokenType:    "Bearer",
		ExpiresIn:    int(time.Until(access.ExpiresAt).Seconds()),
	}, nil
}
