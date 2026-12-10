package content_test

import (
	"strings"
	"testing"

	"apri/api/internal/content"
	"apri/api/internal/testdb"
)

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Kolaborasi Riset: AI & Data 2026": "kolaborasi-riset-ai-data-2026",
		"Jurnal Teknologi & Informatika":   "jurnal-teknologi-informatika",
		"  Café Ünïcode -- Test  ":         "cafe-unicode-test",
		"!!!":                              "",
	}
	for in, want := range cases {
		if got := content.Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
	if got := content.Slugify(strings.Repeat("kata ", 100)); len(got) > 180 || strings.HasSuffix(got, "-") {
		t.Errorf("long slug len=%d %q", len(got), got)
	}
}

func TestUniqueSlug(t *testing.T) {
	d := testdb.New(t)
	d.MustExec(`INSERT INTO tags (id,name,slug) VALUES (1,'a','berita'),(2,'b','berita-2')`)
	if got, err := content.UniqueSlug(d, "tags", "berita", 0); err != nil || got != "berita-3" {
		t.Errorf("new = %q %v", got, err)
	}
	if got, _ := content.UniqueSlug(d, "tags", "berita", 1); got != "berita" {
		t.Errorf("exclude self = %q", got)
	}
	if got, _ := content.UniqueSlug(d, "tags", "lain", 0); got != "lain" {
		t.Errorf("free = %q", got)
	}
}
