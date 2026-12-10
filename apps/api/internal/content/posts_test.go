package content_test

import (
	"testing"

	"github.com/jmoiron/sqlx"
)

const past = "DATE_SUB(UTC_TIMESTAMP(), INTERVAL 1 DAY)"

type postSeed struct {
	slug, status, when string
	author, category   any
	featured           int
}

func seedPostBase(t *testing.T, d *sqlx.DB) {
	t.Helper()
	d.MustExec(`INSERT INTO authors (id,name,slug) VALUES (1,'Budi','budi'),(2,'Sari','sari')`)
	d.MustExec(`INSERT INTO categories (id,name,name_en,slug) VALUES (1,'Riset','Research','riset'),(2,'Kegiatan',NULL,'kegiatan')`)
	d.MustExec(`INSERT INTO tags (id,name,slug) VALUES (1,'AI','ai'),(2,'Data','data')`)
}

func seedPost(t *testing.T, d *sqlx.DB, p postSeed) int64 {
	t.Helper()
	if p.status == "" {
		p.status = "published"
	}
	if p.when == "" {
		p.when = past
	}
	if p.author == nil {
		p.author = 1
	}
	res := d.MustExec(`INSERT INTO posts (author_id,category_id,title,slug,status,is_featured,published_at) VALUES (?,?,?,?,?,?,`+p.when+`)`,
		p.author, p.category, p.slug, p.slug, p.status, p.featured)
	id, _ := res.LastInsertId()
	return id
}

func slugsOf(out listResp) []string {
	var s []string
	for _, it := range out.Data {
		s = append(s, it["slug"].(string))
	}
	return s
}

func eqSlugs(got []string, want ...string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestPostsFilterByCategorySlug(t *testing.T) {
	h, d := newEnv(t)
	seedPostBase(t, d)
	seedPost(t, d, postSeed{slug: "r1", category: 1})
	seedPost(t, d, postSeed{slug: "r-draft", category: 1, status: "draft"})
	seedPost(t, d, postSeed{slug: "k1", category: 2})
	seedPost(t, d, postSeed{slug: "none"})
	out := getList(t, h, "/api/public/posts?category=riset")
	if !eqSlugs(slugsOf(out), "r1") || out.Meta.Total != 1 {
		t.Fatalf("category=riset: %v total %d", slugsOf(out), out.Meta.Total)
	}
	if out := getList(t, h, "/api/public/posts?category=tidak-ada"); len(out.Data) != 0 {
		t.Fatalf("unknown category: %v", slugsOf(out))
	}
}

func TestPostsFilterByTagSlug(t *testing.T) {
	h, d := newEnv(t)
	seedPostBase(t, d)
	a := seedPost(t, d, postSeed{slug: "a"})
	b := seedPost(t, d, postSeed{slug: "b"})
	c := seedPost(t, d, postSeed{slug: "c-draft", status: "draft"})
	d.MustExec(`INSERT INTO post_tag (post_id,tag_id) VALUES (?,1),(?,1),(?,1),(?,2)`, a, b, c, b)
	out := getList(t, h, "/api/public/posts?tag=ai")
	if !eqSlugs(slugsOf(out), "b", "a") && !eqSlugs(slugsOf(out), "a", "b") || out.Meta.Total != 2 {
		t.Fatalf("tag=ai: %v total %d", slugsOf(out), out.Meta.Total)
	}
	if out := getList(t, h, "/api/public/posts?tag=data"); !eqSlugs(slugsOf(out), "b") {
		t.Fatalf("tag=data: %v", slugsOf(out))
	}
}

func TestPostsFilterByAuthorSlug(t *testing.T) {
	h, d := newEnv(t)
	seedPostBase(t, d)
	seedPost(t, d, postSeed{slug: "b1", author: 1})
	seedPost(t, d, postSeed{slug: "s1", author: 2})
	seedPost(t, d, postSeed{slug: "s-draft", author: 2, status: "draft"})
	out := getList(t, h, "/api/public/posts?author=sari")
	if !eqSlugs(slugsOf(out), "s1") {
		t.Fatalf("author=sari: %v", slugsOf(out))
	}
}

func TestPostsFeaturedAndOrder(t *testing.T) {
	h, d := newEnv(t)
	seedPostBase(t, d)
	seedPost(t, d, postSeed{slug: "old", when: "DATE_SUB(UTC_TIMESTAMP(), INTERVAL 3 DAY)", featured: 1})
	seedPost(t, d, postSeed{slug: "new", when: "DATE_SUB(UTC_TIMESTAMP(), INTERVAL 1 DAY)"})
	seedPost(t, d, postSeed{slug: "mid", when: "DATE_SUB(UTC_TIMESTAMP(), INTERVAL 2 DAY)", featured: 1})
	if out := getList(t, h, "/api/public/posts"); !eqSlugs(slugsOf(out), "new", "mid", "old") {
		t.Fatalf("order: %v", slugsOf(out))
	}
	if out := getList(t, h, "/api/public/posts?featured=1"); !eqSlugs(slugsOf(out), "mid", "old") {
		t.Fatalf("featured: %v", slugsOf(out))
	}
	item := getList(t, h, "/api/public/posts").Data[0]
	for _, k := range []string{"excerpt", "featured_image", "published_at", "reading_time", "author", "category"} {
		if _, ok := item[k]; !ok {
			t.Errorf("list item missing %s", k)
		}
	}
}

func TestPostDetailRelatedExcludesSelfAndDrafts(t *testing.T) {
	h, d := newEnv(t)
	seedPostBase(t, d)
	seedPost(t, d, postSeed{slug: "main", category: 1})
	seedPost(t, d, postSeed{slug: "rel1", category: 1, when: "DATE_SUB(UTC_TIMESTAMP(), INTERVAL 2 DAY)"})
	seedPost(t, d, postSeed{slug: "rel2", category: 1, when: "DATE_SUB(UTC_TIMESTAMP(), INTERVAL 3 DAY)"})
	seedPost(t, d, postSeed{slug: "rel3", category: 1, when: "DATE_SUB(UTC_TIMESTAMP(), INTERVAL 4 DAY)"})
	seedPost(t, d, postSeed{slug: "rel4", category: 1, when: "DATE_SUB(UTC_TIMESTAMP(), INTERVAL 5 DAY)"})
	seedPost(t, d, postSeed{slug: "draft", category: 1, status: "draft"})
	seedPost(t, d, postSeed{slug: "future", category: 1, when: "DATE_ADD(UTC_TIMESTAMP(), INTERVAL 1 DAY)"})
	seedPost(t, d, postSeed{slug: "other", category: 2})
	seedPost(t, d, postSeed{slug: "lonely"})

	code, out := getItem(t, h, "/api/public/posts/main", nil)
	if code != 200 {
		t.Fatalf("detail = %d", code)
	}
	rel, ok := out.Data["related"].([]any)
	if !ok || len(rel) != 3 {
		t.Fatalf("related = %#v", out.Data["related"])
	}
	for i, want := range []string{"rel1", "rel2", "rel3"} {
		m := rel[i].(map[string]any)
		if m["slug"] != want {
			t.Errorf("related[%d] = %v, want %s", i, m["slug"], want)
		}
		if _, has := m["content_html"]; has {
			t.Errorf("related item has content_html")
		}
	}
	if _, has := out.Data["content_html"]; !has {
		t.Errorf("detail missing content_html")
	}
	if _, has := out.Data["tags"]; !has {
		t.Errorf("detail missing tags")
	}
	// no category => empty array
	_, out = getItem(t, h, "/api/public/posts/lonely", nil)
	if rel, ok := out.Data["related"].([]any); !ok || len(rel) != 0 {
		t.Fatalf("lonely related = %#v", out.Data["related"])
	}
	// list items have no related key
	if l := getList(t, h, "/api/public/posts"); l.Data[0]["related"] != nil {
		t.Errorf("list item has related")
	}
}

func TestCategoryNameFallbackEN(t *testing.T) {
	h, d := newEnv(t)
	seedPostBase(t, d)
	seedPost(t, d, postSeed{slug: "r", category: 1})
	seedPost(t, d, postSeed{slug: "k", category: 2})
	for slug, want := range map[string]string{"r": "Research", "k": "Kegiatan"} {
		_, out := getItem(t, h, "/api/public/posts/"+slug+"?locale=en", nil)
		cat := out.Data["category"].(map[string]any)
		if cat["name"] != want {
			t.Errorf("%s category.name(en) = %v, want %s", slug, cat["name"], want)
		}
	}
}
