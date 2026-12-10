package content_test

import (
	"encoding/json"
	"strings"
	"testing"

	"apri/api/internal/authtest"
)

func TestAdminCreateGeneratesUniqueSlug(t *testing.T) {
	h, d := newEnv(t)
	c, uid := authtest.AdminCookie(t, d)
	var slugs []string
	for i := 0; i < 2; i++ {
		rec := request(h, "POST", "/api/admin/journals", `{"title":"Jurnal Teknologi & Informatika","title_en":"Tech Journal","indexing_platforms":["Sinta"]}`, c)
		if rec.Code != 201 {
			t.Fatalf("create %d: %d %s", i, rec.Code, rec.Body)
		}
		var out itemResp
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		slugs = append(slugs, out.Data["slug"].(string))
		if out.Data["title_en"] != "Tech Journal" {
			t.Errorf("raw item lacks title_en: %v", out.Data)
		}
	}
	if slugs[0] != "jurnal-teknologi-informatika" || slugs[1] != "jurnal-teknologi-informatika-2" {
		t.Fatalf("slugs = %v", slugs)
	}
	var n int
	_ = d.Get(&n, `SELECT COUNT(*) FROM admin_activity_logs WHERE user_id=? AND action='create' AND resource='journals'`, uid)
	if n != 2 {
		t.Errorf("activity logs = %d", n)
	}
	var stored string
	_ = d.Get(&stored, `SELECT indexing_platforms FROM journals WHERE slug='jurnal-teknologi-informatika'`)
	if stored != `["Sinta"]` {
		t.Errorf("list stored as %q", stored)
	}
}

func TestAdminValidation(t *testing.T) {
	h, d := newEnv(t)
	c, _ := authtest.AdminCookie(t, d)
	cases := []struct{ path, body, field string }{
		{"/api/admin/journals", `{"description":"x"}`, "title"},
		{"/api/admin/journals", `{"title":"   "}`, "title"},
		{"/api/admin/journals", `{"title":"A","journal_url":"bukan url"}`, "journal_url"},
		{"/api/admin/members", `{"name":"A","contact_email":"bukan email"}`, "contact_email"},
		{"/api/admin/pages", `{"title":"A","status":"terbit"}`, "status"},
		{"/api/admin/journals", `{"title":"A","sort_order":"satu"}`, "sort_order"},
		{"/api/admin/posts", `{"title":"A","author_id":999}`, "author_id"},
	}
	for _, tc := range cases {
		rec := request(h, "POST", tc.path, tc.body, c)
		var out itemResp
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		if rec.Code != 422 || out.Error != "validation" || out.Fields[tc.field] == "" {
			t.Errorf("%s %s = %d %s", tc.path, tc.body, rec.Code, rec.Body)
		}
	}
	var n int
	_ = d.Get(&n, `SELECT COUNT(*) FROM journals`)
	if n != 0 {
		t.Errorf("journals = %d after invalid creates", n)
	}
}

func TestAdminPostTagsRoundTrip(t *testing.T) {
	h, d := newEnv(t)
	c, _ := authtest.AdminCookie(t, d)
	d.MustExec(`INSERT INTO authors (id,name,slug) VALUES (1,'Penulis','penulis')`)
	d.MustExec(`INSERT INTO tags (id,name,slug) VALUES (1,'Satu','satu'),(2,'Dua','dua')`)
	rec := request(h, "POST", "/api/admin/posts", `{"title":"Berita","author_id":1,"status":"published","published_at":"2026-01-01T00:00:00Z","tags":[1,2]}`, c)
	if rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	var created itemResp
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	id := int64(created.Data["id"].(float64))
	if tags, _ := created.Data["tags"].([]any); len(tags) != 2 {
		t.Errorf("created tags = %v", created.Data["tags"])
	}
	path := "/api/admin/posts/" + jsonNum(id)
	if rec := request(h, "PUT", path, `{"tags":[2]}`, c); rec.Code != 200 {
		t.Fatalf("update: %d %s", rec.Code, rec.Body)
	}
	var n int
	_ = d.Get(&n, `SELECT COUNT(*) FROM post_tag WHERE post_id=?`, id)
	if n != 1 {
		t.Fatalf("post_tag rows = %d", n)
	}
	code, pub := getItem(t, h, "/api/public/posts/berita", nil)
	if code != 200 {
		t.Fatalf("public detail = %d", code)
	}
	tags, _ := pub.Data["tags"].([]any)
	if len(tags) != 1 {
		t.Fatalf("public tags = %v", pub.Data["tags"])
	}
	tag := tags[0].(map[string]any)
	if tag["id"] != float64(2) || tag["slug"] != "dua" || tag["name"] != "Dua" {
		t.Errorf("tag = %v", tag)
	}
	code, raw := getItem(t, h, path, c)
	if code != 200 || raw.Data["title"] != "Berita" || raw.Data["author_id"] != float64(1) {
		t.Errorf("admin detail = %d %v", code, raw.Data)
	}
	var logs int
	_ = d.Get(&logs, `SELECT COUNT(*) FROM admin_activity_logs WHERE resource='posts' AND resource_id=?`, id)
	if logs != 2 {
		t.Errorf("logs = %d", logs)
	}
}

func TestAdminListUpdateDelete(t *testing.T) {
	h, d := newEnv(t)
	c, _ := authtest.AdminCookie(t, d)
	d.MustExec(`INSERT INTO journals (id,title,slug,is_active) VALUES (1,'Alpha','alpha',0),(2,'Beta','beta',1)`)

	rec := request(h, "GET", "/api/admin/journals?q=alp", "", c)
	var list listResp
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if rec.Code != 200 || list.Meta.Total != 1 || list.Data[0]["slug"] != "alpha" {
		t.Fatalf("admin list (includes inactive) = %d %s", rec.Code, rec.Body)
	}

	if rec := request(h, "PUT", "/api/admin/journals/1", `{"title":"Alpha 2","journal_url":"https://a.test"}`, c); rec.Code != 200 {
		t.Fatalf("update = %d %s", rec.Code, rec.Body)
	}
	var title, slug string
	_ = d.QueryRow(`SELECT title, slug FROM journals WHERE id=1`).Scan(&title, &slug)
	if title != "Alpha 2" || slug != "alpha" {
		t.Errorf("after update title=%q slug=%q", title, slug)
	}
	if rec := request(h, "PUT", "/api/admin/journals/1", `{"slug":"Beta"}`, c); rec.Code != 200 {
		t.Fatalf("slug update = %d %s", rec.Code, rec.Body)
	}
	_ = d.Get(&slug, `SELECT slug FROM journals WHERE id=1`)
	if slug != "beta-2" {
		t.Errorf("slug collision → %q", slug)
	}

	if rec := request(h, "DELETE", "/api/admin/journals/1", "", c); rec.Code != 204 {
		t.Fatalf("delete = %d %s", rec.Code, rec.Body)
	}
	if code, _ := getItem(t, h, "/api/admin/journals/1", c); code != 404 {
		t.Errorf("after delete = %d", code)
	}
	if rec := request(h, "DELETE", "/api/admin/journals/1", "", c); rec.Code != 404 {
		t.Errorf("delete missing = %d", rec.Code)
	}
	var logs int
	_ = d.Get(&logs, `SELECT COUNT(*) FROM admin_activity_logs WHERE resource='journals' AND resource_id=1`)
	if logs != 3 {
		t.Errorf("logs = %d", logs)
	}
	if code, _ := getItem(t, h, "/api/admin/users", c); code != 404 {
		t.Errorf("unknown admin resource = %d", code)
	}
}

func TestAdminMenuAndRedirectResources(t *testing.T) {
	h, d := newEnv(t)
	c, _ := authtest.AdminCookie(t, d)
	if rec := request(h, "POST", "/api/admin/menu_items", `{"location":"header","label":"Beranda","url":"/"}`, c); rec.Code != 201 {
		t.Fatalf("menu create = %d %s", rec.Code, rec.Body)
	}
	if rec := request(h, "POST", "/api/admin/redirects", `{"from_path":"/lama","to_path":"/baru"}`, c); rec.Code != 201 {
		t.Fatalf("redirect create = %d %s", rec.Code, rec.Body)
	}
	if rec := request(h, "POST", "/api/admin/redirects", `{"from_path":"/lama","to_path":"/lain"}`, c); rec.Code != 409 {
		t.Errorf("duplicate redirect = %d %s", rec.Code, rec.Body)
	}
}

func TestAdminSchema(t *testing.T) {
	h, d := newEnv(t)
	c, _ := authtest.AdminCookie(t, d)
	rec := request(h, "GET", "/api/admin/schema", "", c)
	if rec.Code != 200 {
		t.Fatalf("schema = %d", rec.Code)
	}
	var out struct {
		Data []struct {
			Name      string `json:"name"`
			HasSlug   bool   `json:"has_slug"`
			AdminOnly bool   `json:"admin_only"`
			Fields    []struct {
				Name, Kind, Ref string
				Translatable    bool
				Options         []string
			} `json:"fields"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Data) != 13 {
		t.Fatalf("resources = %d", len(out.Data))
	}
	byName := map[string]bool{}
	for _, r := range out.Data {
		byName[r.Name] = true
		if r.Name == "posts" {
			kinds := map[string]string{}
			for _, f := range r.Fields {
				kinds[f.Name] = f.Kind + ":" + f.Ref
			}
			if kinds["tags"] != "refs:tags" || kinds["author_id"] != "ref:authors" {
				t.Errorf("posts fields = %v", kinds)
			}
		}
		if (r.Name == "redirects" || r.Name == "menu_items") != r.AdminOnly {
			t.Errorf("%s admin_only = %v", r.Name, r.AdminOnly)
		}
	}
	if !byName["menu_items"] || !byName["journals"] {
		t.Errorf("schema names = %v", byName)
	}
	if strings.Contains(rec.Body.String(), "post_tag") {
		t.Error("schema leaks join table internals")
	}
}

func TestAdminRequiresAuth(t *testing.T) {
	h, d := newEnv(t)
	for _, p := range []string{"/api/admin/schema", "/api/admin/journals", "/api/admin/journals/1"} {
		if rec := request(h, "GET", p, "", nil); rec.Code != 401 {
			t.Errorf("GET %s = %d", p, rec.Code)
		}
	}
	if rec := request(h, "POST", "/api/admin/journals", `{"title":"A"}`, nil); rec.Code != 401 {
		t.Errorf("POST = %d", rec.Code)
	}
	pc, _ := authtest.SessionCookie(t, d, "p@test.local", "participant")
	if rec := request(h, "GET", "/api/admin/journals", "", pc); rec.Code != 403 {
		t.Errorf("participant = %d", rec.Code)
	}
}

func jsonNum(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestAdminRedirectValidation(t *testing.T) {
	h, d := newEnv(t)
	c, _ := authtest.AdminCookie(t, d)
	bad := map[string]string{
		"absolute url":    `{"from_path":"/a","to_path":"https://evil.example"}`,
		"protocol-rel":    `{"from_path":"/a","to_path":"//evil.example"}`,
		"backslash":       `{"from_path":"/a","to_path":"/\\evil.example"}`,
		"scheme":          `{"from_path":"/a","to_path":"javascript:alert(1)"}`,
		"from not local":  `{"from_path":"//a","to_path":"/b"}`,
		"from == to":      `{"from_path":"/a","to_path":"/a"}`,
		"bad status code": `{"from_path":"/a","to_path":"/b","status_code":200}`,
	}
	for name, body := range bad {
		if rec := request(h, "POST", "/api/admin/redirects", body, c); rec.Code != 422 {
			t.Errorf("%s: = %d %s, want 422", name, rec.Code, rec.Body)
		}
	}
	if rec := request(h, "POST", "/api/admin/redirects", `{"from_path":"/a","to_path":"/b?x=1","status_code":308}`, c); rec.Code != 201 {
		t.Errorf("valid = %d %s", rec.Code, rec.Body)
	}
}

func TestAdminAutoPublishedAt(t *testing.T) {
	h, d := newEnv(t)
	c, _ := authtest.AdminCookie(t, d)
	d.MustExec(`INSERT INTO authors (id,name,slug) VALUES (1,'Penulis','penulis')`)

	// create published without published_at -> publicly visible
	rec := request(h, "POST", "/api/admin/posts", `{"title":"Langsung","author_id":1,"status":"published"}`, c)
	if rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	pub := request(h, "GET", "/api/public/posts", "", nil)
	if !strings.Contains(pub.Body.String(), "Langsung") {
		t.Fatalf("published post without date not visible: %s", pub.Body)
	}

	// draft -> published via partial update sets published_at
	rec = request(h, "POST", "/api/admin/posts", `{"title":"Draf","author_id":1}`, c)
	var created itemResp
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	path := "/api/admin/posts/" + jsonNum(int64(created.Data["id"].(float64)))
	if created.Data["published_at"] != nil {
		t.Fatalf("draft got published_at: %v", created.Data["published_at"])
	}
	rec = request(h, "PUT", path, `{"status":"published"}`, c)
	var upd itemResp
	_ = json.Unmarshal(rec.Body.Bytes(), &upd)
	if rec.Code != 200 || upd.Data["published_at"] == nil {
		t.Fatalf("update: %d %s", rec.Code, rec.Body)
	}

	// explicit future date is kept
	rec = request(h, "POST", "/api/admin/posts", `{"title":"Nanti","author_id":1,"status":"published","published_at":"2999-01-01T00:00:00Z"}`, c)
	var fut itemResp
	_ = json.Unmarshal(rec.Body.Bytes(), &fut)
	if s, _ := fut.Data["published_at"].(string); !strings.HasPrefix(s, "2999-01-01") {
		t.Fatalf("future date lost: %s", rec.Body)
	}
	if strings.Contains(request(h, "GET", "/api/public/posts", "", nil).Body.String(), "Nanti") {
		t.Fatal("future post is visible")
	}
}

func TestAdminClearPublishedAt(t *testing.T) {
	h, d := newEnv(t)
	c, _ := authtest.AdminCookie(t, d)
	d.MustExec(`INSERT INTO authors (id,name,slug) VALUES (1,'Penulis','penulis')`)
	mk := func(body string) string {
		rec := request(h, "POST", "/api/admin/posts", body, c)
		if rec.Code != 201 {
			t.Fatalf("create: %d %s", rec.Code, rec.Body)
		}
		var o itemResp
		_ = json.Unmarshal(rec.Body.Bytes(), &o)
		return "/api/admin/posts/" + jsonNum(int64(o.Data["id"].(float64)))
	}
	check := func(path, body string) {
		rec := request(h, "PUT", path, body, c)
		var o itemResp
		_ = json.Unmarshal(rec.Body.Bytes(), &o)
		if rec.Code != 200 || o.Data["published_at"] != nil {
			t.Fatalf("PUT %s: %d published_at=%v", body, rec.Code, o.Data["published_at"])
		}
	}
	check(mk(`{"title":"D1","author_id":1,"status":"draft","published_at":"2999-01-01T00:00:00Z"}`), `{"published_at":null}`)
	check(mk(`{"title":"P1","author_id":1,"status":"published","published_at":"2026-01-01T00:00:00Z"}`), `{"status":"draft","published_at":null}`)
}
