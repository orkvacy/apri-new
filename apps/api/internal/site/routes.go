package site

import (
	"apri/api/internal/httpx"

	"github.com/go-chi/chi/v5"
)

// PublicRoutes registers the site endpoints under /api/public. Register them
// before the generic /{resource} routes (chi prefers static segments anyway).
func (h *Handler) PublicRoutes(r chi.Router) {
	r.Get("/settings", h.PublicSettings)
	r.Get("/menus/{location}", h.PublicMenu)
	r.Get("/stats", h.PublicStats)
	r.Get("/redirects", h.PublicRedirects)
	r.With(httpx.RateLimit(5)).Post("/contact", h.PublicContact)
}

// AdminRoutes registers the admin endpoints (behind CSRF + admin session).
func (h *Handler) AdminRoutes(r chi.Router) {
	r.Get("/settings", h.AdminGetSettings)
	r.Put("/settings", h.AdminPutSettings)
	r.Get("/contact-messages", h.AdminListContacts)
	r.Put("/contact-messages/{id}/read", h.AdminMarkRead)
}
