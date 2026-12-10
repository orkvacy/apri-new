package content_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"apri/api/internal/config"
	"apri/api/internal/server"
	"apri/api/internal/testdb"

	"github.com/jmoiron/sqlx"
)

type listResp struct {
	Data []map[string]any `json:"data"`
	Meta struct {
		Page    int `json:"page"`
		PerPage int `json:"per_page"`
		Total   int `json:"total"`
	} `json:"meta"`
}

type itemResp struct {
	Data   map[string]any    `json:"data"`
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields"`
}

func newEnv(t *testing.T) (http.Handler, *sqlx.DB) {
	t.Helper()
	d := testdb.New(t)
	return server.NewRouter(server.Deps{DB: d, Cfg: config.Config{}}), d
}

func request(h http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("X-Requested-With", "apri")
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func getList(t *testing.T, h http.Handler, path string) listResp {
	t.Helper()
	rec := request(h, "GET", path, "", nil)
	if rec.Code != 200 {
		t.Fatalf("GET %s = %d %s", path, rec.Code, rec.Body)
	}
	var out listResp
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s: %v", rec.Body, err)
	}
	return out
}

func getItem(t *testing.T, h http.Handler, path string, cookie *http.Cookie) (int, itemResp) {
	t.Helper()
	rec := request(h, "GET", path, "", cookie)
	var out itemResp
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode %s: %v", rec.Body, err)
		}
	}
	return rec.Code, out
}

func addJournal(t *testing.T, d *sqlx.DB, title, slug string, active bool) {
	t.Helper()
	d.MustExec(`INSERT INTO journals (title,slug,is_active) VALUES (?,?,?)`, title, slug, active)
}

func TestPublicListOnlyActive(t *testing.T) {
	h, d := newEnv(t)
	addJournal(t, d, "A", "a", true)
	addJournal(t, d, "B", "b", true)
	addJournal(t, d, "C", "c", false)
	out := getList(t, h, "/api/public/journals")
	if out.Meta.Total != 2 || len(out.Data) != 2 {
		t.Fatalf("total=%d len=%d", out.Meta.Total, len(out.Data))
	}
	if out.Meta.Page != 1 || out.Meta.PerPage != 12 {
		t.Errorf("meta = %+v", out.Meta)
	}
	for _, it := range out.Data {
		if it["slug"] == "c" {
			t.Error("inactive journal listed")
		}
		for _, k := range []string{"id", "slug", "updated_at", "title"} {
			if _, ok := it[k]; !ok {
				t.Errorf("item lacks %q: %v", k, it)
			}
		}
	}
}

func TestPublicDetailInactiveIs404(t *testing.T) {
	h, d := newEnv(t)
	addJournal(t, d, "A", "a", true)
	addJournal(t, d, "C", "c", false)
	if code, out := getItem(t, h, "/api/public/journals/a", nil); code != 200 || out.Data["title"] != "A" {
		t.Fatalf("active = %d %v", code, out)
	}
	code, out := getItem(t, h, "/api/public/journals/c", nil)
	if code != 404 || out.Error != "not_found" {
		t.Fatalf("inactive = %d %+v", code, out)
	}
}

func TestPublicPostsVisibility(t *testing.T) {
	h, d := newEnv(t)
	d.MustExec(`INSERT INTO authors (id,name,slug) VALUES (1,'Penulis','penulis')`)
	ins := func(slug, status, when string) {
		d.MustExec(`INSERT INTO posts (author_id,title,slug,status,published_at) VALUES (1,?,?,?,`+when+`)`, slug, slug, status)
	}
	ins("ok", "published", "DATE_SUB(UTC_TIMESTAMP(), INTERVAL 1 DAY)")
	ins("draft", "draft", "DATE_SUB(UTC_TIMESTAMP(), INTERVAL 1 DAY)")
	ins("archived", "archived", "DATE_SUB(UTC_TIMESTAMP(), INTERVAL 1 DAY)")
	ins("future", "published", "DATE_ADD(UTC_TIMESTAMP(), INTERVAL 1 DAY)")
	ins("nodate", "published", "NULL")

	out := getList(t, h, "/api/public/posts")
	if out.Meta.Total != 1 || len(out.Data) != 1 || out.Data[0]["slug"] != "ok" {
		t.Fatalf("list = %+v", out)
	}
	author, _ := out.Data[0]["author"].(map[string]any)
	if author["slug"] != "penulis" || author["name"] != "Penulis" {
		t.Errorf("author = %v", out.Data[0]["author"])
	}
	if code, _ := getItem(t, h, "/api/public/posts/ok", nil); code != 200 {
		t.Errorf("ok detail = %d", code)
	}
	for _, s := range []string{"draft", "archived", "future", "nodate"} {
		if code, _ := getItem(t, h, "/api/public/posts/"+s, nil); code != 404 {
			t.Errorf("%s detail = %d", s, code)
		}
	}
}

func TestLocaleFallbackPerField(t *testing.T) {
	h, d := newEnv(t)
	d.MustExec(`INSERT INTO journals (title,title_en,slug,description,description_en) VALUES ('Jurnal A','Journal A','a','Deskripsi',NULL)`)
	_, en := getItem(t, h, "/api/public/journals/a?locale=en", nil)
	if en.Data["title"] != "Journal A" || en.Data["description"] != "Deskripsi" {
		t.Errorf("en = %v", en.Data)
	}
	if _, ok := en.Data["title_en"]; ok {
		t.Error("public item exposes title_en")
	}
	_, id := getItem(t, h, "/api/public/journals/a?locale=id", nil)
	if id.Data["title"] != "Jurnal A" {
		t.Errorf("id = %v", id.Data)
	}
	list := getList(t, h, "/api/public/journals?locale=en")
	if list.Data[0]["title"] != "Journal A" {
		t.Errorf("list en = %v", list.Data[0])
	}
}

func TestInvalidLocaleDefaultsToID(t *testing.T) {
	h, d := newEnv(t)
	d.MustExec(`INSERT INTO journals (title,title_en,slug) VALUES ('Jurnal A','Journal A','a')`)
	_, fr := getItem(t, h, "/api/public/journals/a?locale=fr", nil)
	_, id := getItem(t, h, "/api/public/journals/a?locale=id", nil)
	if fr.Data["title"] != "Jurnal A" || fmt.Sprint(fr.Data) != fmt.Sprint(id.Data) {
		t.Errorf("fr = %v, id = %v", fr.Data, id.Data)
	}
}

func TestFilterAndSearch(t *testing.T) {
	h, d := newEnv(t)
	ins := func(name, slug, typ, expertiseEN string) {
		d.MustExec(`INSERT INTO members (name,slug,membership_type,expertise_area_en) VALUES (?,?,?,?)`, name, slug, typ, expertiseEN)
	}
	ins("Budi Santoso", "budi", "Individu", "")
	ins("Budiman", "budiman", "Institusi", "")
	ins("Siti", "siti", "Individu", "")
	ins("Rina", "rina", "Individu", "Budi studies")
	out := getList(t, h, "/api/public/members?membership_type=Individu&q=budi")
	got := map[string]bool{}
	for _, it := range out.Data {
		got[it["slug"].(string)] = true
		if _, ok := it["title"]; ok {
			t.Error("member item has title")
		}
	}
	if out.Meta.Total != 2 || !got["budi"] || !got["rina"] {
		t.Fatalf("got %v total %d", got, out.Meta.Total)
	}
	if out := getList(t, h, "/api/public/members?q=100%25"); out.Meta.Total != 0 {
		t.Errorf("q=100%% matched %d", out.Meta.Total)
	}
}

func TestPagination(t *testing.T) {
	h, d := newEnv(t)
	for i := 0; i < 30; i++ {
		addJournal(t, d, fmt.Sprintf("J%d", i), fmt.Sprintf("j%d", i), true)
	}
	out := getList(t, h, "/api/public/journals?page=2&per_page=12")
	if len(out.Data) != 12 || out.Meta.Total != 30 || out.Meta.Page != 2 {
		t.Fatalf("page2 len=%d meta=%+v", len(out.Data), out.Meta)
	}
	out = getList(t, h, "/api/public/journals?per_page=500")
	if out.Meta.PerPage != 50 || len(out.Data) != 30 {
		t.Fatalf("per_page=500 → %+v len=%d", out.Meta, len(out.Data))
	}
	out = getList(t, h, "/api/public/journals?page=3&per_page=12")
	if len(out.Data) != 6 {
		t.Fatalf("page3 len=%d", len(out.Data))
	}
}

func TestUnknownResource404(t *testing.T) {
	h, _ := newEnv(t)
	for _, p := range []string{"/api/public/users", "/api/public/users/x", "/api/public/menu_items"} {
		code, out := getItem(t, h, p, nil)
		if code != 404 || out.Error != "not_found" {
			t.Errorf("%s = %d %+v", p, code, out)
		}
	}
}

func TestPublicFAQListAndNoDetail(t *testing.T) {
	h, d := newEnv(t)
	d.MustExec(`INSERT INTO faqs (question,question_en,answer) VALUES ('Apa?','What?','Jawab')`)
	out := getList(t, h, "/api/public/faqs?locale=en")
	if len(out.Data) != 1 || out.Data[0]["question"] != "What?" || out.Data[0]["answer"] != "Jawab" {
		t.Fatalf("faqs = %+v", out.Data)
	}
	if code, _ := getItem(t, h, "/api/public/faqs/apa", nil); code != 404 {
		t.Errorf("faq detail = %d", code)
	}
}

func TestPublicListFieldDecoded(t *testing.T) {
	h, d := newEnv(t)
	d.MustExec(`INSERT INTO journals (title,slug,indexing_platforms) VALUES ('A','a','["Sinta","Garuda"]')`)
	_, out := getItem(t, h, "/api/public/journals/a", nil)
	l, ok := out.Data["indexing_platforms"].([]any)
	if !ok || len(l) != 2 || l[0] != "Sinta" {
		t.Fatalf("indexing_platforms = %#v", out.Data["indexing_platforms"])
	}
	if out.Data["is_active"] != true {
		t.Errorf("is_active = %#v", out.Data["is_active"])
	}
}

func TestPublicListOmitsHTMLFields(t *testing.T) {
	h, d := newEnv(t)
	d.MustExec(`INSERT INTO authors (id,name,slug) VALUES (1,'P','p')`)
	d.MustExec(`INSERT INTO posts (author_id,title,slug,content_html,status,published_at) VALUES (1,'A','a','<p>isi</p>','published',DATE_SUB(UTC_TIMESTAMP(), INTERVAL 1 DAY))`)
	list := getList(t, h, "/api/public/posts")
	if len(list.Data) != 1 {
		t.Fatalf("list = %v", list.Data)
	}
	if _, ok := list.Data[0]["content_html"]; ok {
		t.Error("list item has content_html")
	}
	if _, ok := list.Data[0]["excerpt"]; !ok {
		t.Error("list item lacks excerpt")
	}
	if _, detail := getItem(t, h, "/api/public/posts/a", nil); detail.Data["content_html"] != "<p>isi</p>" {
		t.Errorf("detail content_html = %v", detail.Data["content_html"])
	}
}

func TestMemberContactDetailOnly(t *testing.T) {
	h, d := newEnv(t)
	d.MustExec(`INSERT INTO members (name,slug,contact_email,contact_phone) VALUES ('Ani','ani','ani@example.org','0812')`)
	d.MustExec(`INSERT INTO journals (title,slug,contact_phone) VALUES ('J','j','0811')`)
	list := getList(t, h, "/api/public/members")
	if len(list.Data) != 1 {
		t.Fatalf("list = %v", list.Data)
	}
	for _, k := range []string{"contact_email", "contact_phone"} {
		if _, ok := list.Data[0][k]; ok {
			t.Errorf("member list exposes %s", k)
		}
	}
	_, one := getItem(t, h, "/api/public/members/ani", nil)
	if one.Data["contact_email"] != "ani@example.org" {
		t.Errorf("detail = %v", one.Data)
	}
	// Owner decision: member phone numbers are never public (email only).
	if _, ok := one.Data["contact_phone"]; ok {
		t.Errorf("member detail exposes contact_phone: %v", one.Data)
	}
	jl := getList(t, h, "/api/public/journals")
	if jl.Data[0]["contact_phone"] != "0811" {
		t.Errorf("journal list lost contact_phone: %v", jl.Data[0])
	}
}
