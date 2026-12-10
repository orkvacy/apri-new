package content

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

// errNotFound is returned when a single-row lookup matches nothing.
var errNotFound = errors.New("not found")

// qi quotes a trusted identifier taken from a descriptor.
func qi(name string) string { return "`" + name + "`" }

// colSpec is one selected column and how to decode it.
type colSpec struct {
	col  string
	kind Kind
}

// selectCols lists the columns read for a resource: id, slug, every field
// column (plus its _en twin), created_at, updated_at.
func selectCols(res Resource) []colSpec {
	cols := []colSpec{{"id", KindInt}}
	if res.HasSlug {
		cols = append(cols, colSpec{"slug", KindText})
	}
	for _, f := range res.Fields {
		if !f.HasColumn() {
			continue
		}
		cols = append(cols, colSpec{f.Name, f.Kind})
		if f.Translatable {
			cols = append(cols, colSpec{f.Name + "_en", f.Kind})
		}
	}
	return append(cols, colSpec{"created_at", KindDatetime}, colSpec{"updated_at", KindDatetime})
}

func colList(cols []colSpec) string {
	names := make([]string, len(cols))
	for i, c := range cols {
		names[i] = qi(c.col)
	}
	return strings.Join(names, ", ")
}

// record is one row keyed by column name, values decoded by kind. For refs
// fields (admin reads) the key is the field name and the value []int64.
type record map[string]any

// where accumulates SQL conditions and their parameters.
type where struct {
	conds []string
	args  []any
}

func (w *where) add(cond string, args ...any) {
	w.conds = append(w.conds, cond)
	w.args = append(w.args, args...)
}

func (w *where) sql() string {
	if len(w.conds) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(w.conds, " AND ")
}

// visibilityCond restricts rows to those the public may see.
func visibilityCond(res Resource) string {
	switch res.Visibility {
	case VisActiveFlag:
		return "`is_active` = 1"
	case VisPublished:
		return "`status` = 'published' AND `published_at` IS NOT NULL AND `published_at` <= UTC_TIMESTAMP()"
	}
	return ""
}

// filterValue is a validated equality filter on a Filterable field.
type filterValue struct {
	field Field
	value any
}

// listQuery selects one page of a resource.
type listQuery struct {
	public  bool
	q       string
	filters []filterValue
	page    int
	perPage int
	// slugs are validated slug filters (param -> slug); extra are fixed
	// conditions built by the server with placeholders only.
	slugs []slugValue
	extra []extraCond
}

type slugValue struct {
	filter SlugFilter
	slug   string
}

type extraCond struct {
	sql  string
	args []any
}

// slugCond builds the condition for a slug filter. Identifiers come from
// descriptors; the slug is a parameter.
func slugCond(res Resource, sv slugValue) (string, []any) {
	f := sv.filter
	if f.JoinTable == "" {
		return qi(f.Column) + " IN (SELECT `id` FROM " + qi(f.RefTable) + " WHERE `slug` = ?)", []any{sv.slug}
	}
	return "EXISTS (SELECT 1 FROM " + qi(f.JoinTable) + " j JOIN " + qi(f.RefTable) + " r ON r.`id` = j." + qi(f.JoinRefFK) +
		" WHERE j." + qi(f.JoinFK) + " = " + qi(res.Table) + ".`id` AND r.`slug` = ?)", []any{sv.slug}
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func buildWhere(res Resource, lq listQuery) *where {
	w := &where{}
	if lq.public {
		if c := visibilityCond(res); c != "" {
			w.add(c)
		}
	}
	for _, fv := range lq.filters {
		w.add(qi(fv.field.Name)+" = ?", fv.value)
	}
	for _, sv := range lq.slugs {
		c, a := slugCond(res, sv)
		w.add(c, a...)
	}
	for _, e := range lq.extra {
		w.add(e.sql, e.args...)
	}
	if q := strings.TrimSpace(lq.q); q != "" {
		pat := "%" + escapeLike(q) + "%"
		var ors []string
		var args []any
		for _, f := range res.Fields {
			if !f.Searchable || !f.HasColumn() {
				continue
			}
			ors = append(ors, qi(f.Name)+" LIKE ?")
			args = append(args, pat)
			if f.Translatable {
				ors = append(ors, qi(f.Name+"_en")+" LIKE ?")
				args = append(args, pat)
			}
		}
		if len(ors) > 0 {
			w.add("("+strings.Join(ors, " OR ")+")", args...)
		}
	}
	return w
}

// fetchList returns one page of records and the total match count.
func fetchList(ctx context.Context, db *sqlx.DB, res Resource, lq listQuery) ([]record, int, error) {
	w := buildWhere(res, lq)
	var total int
	if err := db.GetContext(ctx, &total, "SELECT COUNT(*) FROM "+qi(res.Table)+w.sql(), w.args...); err != nil {
		return nil, 0, err
	}
	cols := selectCols(res)
	query := "SELECT " + colList(cols) + " FROM " + qi(res.Table) + w.sql() +
		" ORDER BY " + res.DefaultOrder + " LIMIT ? OFFSET ?"
	args := append(append([]any{}, w.args...), lq.perPage, (lq.page-1)*lq.perPage)
	recs, err := queryRecords(ctx, db, cols, query, args...)
	return recs, total, err
}

// fetchOne returns the record whose column col (id or slug) equals val,
// restricted to publicly visible rows when public is true.
func fetchOne(ctx context.Context, q sqlx.QueryerContext, res Resource, public bool, col string, val any) (record, error) {
	w := &where{}
	if public {
		if c := visibilityCond(res); c != "" {
			w.add(c)
		}
	}
	w.add(qi(col)+" = ?", val)
	cols := selectCols(res)
	recs, err := queryRecords(ctx, q, cols, "SELECT "+colList(cols)+" FROM "+qi(res.Table)+w.sql()+" LIMIT 1", w.args...)
	if err != nil {
		return nil, err
	}
	if len(recs) == 0 {
		return nil, errNotFound
	}
	return recs[0], nil
}

func queryRecords(ctx context.Context, q sqlx.QueryerContext, cols []colSpec, query string, args ...any) ([]record, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []record{}
	raw := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range raw {
		ptrs[i] = &raw[i]
	}
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		rec := make(record, len(cols))
		for i, c := range cols {
			v, err := decode(c.kind, raw[i])
			if err != nil {
				return nil, fmt.Errorf("column %s: %w", c.col, err)
			}
			rec[c.col] = v
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

// decode converts a driver value into its JSON-facing Go value.
func decode(kind Kind, v any) (any, error) {
	if v == nil {
		if kind == KindList {
			return []string{}, nil
		}
		return nil, nil
	}
	switch kind {
	case KindInt, KindRef:
		switch x := v.(type) {
		case int64:
			return x, nil
		case uint64:
			return int64(x), nil
		case []byte:
			return strconv.ParseInt(string(x), 10, 64)
		}
	case KindBool:
		switch x := v.(type) {
		case int64:
			return x != 0, nil
		case bool:
			return x, nil
		case []byte:
			return string(x) != "0" && len(x) > 0, nil
		}
	case KindList:
		b := asBytes(v)
		list := []string{}
		if len(b) > 0 && json.Unmarshal(b, &list) != nil {
			var anyList []any
			if err := json.Unmarshal(b, &anyList); err != nil {
				return []string{}, nil
			}
			list = list[:0]
			for _, a := range anyList {
				list = append(list, fmt.Sprint(a))
			}
		}
		return list, nil
	case KindDate:
		if t, ok := v.(time.Time); ok {
			return t.Format("2006-01-02"), nil
		}
		s := string(asBytes(v))
		if len(s) > 10 {
			s = s[:10]
		}
		return s, nil
	case KindDatetime:
		if t, ok := v.(time.Time); ok {
			return t.UTC().Format(time.RFC3339), nil
		}
		s := string(asBytes(v))
		if t, err := time.Parse("2006-01-02 15:04:05", s); err == nil {
			return t.Format(time.RFC3339), nil
		}
		return s, nil
	default:
		return string(asBytes(v)), nil
	}
	return nil, fmt.Errorf("unexpected %T for kind %s", v, kind)
}

func asBytes(v any) []byte {
	switch x := v.(type) {
	case []byte:
		return x
	case string:
		return []byte(x)
	}
	return []byte(fmt.Sprint(v))
}

func recordIDs(recs []record) []int64 {
	ids := make([]int64, 0, len(recs))
	for _, r := range recs {
		if id, ok := r["id"].(int64); ok {
			ids = append(ids, id)
		}
	}
	return ids
}

// loadRefIDs sets every refs field of recs to the []int64 of linked ids
// (admin / raw representation).
func loadRefIDs(ctx context.Context, db sqlx.QueryerContext, res Resource, recs []record) error {
	ids := recordIDs(recs)
	for _, f := range res.Fields {
		if f.Kind != KindRefs {
			continue
		}
		links := map[int64][]int64{}
		if len(ids) > 0 {
			query, args, err := sqlx.In("SELECT "+qi(f.JoinFK)+", "+qi(f.JoinRefFK)+" FROM "+qi(f.JoinTable)+
				" WHERE "+qi(f.JoinFK)+" IN (?) ORDER BY "+qi(f.JoinRefFK), ids)
			if err != nil {
				return err
			}
			rows, err := db.QueryContext(ctx, query, args...)
			if err != nil {
				return err
			}
			for rows.Next() {
				var owner, target int64
				if err := rows.Scan(&owner, &target); err != nil {
					rows.Close()
					return err
				}
				links[owner] = append(links[owner], target)
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return err
			}
		}
		for _, r := range recs {
			id, _ := r["id"].(int64)
			l := links[id]
			if l == nil {
				l = []int64{}
			}
			r[f.Name] = l
		}
	}
	return nil
}

// resolveLocale returns "en" for "en" and "id" for anything else.
func resolveLocale(s string) string {
	if s == "en" {
		return "en"
	}
	return "id"
}

// translated returns rec[name], or rec[name_en] when locale is en and the
// English value is non-empty.
func translated(rec record, name, locale string) any {
	if locale == "en" {
		if en, ok := rec[name+"_en"].(string); ok && strings.TrimSpace(en) != "" {
			return en
		}
	}
	return rec[name]
}

// summarySelect returns the columns and key for a ref target summary
// {id, slug, name|title|…}.
func summaryCols(target Resource) ([]colSpec, Field, bool) {
	cols := []colSpec{{"id", KindInt}}
	if target.HasSlug {
		cols = append(cols, colSpec{"slug", KindText})
	}
	disp, ok := target.displayField()
	if ok {
		cols = append(cols, colSpec{disp.Name, disp.Kind})
		if disp.Translatable {
			cols = append(cols, colSpec{disp.Name + "_en", disp.Kind})
		}
	}
	return cols, disp, ok
}

func summary(target Resource, disp Field, hasDisp bool, rec record, locale string) map[string]any {
	out := map[string]any{"id": rec["id"]}
	if target.HasSlug {
		out["slug"] = rec["slug"]
	}
	if hasDisp {
		out[disp.Name] = translated(rec, disp.Name, locale)
	}
	return out
}

// refSummaries loads {id, slug, name|title} for the given ids of target.
func refSummaries(ctx context.Context, db *sqlx.DB, target Resource, ids []int64, locale string) (map[int64]map[string]any, error) {
	out := map[int64]map[string]any{}
	if len(ids) == 0 {
		return out, nil
	}
	cols, disp, hasDisp := summaryCols(target)
	query, args, err := sqlx.In("SELECT "+colList(cols)+" FROM "+qi(target.Table)+" WHERE `id` IN (?)", ids)
	if err != nil {
		return nil, err
	}
	recs, err := queryRecords(ctx, db, cols, query, args...)
	if err != nil {
		return nil, err
	}
	for _, r := range recs {
		out[r["id"].(int64)] = summary(target, disp, hasDisp, r, locale)
	}
	return out, nil
}

// refsSummaries loads, per owner id, the summaries linked through f.JoinTable.
func refsSummaries(ctx context.Context, db *sqlx.DB, f Field, ownerIDs []int64, locale string) (map[int64][]map[string]any, error) {
	out := map[int64][]map[string]any{}
	target, ok := Lookup(f.Ref)
	if !ok || len(ownerIDs) == 0 {
		return out, nil
	}
	cols, disp, hasDisp := summaryCols(target)
	sel := make([]string, len(cols))
	for i, c := range cols {
		sel[i] = "t." + qi(c.col)
	}
	query, args, err := sqlx.In("SELECT j."+qi(f.JoinFK)+", "+strings.Join(sel, ", ")+
		" FROM "+qi(f.JoinTable)+" j JOIN "+qi(target.Table)+" t ON t.`id` = j."+qi(f.JoinRefFK)+
		" WHERE j."+qi(f.JoinFK)+" IN (?) ORDER BY t.`id`", ownerIDs)
	if err != nil {
		return nil, err
	}
	recs, err := queryRecords(ctx, db, append([]colSpec{{"_owner", KindInt}}, cols...), query, args...)
	if err != nil {
		return nil, err
	}
	for _, r := range recs {
		owner := r["_owner"].(int64)
		out[owner] = append(out[owner], summary(target, disp, hasDisp, r, locale))
	}
	return out, nil
}

// publicItems converts records into locale-resolved public items with refs
// expanded. List items (list=true) omit html fields; detail items keep them.
func publicItems(ctx context.Context, db *sqlx.DB, res Resource, recs []record, locale string, list bool) ([]map[string]any, error) {
	refMaps := map[string]map[int64]map[string]any{}
	refsMaps := map[string]map[int64][]map[string]any{}
	ids := recordIDs(recs)
	for _, f := range res.Fields {
		switch f.Kind {
		case KindRef:
			target, ok := Lookup(f.Ref)
			if !ok {
				continue
			}
			var refIDs []int64
			for _, r := range recs {
				if id, ok := r[f.Name].(int64); ok {
					refIDs = append(refIDs, id)
				}
			}
			m, err := refSummaries(ctx, db, target, refIDs, locale)
			if err != nil {
				return nil, err
			}
			refMaps[f.Name] = m
		case KindRefs:
			m, err := refsSummaries(ctx, db, f, ids, locale)
			if err != nil {
				return nil, err
			}
			refsMaps[f.Name] = m
		}
	}

	items := make([]map[string]any, 0, len(recs))
	for _, r := range recs {
		item := map[string]any{"id": r["id"], "updated_at": r["updated_at"]}
		if res.HasSlug {
			item["slug"] = r["slug"]
		}
		for _, f := range res.Fields {
			if f.Private || (list && (f.Kind == KindHTML || f.DetailOnly)) {
				continue
			}
			switch f.Kind {
			case KindRef:
				var v any
				if id, ok := r[f.Name].(int64); ok {
					if s, ok := refMaps[f.Name][id]; ok {
						v = s
					}
				}
				item[refKey(f)] = v
			case KindRefs:
				l := refsMaps[f.Name][r["id"].(int64)]
				if l == nil {
					l = []map[string]any{}
				}
				item[f.Name] = l
			default:
				if f.Translatable {
					item[f.Name] = translated(r, f.Name, locale)
				} else {
					item[f.Name] = r[f.Name]
				}
			}
		}
		items = append(items, item)
	}
	return items, nil
}

// ResolveLocale returns "en" for "en" and "id" for anything else.
func ResolveLocale(s string) string { return resolveLocale(s) }

// Translate returns rec[name], or rec[name_en] when locale is "en" and the
// English value is non-empty (per-field fallback to Indonesian).
func Translate(rec map[string]any, name, locale string) any {
	return translated(record(rec), name, locale)
}
