package user

import "context"

type Repository interface {
	Save(ctx context.Context, u *User) error
	FindByPhone(ctx context.Context, phone string) (*User, error)
	FindByID(ctx context.Context, id string) (*User, error)
}
