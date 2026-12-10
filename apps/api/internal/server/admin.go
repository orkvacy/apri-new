package server

import (
	"net/http"

	"apri/api/internal/auth"
	"apri/api/internal/httpx"

	"github.com/go-chi/chi/v5"
)

// registerAdminRoutes is the extension point for admin endpoints (Task 4+).
// The router passed in is mounted at /api/admin and already runs
// httpx.RequireCSRFHeader, auth.LoadSession and
// auth.RequireRole("admin","super_admin"), so handlers can call
// auth.CurrentUser(r) without further checks. Register routes here, e.g.
//
//	r.Get("/profile", profile.Get(d))
//
// Note: chi only runs a sub-router's middleware once it has at least one route.
func registerAdminRoutes(r chi.Router, _ Deps) {
	// Lets the admin UI check that its session is still valid and which role it has.
	r.Get("/whoami", func(w http.ResponseWriter, req *http.Request) {
		u, _ := auth.CurrentUser(req)
		httpx.JSON(w, http.StatusOK, map[string]any{"user": u})
	})
}
