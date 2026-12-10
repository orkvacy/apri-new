package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"apri/api/internal/authtest"
	"apri/api/internal/config"
	"apri/api/internal/media"
	"apri/api/internal/server"
	"apri/api/internal/testdb"

	"github.com/jmoiron/sqlx"
)

func newServer(t *testing.T) (http.Handler, *sqlx.DB) {
	d := testdb.New(t)
	dir := t.TempDir()
	return server.NewRouter(server.Deps{DB: d, Cfg: config.Config{StorageDir: dir}, Storage: media.NewDiskStorage(dir)}), d
}

func do(h http.Handler, method, path, body string, c *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = "9.9.9.9:1"
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("X-Requested-With", "apri")
	if c != nil {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func data(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("%v: %s", err, rec.Body)
	}
	return out.Data
}

func TestSettingsFallbackEN(t *testing.T) {
	h, d := newServer(t)
	d.MustExec(`UPDATE site_settings SET site_name='APRI', tagline='Tagline ID', tagline_en='Tagline EN',
		hero_title='Judul ID', hero_title_en='', social_links='{"instagram":"https://ig.test/apri"}' WHERE id=1`)
	en := data(t, do(h, "GET", "/api/public/settings?locale=en", "", nil))
	if en["tagline"] != "Tagline EN" || en["hero_title"] != "Judul ID" {
		t.Fatalf("en: %v", en)
	}
	if _, ok := en["tagline_en"]; ok {
		t.Fatal("_en key leaked")
	}
	if _, ok := en["id"]; ok {
		t.Fatal("id leaked")
	}
	if en["social_links"].(map[string]any)["instagram"] != "https://ig.test/apri" {
		t.Fatalf("social %v", en["social_links"])
	}
	id := data(t, do(h, "GET", "/api/public/settings", "", nil))
	if id["tagline"] != "Tagline ID" {
		t.Fatalf("id: %v", id)
	}
}

func TestAdminSettingsPartialUpdate(t *testing.T) {
	h, d := newServer(t)
	c, _ := authtest.AdminCookie(t, d)
	rec := do(h, "PUT", "/api/admin/settings", `{"tagline":"Baru","tagline_en":"New","social_links":{"x":"https://x.test"},"unknown":"zzz","id":9}`, c)
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	raw := data(t, do(h, "GET", "/api/admin/settings", "", c))
	if raw["tagline"] != "Baru" || raw["tagline_en"] != "New" || raw["site_name"] != "APRI" {
		t.Fatalf("%v", raw)
	}
	for _, body := range []string{
		`{"maps_embed_url":"http://insecure.test/x"}`,
		`{"maps_embed_url":"javascript:alert(1)"}`,
		`{"contact_email":"bukan-email"}`,
		`{"social_links":"string"}`,
	} {
		if rec := do(h, "PUT", "/api/admin/settings", body, c); rec.Code != 422 {
			t.Errorf("%s: %d", body, rec.Code)
		}
	}
	if rec := do(h, "PUT", "/api/admin/settings", `{"maps_embed_url":"https://www.google.com/maps/embed?x=1"}`, c); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestMenuTreeOrder(t *testing.T) {
	h, d := newServer(t)
	d.MustExec(`INSERT INTO menu_items (id,location,parent_id,label,label_en,url,sort_order) VALUES
		(1,'header',NULL,'Beranda','Home','/',1),
		(2,'header',NULL,'Tentang','About','/tentang',2),
		(3,'header',2,'Visi','Vision','/visi',2),
		(4,'header',2,'Sejarah',NULL,'/sejarah',1),
		(5,'footer',NULL,'Kontak','Contact','/kontak',1)`)
	rec := do(h, "GET", "/api/public/menus/header?locale=en", "", nil)
	var out struct {
		Data []struct {
			Label    string `json:"label"`
			URL      string `json:"url"`
			Children []struct {
				Label string `json:"label"`
			} `json:"children"`
		} `json:"data"`
	}
	json.Unmarshal(rec.Body.Bytes(), &out)
	if len(out.Data) != 2 || out.Data[0].Label != "Home" || out.Data[1].Label != "About" {
		t.Fatalf("%s", rec.Body)
	}
	ch := out.Data[1].Children
	if len(ch) != 2 || ch[0].Label != "Sejarah" || ch[1].Label != "Vision" {
		t.Fatalf("children %s", rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"children":[]`) {
		t.Fatalf("leaf children should be []: %s", rec.Body)
	}
	if rec := do(h, "GET", "/api/public/menus/bogus", "", nil); rec.Code != 404 {
		t.Fatalf("bogus %d", rec.Code)
	}
}

func TestStatsCountsActiveOnly(t *testing.T) {
	h, d := newServer(t)
	d.MustExec(`INSERT INTO members (name,slug,is_active) VALUES ('A','a',1),('B','b',1),('C','c',0)`)
	d.MustExec(`INSERT INTO journals (title,slug,is_active) VALUES ('J','j',1),('K','k',0)`)
	got := data(t, do(h, "GET", "/api/public/stats", "", nil))
	want := map[string]float64{"members": 2, "journals": 1, "collaborations": 0, "researches": 0, "activities": 0}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %v want %v (%v)", k, got[k], v, got)
		}
	}
}

func contact(h http.Handler, body string) *httptest.ResponseRecorder {
	return do(h, "POST", "/api/public/contact", body, nil)
}

func TestContactValidation(t *testing.T) {
	h, d := newServer(t)
	rec := contact(h, `{"name":"Ani","email":"salah","subject":"Halo","message":"Isi"}`)
	if rec.Code != 422 || !strings.Contains(rec.Body.String(), `"email"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := contact(h, `{"name":"","email":"a@b.co","subject":"","message":""}`); rec.Code != 422 {
		t.Fatalf("%d", rec.Code)
	}
	rec = contact(h, `{"name":"Ani","email":"ani@test.id","subject":"Halo","message":"Isi pesan"}`)
	if rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var n int
	d.Get(&n, "SELECT COUNT(*) FROM contact_messages WHERE ip='9.9.9.9'")
	if n != 1 {
		t.Fatalf("stored %d", n)
	}
}

func TestContactHoneypot(t *testing.T) {
	h, d := newServer(t)
	rec := contact(h, `{"name":"Bot","email":"bot@test.id","subject":"s","message":"m","website":"http://spam"}`)
	if rec.Code != 201 {
		t.Fatalf("%d", rec.Code)
	}
	var n int
	d.Get(&n, "SELECT COUNT(*) FROM contact_messages")
	if n != 0 {
		t.Fatalf("stored %d", n)
	}
}

func TestContactRateLimit(t *testing.T) {
	h, _ := newServer(t)
	for i := 1; i <= 6; i++ {
		rec := contact(h, `{"name":"Ani","email":"ani@test.id","subject":"Halo","message":"Isi pesan"}`)
		want := 201
		if i == 6 {
			want = 429
		}
		if rec.Code != want {
			t.Fatalf("req %d: %d", i, rec.Code)
		}
	}
}

func TestAdminContactMessages(t *testing.T) {
	h, d := newServer(t)
	c, _ := authtest.AdminCookie(t, d)
	d.MustExec(`INSERT INTO contact_messages (name,email,subject,message) VALUES ('A','a@b.co','S','M')`)
	rec := do(h, "GET", "/api/admin/contact-messages", "", c)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"is_read":false`) || !strings.Contains(rec.Body.String(), `"total":1`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := do(h, "PUT", "/api/admin/contact-messages/1/read", "", c); rec.Code != 200 {
		t.Fatalf("%d", rec.Code)
	}
	var r bool
	d.Get(&r, "SELECT is_read FROM contact_messages WHERE id=1")
	if !r {
		t.Fatal("not marked read")
	}
	if rec := do(h, "PUT", "/api/admin/contact-messages/99/read", "", c); rec.Code != 404 {
		t.Fatalf("%d", rec.Code)
	}
}

func TestPublicRedirects(t *testing.T) {
	h, d := newServer(t)
	d.MustExec(`INSERT INTO redirects (from_path,to_path,status_code,is_active) VALUES ('/lama','/baru',301,1),('/off','/x',302,0)`)
	rec := do(h, "GET", "/api/public/redirects", "", nil)
	want := `{"data":[{"from":"/lama","to":"/baru","code":301}]}`
	if strings.TrimSpace(rec.Body.String()) != want {
		t.Fatalf("%s", rec.Body)
	}
}
