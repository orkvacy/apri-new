// Package legacy copies content from the old Laravel site (MariaDB + public
// disk) into the new platform. It only reads from the source.
package legacy

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jmoiron/sqlx"
)

// Options configures a Run.
type Options struct {
	// LegacyBaseURL is the old site's public URL (e.g. https://apri.or.id);
	// absolute links to it are treated as local.
	LegacyBaseURL string
	// DryRun computes the report inside a transaction that is rolled back and
	// copies no files.
	DryRun bool
}

type row map[string]any

func (r row) str(c string) string {
	if s, ok := r[c].(string); ok {
		return s
	}
	return ""
}

// val returns the value as written to the new DB (nil for NULL).
func (r row) val(c string) any { return r[c] }

func (r row) i64(c string) int64 {
	switch v := r[c].(type) {
	case int64:
		return v
	case uint64:
		return int64(v)
	}
	return 0
}

func (r row) isNull(c string) bool { return r[c] == nil }

func (r row) tm(c string) (time.Time, bool) {
	t, ok := r[c].(time.Time)
	return t, ok
}

type runner struct {
	ctx    context.Context
	src    *sqlx.DB
	dst    *sqlx.DB
	files  FileCopier
	opts   Options
	rep    *Report
	dryTx  *sqlx.Tx
	ids    map[string]map[int64]int64 // table -> legacy id -> new id
	copied map[string]string          // rel -> "/media/rel" ("" = missing)
	missed map[string]bool
	now    time.Time

	curTable, curSlug, curCol string // context for report entries
}

func (r *runner) at(table, slug, col string) { r.curTable, r.curSlug, r.curCol = table, slug, col }

// Run migrates every supported table. It is idempotent: slugged rows are
// upserted by slug, redirects by from_path, menu items by (location, parent,
// label, url). One transaction per table; with DryRun a single transaction
// spans all tables and is rolled back.
func Run(ctx context.Context, src, dst *sqlx.DB, files FileCopier, opts Options) (Report, error) {
	r := &runner{
		ctx: ctx, src: src, dst: dst, files: files, opts: opts,
		rep:    newReport(opts.DryRun),
		ids:    map[string]map[int64]int64{},
		copied: map[string]string{},
		missed: map[string]bool{},
		now:    time.Now().UTC().Truncate(time.Second),
	}
	if opts.DryRun {
		tx, err := dst.BeginTxx(ctx, nil)
		if err != nil {
			return Report{}, err
		}
		r.dryTx = tx
		defer tx.Rollback()
	}
	steps := []struct {
		name string
		fn   func(*sqlx.Tx) error
	}{
		{"authors", func(tx *sqlx.Tx) error { return r.slugTable(tx, authorsSpec) }},
		{"categories", func(tx *sqlx.Tx) error { return r.slugTable(tx, categoriesSpec) }},
		{"tags", func(tx *sqlx.Tx) error { return r.slugTable(tx, tagsSpec) }},
		{"pages", func(tx *sqlx.Tx) error { return r.slugTable(tx, pagesSpec) }},
		{"journals", func(tx *sqlx.Tx) error { return r.slugTable(tx, journalsSpec) }},
		{"researches", func(tx *sqlx.Tx) error { return r.slugTable(tx, researchesSpec) }},
		{"activities", func(tx *sqlx.Tx) error { return r.slugTable(tx, activitiesSpec) }},
		{"collaborations", func(tx *sqlx.Tx) error { return r.slugTable(tx, collaborationsSpec) }},
		{"members", func(tx *sqlx.Tx) error { return r.slugTable(tx, membersSpec) }},
		{"posts", r.posts},
		{"post_tag", r.postTags},
		{"site_settings", r.siteSettings},
		{"menu_items", r.menuItems},
		{"redirects", r.redirects},
	}
	for _, s := range steps {
		r.rep.stat(s.name)
		if err := r.inTx(s.fn); err != nil {
			return *r.rep, fmt.Errorf("%s: %w", s.name, err)
		}
	}
	sort.Strings(r.rep.MissingFiles)
	return *r.rep, nil
}

func (r *runner) inTx(fn func(*sqlx.Tx) error) error {
	if r.opts.DryRun {
		return fn(r.dryTx)
	}
	tx, err := r.dst.BeginTxx(r.ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// load reads all rows of a legacy table.
func (r *runner) load(query string) ([]row, error) {
	rows, err := r.src.QueryxContext(r.ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []row
	for rows.Next() {
		m := map[string]any{}
		if err := rows.MapScan(m); err != nil {
			return nil, err
		}
		for k, v := range m {
			if b, ok := v.([]byte); ok {
				m[k] = string(b)
			}
		}
		out = append(out, row(m))
	}
	return out, rows.Err()
}

func (r *runner) setID(table string, legacy, id int64) {
	if r.ids[table] == nil {
		r.ids[table] = map[int64]int64{}
	}
	r.ids[table][legacy] = id
}

func (r *runner) ts(rw row, c string, fallback time.Time) time.Time {
	if t, ok := rw.tm(c); ok && !t.IsZero() {
		return t
	}
	return fallback
}

// ---- files ---------------------------------------------------------------

// splitRef decides what a file column value refers to. It returns the
// storage-relative path to copy, or external (non-empty) when the value is a
// URL outside the legacy storage, which is kept untouched.
func (r *runner) splitRef(v string) (rel, external string) {
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, "/media/") {
		return "", v
	}
	if strings.HasPrefix(v, "http://") || strings.HasPrefix(v, "https://") {
		u, err := url.Parse(v)
		if err == nil && stripWWW(u.Host) == stripWWW(legacyHost(r.opts.LegacyBaseURL)) && strings.HasPrefix(u.Path, "/storage/") {
			return unescape(strings.TrimPrefix(u.Path, "/storage/")), ""
		}
		return "", v
	}
	v = strings.TrimPrefix(v, "/storage/")
	return strings.TrimLeft(v, "/"), ""
}

func stripWWW(h string) string { return strings.TrimPrefix(strings.ToLower(h), "www.") }

// copyRel copies one legacy file (or just checks it on a dry run) and returns
// its new URL, or "" when the file is missing.
func (r *runner) copyRel(rel string) (string, error) {
	if !Servable(rel) {
		r.rep.Unservable = append(r.rep.Unservable, UnservableFile{r.curTable, r.curSlug, r.curCol, rel})
		return "", nil
	}
	if u, ok := r.copied[rel]; ok {
		return u, nil
	}
	var u string
	if r.opts.DryRun {
		exists := true
		if c, ok := r.files.(existsChecker); ok {
			exists = c.Exists(rel)
		}
		if exists {
			u = "/media/" + rel
		}
	} else {
		var err error
		u, err = r.files.Copy(rel)
		if err != nil {
			if !errors.Is(err, ErrMissing) {
				return "", fmt.Errorf("copy %s: %w", rel, err)
			}
			u = ""
		}
	}
	if u == "" && !r.missed[rel] {
		r.missed[rel] = true
		r.rep.MissingFiles = append(r.rep.MissingFiles, rel)
	}
	r.copied[rel] = u
	return u, nil
}

// file converts a legacy file column into the new URL (nil when empty/missing).
func (r *runner) file(v any) (any, error) {
	s, ok := v.(string)
	if !ok || strings.TrimSpace(s) == "" {
		return nil, nil
	}
	rel, external := r.splitRef(s)
	if external != "" {
		return external, nil
	}
	u, err := r.copyRel(rel)
	if err != nil {
		return nil, err
	}
	if u == "" {
		return nil, nil
	}
	return u, nil
}

// html rewrites storage links and copies the files they reference.
func (r *runner) html(v any) (any, error) {
	s, ok := v.(string)
	if !ok {
		return nil, nil
	}
	for _, p := range StoragePaths(s, r.opts.LegacyBaseURL) {
		if _, err := r.copyRel(p); err != nil {
			return nil, err
		}
	}
	out := RewriteHTML(s, r.opts.LegacyBaseURL)
	for _, l := range LeftoverStorage(out, r.opts.LegacyBaseURL) {
		r.rep.note("%s %s %s: leftover /storage/ reference not rewritten: %s", r.curTable, r.curSlug, r.curCol, l)
	}
	return out, nil
}

func jsonVal(v any) any {
	s, ok := v.(string)
	if !ok || !json.Valid([]byte(s)) {
		return nil
	}
	return s
}

func truncate(v any, max int) any {
	s, ok := v.(string)
	if !ok || max <= 0 || utf8.RuneCountInString(s) <= max {
		return v
	}
	rs := []rune(s)
	return string(rs[:max])
}

// ---- generic upsert ------------------------------------------------------

// upsert inserts or updates a row identified by the unique column key and
// returns its id and whether it already existed. Columns named created_at
// and the key itself are not touched on update.
func (r *runner) upsert(tx *sqlx.Tx, table, key string, names []string, vals []any) (id int64, existed bool, err error) {
	keyVal := vals[indexOf(names, key)]
	err = tx.GetContext(r.ctx, &id, "SELECT id FROM `"+table+"` WHERE `"+key+"`=?", keyVal)
	switch {
	case err == nil:
		existed = true
	case errors.Is(err, sql.ErrNoRows):
		err = nil
	default:
		return 0, false, err
	}
	cols := make([]string, len(names))
	ph := make([]string, len(names))
	var upd []string
	for i, n := range names {
		cols[i] = "`" + n + "`"
		ph[i] = "?"
		if n != key && n != "created_at" {
			upd = append(upd, "`"+n+"`=VALUES(`"+n+"`)")
		}
	}
	q := "INSERT INTO `" + table + "` (" + strings.Join(cols, ",") + ") VALUES (" + strings.Join(ph, ",") +
		") ON DUPLICATE KEY UPDATE " + strings.Join(upd, ",")
	if _, err = tx.ExecContext(r.ctx, q, vals...); err != nil {
		return 0, false, err
	}
	if err = tx.GetContext(r.ctx, &id, "SELECT id FROM `"+table+"` WHERE `"+key+"`=?", keyVal); err != nil {
		return 0, false, err
	}
	return id, existed, nil
}

func indexOf(s []string, v string) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

func (r *runner) count(table string, existed bool) {
	if existed {
		r.rep.stat(table).Updated++
	} else {
		r.rep.stat(table).Inserted++
	}
}

func (r *runner) skip(table, format string, args ...any) {
	r.rep.stat(table).Skipped++
	r.rep.note("%s: %s", table, fmt.Sprintf(format, args...))
}

// ---- declarative tables --------------------------------------------------

type kind int

const (
	kPlain kind = iota
	kFile
	kJSON
	kHTML
	kStatus
	kConst
)

type col struct {
	dst, src string
	kind     kind
	max      int
	val      any // kConst
}

type spec struct {
	table      string
	cols       []col
	slugAlias  map[string]string
	withParent bool            // categories: second pass sets parent_id
	draftSlugs map[string]bool // legacy slugs imported with status draft
}

func p(name string, max ...int) col {
	c := col{dst: name, src: name}
	if len(max) > 0 {
		c.max = max[0]
	}
	return c
}
func f(name string) col        { return col{dst: name, src: name, kind: kFile} }
func j(name string) col        { return col{dst: name, src: name, kind: kJSON} }
func from(dst, src string) col { return col{dst: dst, src: src} }
func active() col              { return p("is_active") }
func sortOrder() col           { return p("sort_order") }
func phone() col               { return p("contact_phone", 50) }

var (
	authorsSpec = spec{table: "authors", cols: []col{
		from("name", "display_name"), p("bio"), {dst: "avatar_image", src: "avatar_path", kind: kFile},
		{dst: "is_active", kind: kConst, val: 1},
	}}
	categoriesSpec = spec{table: "categories", withParent: true, cols: []col{
		p("name"), p("description"), sortOrder(), active(),
	}}
	tagsSpec  = spec{table: "tags", cols: []col{p("name")}}
	pagesSpec = spec{table: "pages", slugAlias: pageSlugAlias, draftSlugs: staticRouteSlugs, cols: []col{
		p("title"), {dst: "status", src: "status", kind: kStatus}, p("excerpt"),
		{dst: "body_html", src: "body_html", kind: kHTML}, p("meta_title"), p("meta_description"),
		f("og_image"), p("published_at"),
	}}
	journalsSpec = spec{table: "journals", cols: []col{
		p("title"), p("institution_name"), p("journal_type", 100), p("accreditation_level", 100),
		p("publication_period", 100), p("journal_url", 512), j("indexing_platforms"), f("cover_image"),
		f("collaboration_letter_path"), f("collaboration_certificate_path"), p("description"),
		p("contact_person"), phone(), sortOrder(), active(),
	}}
	researchesSpec = spec{table: "researches", cols: []col{
		p("title"), p("institution_name"), p("research_category", 100), p("status", 50), p("year_label", 50),
		p("location"), p("research_url", 512), j("keywords"), f("cover_image"), f("proposal_document_path"),
		f("report_document_path"), p("description"), p("lead_researcher"), p("contact_person"), phone(),
		sortOrder(), active(),
	}}
	activitiesSpec = spec{table: "activities", cols: []col{
		p("title"), p("organizer_name"), p("activity_type", 100), p("status", 50), p("schedule_label"),
		p("location"), p("activity_url", 512), j("tags"), f("cover_image"), f("document_path"),
		p("gallery_link", 512), p("description"), p("contact_person"), phone(), sortOrder(), active(),
	}}
	collaborationsSpec = spec{table: "collaborations", cols: []col{
		p("title"), p("partner_name"), p("collaboration_type", 100), p("status", 50), p("period_label"),
		p("location"), p("collaboration_url", 512), j("focus_areas"), f("cover_image"),
		f("mou_document_path"), f("loa_document_path"), p("description"), p("contact_person"), phone(),
		sortOrder(), active(),
	}}
	membersSpec = spec{table: "members", cols: []col{
		p("name"), p("role_title"), p("institution_name"), p("membership_type", 100), p("expertise_area"),
		p("region"), p("profile_url", 512), f("avatar_image"), f("cv_document_path"), p("bio"),
		p("contact_email"), phone(), sortOrder(), active(),
	}}
)

func (r *runner) convert(c col, rw row) (any, error) {
	switch c.kind {
	case kConst:
		return c.val, nil
	case kFile:
		return r.file(rw.val(c.src))
	case kJSON:
		return jsonVal(rw.val(c.src)), nil
	case kHTML:
		return r.html(rw.val(c.src))
	case kStatus:
		return mapStatus(rw.str(c.src)), nil
	}
	return truncate(rw.val(c.src), c.max), nil
}

// slugTable migrates one table declared by a spec, upserting by slug.
func (r *runner) slugTable(tx *sqlx.Tx, sp spec) error {
	rows, err := r.load("SELECT * FROM `" + sp.table + "` ORDER BY id")
	if err != nil {
		return err
	}
	hasAbout := false
	if sp.table == "pages" {
		for _, rw := range rows {
			hasAbout = hasAbout || strings.TrimSpace(rw.str("slug")) == "about"
		}
	}
	for _, rw := range rows {
		orig := strings.TrimSpace(rw.str("slug"))
		slug := orig
		if hasAbout && orig == "tentang" {
			r.skip(sp.table, "legacy id %d: slug tentang superseded by about", rw.i64("id"))
			continue
		}
		if a, ok := sp.slugAlias[slug]; ok {
			slug = a
		}
		if slug == "" || len(slug) > 191 {
			r.skip(sp.table, "legacy id %d: unusable slug %q", rw.i64("id"), slug)
			continue
		}
		names := []string{"slug"}
		vals := []any{slug}
		for _, c := range sp.cols {
			r.at(sp.table, slug, c.dst)
			v, err := r.convert(c, rw)
			if err != nil {
				return err
			}
			if c.kind == kStatus && sp.draftSlugs[orig] {
				v = "draft"
			}
			if sp.table == "pages" && orig == "about" {
				// about becomes the /tentang page: always published
				if c.dst == "status" {
					v = "published"
				}
				if c.dst == "published_at" && v == nil {
					v = r.ts(rw, "created_at", r.now)
				}
			}
			names = append(names, c.dst)
			vals = append(vals, v)
		}
		created := r.ts(rw, "created_at", r.now)
		names = append(names, "created_at", "updated_at")
		vals = append(vals, created, r.ts(rw, "updated_at", created))
		id, existed, err := r.upsert(tx, sp.table, "slug", names, vals)
		if err != nil {
			return fmt.Errorf("legacy id %d (%s): %w", rw.i64("id"), slug, err)
		}
		r.setID(sp.table, rw.i64("id"), id)
		r.count(sp.table, existed)
	}
	if sp.withParent {
		for _, rw := range rows {
			if rw.isNull("parent_id") {
				continue
			}
			child, parent := r.ids[sp.table][rw.i64("id")], r.ids[sp.table][rw.i64("parent_id")]
			if child == 0 || parent == 0 || child == parent {
				continue
			}
			if _, err := tx.ExecContext(r.ctx, "UPDATE `"+sp.table+"` SET parent_id=? WHERE id=?", parent, child); err != nil {
				return err
			}
		}
	}
	return nil
}

// ---- posts ---------------------------------------------------------------

func (r *runner) posts(tx *sqlx.Tx) error {
	rows, err := r.load("SELECT * FROM posts ORDER BY id")
	if err != nil {
		return err
	}
	for _, rw := range rows {
		id := rw.i64("id")
		slug := strings.TrimSpace(rw.str("slug"))
		if !rw.isNull("deleted_at") {
			r.skip("posts", "legacy id %d (%s): soft-deleted", id, slug)
			continue
		}
		if slug == "" || len(slug) > 191 {
			r.skip("posts", "legacy id %d: unusable slug %q", id, slug)
			continue
		}
		author := r.ids["authors"][rw.i64("author_id")]
		if author == 0 {
			r.skip("posts", "legacy id %d (%s): author %d not migrated", id, slug, rw.i64("author_id"))
			continue
		}
		var category any
		if c := r.ids["categories"][rw.i64("category_id")]; c != 0 {
			category = c
		}

		created := r.ts(rw, "created_at", r.now)
		status, published := "draft", any(nil)
		pub, hasPub := rw.tm("published_at")
		sched, hasSched := rw.tm("scheduled_at")
		switch rw.str("status") {
		case "published":
			status = "published"
			if hasPub {
				published = pub
			} else if hasSched {
				published = sched
			} else {
				published = created
			}
		case "scheduled":
			if hasSched {
				status, published = "published", sched
			}
		case "archived":
			status = "archived"
			if hasPub {
				published = pub
			}
		}
		r.at("posts", slug, "content_html")
		html, err := r.html(rw.val("content_html"))
		if err != nil {
			return err
		}
		if html == nil {
			html = ""
		}
		r.at("posts", slug, "featured_image")
		feat, err := r.file(rw.val("featured_image"))
		if err != nil {
			return err
		}
		reading := rw.i64("reading_time")
		if reading < 1 {
			reading = 1
		}
		names := []string{"slug", "author_id", "category_id", "title", "excerpt", "content_html", "featured_image",
			"is_featured", "meta_title", "meta_description", "canonical_url", "reading_time", "status",
			"published_at", "created_at", "updated_at"}
		vals := []any{slug, author, category, truncate(rw.val("title"), 255), rw.val("excerpt"), html, feat,
			rw.i64("is_featured"), truncate(rw.val("meta_title"), 255), truncate(rw.val("meta_description"), 512),
			truncate(rw.val("canonical_url"), 512), reading, status, published, created, r.ts(rw, "updated_at", created)}
		newID, existed, err := r.upsert(tx, "posts", "slug", names, vals)
		if err != nil {
			return fmt.Errorf("legacy id %d (%s): %w", id, slug, err)
		}
		r.setID("posts", id, newID)
		r.count("posts", existed)
	}
	return nil
}

func (r *runner) postTags(tx *sqlx.Tx) error {
	rows, err := r.load("SELECT post_id, tag_id FROM post_tag ORDER BY id")
	if err != nil {
		return err
	}
	for _, rw := range rows {
		post, tag := r.ids["posts"][rw.i64("post_id")], r.ids["tags"][rw.i64("tag_id")]
		if post == 0 || tag == 0 {
			r.rep.stat("post_tag").Skipped++
			continue
		}
		res, err := tx.ExecContext(r.ctx, "INSERT IGNORE INTO post_tag (post_id, tag_id) VALUES (?,?)", post, tag)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		r.count("post_tag", n == 0)
	}
	return nil
}

// ---- site settings -------------------------------------------------------

func (r *runner) siteSettings(tx *sqlx.Tx) error {
	rows, err := r.load("SELECT * FROM site_settings ORDER BY id LIMIT 1")
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	rw := rows[0]
	name := strings.TrimSpace(rw.str("site_name"))
	if name == "" || strings.EqualFold(name, "Apri Magazine") {
		name = "APRI"
	}
	var logo, logoAlt, favicon, og any
	for _, x := range []struct {
		dst *any
		col string
	}{{&logo, "logo_path"}, {&logoAlt, "logo_alt_path"}, {&favicon, "favicon_path"}, {&og, "default_og_image_path"}} {
		r.at("site_settings", "1", x.col)
		if *x.dst, err = r.file(rw.val(x.col)); err != nil {
			return err
		}
	}
	metaDesc := rw.val("home_meta_description")
	if s, _ := metaDesc.(string); strings.TrimSpace(s) == "" {
		metaDesc = rw.val("default_meta_description")
	}
	color := rw.str("primary_color")
	if color == "" {
		color = "#2F8E4A"
	}
	cols := []string{"site_name", "tagline", "logo_path", "logo_alt_path", "favicon_path", "default_og_image",
		"primary_color", "social_links", "meta_title", "meta_description"}
	vals := []any{name, truncate(rw.val("site_tagline"), 255), logo, logoAlt, favicon, og,
		truncate(color, 20), jsonVal(rw.val("social_links")), truncate(rw.val("home_meta_title"), 255), truncate(metaDesc, 512)}

	var exists int
	if err := tx.GetContext(r.ctx, &exists, "SELECT COUNT(*) FROM site_settings WHERE id=1"); err != nil {
		return err
	}
	if exists == 0 {
		q := "INSERT INTO site_settings (id,`" + strings.Join(cols, "`,`") + "`) VALUES (1," + strings.TrimSuffix(strings.Repeat("?,", len(cols)), ",") + ")"
		if _, err := tx.ExecContext(r.ctx, q, vals...); err != nil {
			return err
		}
		r.count("site_settings", false)
		return nil
	}
	q := "UPDATE site_settings SET `" + strings.Join(cols, "`=?,`") + "`=? WHERE id=1"
	if _, err := tx.ExecContext(r.ctx, q, vals...); err != nil {
		return err
	}
	r.count("site_settings", true)
	return nil
}

// ---- menus ---------------------------------------------------------------

var schemeRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)

// localize converts a legacy URL to the new site's form: absolute links to
// the legacy site become local paths, local paths go through MapPath, "#"
// anchors and http, https, mailto and tel URLs are kept. Anything else
// (javascript:, data:, scheme-relative //host, control characters) is
// rejected (ok=false).
func (r *runner) localize(raw string) (string, bool) {
	u := strings.TrimSpace(raw)
	if u == "" {
		return "#", true
	}
	for _, c := range u {
		if c < 0x20 || c == 0x7f {
			return "", false
		}
	}
	if strings.HasPrefix(u, "//") {
		return "", false
	}
	m := schemeRE.FindString(u)
	isHTTP := strings.EqualFold(m, "http:") || strings.EqualFold(m, "https:")
	if !isHTTP && strings.Contains(u, "\\") {
		// browsers treat "\" like "/": "\evil.com" would become "//evil.com"
		return "", false
	}
	if m != "" {
		switch strings.ToLower(strings.TrimSuffix(m, ":")) {
		case "mailto", "tel":
			return u, true
		case "http", "https":
			pu, err := url.Parse(u)
			if err != nil {
				return "", false
			}
			lh := strings.TrimPrefix(strings.ToLower(legacyHost(r.opts.LegacyBaseURL)), "www.")
			if lh == "" || strings.TrimPrefix(strings.ToLower(pu.Host), "www.") != lh {
				return u, true
			}
			u = pu.EscapedPath()
			if u == "" {
				u = "/"
			}
			if pu.RawQuery != "" {
				u += "?" + pu.RawQuery
			}
		default:
			return "", false
		}
	}
	if strings.HasPrefix(u, "#") {
		return u, true
	}
	if !strings.HasPrefix(u, "/") {
		u = "/" + u
	}
	return MapPath(u), true
}

func (r *runner) menuURL(rw row, cats, posts map[int64]string) (string, bool) {
	switch rw.str("type") {
	case "named_route":
		path, ok := routePaths[rw.str("route_name")]
		if !ok {
			return "", false
		}
		return r.localize(path)
	case "category":
		if s := cats[rw.i64("linked_category_id")]; s != "" {
			return r.localize("/category/" + url.PathEscape(s))
		}
		return r.localize("/category")
	case "post":
		if s := posts[rw.i64("linked_post_id")]; s != "" {
			return r.localize("/posts/" + url.PathEscape(s))
		}
		return "", false
	}
	return r.localize(rw.str("url"))
}

func (r *runner) menuItems(tx *sqlx.Tx) error {
	menus, err := r.load("SELECT * FROM menus")
	if err != nil {
		return err
	}
	loc := map[int64]string{}
	for _, m := range menus {
		if m.i64("is_active") == 0 {
			continue
		}
		if l, ok := menuLocations[m.str("location")]; ok {
			loc[m.i64("id")] = l
		}
	}
	slugs := func(table string) (map[int64]string, error) {
		rs, err := r.load("SELECT id, slug FROM `" + table + "`")
		if err != nil {
			return nil, err
		}
		out := map[int64]string{}
		for _, x := range rs {
			out[x.i64("id")] = x.str("slug")
		}
		return out, nil
	}
	cats, err := slugs("categories")
	if err != nil {
		return err
	}
	posts, err := slugs("posts")
	if err != nil {
		return err
	}
	items, err := r.load("SELECT * FROM menu_items ORDER BY menu_id, sort_order, id")
	if err != nil {
		return err
	}
	pending := items[:0:0]
	for _, it := range items {
		l := loc[it.i64("menu_id")]
		switch {
		case l == "":
			r.skip("menu_items", "legacy id %d (%s): menu %d has no new location", it.i64("id"), it.str("label"), it.i64("menu_id"))
		case it.i64("is_active") == 0:
			r.skip("menu_items", "legacy id %d (%s): inactive", it.i64("id"), it.str("label"))
		default:
			pending = append(pending, it)
		}
	}
	for len(pending) > 0 {
		var next []row
		for _, it := range pending {
			var parent any
			if !it.isNull("parent_id") {
				pid := r.ids["menu_items"][it.i64("parent_id")]
				if pid == 0 {
					next = append(next, it)
					continue
				}
				parent = pid
			}
			if err := r.menuItem(tx, it, loc[it.i64("menu_id")], parent, cats, posts); err != nil {
				return err
			}
		}
		if len(next) == len(pending) {
			for _, it := range next {
				r.skip("menu_items", "legacy id %d (%s): parent %d not migrated", it.i64("id"), it.str("label"), it.i64("parent_id"))
			}
			break
		}
		pending = next
	}
	return nil
}

func (r *runner) menuItem(tx *sqlx.Tx, it row, location string, parent any, cats, posts map[int64]string) error {
	u, ok := r.menuURL(it, cats, posts)
	if !ok {
		r.skip("menu_items", "legacy id %d (%s): unresolvable or unsafe link (type %s, route %q, url %q)", it.i64("id"), it.str("label"), it.str("type"), it.str("route_name"), it.str("url"))
		return nil
	}
	if len(u) > 512 {
		r.skip("menu_items", "legacy id %d (%s): url too long", it.i64("id"), it.str("label"))
		return nil
	}
	label := truncate(it.str("label"), 255)
	created := r.ts(it, "created_at", r.now)
	var id int64
	err := tx.GetContext(r.ctx, &id, "SELECT id FROM menu_items WHERE location=? AND label=? AND url=? AND parent_id <=> ? ORDER BY id LIMIT 1",
		location, label, u, parent)
	switch {
	case err == nil:
		if _, err := tx.ExecContext(r.ctx, "UPDATE menu_items SET sort_order=?, open_new_tab=? WHERE id=?",
			it.i64("sort_order"), it.i64("open_in_new_tab"), id); err != nil {
			return err
		}
		r.count("menu_items", true)
	case errors.Is(err, sql.ErrNoRows):
		res, err := tx.ExecContext(r.ctx, "INSERT INTO menu_items (location, parent_id, label, url, sort_order, open_new_tab, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?)",
			location, parent, label, u, it.i64("sort_order"), it.i64("open_in_new_tab"), created, r.ts(it, "updated_at", created))
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		r.count("menu_items", false)
	default:
		return err
	}
	r.setID("menu_items", it.i64("id"), id)
	return nil
}

// ---- redirects -----------------------------------------------------------

func localPath(p string) bool {
	return strings.HasPrefix(p, "/") && !strings.HasPrefix(p, "//") && !strings.HasPrefix(p, "/\\")
}

func (r *runner) redirects(tx *sqlx.Tx) error {
	rows, err := r.load("SELECT * FROM redirects ORDER BY id")
	if err != nil {
		return err
	}
	for _, rw := range rows {
		id := rw.i64("id")
		from := strings.TrimSpace(rw.str("from_path"))
		if from != "" && !strings.HasPrefix(from, "/") {
			from = "/" + from
		}
		to, toOK := r.localize(rw.str("to_url"))
		if !toOK {
			to = ""
		}
		code := rw.i64("status_code")
		switch {
		case !localPath(from) || len(from) > 191:
			r.skip("redirects", "legacy id %d: invalid from_path %q", id, rw.str("from_path"))
		case !localPath(to) || len(to) > 512:
			r.skip("redirects", "legacy id %d (%s): to_url %q is not a local path", id, from, rw.str("to_url"))
		case from == to:
			r.skip("redirects", "legacy id %d (%s): from equals to", id, from)
		case code != 301 && code != 302 && code != 307 && code != 308:
			r.skip("redirects", "legacy id %d (%s): status %d not allowed", id, from, code)
		default:
			created := r.ts(rw, "created_at", r.now)
			_, existed, err := r.upsert(tx, "redirects", "from_path",
				[]string{"from_path", "to_path", "status_code", "is_active", "created_at", "updated_at"},
				[]any{from, to, code, rw.i64("is_active"), created, r.ts(rw, "updated_at", created)})
			if err != nil {
				return fmt.Errorf("legacy id %d (%s): %w", id, from, err)
			}
			r.count("redirects", existed)
		}
	}
	return nil
}
