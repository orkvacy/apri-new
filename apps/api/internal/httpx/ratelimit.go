package httpx

import (
	"net"
	"net/http"
	"strings"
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
			ip := clientKey(r.RemoteAddr)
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

// clientKey derives the bucket key from a RemoteAddr ("host:port" or bare
// host). IPv4 clients are keyed by full address; IPv6 clients by their /64
// prefix, since one subscriber typically controls a whole /64 and could
// otherwise dodge the limit by rotating addresses.
func clientKey(remote string) string {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if ip == nil {
		return host
	}
	if ip.To4() != nil {
		return ip.String()
	}
	masked := make(net.IP, net.IPv6len)
	copy(masked, ip.To16()[:8])
	return masked.String() + "/64"
}
