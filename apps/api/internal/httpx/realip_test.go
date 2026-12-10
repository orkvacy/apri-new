package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5/middleware"
)

func TestStripTrueClientIPBeforeRealIP(t *testing.T) {
	var got string
	h := StripTrueClientIP(middleware.RealIP(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.RemoteAddr
	})))
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("True-Client-IP", "1.2.3.4")
	req.Header.Set("X-Real-IP", "5.6.7.8")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if got != "5.6.7.8" {
		t.Fatalf("RemoteAddr = %q, want 5.6.7.8", got)
	}
}
