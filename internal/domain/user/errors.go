package user

import "errors"

var (
	ErrInvalidPhone       = errors.New("invalid phone")
	ErrInvalidPass        = errors.New("invalid password")
	ErrPhoneAlreadyExists = errors.New("phone already exists")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
)
