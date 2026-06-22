package bootstrap

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Popov-Serge/eventure/internal/db"
	httpapi "github.com/Popov-Serge/eventure/internal/http"
)

// App держит собранные зависимости приложения и их жизненный цикл.
type App struct {
	Server *http.Server
	pool   *pgxpool.Pool
}

// Init поднимает зависимости (БД, роутер, HTTP-сервер) и связывает их вместе.
func Init(ctx context.Context) (*App, error) {
	pool, err := db.Connect(ctx)
	if err != nil {
		return nil, fmt.Errorf("connect db: %w", err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is not set")
	}

	router := httpapi.NewRouter(pool, httpapi.Config{
		JWTSecret:  jwtSecret,
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 30 * 24 * time.Hour,
	})

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	return &App{Server: srv, pool: pool}, nil
}

// Close освобождает ресурсы приложения.
func (a *App) Close() {
	a.pool.Close()
}
