package auth

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"

	"apri/api/internal/httpx"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
)

// Handler serves /api/auth/* endpoints.
type Handler struct {
	DB *sqlx.DB
	// SecureCookie sets the Secure flag on the session cookie (production).
	SecureCookie bool
}

// Routes registers login, logout and me on r. The caller is expected to have
// applied httpx.RequireCSRFHeader.
func (h *Handler) Routes(r chi.Router) {
	r.With(httpx.RateLimit(10)).Post("/login", h.Login)
	r.Post("/logout", h.Logout)
	r.With(LoadSession(h.DB), RequireRole("participant", "instructor", "admin", "super_admin")).Get("/me", h.Me)
}

func (h *Handler) cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: CookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: h.SecureCookie,
	}
}

const invalidMsg = "Email atau kata sandi salah"

// Login verifies credentials and creates a session.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Permintaan tidak valid")
		return
	}
	in.Email = strings.TrimSpace(in.Email)

	var row struct {
		User
		PasswordHash sql.NullString `db:"password_hash"`
	}
	err := h.DB.GetContext(r.Context(), &row,
		`SELECT id, name, email, role, is_active, password_hash FROM users WHERE email = ?`, in.Email)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Terjadi kesalahan")
		return
	}
	found := err == nil && row.PasswordHash.Valid
	if !found {
		burnDummy(in.Password)
	}
	if !found || !CheckPassword(row.PasswordHash.String, in.Password) || !row.IsActive {
		httpx.Error(w, http.StatusUnauthorized, "invalid_credentials", invalidMsg)
		return
	}

	token, hash, err := NewToken()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Terjadi kesalahan")
		return
	}
	ip, _, splitErr := net.SplitHostPort(r.RemoteAddr)
	if splitErr != nil {
		ip = r.RemoteAddr
	}
	ua := r.UserAgent()
	if len(ua) > 512 {
		ua = ua[:512]
	}
	_, err = h.DB.ExecContext(r.Context(), `
INSERT INTO sessions (token_hash, user_id, expires_at, ip, user_agent)
VALUES (?, ?, DATE_ADD(UTC_TIMESTAMP(), INTERVAL ? SECOND), ?, ?)`,
		hash, row.ID, SessionTTLSeconds, ip, ua)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal", "Terjadi kesalahan")
		return
	}
	http.SetCookie(w, h.cookie(token, SessionTTLSeconds))
	httpx.JSON(w, http.StatusOK, map[string]any{"user": row.User})
}

// Logout deletes the current session (if any) and clears the cookie.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(CookieName); err == nil && c.Value != "" {
		if _, err := h.DB.ExecContext(r.Context(), `DELETE FROM sessions WHERE token_hash = ?`, HashToken(c.Value)); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal", "Terjadi kesalahan")
			return
		}
	}
	http.SetCookie(w, h.cookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

// Me returns the current user.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	u, _ := CurrentUser(r)
	httpx.JSON(w, http.StatusOK, map[string]any{"user": u})
}
