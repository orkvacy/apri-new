package site

import (
	"net/http"

	"apri/api/internal/content"
	"apri/api/internal/httpx"

	"github.com/go-chi/chi/v5"
)

type menuNode struct {
	Label      string      `json:"label"`
	URL        string      `json:"url"`
	OpenNewTab bool        `json:"open_new_tab"`
	Children   []*menuNode `json:"children"`
}

// PublicMenu handles GET /api/public/menus/{location}?locale=.
func (h *Handler) PublicMenu(w http.ResponseWriter, r *http.Request) {
	loc := chi.URLParam(r, "location")
	if loc != "header" && loc != "footer" {
		httpx.Error(w, http.StatusNotFound, "not_found", "Data tidak ditemukan")
		return
	}
	locale := content.ResolveLocale(r.URL.Query().Get("locale"))
	rows, err := h.DB.QueryxContext(r.Context(),
		"SELECT id, parent_id, label, label_en, url, open_new_tab FROM menu_items WHERE location = ? ORDER BY sort_order ASC, id ASC", loc)
	if err != nil {
		internalErr(w, err)
		return
	}
	defer rows.Close()
	nodes := map[int64]*menuNode{}
	type ent struct {
		id     int64
		parent *int64
	}
	var order []ent
	for rows.Next() {
		var (
			id      int64
			parent  *int64
			label   string
			labelEN *string
			url     string
			openNew bool
		)
		if err := rows.Scan(&id, &parent, &label, &labelEN, &url, &openNew); err != nil {
			internalErr(w, err)
			return
		}
		rec := map[string]any{"label": label}
		if labelEN != nil {
			rec["label_en"] = *labelEN
		}
		nodes[id] = &menuNode{
			Label: content.Translate(rec, "label", locale).(string), URL: url,
			OpenNewTab: openNew, Children: []*menuNode{},
		}
		order = append(order, ent{id, parent})
	}
	if err := rows.Err(); err != nil {
		internalErr(w, err)
		return
	}
	roots := []*menuNode{}
	for _, e := range order {
		n := nodes[e.id]
		if e.parent == nil {
			roots = append(roots, n)
		} else if p, ok := nodes[*e.parent]; ok {
			p.Children = append(p.Children, n)
		}
	}
	httpx.JSON(w, http.StatusOK, roots)
}
