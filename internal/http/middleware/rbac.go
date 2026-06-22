package middleware

import (
	"net/http"

	"github.com/Popov-Serge/eventure/internal/domain/user"
)

// RequireRole пропускает дальше только пользователей с одной из указанных ролей.
// Должен стоять после Authenticator.Middleware (нужен загруженный пользователь).
func RequireRole(roles ...user.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := UserFrom(r.Context())
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			for _, role := range roles {
				if u.HasRole(role) {
					next.ServeHTTP(w, r)
					return
				}
			}

			http.Error(w, "forbidden", http.StatusForbidden)
		})
	}
}
