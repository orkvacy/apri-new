package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCSRFHeader(t *testing.T) {
	h := RequireCSRFHeader(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }))
	cases := []struct {
		method, hdr string
		want        int
	}{
		{"POST", "", 403}, {"PUT", "", 403}, {"PATCH", "", 403}, {"DELETE", "", 403},
		{"POST", "other", 403}, {"POST", "apri", 200}, {"GET", "", 200},
	}
	for _, c := range cases {
		req := httptest.NewRequest(c.method, "/x", nil)
		if c.hdr != "" {
			req.Header.Set("X-Requested-With", c.hdr)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s hdr=%q: %d want %d", c.method, c.hdr, rec.Code, c.want)
		}
		if c.want == 403 && !strings.Contains(rec.Body.String(), `"error":"csrf"`) {
			t.Errorf("body = %s", rec.Body.String())
		}
	}
}

func TestRateLimitPerIP(t *testing.T) {
	h := RateLimit(2)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }))
	do := func(addr string) int {
		req := httptest.NewRequest("POST", "/", nil)
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if do("1.1.1.1:1") != 200 || do("1.1.1.1:2") != 200 {
		t.Fatal("first two should pass")
	}
	if got := do("1.1.1.1:3"); got != 429 {
		t.Fatalf("third = %d", got)
	}
	if do("2.2.2.2:1") != 200 {
		t.Fatal("other IP should pass")
	}
}
