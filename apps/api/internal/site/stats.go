package site

import (
	"net/http"

	"apri/api/internal/httpx"
)

// PublicStats handles GET /api/public/stats (active rows only).
func (h *Handler) PublicStats(w http.ResponseWriter, r *http.Request) {
	out := map[string]int{}
	// Table names are constants; all use the is_active visibility flag.
	for _, t := range []string{"members", "journals", "collaborations", "researches", "activities"} {
		var n int
		if err := h.DB.GetContext(r.Context(), &n, "SELECT COUNT(*) FROM `"+t+"` WHERE is_active = 1"); err != nil {
			internalErr(w, err)
			return
		}
		out[t] = n
	}
	httpx.JSON(w, http.StatusOK, out)
}
