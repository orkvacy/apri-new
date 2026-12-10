package legacy

import "testing"

func TestSplitRefWWWInsensitive(t *testing.T) {
	for _, base := range []string{"https://apri.or.id", "https://www.apri.or.id"} {
		r := &runner{opts: Options{LegacyBaseURL: base}}
		for _, v := range []string{"https://apri.or.id/storage/a/b.jpg", "https://www.apri.or.id/storage/a/b.jpg"} {
			rel, ext := r.splitRef(v)
			if rel != "a/b.jpg" || ext != "" {
				t.Errorf("base %s ref %s -> %q, %q", base, v, rel, ext)
			}
		}
		if rel, ext := r.splitRef("https://other.example/storage/a.jpg"); rel != "" || ext == "" {
			t.Errorf("foreign host should stay external, got %q %q", rel, ext)
		}
	}
}
