package media

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

// Serve handles GET and HEAD /media/* from the storage. Unknown extensions, traversal
// attempts and missing files all yield 404.
func (h *Handler) Serve(w http.ResponseWriter, r *http.Request) {
	rel := chi.URLParam(r, "*")
	if !validRel(rel) {
		http.NotFound(w, r)
		return
	}
	dot := strings.LastIndexByte(rel, '.')
	if dot < 0 {
		http.NotFound(w, r)
		return
	}
	ext := strings.ToLower(rel[dot+1:])
	info, ok := allowed[ext]
	if !ok {
		http.NotFound(w, r)
		return
	}
	f, err := h.Storage.Open(rel)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	hd := w.Header()
	hd.Set("Content-Type", info.mime)
	hd.Set("X-Content-Type-Options", "nosniff")
	hd.Set("Cache-Control", "public, max-age=31536000, immutable")
	if ext == "svg" {
		hd.Set("Content-Security-Policy", "sandbox")
	}
	if ext == "doc" || ext == "docx" {
		hd.Set("Content-Disposition", "attachment")
	}
	http.ServeContent(w, r, "", time.Time{}, f)
}

// PublicRoutes registers GET and HEAD /media/* at the router root.
func (h *Handler) PublicRoutes(r chi.Router) {
	r.Get("/media/*", h.Serve)
	r.Head("/media/*", h.Serve)
}
