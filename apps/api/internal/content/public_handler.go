package content

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"apri/api/internal/httpx"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
)

const (
	defaultPerPage     = 12
	maxPublicPerPage   = 50
	maxAdminPerPage    = 100
	notFoundMsg        = "Data tidak ditemukan"
	internalErrMessage = "Terjadi kesalahan"
)

// Handler serves the generic content endpoints.
type Handler struct {
	DB *sqlx.DB
}

// PublicRoutes registers GET /{resource} and GET /{resource}/{slug}; mount it
// under /api/public.
func (h *Handler) PublicRoutes(r chi.Router) {
	r.Get("/{resource}", h.publicList)
	r.Get("/{resource}/{slug}", h.publicDetail)
}

func publicResource(w http.ResponseWriter, r *http.Request) (Resource, bool) {
	res, ok := Lookup(chi.URLParam(r, "resource"))
	if !ok || res.AdminOnly {
		httpx.Error(w, http.StatusNotFound, "not_found", notFoundMsg)
		return Resource{}, false
	}
	return res, true
}

func internalError(w http.ResponseWriter, err error) {
	log.Printf("content: %v", err)
	httpx.Error(w, http.StatusInternalServerError, "internal", internalErrMessage)
}

// pageParams reads page/per_page with defaults and the given cap.
func pageParams(q url.Values, maxPer int) (page, perPage int) {
	page, _ = strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ = strconv.Atoi(q.Get("per_page"))
	if perPage < 1 {
		perPage = defaultPerPage
	}
	if perPage > maxPer {
		perPage = maxPer
	}
	return page, perPage
}

// filterParams returns equality filters for query keys that name a
// Filterable field; other keys are ignored. Values are converted per kind.
func filterParams(res Resource, q url.Values) ([]filterValue, error) {
	var out []filterValue
	for _, f := range res.Fields {
		param := f.Name
		if !f.Filterable || !f.HasColumn() {
			continue
		}
		if !q.Has(param) {
			param = ""
			for alias, target := range res.FilterAliases {
				if target == f.Name && q.Has(alias) {
					param = alias
				}
			}
			if param == "" {
				continue
			}
		}
		raw := strings.TrimSpace(q.Get(param))
		var v any = raw
		switch f.Kind {
		case KindInt, KindRef:
			n, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				return nil, errors.New(f.Name)
			}
			v = n
		case KindBool:
			b, ok := parseBoolString(raw)
			if !ok {
				return nil, errors.New(f.Name)
			}
			v = b
		}
		out = append(out, filterValue{field: f, value: v})
	}
	return out, nil
}

func parseBoolString(s string) (bool, bool) {
	switch strings.ToLower(s) {
	case "1", "true":
		return true, true
	case "0", "false":
		return false, true
	}
	return false, false
}

func (h *Handler) publicList(w http.ResponseWriter, r *http.Request) {
	res, ok := publicResource(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	filters, err := filterParams(res, q)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Filter "+err.Error()+" tidak valid")
		return
	}
	page, perPage := pageParams(q, maxPublicPerPage)
	var slugs []slugValue
	for _, sf := range res.SlugFilters {
		if v := strings.TrimSpace(q.Get(sf.Param)); v != "" {
			slugs = append(slugs, slugValue{filter: sf, slug: v})
		}
	}
	recs, total, err := fetchList(r.Context(), h.DB, res, listQuery{
		public: true, q: q.Get("q"), filters: filters, page: page, perPage: perPage, slugs: slugs,
	})
	if err != nil {
		internalError(w, err)
		return
	}
	items, err := publicItems(r.Context(), h.DB, res, recs, resolveLocale(q.Get("locale")), true)
	if err != nil {
		internalError(w, err)
		return
	}
	httpx.JSONPage(w, items, httpx.PageMeta{Page: page, PerPage: perPage, Total: total})
}

func (h *Handler) publicDetail(w http.ResponseWriter, r *http.Request) {
	res, ok := publicResource(w, r)
	if !ok {
		return
	}
	if !res.HasSlug {
		httpx.Error(w, http.StatusNotFound, "not_found", notFoundMsg)
		return
	}
	rec, err := fetchOne(r.Context(), h.DB, res, true, "slug", chi.URLParam(r, "slug"))
	if errors.Is(err, errNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", notFoundMsg)
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	locale := resolveLocale(r.URL.Query().Get("locale"))
	items, err := publicItems(r.Context(), h.DB, res, []record{rec}, locale, false)
	if err != nil {
		internalError(w, err)
		return
	}
	if res.RelatedBy != "" {
		related, err := h.related(r, res, rec, locale)
		if err != nil {
			internalError(w, err)
			return
		}
		items[0]["related"] = related
	}
	httpx.JSON(w, http.StatusOK, items[0])
}

// related returns up to RelatedLimit other publicly visible rows that share
// the RelatedBy ref with rec, as list items. Empty when rec has no such ref.
func (h *Handler) related(r *http.Request, res Resource, rec record, locale string) ([]map[string]any, error) {
	refID, ok := rec[res.RelatedBy].(int64)
	if !ok {
		return []map[string]any{}, nil
	}
	recs, _, err := fetchList(r.Context(), h.DB, res, listQuery{
		public: true, page: 1, perPage: res.RelatedLimit,
		extra: []extraCond{{sql: qi(res.RelatedBy) + " = ? AND `id` <> ?", args: []any{refID, rec["id"]}}},
	})
	if err != nil {
		return nil, err
	}
	return publicItems(r.Context(), h.DB, res, recs, locale, true)
}
