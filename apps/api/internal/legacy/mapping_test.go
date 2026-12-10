package legacy

import "testing"

func TestMapPath(t *testing.T) {
	cases := map[string]string{
		"/posts/x":            "/berita/x",
		"/about":              "/tentang",
		"/category/tech":      "/berita?kategori=tech",
		"/privacy-policy":     "/p/kebijakan-privasi",
		"/p/jurnal":           "/jurnal",
		"/contact":            "/kontak",
		"/jurnal/abc":         "/jurnal/abc",
		"/tags/ai":            "/berita?tag=ai",
		"/authors/jo":         "/berita?penulis=jo",
		"/search?q=riset":     "/berita?q=riset",
		"/artikel":            "/berita",
		"/classic":            "/",
		"/p/about":            "/tentang",
		"/p/privacy-policy":   "/p/kebijakan-privasi",
		"/p/terms-of-service": "/p/syarat-ketentuan",
		"/p/halaman-x":        "/p/halaman-x",
		"/":                   "/",
		"/about/":             "/tentang",
		"/tidak-dikenal":      "/tidak-dikenal",
		"https://lain.com/a":  "https://lain.com/a",
		"#top":                "#top",
	}
	for in, want := range cases {
		if got := MapPath(in); got != want {
			t.Errorf("MapPath(%q) = %q, want %q", in, got, want)
		}
	}
}
