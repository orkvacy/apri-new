package auth_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"apri/api/internal/auth"
	"apri/api/internal/config"
	"apri/api/internal/server"
	"apri/api/internal/testdb"

	"github.com/jmoiron/sqlx"
)

const pw = "correct-horse-battery"

func newEnv(t *testing.T, trustProxy bool) (http.Handler, *sqlx.DB) {
	t.Helper()
	d := testdb.New(t)
	return server.NewRouter(server.Deps{DB: d, Cfg: config.Config{TrustProxy: trustProxy}}), d
}

func addUser(t *testing.T, d *sqlx.DB, email, role string, active bool) int64 {
	t.Helper()
	h, err := auth.HashPassword(pw)
	if err != nil {
		t.Fatal(err)
	}
	res, err := d.Exec(`INSERT INTO users (name,email,password_hash,role,is_active) VALUES (?,?,?,?,?)`,
		"U", email, h, role, active)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func do(h http.Handler, method, path, body string, hdr map[string]string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = "9.9.9.9:1234"
	req.Header.Set("X-Requested-With", "apri")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func login(h http.Handler, email, password string) *httptest.ResponseRecorder {
	return do(h, "POST", "/api/auth/login", `{"email":"`+email+`","password":"`+password+`"}`, nil, nil)
}

func sessionCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == "apri_session" {
			return c
		}
	}
	return nil
}

func count(t *testing.T, d *sqlx.DB, table string) int {
	var n int
	if err := d.Get(&n, "SELECT COUNT(*) FROM "+table); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestLoginSuccessSetsCookie(t *testing.T) {
	h, d := newEnv(t, false)
	addUser(t, d, "a@b.test", "admin", true)
	rec := login(h, "a@b.test", pw)
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	sc := rec.Header().Get("Set-Cookie")
	for _, want := range []string{"apri_session=", "HttpOnly", "SameSite=Lax", "Max-Age=604800"} {
		if !strings.Contains(sc, want) {
			t.Errorf("Set-Cookie %q missing %q", sc, want)
		}
	}
	if strings.Contains(sc, "Secure") {
		t.Error("Secure set in non-production")
	}
	if n := count(t, d, "sessions"); n != 1 {
		t.Fatalf("sessions = %d", n)
	}
	var stored string
	_ = d.Get(&stored, "SELECT token_hash FROM sessions")
	if c := sessionCookie(rec); c == nil || stored != auth.HashToken(c.Value) || stored == c.Value {
		t.Error("db must store sha256 of cookie token")
	}
	if !strings.Contains(rec.Body.String(), `"data":{"user":`) || strings.Contains(rec.Body.String(), "password") {
		t.Errorf("body = %s", rec.Body)
	}
}

func TestLoginSecureCookieInProduction(t *testing.T) {
	d := testdb.New(t)
	addUser(t, d, "a@b.test", "admin", true)
	h := server.NewRouter(server.Deps{DB: d, Cfg: config.Config{AppEnv: "production"}})
	if sc := login(h, "a@b.test", pw).Header().Get("Set-Cookie"); !strings.Contains(sc, "Secure") {
		t.Errorf("Set-Cookie %q lacks Secure", sc)
	}
}

func TestLoginFailuresIdentical(t *testing.T) {
	h, d := newEnv(t, false)
	addUser(t, d, "a@b.test", "admin", true)
	addUser(t, d, "off@b.test", "admin", false)
	wrong := login(h, "a@b.test", "nope")
	unknown := login(h, "ghost@b.test", pw)
	inactive := login(h, "off@b.test", pw)
	for name, rec := range map[string]*httptest.ResponseRecorder{"wrong": wrong, "unknown": unknown, "inactive": inactive} {
		if rec.Code != 401 || !strings.Contains(rec.Body.String(), `"error":"invalid_credentials"`) {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
		if rec.Body.String() != wrong.Body.String() {
			t.Errorf("%s body differs", name)
		}
	}
	if n := count(t, d, "sessions"); n != 0 {
		t.Errorf("sessions = %d", n)
	}
}

func TestMeWithExpiredSession(t *testing.T) {
	h, d := newEnv(t, false)
	id := addUser(t, d, "a@b.test", "admin", true)
	tok, hash, _ := auth.NewToken()
	d.MustExec(`INSERT INTO sessions (token_hash,user_id,expires_at) VALUES (?,?,DATE_SUB(UTC_TIMESTAMP(), INTERVAL 1 MINUTE))`, hash, id)
	rec := do(h, "GET", "/api/auth/me", "", nil, &http.Cookie{Name: "apri_session", Value: tok})
	if rec.Code != 401 {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestMeAndLogoutDeletesSession(t *testing.T) {
	h, d := newEnv(t, false)
	addUser(t, d, "a@b.test", "admin", true)
	c := sessionCookie(login(h, "a@b.test", pw))
	if rec := do(h, "GET", "/api/auth/me", "", nil, c); rec.Code != 200 || !strings.Contains(rec.Body.String(), "a@b.test") {
		t.Fatalf("me: %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, "POST", "/api/auth/logout", "", nil, c); rec.Code != 204 {
		t.Fatalf("logout: %d", rec.Code)
	}
	if n := count(t, d, "sessions"); n != 0 {
		t.Errorf("sessions = %d", n)
	}
	if rec := do(h, "GET", "/api/auth/me", "", nil, c); rec.Code != 401 {
		t.Fatalf("me after logout: %d", rec.Code)
	}
}

func TestRequireRoleParticipantForbidden(t *testing.T) {
	h, d := newEnv(t, false)
	addUser(t, d, "p@b.test", "participant", true)
	addUser(t, d, "a@b.test", "admin", true)
	test := auth.LoadSession(d)(auth.RequireRole("admin", "super_admin")(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })))
	call := func(c *http.Cookie) int {
		req := httptest.NewRequest("GET", "/", nil)
		if c != nil {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		test.ServeHTTP(rec, req)
		return rec.Code
	}
	if got := call(sessionCookie(login(h, "p@b.test", pw))); got != 403 {
		t.Errorf("participant = %d", got)
	}
	if got := call(nil); got != 401 {
		t.Errorf("anonymous = %d", got)
	}
	if got := call(sessionCookie(login(h, "a@b.test", pw))); got != 200 {
		t.Errorf("admin = %d", got)
	}
}

func TestAdminMountRequiresAuth(t *testing.T) {
	h, _ := newEnv(t, false)
	if rec := do(h, "GET", "/api/admin/whoami", "", nil, nil); rec.Code != 401 {
		t.Errorf("GET = %d", rec.Code)
	}
	req := httptest.NewRequest("POST", "/api/admin/whoami", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), `"csrf"`) {
		t.Errorf("POST without header = %d %s", rec.Code, rec.Body)
	}
}

func TestLoginRateLimited(t *testing.T) {
	h, d := newEnv(t, false)
	addUser(t, d, "a@b.test", "admin", true)
	for i := 1; i <= 10; i++ {
		if rec := login(h, "a@b.test", "bad"); rec.Code != 401 {
			t.Fatalf("attempt %d = %d", i, rec.Code)
		}
	}
	rec := login(h, "a@b.test", "bad")
	if rec.Code != 429 || !strings.Contains(rec.Body.String(), "too_many_requests") {
		t.Fatalf("11th = %d %s", rec.Code, rec.Body)
	}
}

func TestRateLimitIgnoresSpoofedForwardedFor(t *testing.T) {
	h, d := newEnv(t, false) // TrustProxy=false
	addUser(t, d, "a@b.test", "admin", true)
	var last int
	for i := 1; i <= 11; i++ {
		rec := do(h, "POST", "/api/auth/login", `{"email":"a@b.test","password":"bad"}`,
			map[string]string{"X-Forwarded-For": "10.0.0." + string(rune('0'+i%10)), "X-Real-IP": "8.8.8.8"}, nil)
		last = rec.Code
	}
	if last != 429 {
		t.Fatalf("11th with spoofed XFF = %d, want 429", last)
	}
}

func TestCSRFHeaderMissing(t *testing.T) {
	h, _ := newEnv(t, false)
	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), `"error":"csrf"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
