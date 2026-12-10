package site

import (
	"net/http"

	"apri/api/internal/httpx"
)

// PublicRedirects handles GET /api/public/redirects (active rules).
func (h *Handler) PublicRedirects(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryxContext(r.Context(),
		"SELECT from_path, to_path, status_code FROM redirects WHERE is_active = 1 ORDER BY from_path ASC")
	if err != nil {
		internalErr(w, err)
		return
	}
	defer rows.Close()
	type rd struct {
		From string `json:"from"`
		To   string `json:"to"`
		Code int    `json:"code"`
	}
	out := []rd{}
	for rows.Next() {
		var x rd
		if err := rows.Scan(&x.From, &x.To, &x.Code); err != nil {
			internalErr(w, err)
			return
		}
		out = append(out, x)
	}
	if err := rows.Err(); err != nil {
		internalErr(w, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	httpx.JSON(w, http.StatusOK, out)
}
