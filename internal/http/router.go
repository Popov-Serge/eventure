package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/Popov-Serge/eventure/internal/application/auth"
	"github.com/Popov-Serge/eventure/internal/handler"
	tokenpg "github.com/Popov-Serge/eventure/internal/infrastructure/token/postgres"
	userpg "github.com/Popov-Serge/eventure/internal/infrastructure/user/postgres"
	"github.com/Popov-Serge/eventure/internal/infrastructure/security/jwt"
	appmw "github.com/Popov-Serge/eventure/internal/http/middleware"
	"github.com/Popov-Serge/eventure/internal/domain/user"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Config — параметры, нужные для сборки HTTP-слоя.
type Config struct {
	JWTSecret  string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

func NewRouter(pool *pgxpool.Pool, cfg Config) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", healthz)
	r.Get("/readyz", readyz(pool))

	// =========================
	// DI (сборка зависимостей)
	// =========================

	tokenService := jwt.NewService(cfg.JWTSecret, cfg.AccessTTL, cfg.RefreshTTL)

	userRepo := userpg.NewUserRepo(pool)
	refreshRepo := tokenpg.NewRefreshTokenRepo(pool)
	blacklist := tokenpg.NewBlacklistRepo(pool)

	registerUC := auth.NewRegisterUser(userRepo)
	loginUC := auth.NewLoginUseCase(userRepo, refreshRepo, tokenService)
	refreshUC := auth.NewRefreshUseCase(userRepo, refreshRepo, tokenService)
	logoutUC := auth.NewLogoutUseCase(refreshRepo, blacklist)

	authHandler := handler.NewAuthHandler(registerUC, loginUC, refreshUC, logoutUC)
	userHandler := handler.NewUserHandler()

	authenticator := appmw.NewAuthenticator(tokenService, userRepo, blacklist)

	// =========================
	// business API
	// =========================

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
		r.Post("/refresh", authHandler.Refresh)

		r.Group(func(r chi.Router) {
			r.Use(authenticator.Middleware)
			r.Post("/logout", authHandler.Logout)
		})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(authenticator.Middleware)

		r.Get("/me", userHandler.Me)
		r.With(appmw.RequireRole(user.RoleAdmin)).Get("/admin", userHandler.AdminOnly)
	})

	return r
}

func readyz(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx, cancel := context.WithTimeout(req.Context(), 2*time.Second)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
			http.Error(w, "db unavailable", http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready"))
	}
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
