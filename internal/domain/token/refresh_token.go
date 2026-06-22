package token

import "time"

// RefreshToken — серверное представление refresh-токена.
// В БД хранится только хеш токена (tokenHash), сам секрет живёт только у клиента.
type RefreshToken struct {
	id        string
	userID    string
	tokenHash string
	expiresAt time.Time
	revoked   bool
	createdAt time.Time
}

func NewRefreshToken(id, userID, tokenHash string, expiresAt time.Time) *RefreshToken {
	return &RefreshToken{
		id:        id,
		userID:    userID,
		tokenHash: tokenHash,
		expiresAt: expiresAt,
		revoked:   false,
		createdAt: time.Now(),
	}
}

func Reconstruct(id, userID, tokenHash string, expiresAt time.Time, revoked bool, createdAt time.Time) *RefreshToken {
	return &RefreshToken{
		id:        id,
		userID:    userID,
		tokenHash: tokenHash,
		expiresAt: expiresAt,
		revoked:   revoked,
		createdAt: createdAt,
	}
}

func (t *RefreshToken) IsActive() bool {
	return !t.revoked && time.Now().Before(t.expiresAt)
}

func (t *RefreshToken) ID() string           { return t.id }
func (t *RefreshToken) UserID() string        { return t.userID }
func (t *RefreshToken) TokenHash() string     { return t.tokenHash }
func (t *RefreshToken) ExpiresAt() time.Time  { return t.expiresAt }
func (t *RefreshToken) Revoked() bool         { return t.revoked }
func (t *RefreshToken) CreatedAt() time.Time  { return t.createdAt }
