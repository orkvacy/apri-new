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

func TestRewriteHTMLSrcsetCSSAndWWW(t *testing.T) {
	base := "https://apri.or.id"
	in := `<img srcset="/storage/a.jpg 1x, https://www.apri.or.id/storage/b.jpg 2x,//apri.or.id/storage/c.jpg 3x" src="//www.apri.or.id/storage/d.jpg">` +
		`<div style="background:url(/storage/e.png)"></div><div style='background: url( "http://apri.or.id/storage/f.png" )'></div>` +
		`<div style="background:url(https://cdn.x.com/storage/g.png)"></div>`
	want := `<img srcset="/media/a.jpg 1x, /media/b.jpg 2x,/media/c.jpg 3x" src="/media/d.jpg">` +
		`<div style="background:url(/media/e.png)"></div><div style='background: url( "/media/f.png" )'></div>` +
		`<div style="background:url(https://cdn.x.com/storage/g.png)"></div>`
	if got := RewriteHTML(in, base); got != want {
		t.Errorf("RewriteHTML:\n got %s\nwant %s", got, want)
	}
	if got := RewriteHTML(`<img src="https://apri.or.id/storage/a.jpg">`, "https://www.apri.or.id"); got != `<img src="/media/a.jpg">` {
		t.Errorf("www base: %s", got)
	}
	paths := StoragePaths(in, base)
	wantP := []string{"a.jpg", "b.jpg", "c.jpg", "d.jpg", "e.png", "f.png"}
	if !reflect.DeepEqual(paths, wantP) {
		t.Errorf("StoragePaths = %v, want %v", paths, wantP)
	}
}

func TestRewriteHTMLSpecialCharsInAttr(t *testing.T) {
	in := `<img src="/storage/uploads/image(1).jpg"><a href="/storage/a,b.pdf">x</a>`
	want := `<img src="/media/uploads/image(1).jpg"><a href="/media/a,b.pdf">x</a>`
	if got := RewriteHTML(in, ""); got != want {
		t.Errorf("got %s", got)
	}
	if got := StoragePaths(in, ""); !reflect.DeepEqual(got, []string{"uploads/image(1).jpg", "a,b.pdf"}) {
		t.Errorf("StoragePaths = %v", got)
	}
}

func TestLeftoverStorage(t *testing.T) {
	base := "https://apri.or.id"
	in := `<div data-bg="/storage/x.jpg"></div><p>lihat https://www.apri.or.id/storage/y.pdf</p>` +
		`<img src="https://lain.com/storage/z.jpg"><img src="/media/ok.jpg"><a href="//apri.or.id/storage/w.pdf">w</a>`
	got := LeftoverStorage(in, base)
	want := []string{"/storage/x.jpg", "https://www.apri.or.id/storage/y.pdf", "//apri.or.id/storage/w.pdf"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LeftoverStorage = %v, want %v", got, want)
	}
	if l := LeftoverStorage(RewriteHTML(`<img src="/storage/a.jpg">`, base), base); len(l) != 0 {
		t.Errorf("leftover after rewrite: %v", l)
	}
}
