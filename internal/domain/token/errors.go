package token

import "errors"

var (
	ErrNotFound      = errors.New("refresh token not found")
	ErrInvalidToken  = errors.New("invalid or expired token")
)
