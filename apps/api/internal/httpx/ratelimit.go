package httpx

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// RateLimit returns middleware allowing at most perMinute requests per client
// IP per fixed one-minute window (in-memory). The client IP is taken from
// r.RemoteAddr only; behind a trusted proxy the router applies
// middleware.RealIP first (see config.TrustProxy). Excess requests get 429
// "too_many_requests".
func RateLimit(perMinute int) func(http.Handler) http.Handler {
	type bucket struct {
		start time.Time
		n     int
	}
	var (
		mu      sync.Mutex
		buckets = map[string]*bucket{}
	)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}
			now := time.Now()
			mu.Lock()
			if len(buckets) > 10000 {
				for k, b := range buckets {
					if now.Sub(b.start) >= time.Minute {
						delete(buckets, k)
					}
				}
			}
			b := buckets[ip]
			if b == nil || now.Sub(b.start) >= time.Minute {
				b = &bucket{start: now}
				buckets[ip] = b
			}
			b.n++
			allowed := b.n <= perMinute
			mu.Unlock()
			if !allowed {
				w.Header().Set("Retry-After", "60")
				Error(w, http.StatusTooManyRequests, "too_many_requests", "Terlalu banyak percobaan, coba lagi nanti")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
