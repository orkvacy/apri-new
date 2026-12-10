package content

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"apri/api/internal/auth"
	"apri/api/internal/httpx"

	"github.com/go-chi/chi/v5"
	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

const maxAdminBody = 4 << 20 // 4 MiB, room for long HTML bodies

// AdminRoutes registers the schema and CRUD endpoints. Mount it on the
// /api/admin router, which already enforces CSRF + admin session.
func (h *Handler) AdminRoutes(r chi.Router) {
	r.Get("/schema", h.adminSchema)
	r.Get("/{resource}", h.adminList)
	r.Post("/{resource}", h.adminCreate)
	r.Get("/{resource}/{id}", h.adminGet)
	r.Put("/{resource}/{id}", h.adminUpdate)
	r.Delete("/{resource}/{id}", h.adminDelete)
}

func (h *Handler) adminSchema(w http.ResponseWriter, _ *http.Request) {
	httpx.JSON(w, http.StatusOK, Resources())
}

func adminResource(w http.ResponseWriter, r *http.Request) (Resource, bool) {
	res, ok := Lookup(chi.URLParam(r, "resource"))
	if !ok {
		httpx.Error(w, http.StatusNotFound, "not_found", notFoundMsg)
	}
	return res, ok
}

func adminID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.Error(w, http.StatusNotFound, "not_found", notFoundMsg)
		return 0, false
	}
	return id, true
}

func (h *Handler) adminList(w http.ResponseWriter, r *http.Request) {
	res, ok := adminResource(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	filters, err := filterParams(res, q)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Filter "+err.Error()+" tidak valid")
		return
	}
	page, perPage := pageParams(q, maxAdminPerPage)
	recs, total, err := fetchList(r.Context(), h.DB, res, listQuery{
		q: q.Get("q"), filters: filters, page: page, perPage: perPage,
	})
	if err == nil {
		err = loadRefIDs(r.Context(), h.DB, res, recs)
	}
	if err != nil {
		internalError(w, err)
		return
	}
	httpx.JSONPage(w, recs, httpx.PageMeta{Page: page, PerPage: perPage, Total: total})
}

// rawItem loads one row in admin (raw) form: every column incl. _en twins,
// refs fields as id arrays.
func (h *Handler) rawItem(ctx context.Context, res Resource, id int64) (record, error) {
	rec, err := fetchOne(ctx, h.DB, res, false, "id", id)
	if err != nil {
		return nil, err
	}
	if err := loadRefIDs(ctx, h.DB, res, []record{rec}); err != nil {
		return nil, err
	}
	return rec, nil
}

func (h *Handler) writeItem(w http.ResponseWriter, r *http.Request, res Resource, id int64, status int) {
	rec, err := h.rawItem(r.Context(), res, id)
	if errors.Is(err, errNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", notFoundMsg)
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	httpx.JSON(w, status, rec)
}

func (h *Handler) adminGet(w http.ResponseWriter, r *http.Request) {
	res, ok := adminResource(w, r)
	if !ok {
		return
	}
	id, ok := adminID(w, r)
	if !ok {
		return
	}
	h.writeItem(w, r, res, id, http.StatusOK)
}

func readBody(w http.ResponseWriter, r *http.Request) (map[string]json.RawMessage, bool) {
	var body map[string]json.RawMessage
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAdminBody)).Decode(&body)
	if err != nil || body == nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Body harus berupa objek JSON")
		return nil, false
	}
	return body, true
}

// slugFor returns a unique slug: from the requested slug when non-blank,
// otherwise from the SlugFrom value (fallback: current, then resource name).
func slugFor(tx *sqlx.Tx, res Resource, in *input, current record, selfID int64) (string, error) {
	base := ""
	if in.slug != nil {
		base = Slugify(*in.slug)
	}
	if base == "" {
		if v, ok := in.value(res.SlugFrom); ok && v != nil {
			base = Slugify(fmt.Sprint(v))
		} else if current != nil {
			if s, ok := current[res.SlugFrom].(string); ok {
				base = Slugify(s)
			}
		}
	}
	if base == "" {
		base = Slugify(res.Name)
	}
	return uniqueSlug(tx, res.Table, base, selfID)
}

// replaceRefs rewrites the join rows of every refs field present in in.refs.
func replaceRefs(ctx context.Context, tx *sqlx.Tx, res Resource, id int64, in *input) error {
	for _, f := range res.Fields {
		ids, ok := in.refs[f.Name]
		if f.Kind != KindRefs || !ok {
			continue
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+qi(f.JoinTable)+" WHERE "+qi(f.JoinFK)+" = ?", id); err != nil {
			return err
		}
		for _, ref := range ids {
			if _, err := tx.ExecContext(ctx, "INSERT INTO "+qi(f.JoinTable)+" ("+qi(f.JoinFK)+", "+qi(f.JoinRefFK)+") VALUES (?, ?)", id, ref); err != nil {
				return err
			}
		}
	}
	return nil
}

func logActivity(ctx context.Context, tx *sqlx.Tx, r *http.Request, action string, res Resource, id int64) error {
	u, ok := auth.CurrentUser(r)
	if !ok {
		return errors.New("activity log: no current user")
	}
	_, err := tx.ExecContext(ctx, "INSERT INTO admin_activity_logs (user_id, action, resource, resource_id) VALUES (?, ?, ?, ?)",
		u.ID, action, res.Name, id)
	return err
}

// writeDBError maps constraint violations to 409 and anything else to 500.
func writeDBError(w http.ResponseWriter, err error) {
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		switch me.Number {
		case 1062:
			httpx.Error(w, http.StatusConflict, "conflict", "Data dengan nilai yang sama sudah ada")
			return
		case 1451:
			httpx.Error(w, http.StatusConflict, "conflict", "Data masih digunakan oleh data lain")
			return
		}
	}
	internalError(w, err)
}


// autoPublish makes a published row of a VisPublished resource visible: when the
// resulting status is "published" and published_at is empty, it is set to now (UTC).
func autoPublish(res Resource, in *input, current record) {
	if res.Visibility != VisPublished {
		return
	}
	if _, ok := res.Field("status"); !ok {
		return
	}
	if _, ok := res.Field("published_at"); !ok {
		return
	}
	status, pub := any(nil), any(nil)
	if current != nil {
		status, pub = current["status"], current["published_at"]
	}
	if v, ok := in.value("status"); ok {
		status = v
	}
	if v, ok := in.value("published_at"); ok {
		pub = v
		for i, c := range in.cols {
			if c == "published_at" && v == nil {
				in.cols = append(in.cols[:i], in.cols[i+1:]...)
				in.vals = append(in.vals[:i], in.vals[i+1:]...)
				break
			}
		}
	}
	if st, _ := status.(string); st != "published" {
		return
	}
	if pub == nil {
		in.set("published_at", time.Now().UTC())
	} else if str, ok := pub.(string); ok && str == "" {
		in.set("published_at", time.Now().UTC())
	}
}

func (h *Handler) adminCreate(w http.ResponseWriter, r *http.Request) {
	res, ok := adminResource(w, r)
	if !ok {
		return
	}
	body, ok := readBody(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	in, errs, err := parseInput(ctx, h.DB, res, body, true, 0)
	if err != nil {
		internalError(w, err)
		return
	}
	if errs != nil {
		httpx.ValidationError(w, errs)
		return
	}
	autoPublish(res, in, nil)
	tx, err := h.DB.BeginTxx(ctx, nil)
	if err != nil {
		internalError(w, err)
		return
	}
	defer tx.Rollback()

	if res.HasSlug {
		s, err := slugFor(tx, res, in, nil, 0)
		if err != nil {
			internalError(w, err)
			return
		}
		in.set("slug", s)
	}
	cols := make([]string, len(in.cols))
	for i, c := range in.cols {
		cols[i] = qi(c)
	}
	query := "INSERT INTO " + qi(res.Table) + " (" + strings.Join(cols, ", ") + ") VALUES (" +
		strings.TrimSuffix(strings.Repeat("?, ", len(cols)), ", ") + ")"
	result, err := tx.ExecContext(ctx, query, in.vals...)
	if err != nil {
		writeDBError(w, err)
		return
	}
	id, err := result.LastInsertId()
	if err == nil {
		err = replaceRefs(ctx, tx, res, id, in)
	}
	if err == nil {
		err = logActivity(ctx, tx, r, "create", res, id)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		writeDBError(w, err)
		return
	}
	h.writeItem(w, r, res, id, http.StatusCreated)
}

func (h *Handler) adminUpdate(w http.ResponseWriter, r *http.Request) {
	res, ok := adminResource(w, r)
	if !ok {
		return
	}
	id, ok := adminID(w, r)
	if !ok {
		return
	}
	body, ok := readBody(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	current, err := fetchOne(ctx, h.DB, res, false, "id", id)
	if errors.Is(err, errNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", notFoundMsg)
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	in, errs, err := parseInput(ctx, h.DB, res, body, false, id)
	if err != nil {
		internalError(w, err)
		return
	}
	if errs != nil {
		httpx.ValidationError(w, errs)
		return
	}
	autoPublish(res, in, current)
	tx, err := h.DB.BeginTxx(ctx, nil)
	if err != nil {
		internalError(w, err)
		return
	}
	defer tx.Rollback()

	if res.HasSlug && in.slug != nil {
		s, err := slugFor(tx, res, in, current, id)
		if err != nil {
			internalError(w, err)
			return
		}
		in.set("slug", s)
	}
	if len(in.cols) > 0 {
		sets := make([]string, len(in.cols))
		for i, c := range in.cols {
			sets[i] = qi(c) + " = ?"
		}
		args := append(append([]any{}, in.vals...), id)
		if _, err := tx.ExecContext(ctx, "UPDATE "+qi(res.Table)+" SET "+strings.Join(sets, ", ")+" WHERE `id` = ?", args...); err != nil {
			writeDBError(w, err)
			return
		}
	}
	err = replaceRefs(ctx, tx, res, id, in)
	if err == nil {
		err = logActivity(ctx, tx, r, "update", res, id)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		writeDBError(w, err)
		return
	}
	h.writeItem(w, r, res, id, http.StatusOK)
}

func (h *Handler) adminDelete(w http.ResponseWriter, r *http.Request) {
	res, ok := adminResource(w, r)
	if !ok {
		return
	}
	id, ok := adminID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	tx, err := h.DB.BeginTxx(ctx, nil)
	if err != nil {
		internalError(w, err)
		return
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "DELETE FROM "+qi(res.Table)+" WHERE `id` = ?", id)
	if err != nil {
		writeDBError(w, err)
		return
	}
	if n, _ := result.RowsAffected(); n == 0 {
		httpx.Error(w, http.StatusNotFound, "not_found", notFoundMsg)
		return
	}
	err = logActivity(ctx, tx, r, "delete", res, id)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		writeDBError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
