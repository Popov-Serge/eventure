package auth

import (
	"context"
	"errors"

	"github.com/Popov-Serge/eventure/internal/domain/token"
	"github.com/Popov-Serge/eventure/internal/domain/user"
)

type RefreshUseCase struct {
	userRepo     user.Repository
	refreshRepo  token.RefreshTokenRepository
	tokenService TokenService
}

func NewRefreshUseCase(
	userRepo user.Repository,
	refreshRepo token.RefreshTokenRepository,
	tokenService TokenService,
) *RefreshUseCase {
	return &RefreshUseCase{
		userRepo:     userRepo,
		refreshRepo:  refreshRepo,
		tokenService: tokenService,
	}
}

// Execute проверяет refresh-токен и выдаёт новую пару с ротацией:
// старый refresh-токен отзывается, выпускается новый.
func (uc *RefreshUseCase) Execute(ctx context.Context, refreshPlaintext string) (TokenPair, error) {
	hash := uc.tokenService.HashRefresh(refreshPlaintext)

	stored, err := uc.refreshRepo.FindByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, token.ErrNotFound) {
			return TokenPair{}, token.ErrInvalidToken
		}
		return TokenPair{}, err
	}

	if !stored.IsActive() {
		return TokenPair{}, token.ErrInvalidToken
	}

	u, err := uc.userRepo.FindByID(ctx, stored.UserID())
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return TokenPair{}, token.ErrInvalidToken
		}
		return TokenPair{}, err
	}

	// ротация: гасим использованный refresh-токен.
	if err := uc.refreshRepo.Revoke(ctx, stored.ID()); err != nil {
		return TokenPair{}, err
	}

	return issueTokenPair(ctx, uc.tokenService, uc.refreshRepo, u)
}
