package legacy

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"apri/api/internal/db"
	"apri/api/internal/testdb"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

//go:embed testdata/legacy_schema.sql
var legacySchema string

const legacyDBName = "apri_legacy_test"

// newLegacyDB (re)creates the legacy fixture database next to APRI_TEST_DSN.
func newLegacyDB(t *testing.T) *sqlx.DB {
	t.Helper()
	dsn := os.Getenv("APRI_TEST_DSN")
	if dsn == "" {
		t.Fatal("APRI_TEST_DSN not set")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.DBName = legacyDBName
	legacyDSN := cfg.FormatDSN()
	if err := db.RequireTestDatabase(legacyDSN); err != nil {
		t.Fatal(err)
	}
	cfg.DBName = ""
	admin, err := db.Open(cfg.FormatDSN())
	if err != nil {
		t.Fatalf("open server: %v", err)
	}
	defer admin.Close()
	if _, err := admin.Exec("DROP DATABASE IF EXISTS " + legacyDBName); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec("CREATE DATABASE " + legacyDBName + " CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		t.Fatal(err)
	}
	src, err := db.Open(legacyDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		src.Close()
		if a, err := db.Open(cfg.FormatDSN()); err == nil {
			a.Exec("DROP DATABASE IF EXISTS " + legacyDBName)
			a.Close()
		}
	})
	if _, err := src.Exec(legacySchema); err != nil {
		t.Fatalf("load legacy schema: %v", err)
	}
	return src
}

func mustExec(t *testing.T, d *sqlx.DB, q string, args ...any) {
	t.Helper()
	if _, err := d.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

func count(t *testing.T, d *sqlx.DB, table string) int {
	t.Helper()
	var n int
	if err := d.Get(&n, "SELECT COUNT(*) FROM `"+table+"`"); err != nil {
		t.Fatal(err)
	}
	return n
}

type env struct {
	src, dst          *sqlx.DB
	legacyDir, newDir string
	files             DiskCopier
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{src: newLegacyDB(t), dst: testdb.New(t), legacyDir: t.TempDir(), newDir: t.TempDir()}
	e.files = DiskCopier{LegacyDir: e.legacyDir, NewDir: e.newDir}
	return e
}

func (e *env) writeLegacy(t *testing.T, rel, content string) {
	t.Helper()
	p := filepath.Join(e.legacyDir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (e *env) run(t *testing.T, dry bool) Report {
	t.Helper()
	rep, err := Run(context.Background(), e.src, e.dst, e.files, Options{LegacyBaseURL: "http://localhost", DryRun: dry})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return rep
}

func TestMigrateJournalsAndFiles(t *testing.T) {
	e := newEnv(t)
	e.writeLegacy(t, "journals/a.jpg", "JPEGDATA")
	mustExec(t, e.src, `INSERT INTO journals (title, slug, institution_name, cover_image, indexing_platforms, description, contact_phone, is_active, sort_order) VALUES
	 ('Jurnal A','jurnal-a','Univ A','journals/a.jpg','["sinta","doaj"]','Deskripsi A','0812',1,2),
	 ('Jurnal B','jurnal-b','Univ B','journals/hilang.jpg',NULL,NULL,NULL,0,1)`)
	rep := e.run(t, false)

	if n := count(t, e.dst, "journals"); n != 2 {
		t.Fatalf("journals = %d, want 2", n)
	}
	type row struct {
		Slug        string  `db:"slug"`
		Cover       *string `db:"cover_image"`
		Title       string  `db:"title"`
		TitleEn     *string `db:"title_en"`
		Desc        *string `db:"description"`
		Active      bool    `db:"is_active"`
		Indexing    *string `db:"indexing_platforms"`
		Institution *string `db:"institution_name"`
	}
	var rows []row
	if err := e.dst.Select(&rows, "SELECT slug, cover_image, title, title_en, description, is_active, indexing_platforms, institution_name FROM journals ORDER BY slug"); err != nil {
		t.Fatal(err)
	}
	a, b := rows[0], rows[1]
	if a.Cover == nil || *a.Cover != "/media/journals/a.jpg" {
		t.Errorf("cover a = %v", a.Cover)
	}
	if a.TitleEn != nil || a.Title != "Jurnal A" || a.Desc == nil || *a.Desc != "Deskripsi A" || !a.Active {
		t.Errorf("row a = %+v", a)
	}
	if a.Indexing == nil || !strings.Contains(*a.Indexing, "sinta") {
		t.Errorf("indexing = %v", a.Indexing)
	}
	if b.Cover != nil || b.Active {
		t.Errorf("row b = %+v", b)
	}
	data, err := os.ReadFile(filepath.Join(e.newDir, "journals", "a.jpg"))
	if err != nil || string(data) != "JPEGDATA" {
		t.Errorf("copied file: %q %v", data, err)
	}
	if len(rep.MissingFiles) != 1 || rep.MissingFiles[0] != "journals/hilang.jpg" {
		t.Errorf("MissingFiles = %v", rep.MissingFiles)
	}
	if s := rep.Tables["journals"]; s == nil || s.Inserted != 2 {
		t.Errorf("journals stat = %+v", s)
	}
}

func TestMigratePostStatuses(t *testing.T) {
	e := newEnv(t)
	// Offset destination ids so legacy ids never coincide with new ids.
	mustExec(t, e.dst, "INSERT INTO authors (name, slug) VALUES ('Pra','pra-1'),('Pra','pra-2'),('Pra','pra-3')")
	mustExec(t, e.dst, "INSERT INTO categories (name, slug) VALUES ('Pra','pra-1'),('Pra','pra-2')")
	mustExec(t, e.src, "INSERT INTO authors (user_id, display_name, slug, bio) VALUES (7,'Editor','editor','Bio')")
	mustExec(t, e.src, "INSERT INTO categories (id, parent_id, name, slug) VALUES (1,NULL,'Induk','induk'),(2,1,'Anak','anak')")
	mustExec(t, e.src, "INSERT INTO tags (name, slug) VALUES ('AI','ai'),('Data','data')")
	statuses := []struct{ slug, status, sched, pub string }{
		{"s-draft", "draft", "", ""},
		{"s-review", "in_review", "", ""},
		{"s-rev", "needs_revision", "", ""},
		{"s-appr", "approved", "", ""},
		{"s-sched", "scheduled", "2026-04-08 10:56:55", ""},
		{"s-sched-null", "scheduled", "", ""},
		{"s-pub", "published", "", "2026-03-05 08:00:00"},
		{"s-arch", "archived", "", "2026-02-01 08:00:00"},
	}
	for _, s := range statuses {
		var sched, pub any
		if s.sched != "" {
			sched = s.sched
		}
		if s.pub != "" {
			pub = s.pub
		}
		mustExec(t, e.src, `INSERT INTO posts (author_id, category_id, title, slug, content_html, status, scheduled_at, published_at, reading_time, is_featured)
		  VALUES (1, 2, ?, ?, '<p>x</p>', ?, ?, ?, 3, 1)`, "T "+s.slug, s.slug, s.status, sched, pub)
	}
	mustExec(t, e.src, `INSERT INTO posts (author_id, title, slug, content_html, status, deleted_at) VALUES (1,'Dihapus','dihapus','x','published',NOW())`)
	mustExec(t, e.src, "INSERT INTO post_tag (post_id, tag_id) VALUES (1,1),(1,2),(7,2)")
	rep := e.run(t, false)

	type row struct {
		Slug     string  `db:"slug"`
		Status   string  `db:"status"`
		Pub      *string `db:"pub"`
		Author   string  `db:"aslug"`
		Category *string `db:"cslug"`
		Featured bool    `db:"is_featured"`
		Reading  int     `db:"reading_time"`
	}
	var rows []row
	err := e.dst.Select(&rows, `SELECT p.slug, p.status, DATE_FORMAT(p.published_at,'%Y-%m-%d %H:%i:%s') AS pub, a.slug AS aslug, c.slug AS cslug, p.is_featured, p.reading_time
	  FROM posts p JOIN authors a ON a.id=p.author_id LEFT JOIN categories c ON c.id=p.category_id ORDER BY p.id`)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 8 {
		t.Fatalf("posts = %d, want 8 (soft-deleted skipped)", len(rows))
	}
	want := map[string]struct{ status, pub string }{
		"s-draft": {"draft", ""}, "s-review": {"draft", ""}, "s-rev": {"draft", ""}, "s-appr": {"draft", ""},
		"s-sched": {"published", "2026-04-08 10:56:55"}, "s-sched-null": {"draft", ""},
		"s-pub": {"published", "2026-03-05 08:00:00"}, "s-arch": {"archived", "2026-02-01 08:00:00"},
	}
	for _, r := range rows {
		w := want[r.Slug]
		got := ""
		if r.Pub != nil {
			got = *r.Pub
		}
		if r.Status != w.status || got != w.pub {
			t.Errorf("%s: status=%s pub=%q, want %s %q", r.Slug, r.Status, got, w.status, w.pub)
		}
		if r.Author != "editor" || r.Category == nil || *r.Category != "anak" || !r.Featured || r.Reading != 3 {
			t.Errorf("%s: relations/fields %+v", r.Slug, r)
		}
	}
	var parent *string
	if err := e.dst.Get(&parent, "SELECT p.slug FROM categories c JOIN categories p ON p.id=c.parent_id WHERE c.slug='anak'"); err != nil || parent == nil || *parent != "induk" {
		t.Errorf("category parent = %v %v", parent, err)
	}
	var tags []string
	if err := e.dst.Select(&tags, `SELECT t.slug FROM post_tag pt JOIN posts p ON p.id=pt.post_id JOIN tags t ON t.id=pt.tag_id WHERE p.slug='s-draft' ORDER BY t.slug`); err != nil {
		t.Fatal(err)
	}
	if strings.Join(tags, ",") != "ai,data" {
		t.Errorf("tags of s-draft = %v", tags)
	}
	if n := count(t, e.dst, "post_tag"); n != 3 {
		t.Errorf("post_tag = %d, want 3", n)
	}
	if s := rep.Tables["posts"]; s == nil || s.Inserted != 8 || s.Skipped != 1 {
		t.Errorf("posts stat = %+v", s)
	}
}

func TestMigratePostHTMLRewriteAndFiles(t *testing.T) {
	e := newEnv(t)
	e.writeLegacy(t, "uploads/posts/a.jpg", "A")
	e.writeLegacy(t, "uploads/posts/feat.jpg", "F")
	mustExec(t, e.src, "INSERT INTO authors (user_id, display_name, slug) VALUES (1,'E','e')")
	mustExec(t, e.src, `INSERT INTO posts (author_id, title, slug, content_html, status, featured_image) VALUES
	 (1,'P','p','<img src="/storage/uploads/posts/a.jpg"><img src="http://localhost/storage/uploads/posts/b.jpg">','published','uploads/posts/feat.jpg')`)
	rep := e.run(t, false)
	var html, feat string
	if err := e.dst.QueryRow("SELECT content_html, featured_image FROM posts WHERE slug='p'").Scan(&html, &feat); err != nil {
		t.Fatal(err)
	}
	if html != `<img src="/media/uploads/posts/a.jpg"><img src="/media/uploads/posts/b.jpg">` || feat != "/media/uploads/posts/feat.jpg" {
		t.Errorf("html=%q feat=%q", html, feat)
	}
	for _, f := range []string{"uploads/posts/a.jpg", "uploads/posts/feat.jpg"} {
		if _, err := os.Stat(filepath.Join(e.newDir, filepath.FromSlash(f))); err != nil {
			t.Errorf("not copied: %s", f)
		}
	}
	if len(rep.MissingFiles) != 1 || rep.MissingFiles[0] != "uploads/posts/b.jpg" {
		t.Errorf("MissingFiles = %v", rep.MissingFiles)
	}
}

func TestMigrateSettingsMenusRedirectsPages(t *testing.T) {
	e := newEnv(t)
	e.writeLegacy(t, "uploads/settings/logo.png", "PNG")
	mustExec(t, e.src, `INSERT INTO site_settings (site_name, site_tagline, default_meta_description, home_meta_title, logo_path, primary_color, social_links)
	  VALUES ('Apri Magazine','Tagline lama','Deskripsi default','Judul beranda','uploads/settings/logo.png','#112233','{"facebook":"#"}')`)
	mustExec(t, e.src, "INSERT INTO categories (id, name, slug) VALUES (3,'Tech','tech')")
	mustExec(t, e.src, "INSERT INTO authors (user_id, display_name, slug) VALUES (1,'E','e')")
	mustExec(t, e.src, "INSERT INTO posts (id, author_id, title, slug, content_html, status) VALUES (5,1,'P','pos-lima','x','published')")
	mustExec(t, e.src, "INSERT INTO menus (id, name, location) VALUES (1,'Utama','primary'),(2,'Canvas','canvas'),(3,'Lain','sidebar')")
	mustExec(t, e.src, `INSERT INTO menu_items (id, menu_id, parent_id, label, type, url, route_name, linked_category_id, linked_post_id, open_in_new_tab, is_active, sort_order) VALUES
	 (10,1,NULL,'Beranda','named_route',NULL,'home',NULL,NULL,0,1,1),
	 (11,1,NULL,'Tentang','named_route',NULL,'about',NULL,NULL,0,1,2),
	 (12,1,11,'Anak','custom_url','/posts/x',NULL,NULL,NULL,0,1,1),
	 (13,1,NULL,'Kategori','category',NULL,NULL,3,NULL,0,1,3),
	 (14,1,NULL,'Posting','post',NULL,NULL,NULL,5,0,1,4),
	 (15,1,NULL,'Luar','custom_url','https://contoh.com/a',NULL,NULL,NULL,1,1,5),
	 (16,1,NULL,'Mati','named_route',NULL,'home',NULL,NULL,0,0,6),
	 (17,2,NULL,'Kontak','named_route',NULL,'contact',NULL,NULL,0,1,1),
	 (18,3,NULL,'Sidebar','named_route',NULL,'home',NULL,NULL,0,1,1)`)
	mustExec(t, e.src, `INSERT INTO redirects (from_path, to_url, status_code, is_active) VALUES
	 ('/lama','/posts/baru',301,1),
	 ('/abs','http://localhost/about',302,1),
	 ('/ext','https://evil.com/x',301,1),
	 ('/loop','/loop',301,1),
	 ('/kode','/tujuan',200,1),
	 ('//proto','/tujuan',301,1)`)
	mustExec(t, e.src, `INSERT INTO pages (title, slug, status, body_html, published_at) VALUES
	 ('Privasi','privacy-policy','published','<p>x</p>','2026-01-01 00:00:00'),
	 ('Syarat','terms-of-service','draft','<p>y</p>',NULL),
	 ('Tentang','about','published','<p>z</p>',NULL),
	 ('Lama','tentang','published','<p>old</p>',NULL),
	 ('Beranda','home','published','<p>h</p>',NULL),
	 ('Halaman','halaman-x','published','<p>h</p>',NULL)`)
	rep := e.run(t, false)

	var name string
	var tag *string
	var color, logo string
	var social *string
	if err := e.dst.QueryRow("SELECT site_name, tagline, primary_color, logo_path, social_links FROM site_settings WHERE id=1").Scan(&name, &tag, &color, &logo, &social); err != nil {
		t.Fatal(err)
	}
	if name != "APRI" || tag == nil || *tag != "Tagline lama" || color != "#112233" || logo != "/media/uploads/settings/logo.png" {
		t.Errorf("settings: %q %v %q %q", name, tag, color, logo)
	}
	if count(t, e.dst, "site_settings") != 1 {
		t.Error("site_settings should keep a single row")
	}
	var mt, md *string
	e.dst.QueryRow("SELECT meta_title, meta_description FROM site_settings WHERE id=1").Scan(&mt, &md)
	if mt == nil || *mt != "Judul beranda" || md == nil || *md != "Deskripsi default" {
		t.Errorf("meta: %v %v", mt, md)
	}

	type mi struct {
		Location string  `db:"location"`
		Label    string  `db:"label"`
		URL      string  `db:"url"`
		Parent   *string `db:"parent"`
		NewTab   bool    `db:"open_new_tab"`
	}
	var items []mi
	if err := e.dst.Select(&items, `SELECT m.location, m.label, m.url, p.label AS parent, m.open_new_tab FROM menu_items m LEFT JOIN menu_items p ON p.id=m.parent_id ORDER BY m.location, m.sort_order, m.id`); err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, i := range items {
		par := ""
		if i.Parent != nil {
			par = "<" + *i.Parent
		}
		got = append(got, fmt.Sprintf("%s:%s=%s%s", i.Location, i.Label, i.URL, par))
	}
	wantItems := []string{
		"header:Beranda=/",
		"header:Anak=/berita/x<Tentang",
		"header:Tentang=/tentang",
		"header:Kategori=/berita?kategori=tech",
		"header:Posting=/berita/pos-lima",
		"header:Luar=https://contoh.com/a",
	}
	// header items ordered by sort_order: Beranda(1), Tentang(2), Anak(1 child), ...
	sortStrings := func(s []string) string { x := append([]string{}, s...); sort.Strings(x); return strings.Join(x, "\n") }
	if sortStrings(got) != sortStrings(wantItems) {
		t.Errorf("menu items:\n got %v\nwant %v", got, wantItems)
	}
	if s := rep.Tables["menu_items"]; s == nil || s.Inserted != 6 || s.Skipped != 3 {
		t.Errorf("menu_items stat = %+v", s)
	}

	type rd struct {
		From string `db:"from_path"`
		To   string `db:"to_path"`
		Code int    `db:"status_code"`
	}
	var rds []rd
	e.dst.Select(&rds, "SELECT from_path, to_path, status_code FROM redirects ORDER BY from_path")
	if len(rds) != 2 || rds[0] != (rd{"/abs", "/tentang", 302}) || rds[1] != (rd{"/lama", "/berita/baru", 301}) {
		t.Errorf("redirects = %+v", rds)
	}
	if s := rep.Tables["redirects"]; s == nil || s.Inserted != 2 || s.Skipped != 4 {
		t.Errorf("redirects stat = %+v", s)
	}
	if len(rep.Notes) == 0 {
		t.Error("expected notes for skipped rows")
	}

	var slugs []string
	e.dst.Select(&slugs, "SELECT slug FROM pages ORDER BY slug")
	if strings.Join(slugs, ",") != "halaman-x,home,kebijakan-privasi,syarat-ketentuan,tentang" {
		t.Errorf("page slugs = %v", slugs)
	}
	var st string
	e.dst.Get(&st, "SELECT status FROM pages WHERE slug='syarat-ketentuan'")
	if st != "draft" {
		t.Errorf("page status = %s", st)
	}
	var sts []string
	e.dst.Select(&sts, "SELECT CONCAT(slug,'=',status) FROM pages WHERE slug IN ('tentang','home','halaman-x','kebijakan-privasi') ORDER BY slug")
	if strings.Join(sts, ",") != "halaman-x=published,home=draft,kebijakan-privasi=published,tentang=published" {
		t.Errorf("page statuses = %v", sts)
	}
	var body string
	e.dst.Get(&body, "SELECT body_html FROM pages WHERE slug='tentang'")
	if body != "<p>z</p>" {
		t.Errorf("tentang body = %q (about must win)", body)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	e := newEnv(t)
	e.writeLegacy(t, "journals/a.jpg", "J")
	mustExec(t, e.src, "INSERT INTO authors (user_id, display_name, slug) VALUES (1,'E','e')")
	mustExec(t, e.src, "INSERT INTO categories (id, name, slug) VALUES (1,'C','c')")
	mustExec(t, e.src, "INSERT INTO tags (name, slug) VALUES ('T','t')")
	mustExec(t, e.src, "INSERT INTO posts (author_id, category_id, title, slug, content_html, status) VALUES (1,1,'P','p','x','published')")
	mustExec(t, e.src, "INSERT INTO post_tag (post_id, tag_id) VALUES (1,1)")
	mustExec(t, e.src, "INSERT INTO journals (title, slug, institution_name, cover_image) VALUES ('J','j','U','journals/a.jpg')")
	mustExec(t, e.src, "INSERT INTO members (name, slug) VALUES ('M','m')")
	mustExec(t, e.src, "INSERT INTO menus (id, name, location) VALUES (1,'U','primary')")
	mustExec(t, e.src, "INSERT INTO menu_items (menu_id, label, type, route_name) VALUES (1,'Beranda','named_route','home')")
	mustExec(t, e.src, "INSERT INTO redirects (from_path, to_url) VALUES ('/a','/about')")
	mustExec(t, e.src, "INSERT INTO site_settings (site_name) VALUES ('Apri Magazine')")

	tables := []string{"authors", "categories", "tags", "posts", "post_tag", "journals", "members", "menu_items", "redirects", "pages", "site_settings"}
	e.run(t, false)
	before := map[string]int{}
	for _, tb := range tables {
		before[tb] = count(t, e.dst, tb)
	}
	rep := e.run(t, false)
	for _, tb := range tables {
		if n := count(t, e.dst, tb); n != before[tb] {
			t.Errorf("%s: %d rows after second run, %d after first", tb, n, before[tb])
		}
		if s := rep.Tables[tb]; s != nil && s.Inserted != 0 {
			t.Errorf("%s: second run inserted=%d", tb, s.Inserted)
		}
	}
	if s := rep.Tables["posts"]; s == nil || s.Updated != 1 {
		t.Errorf("posts stat after second run = %+v", s)
	}
}

func TestMigrateDryRunWritesNothing(t *testing.T) {
	e := newEnv(t)
	e.writeLegacy(t, "journals/a.jpg", "J")
	mustExec(t, e.src, "INSERT INTO authors (user_id, display_name, slug, avatar_path) VALUES (1,'E','e','journals/a.jpg')")
	mustExec(t, e.src, "INSERT INTO categories (id, name, slug) VALUES (1,'C','c')")
	mustExec(t, e.src, "INSERT INTO posts (author_id, category_id, title, slug, content_html, status, featured_image) VALUES (1,1,'P','p','<img src=\"/storage/z.jpg\">','published','journals/a.jpg')")
	mustExec(t, e.src, "INSERT INTO journals (title, slug, institution_name, cover_image) VALUES ('J','j','U','journals/a.jpg'),('K','k','U','journals/gone.jpg')")
	mustExec(t, e.src, "INSERT INTO menus (id, name, location) VALUES (1,'U','primary')")
	mustExec(t, e.src, "INSERT INTO menu_items (menu_id, label, type, route_name) VALUES (1,'Beranda','named_route','home')")
	mustExec(t, e.src, "INSERT INTO redirects (from_path, to_url) VALUES ('/a','/about')")
	mustExec(t, e.src, "INSERT INTO site_settings (site_name, site_tagline) VALUES ('Apri Magazine','Tag')")

	rep := e.run(t, true)
	for _, tb := range []string{"authors", "categories", "tags", "posts", "post_tag", "journals", "members", "menu_items", "redirects", "pages"} {
		if n := count(t, e.dst, tb); n != 0 {
			t.Errorf("dry run wrote %d rows to %s", n, tb)
		}
	}
	var tag *string
	e.dst.Get(&tag, "SELECT tagline FROM site_settings WHERE id=1")
	if tag != nil {
		t.Errorf("dry run changed site_settings: %v", *tag)
	}
	entries, _ := os.ReadDir(e.newDir)
	if len(entries) != 0 {
		t.Errorf("dry run copied files: %v", entries)
	}
	if s := rep.Tables["posts"]; s == nil || s.Inserted != 1 {
		t.Errorf("dry-run report posts = %+v", s)
	}
	if s := rep.Tables["journals"]; s == nil || s.Inserted != 2 {
		t.Errorf("dry-run report journals = %+v", s)
	}
	wantMissing := map[string]bool{"journals/gone.jpg": true, "z.jpg": true}
	if len(rep.MissingFiles) != 2 || !wantMissing[rep.MissingFiles[0]] || !wantMissing[rep.MissingFiles[1]] {
		t.Errorf("dry-run MissingFiles = %v", rep.MissingFiles)
	}
}

func TestMigrateFileFromPublicDir(t *testing.T) {
	e := newEnv(t)
	pub := t.TempDir()
	e.files.PublicDir = pub
	p := filepath.Join(pub, "themes", "katen", "x.jpg")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte("PUB"), 0o644)
	mustExec(t, e.src, "INSERT INTO journals (title, slug, institution_name, cover_image) VALUES ('J','j','U','themes/katen/x.jpg'),('K','k','U','themes/katen/none.jpg')")
	rep := e.run(t, false)
	var c *string
	e.dst.Get(&c, "SELECT cover_image FROM journals WHERE slug='j'")
	if c == nil || *c != "/media/themes/katen/x.jpg" {
		t.Errorf("cover = %v", c)
	}
	if b, err := os.ReadFile(filepath.Join(e.newDir, "themes", "katen", "x.jpg")); err != nil || string(b) != "PUB" {
		t.Errorf("copied: %q %v", b, err)
	}
	if len(rep.MissingFiles) != 1 || rep.MissingFiles[0] != "themes/katen/none.jpg" {
		t.Errorf("MissingFiles = %v", rep.MissingFiles)
	}
}

func TestMigrateUnservableFilesNotCopied(t *testing.T) {
	e := newEnv(t)
	pub := t.TempDir()
	e.files.PublicDir = pub
	for _, rel := range []string{"index.php", ".htaccess", "js/app.js", "x.php.jpg", "ok.png"} {
		e.writeLegacy(t, rel, "DATA")
	}
	os.WriteFile(filepath.Join(pub, "shell.php"), []byte("<?php"), 0o644)
	mustExec(t, e.src, "INSERT INTO authors (user_id, display_name, slug) VALUES (1,'E','e')")
	mustExec(t, e.src, `INSERT INTO journals (title, slug, institution_name, cover_image, collaboration_letter_path, collaboration_certificate_path)
	  VALUES ('J','j','U','index.php','js/app.js','shell.php'),('K','k','U','x.php.jpg','.htaccess','ok.png')`)
	mustExec(t, e.src, `INSERT INTO posts (author_id, title, slug, content_html, status) VALUES
	  (1,'P','p','<script src="/storage/js/app.js"></script><img src="/storage/ok.png">','published')`)
	rep := e.run(t, false)
	var cols []string
	e.dst.Select(&cols, `SELECT CONCAT(slug,':',IFNULL(cover_image,'-'),':',IFNULL(collaboration_letter_path,'-'),':',IFNULL(collaboration_certificate_path,'-')) FROM journals ORDER BY slug`)
	if strings.Join(cols, "|") != "j:-:-:-|k:-:-:/media/ok.png" {
		t.Errorf("journal file columns = %v", cols)
	}
	var entries []string
	filepath.Walk(e.newDir, func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			entries = append(entries, filepath.Base(p))
		}
		return nil
	})
	if strings.Join(entries, ",") != "ok.png" {
		t.Errorf("files in new storage = %v, want only ok.png", entries)
	}
	got := map[string]bool{}
	for _, u := range rep.Unservable {
		got[u.Table+"/"+u.Slug+"/"+u.Column+"/"+u.Path] = true
	}
	for _, w := range []string{
		"journals/j/cover_image/index.php", "journals/j/collaboration_letter_path/js/app.js",
		"journals/j/collaboration_certificate_path/shell.php", "journals/k/cover_image/x.php.jpg",
		"journals/k/collaboration_letter_path/.htaccess", "posts/p/content_html/js/app.js",
	} {
		if !got[w] {
			t.Errorf("Unservable missing %s (got %v)", w, rep.Unservable)
		}
	}
	if len(rep.Unservable) != 6 {
		t.Errorf("Unservable = %d entries, want 6", len(rep.Unservable))
	}
}

func TestMigrateHTMLSrcsetAndLeftoverNote(t *testing.T) {
	e := newEnv(t)
	e.writeLegacy(t, "uploads/a.jpg", "A")
	e.writeLegacy(t, "uploads/b.jpg", "B")
	e.writeLegacy(t, "uploads/bg.png", "G")
	mustExec(t, e.src, "INSERT INTO authors (user_id, display_name, slug) VALUES (1,'E','e')")
	mustExec(t, e.src, `INSERT INTO posts (author_id, title, slug, content_html, status) VALUES (1,'P','p',
	  '<img srcset="/storage/uploads/a.jpg 1x, http://www.localhost/storage/uploads/b.jpg 2x"><div style="background:url(/storage/uploads/bg.png)"></div><div data-x="/storage/uploads/zz.jpg"></div>','published')`)
	rep := e.run(t, false)
	var html string
	e.dst.Get(&html, "SELECT content_html FROM posts WHERE slug='p'")
	if !strings.Contains(html, `srcset="/media/uploads/a.jpg 1x, /media/uploads/b.jpg 2x"`) || !strings.Contains(html, "url(/media/uploads/bg.png)") {
		t.Errorf("html = %s", html)
	}
	for _, f := range []string{"a.jpg", "b.jpg", "bg.png"} {
		if _, err := os.Stat(filepath.Join(e.newDir, "uploads", f)); err != nil {
			t.Errorf("not copied: %s", f)
		}
	}
	found := false
	for _, n := range rep.Notes {
		if strings.Contains(n, "posts p content_html") && strings.Contains(n, "/storage/uploads/zz.jpg") {
			found = true
		}
	}
	if !found {
		t.Errorf("no leftover note in %v", rep.Notes)
	}
}

func TestMigrateMenuURLSchemes(t *testing.T) {
	e := newEnv(t)
	mustExec(t, e.src, "INSERT INTO menus (id, name, location) VALUES (1,'U','primary')")
	mustExec(t, e.src, `INSERT INTO menu_items (menu_id, label, type, url, sort_order) VALUES
	 (1,'js','custom_url','javascript:alert(1)',1),
	 (1,'js2','custom_url',' JaVaScript:alert(1)',2),
	 (1,'data','custom_url','data:text/html,x',3),
	 (1,'proto','custom_url','//evil.com/x',4),
	 (1,'mail','custom_url','mailto:a@b.co',5),
	 (1,'tel','custom_url','tel:+62812',6),
	 (1,'web','custom_url','https://contoh.com',7),
	 (1,'anchor','custom_url','#top',8),
	 (1,'bs','custom_url','\\\\evil.com',9),
	 (1,'bs2','custom_url','/\\\\evil.com',10)`)
	rep := e.run(t, false)
	var labels []string
	e.dst.Select(&labels, "SELECT label FROM menu_items ORDER BY sort_order")
	if strings.Join(labels, ",") != "mail,tel,web,anchor" {
		t.Errorf("migrated labels = %v", labels)
	}
	if s := rep.Tables["menu_items"]; s == nil || s.Skipped != 6 {
		t.Errorf("menu_items stat = %+v", s)
	}
}

func TestMigrateAboutPageForcedPublished(t *testing.T) {
	e := newEnv(t)
	mustExec(t, e.src, "INSERT INTO pages (title, slug, status, body_html, created_at) VALUES ('Tentang','about','draft','<p>a</p>','2026-01-02 03:04:05')")
	e.run(t, false)
	var st string
	var pub *string
	e.dst.QueryRow("SELECT status, DATE_FORMAT(published_at,'%Y-%m-%d %H:%i:%s') FROM pages WHERE slug='tentang'").Scan(&st, &pub)
	if st != "published" || pub == nil || *pub != "2026-01-02 03:04:05" {
		t.Errorf("about -> %s %v", st, pub)
	}
}

func TestReadOnlyVar(t *testing.T) {
	for v, want := range map[string]string{
		"10.4.32-MariaDB": "tx_read_only", "11.0.5-MariaDB": "tx_read_only", "11.1.2-MariaDB": "transaction_read_only",
		"11.4.2-MariaDB-log": "transaction_read_only", "8.0.36": "transaction_read_only", "5.7.44-log": "transaction_read_only",
	} {
		if got := readOnlyVar(v); got != want {
			t.Errorf("readOnlyVar(%q) = %s, want %s", v, got, want)
		}
	}
}

func TestOpenSourceIsReadOnlyAcrossReconnects(t *testing.T) {
	newLegacyDB(t) // creates apri_legacy_test with the schema
	cfg, err := mysql.ParseDSN(os.Getenv("APRI_TEST_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	cfg.DBName = legacyDBName
	src, err := OpenSource(cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	src.SetMaxIdleConns(0) // every statement opens a fresh connection
	for i := 0; i < 3; i++ {
		_, err := src.Exec("INSERT INTO tags (name, slug) VALUES ('x', ?)", fmt.Sprint("s", i))
		var me *mysql.MySQLError
		if !errors.As(err, &me) || me.Number != 1792 {
			t.Fatalf("insert %d on fresh connection: err = %v, want error 1792", i, err)
		}
	}
	var n int
	if err := src.Get(&n, "SELECT COUNT(*) FROM tags"); err != nil || n != 0 {
		t.Errorf("select: %d %v", n, err)
	}
}
