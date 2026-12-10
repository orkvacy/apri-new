// Package authtest provides helpers for tests that need an authenticated user.
package authtest

import (
	"net/http"
	"testing"

	"apri/api/internal/auth"

	"github.com/jmoiron/sqlx"
)

// SessionCookie inserts an active user with the given role plus a valid
// session and returns the session cookie and the user id.
func SessionCookie(t *testing.T, d *sqlx.DB, email, role string) (*http.Cookie, int64) {
	t.Helper()
	res, err := d.Exec(`INSERT INTO users (name,email,password_hash,role,is_active) VALUES (?,?,NULL,?,1)`, "Test", email, role)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	tok, hash, err := auth.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`INSERT INTO sessions (token_hash,user_id,expires_at) VALUES (?,?,DATE_ADD(UTC_TIMESTAMP(), INTERVAL 1 HOUR))`, hash, id); err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: auth.CookieName, Value: tok}, id
}

// AdminCookie is SessionCookie for an "admin" user.
func AdminCookie(t *testing.T, d *sqlx.DB) (*http.Cookie, int64) {
	t.Helper()
	return SessionCookie(t, d, "admin@test.local", "admin")
}
