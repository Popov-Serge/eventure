package auth

import (
	"time"

	"github.com/Popov-Serge/eventure/internal/domain/user"
)

// AccessToken — выпущенный access-токен (JWT) и его метаданные.
type AccessToken struct {
	Value     string
	JTI       string
	ExpiresAt time.Time
}

// AccessClaims — разобранные данные из access-токена.
type AccessClaims struct {
	UserID    string
	Role      user.Role
	JTI       string
	ExpiresAt time.Time
}

// TokenPair — то, что отдаётся клиенту после login/refresh.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
	TokenType    string
	ExpiresIn    int
}

// TokenService инкапсулирует всю криптографию токенов.
// Хендлеры и юзкейсы не знают про JWT/секреты — только про этот порт.
type TokenService interface {
	GenerateAccess(userID string, role user.Role) (AccessToken, error)
	ParseAccess(raw string) (AccessClaims, error)

	// GenerateRefresh возвращает (секрет для клиента, хеш для хранения).
	GenerateRefresh() (plaintext string, hash string, err error)
	HashRefresh(plaintext string) string

	RefreshTTL() time.Duration
}
