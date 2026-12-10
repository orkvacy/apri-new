package server

import (
	"net/http"

	"apri/api/internal/config"
	"apri/api/internal/httpx"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jmoiron/sqlx"
)

// Deps are the shared dependencies of HTTP handlers.
// Storage (media.Storage) is added in Task 6.
type Deps struct {
	DB  *sqlx.DB
	Cfg config.Config
}

// NewRouter builds the HTTP handler tree.
func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer, middleware.RequestID, middleware.RealIP)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	return r
}
