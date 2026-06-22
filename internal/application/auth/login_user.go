package auth

import (
	"context"
	"errors"

	"github.com/Popov-Serge/eventure/internal/domain/token"
	"github.com/Popov-Serge/eventure/internal/domain/user"
)

type LoginUseCase struct {
	userRepo     user.Repository
	refreshRepo  token.RefreshTokenRepository
	tokenService TokenService
}

func NewLoginUseCase(
	userRepo user.Repository,
	refreshRepo token.RefreshTokenRepository,
	tokenService TokenService,
) *LoginUseCase {
	return &LoginUseCase{
		userRepo:     userRepo,
		refreshRepo:  refreshRepo,
		tokenService: tokenService,
	}
}

func (uc *LoginUseCase) Execute(
	ctx context.Context,
	phone string,
	password string,
) (TokenPair, error) {

	u, err := uc.userRepo.FindByPhone(ctx, phone)
	if err != nil {
		// не раскрываем, существует ли пользователь, чтобы не давать перебирать телефоны.
		if errors.Is(err, user.ErrUserNotFound) {
			return TokenPair{}, user.ErrInvalidCredentials
		}
		return TokenPair{}, err
	}

	if !u.CheckPassword(password) {
		return TokenPair{}, user.ErrInvalidCredentials
	}

	return issueTokenPair(ctx, uc.tokenService, uc.refreshRepo, u)
}
