package auth

import (
	"context"

	"github.com/Popov-Serge/eventure/internal/domain/user"
	"github.com/google/uuid"
)

type RegisterUserUseCase struct {
	repo user.Repository
}

func NewRegisterUser(repo user.Repository) *RegisterUserUseCase {
	return &RegisterUserUseCase{
		repo: repo,
	}
}

func (uc *RegisterUserUseCase) Execute(
	ctx context.Context,
	phone string,
	password string,
) (string, error) {

	u, err := user.NewUser(
		uuid.NewString(),
		phone,
		password,
	)
	if err != nil {
		return "", err
	}

	if err := uc.repo.Save(ctx, u); err != nil {
		return "", err
	}

	return u.UUID(), nil
}
