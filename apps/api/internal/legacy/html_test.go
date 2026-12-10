package legacy

import (
	"reflect"
	"testing"
)

func TestRewriteHTML(t *testing.T) {
	base := "https://apri.or.id"
	in := `<p><img src="/storage/posts/a.jpg"> <img src="https://apri.or.id/storage/b.png">` +
		`<a href="http://apri.or.id/storage/c.pdf">x</a> <img src="https://lain.com/storage/x.jpg">` +
		`<a href='/storage/d%20e.pdf'>y</a> <a href="/storagex/z">z</a></p>`
	want := `<p><img src="/media/posts/a.jpg"> <img src="/media/b.png">` +
		`<a href="/media/c.pdf">x</a> <img src="https://lain.com/storage/x.jpg">` +
		`<a href='/media/d%20e.pdf'>y</a> <a href="/storagex/z">z</a></p>`
	if got := RewriteHTML(in, base); got != want {
		t.Errorf("RewriteHTML:\n got %s\nwant %s", got, want)
	}
	// base with trailing slash and no base at all
	if got := RewriteHTML(`<img src="/storage/a.jpg">`, ""); got != `<img src="/media/a.jpg">` {
		t.Errorf("empty base: %s", got)
	}
	if got := RewriteHTML(`<img src="http://localhost/storage/a.jpg">`, "http://localhost/"); got != `<img src="/media/a.jpg">` {
		t.Errorf("trailing slash base: %s", got)
	}
}

func TestStoragePaths(t *testing.T) {
	in := `<img src="/storage/posts/a.jpg?v=1"><a href="https://apri.or.id/storage/d%20e.pdf">x</a><img src="/storage/posts/a.jpg">`
	got := StoragePaths(in, "https://apri.or.id")
	want := []string{"posts/a.jpg", "d e.pdf"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("StoragePaths = %v, want %v", got, want)
	}
}
