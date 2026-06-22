package middleware

import (
	"net/http"
	"strings"

	"github.com/Popov-Serge/eventure/internal/application/auth"
	"github.com/Popov-Serge/eventure/internal/domain/token"
	"github.com/Popov-Serge/eventure/internal/domain/user"
)

// Authenticator проверяет access-токен, отсекает отозванные (blacklist)
// и подгружает актуального пользователя из БД (user loader),
// складывая его и claims в контекст запроса.
type Authenticator struct {
	tokenService auth.TokenService
	users        user.Repository
	blacklist    token.Blacklist
}

func NewAuthenticator(
	tokenService auth.TokenService,
	users user.Repository,
	blacklist token.Blacklist,
) *Authenticator {
	return &Authenticator{
		tokenService: tokenService,
		users:        users,
		blacklist:    blacklist,
	}
}

func (a *Authenticator) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, ok := bearerToken(r)
		if !ok {
			unauthorized(w, "missing bearer token")
			return
		}

		claims, err := a.tokenService.ParseAccess(raw)
		if err != nil {
			unauthorized(w, "invalid token")
			return
		}

		revoked, err := a.blacklist.Exists(r.Context(), claims.JTI)
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		if revoked {
			unauthorized(w, "token revoked")
			return
		}

		u, err := a.users.FindByID(r.Context(), claims.UserID)
		if err != nil {
			unauthorized(w, "user not found")
			return
		}

		ctx := withUser(r.Context(), u)
		ctx = withClaims(ctx, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func bearerToken(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	if h == "" {
		return "", false
	}
	const prefix = "Bearer "
	if len(h) <= len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
		return "", false
	}
	return strings.TrimSpace(h[len(prefix):]), true
}

func unauthorized(w http.ResponseWriter, msg string) {
	http.Error(w, msg, http.StatusUnauthorized)
}
