package handler

import (
	"net/http"

	mw "github.com/Popov-Serge/eventure/internal/http/middleware"
)

type UserHandler struct{}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

// Me возвращает профиль текущего пользователя (загружен middleware из контекста).
func (h *UserHandler) Me(w http.ResponseWriter, r *http.Request) {
	u, ok := mw.UserFrom(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":         u.UUID(),
		"phone":      u.Phone(),
		"role":       u.Role().String(),
		"created_at": u.CreatedAt(),
	})
}

// AdminOnly — пример эндпоинта, защищённого RBAC (роль admin).
func (h *UserHandler) AdminOnly(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"message": "welcome, admin",
	})
}
