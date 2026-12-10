package server

import (
	"net/http"

	"apri/api/internal/auth"
	"apri/api/internal/config"
	"apri/api/internal/content"
	"apri/api/internal/httpx"
	"apri/api/internal/media"
	"apri/api/internal/site"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jmoiron/sqlx"
)

// Deps are the shared dependencies of HTTP handlers.
type Deps struct {
	DB      *sqlx.DB
	Cfg     config.Config
	Storage media.Storage
}

// NewRouter builds the HTTP handler tree.
func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer, middleware.RequestID)
	// RealIP trusts client-supplied X-Forwarded-For; only enable behind a proxy,
	// otherwise the login rate limit can be bypassed by spoofing the header.
	if d.Cfg.TrustProxy {
		r.Use(httpx.StripTrueClientIP, middleware.RealIP)
	}

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	if d.DB != nil {
		ah := &auth.Handler{DB: d.DB, SecureCookie: d.Cfg.AppEnv == "production"}
		r.Route("/api/auth", func(r chi.Router) {
			r.Use(httpx.RequireCSRFHeader)
			ah.Routes(r)
		})

		ch := &content.Handler{DB: d.DB}
		sh := &site.Handler{DB: d.DB}
		r.Route("/api/public", func(r chi.Router) {
			sh.PublicRoutes(r)
			ch.PublicRoutes(r)
		})
		if d.Storage != nil {
			mh := &media.Handler{DB: d.DB, Storage: d.Storage}
			mh.PublicRoutes(r)
		}

		r.Route("/api/admin", func(r chi.Router) {
			r.Use(httpx.RequireCSRFHeader, auth.LoadSession(d.DB), auth.RequireRole("admin", "super_admin"))
			registerAdminRoutes(r, d)
		})
	}
	return r
}
