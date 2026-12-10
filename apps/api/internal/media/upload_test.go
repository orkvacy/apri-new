package media_test

import (
	"bytes"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"apri/api/internal/authtest"
	"apri/api/internal/config"
	"apri/api/internal/media"
	"apri/api/internal/server"
	"apri/api/internal/testdb"
)

var pngBytes = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89\x00\x00\x00\rIDATx\x9cc\xf8\xff\xff?\x00\x05\xfe\x02\xfe\xa7V\xd5\xa7\x00\x00\x00\x00IEND\xaeB`\x82")

func upload(t *testing.T, h http.Handler, c *http.Cookie, name string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", name)
	fw.Write(content)
	mw.Close()
	req := httptest.NewRequest("POST", "/api/admin/media", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-Requested-With", "apri")
	req.AddCookie(c)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func countFiles(t *testing.T, dir string) int {
	n := 0
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, _ error) error {
		if !d.IsDir() {
			n++
		}
		return nil
	})
	return n
}

func setup(t *testing.T) (http.Handler, *http.Cookie, string, func(string) int) {
	d := testdb.New(t)
	dir := t.TempDir()
	h := server.NewRouter(server.Deps{DB: d, Cfg: config.Config{StorageDir: dir}, Storage: media.NewDiskStorage(dir)})
	c, _ := authtest.AdminCookie(t, d)
	rows := func(path string) int {
		var n int
		d.Get(&n, "SELECT COUNT(*) FROM media_assets WHERE path = ?", path)
		return n
	}
	return h, c, dir, rows
}

func TestUploadAcceptsPNG(t *testing.T) {
	h, c, dir, rows := setup(t)
	rec := upload(t, h, c, "Foto.PNG", pngBytes)
	if rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"url":"/media/`) || !strings.Contains(body, `"mime":"image/png"`) {
		t.Fatalf("body %s", body)
	}
	if countFiles(t, dir) != 1 {
		t.Fatal("file not on disk")
	}
	var rel string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, _ error) error {
		if !d.IsDir() {
			rel, _ = filepath.Rel(dir, p)
		}
		return nil
	})
	rel = filepath.ToSlash(rel)
	if rows(rel) != 1 {
		t.Fatalf("no media_assets row for %s", rel)
	}
	// serve it back
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest("GET", "/media/"+rel, nil))
	if rec2.Code != 200 || rec2.Header().Get("X-Content-Type-Options") != "nosniff" ||
		!strings.Contains(rec2.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("serve %d %v", rec2.Code, rec2.Header())
	}
	// HEAD: same headers, no body
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, httptest.NewRequest("HEAD", "/media/"+rel, nil))
	if rec3.Code != 200 || rec3.Header().Get("Content-Type") != "image/png" || rec3.Body.Len() != 0 ||
		rec3.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("head %d %v body=%d", rec3.Code, rec3.Header(), rec3.Body.Len())
	}
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, httptest.NewRequest("HEAD", "/media/nope.png", nil))
	if rec4.Code != 404 {
		t.Fatalf("head missing = %d", rec4.Code)
	}
}

func TestUploadRejects(t *testing.T) {
	h, c, dir, _ := setup(t)
	cases := map[string]struct {
		name    string
		content []byte
	}{
		"php":       {"shell.php", []byte("<?php echo 1;")},
		"double":    {"x.jpg.php", pngBytes},
		"spoofed":   {"x.jpg", []byte("<?php system($_GET['c']); ?>")},
		"noext":     {"x", pngBytes},
		"svgbad":    {"x.svg", []byte("<?php ?>")},
		"docxbad":   {"x.docx", []byte("hello world")},
		"pdfhtml":   {"x.pdf", []byte("<html><script>1</script></html>")},
		"svgscript": {"x.svg.html", []byte("<svg/>")},
	}
	for n, tc := range cases {
		rec := upload(t, h, c, tc.name, tc.content)
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), `"file_type"`) {
			t.Errorf("%s: %d %s", n, rec.Code, rec.Body)
		}
	}
	if countFiles(t, dir) != 0 {
		t.Fatal("files were written")
	}
}

func TestUploadAcceptsSVGAndServesSandboxed(t *testing.T) {
	h, c, dir, _ := setup(t)
	rec := upload(t, h, c, "a.svg", []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"/>`))
	if rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var rel string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, _ error) error {
		if !d.IsDir() {
			rel, _ = filepath.Rel(dir, p)
		}
		return nil
	})
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest("GET", "/media/"+filepath.ToSlash(rel), nil))
	if rec2.Header().Get("Content-Security-Policy") != "sandbox" || rec2.Header().Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("headers %v", rec2.Header())
	}
}

func TestUploadTooLarge(t *testing.T) {
	h, c, dir, _ := setup(t)
	big := append([]byte{}, pngBytes...)
	big = append(big, bytes.Repeat([]byte{0}, 11<<20)...)
	rec := upload(t, h, c, "big.png", big)
	if rec.Code != 413 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if countFiles(t, dir) != 0 {
		t.Fatal("files were written")
	}
}

func TestUploadRequiresAuth(t *testing.T) {
	h, _, _, _ := setup(t)
	req := httptest.NewRequest("POST", "/api/admin/media", nil)
	req.Header.Set("X-Requested-With", "apri")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 401 && rec.Code != 403 {
		t.Fatalf("%d", rec.Code)
	}
}

func TestServeMediaTraversal(t *testing.T) {
	h, _, _, _ := setup(t)
	for _, p := range []string{"/media/../go.mod", "/media/%2e%2e/go.mod", "/media/..%2fgo.mod", "/media/2026/../../go.mod", "/media/nope.png"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		if rec.Code != 404 {
			t.Errorf("%s: %d", p, rec.Code)
		}
	}
	_ = os.Stdout
}
