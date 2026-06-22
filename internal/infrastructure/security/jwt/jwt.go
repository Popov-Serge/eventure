package jwt

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	appauth "github.com/Popov-Serge/eventure/internal/application/auth"
	"github.com/Popov-Serge/eventure/internal/domain/user"
	"github.com/google/uuid"
)

// проверка реализации порта на этапе компиляции.
var _ appauth.TokenService = (*Service)(nil)

type Service struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
	issuer     string
}

func NewService(secret string, accessTTL, refreshTTL time.Duration) *Service {
	return &Service{
		secret:     []byte(secret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
		issuer:     "eventure",
	}
}

type claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func (s *Service) GenerateAccess(userID string, role user.Role) (appauth.AccessToken, error) {
	now := time.Now()
	exp := now.Add(s.accessTTL)
	jti := uuid.NewString()

	c := claims{
		Role: role.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,
			Subject:   userID,
			ID:        jti,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	signed, err := tok.SignedString(s.secret)
	if err != nil {
		return appauth.AccessToken{}, fmt.Errorf("sign access token: %w", err)
	}

	return appauth.AccessToken{Value: signed, JTI: jti, ExpiresAt: exp}, nil
}

func (s *Service) ParseAccess(raw string) (appauth.AccessClaims, error) {
	var c claims

	_, err := jwt.ParseWithClaims(raw, &c, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.secret, nil
	}, jwt.WithIssuer(s.issuer))
	if err != nil {
		return appauth.AccessClaims{}, fmt.Errorf("parse access token: %w", err)
	}

	exp := time.Time{}
	if c.ExpiresAt != nil {
		exp = c.ExpiresAt.Time
	}

	return appauth.AccessClaims{
		UserID:    c.Subject,
		Role:      user.Role(c.Role),
		JTI:       c.ID,
		ExpiresAt: exp,
	}, nil
}

func (s *Service) GenerateRefresh() (string, string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}
	plaintext := base64.RawURLEncoding.EncodeToString(buf)
	return plaintext, s.HashRefresh(plaintext), nil
}

func (s *Service) HashRefresh(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

func (s *Service) RefreshTTL() time.Duration {
	return s.refreshTTL
}
