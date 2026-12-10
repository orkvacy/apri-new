package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func hit(h http.Handler, remote string) int {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = remote
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec.Code
}

func newLimited(n int) http.Handler {
	return RateLimit(n)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }))
}

func TestRateLimitIPv6SameSlash64SharesBucket(t *testing.T) {
	h := newLimited(2)
	if hit(h, "[2001:db8:1:2::1]:1000") != 200 || hit(h, "[2001:db8:1:2:ffff::9]:2000") != 200 {
		t.Fatal("first two should pass")
	}
	if got := hit(h, "[2001:db8:1:2:abcd::5]:3000"); got != 429 {
		t.Fatalf("same /64 third request = %d, want 429", got)
	}
}

func TestRateLimitIPv6DifferentSlash64Separate(t *testing.T) {
	h := newLimited(1)
	if hit(h, "[2001:db8:1:2::1]:1") != 200 {
		t.Fatal("first")
	}
	if got := hit(h, "[2001:db8:1:3::1]:1"); got != 200 {
		t.Fatalf("different /64 = %d, want 200", got)
	}
	if got := hit(h, "[2001:db8:1:2::2]:1"); got != 429 {
		t.Fatalf("same /64 again = %d, want 429", got)
	}
}

func TestRateLimitIPv4Unchanged(t *testing.T) {
	h := newLimited(1)
	if hit(h, "192.0.2.1:100") != 200 || hit(h, "192.0.2.1:200") != 429 {
		t.Fatal("same v4 host (port ignored) should share bucket")
	}
	if hit(h, "192.0.2.2:100") != 200 {
		t.Fatal("different v4 host must not share")
	}
}

func TestClientKey(t *testing.T) {
	for in, want := range map[string]string{
		"192.0.2.1:80":          "192.0.2.1",
		"192.0.2.1":             "192.0.2.1",
		"[2001:db8:1:2::1]:80":  "2001:db8:1:2::/64",
		"2001:db8:1:2:3:4:5:6":  "2001:db8:1:2::/64",
		"[::ffff:192.0.2.7]:80": "192.0.2.7",
		"weird":                 "weird",
	} {
		if got := clientKey(in); got != want {
			t.Errorf("clientKey(%q) = %q, want %q", in, got, want)
		}
	}
}
