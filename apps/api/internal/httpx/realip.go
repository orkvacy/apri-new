package httpx

import "net/http"

// StripTrueClientIP removes the True-Client-IP header. chi's RealIP prefers it
// over X-Real-IP, and a proxy that does not overwrite it would let clients spoof
// their address. Use it before middleware.RealIP.
func StripTrueClientIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Del("True-Client-IP")
		next.ServeHTTP(w, r)
	})
}
