package auth

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"apri/api/internal/httpx"

	"github.com/jmoiron/sqlx"
)

type ctxKey struct{}

// CurrentUser returns the user placed in the context by LoadSession.
func CurrentUser(r *http.Request) (*User, bool) {
	u, ok := r.Context().Value(ctxKey{}).(*User)
	return u, ok && u != nil
}

// LoadSession reads the session cookie and, when it maps to an unexpired
// session of an active user, stores the user in the request context. It never
// rejects the request; use RequireRole for that.
func LoadSession(db *sqlx.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if c, err := r.Cookie(CookieName); err == nil && c.Value != "" {
				var u User
				err := db.GetContext(r.Context(), &u, `
SELECT u.id, u.name, u.email, u.role, u.is_active
FROM sessions s JOIN users u ON u.id = s.user_id
WHERE s.token_hash = ? AND s.expires_at > UTC_TIMESTAMP() AND u.is_active = 1`, HashToken(c.Value))
				if err == nil {
					r = r.WithContext(context.WithValue(r.Context(), ctxKey{}, &u))
				} else if !errors.Is(err, sql.ErrNoRows) {
					httpx.Error(w, http.StatusInternalServerError, "internal", "Terjadi kesalahan")
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireRole answers 401 "unauthenticated" without a session and 403
// "forbidden" when the user's role is not in roles.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := CurrentUser(r)
			if !ok {
				httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Silakan login terlebih dahulu")
				return
			}
			for _, role := range roles {
				if u.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}
			httpx.Error(w, http.StatusForbidden, "forbidden", "Anda tidak memiliki akses")
		})
	}
}
