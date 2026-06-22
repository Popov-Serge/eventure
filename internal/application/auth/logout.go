package auth

import (
	"context"
	"time"

	"github.com/Popov-Serge/eventure/internal/domain/token"
)

type LogoutUseCase struct {
	refreshRepo token.RefreshTokenRepository
	blacklist   token.Blacklist
}

func NewLogoutUseCase(
	refreshRepo token.RefreshTokenRepository,
	blacklist token.Blacklist,
) *LogoutUseCase {
	return &LogoutUseCase{
		refreshRepo: refreshRepo,
		blacklist:   blacklist,
	}
}

// Execute завершает сессию:
//   - заносит текущий access-токен (по jti) в blacklist до его истечения;
//   - отзывает все refresh-токены пользователя.
func (uc *LogoutUseCase) Execute(
	ctx context.Context,
	userID string,
	accessJTI string,
	accessExpiresAt time.Time,
) error {
	if err := uc.blacklist.Add(ctx, accessJTI, accessExpiresAt); err != nil {
		return err
	}

	if err := uc.refreshRepo.RevokeAllForUser(ctx, userID); err != nil {
		return err
	}

	return nil
}
