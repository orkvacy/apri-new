// Package site serves site-wide data: settings, menus, stats, contact
// messages and redirects.
package site

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"

	"apri/api/internal/content"
	"apri/api/internal/httpx"

	"github.com/jmoiron/sqlx"
)

// Handler holds the dependencies of the site endpoints.
type Handler struct{ DB *sqlx.DB }

func internalErr(w http.ResponseWriter, err error) {
	log.Printf("site: %v", err)
	httpx.Error(w, http.StatusInternalServerError, "internal", "Terjadi kesalahan")
}

type settingKind int

const (
	sText settingKind = iota
	sEmail
	sHTTPSURL
	sColor
	sJSON
)

type settingCol struct {
	name     string
	kind     settingKind
	maxLen   int
	required bool
}

// settingCols is the whitelist of writable site_settings columns.
var settingCols = []settingCol{
	{"site_name", sText, 255, true},
	{"tagline", sText, 255, false}, {"tagline_en", sText, 255, false},
	{"logo_path", sText, 512, false}, {"logo_alt_path", sText, 512, false},
	{"favicon_path", sText, 512, false}, {"default_og_image", sText, 512, false},
	{"primary_color", sColor, 20, true},
	{"social_links", sJSON, 0, false},
	{"contact_email", sEmail, 255, false}, {"contact_phone", sText, 50, false},
	{"address", sText, 65535, false}, {"address_en", sText, 65535, false},
	{"maps_embed_url", sHTTPSURL, 1024, false},
	{"hero_title", sText, 255, false}, {"hero_title_en", sText, 255, false},
	{"hero_subtitle", sText, 65535, false}, {"hero_subtitle_en", sText, 65535, false},
	{"hero_image", sText, 512, false},
	{"about_summary", sText, 65535, false}, {"about_summary_en", sText, 65535, false},
	{"meta_title", sText, 255, false}, {"meta_title_en", sText, 255, false},
	{"meta_description", sText, 512, false}, {"meta_description_en", sText, 512, false},
}

// translatableSettings have a sibling "<name>_en" column.
var translatableSettings = []string{"tagline", "address", "hero_title", "hero_subtitle", "about_summary", "meta_title", "meta_description"}

var colorRe = regexp.MustCompile(`^#[0-9a-fA-F]{3,8}$`)

func (h *Handler) loadSettings(r *http.Request) (map[string]any, error) {
	row := map[string]any{}
	rows, err := h.DB.QueryxContext(r.Context(), "SELECT * FROM site_settings WHERE id = 1")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if rows.Next() {
		if err := rows.MapScan(row); err != nil {
			return nil, err
		}
	}
	for k, v := range row {
		switch x := v.(type) {
		case []byte:
			if k == "social_links" {
				row[k] = json.RawMessage(x)
			} else {
				row[k] = string(x)
			}
		case time.Time:
			row[k] = x.UTC().Format(time.RFC3339)
		}
	}
	return row, nil
}

// PublicSettings handles GET /api/public/settings?locale=.
func (h *Handler) PublicSettings(w http.ResponseWriter, r *http.Request) {
	row, err := h.loadSettings(r)
	if err != nil {
		internalErr(w, err)
		return
	}
	locale := content.ResolveLocale(r.URL.Query().Get("locale"))
	out := map[string]any{}
	for _, c := range settingCols {
		if strings.HasSuffix(c.name, "_en") {
			continue
		}
		out[c.name] = row[c.name]
	}
	for _, n := range translatableSettings {
		out[n] = content.Translate(row, n, locale)
	}
	if out["social_links"] == nil {
		out["social_links"] = map[string]any{}
	}
	httpx.JSON(w, http.StatusOK, out)
}

// AdminGetSettings handles GET /api/admin/settings (raw row).
func (h *Handler) AdminGetSettings(w http.ResponseWriter, r *http.Request) {
	row, err := h.loadSettings(r)
	if err != nil {
		internalErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, row)
}

// AdminPutSettings handles PUT /api/admin/settings (partial update).
func (h *Handler) AdminPutSettings(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	var body map[string]json.RawMessage
	if err != nil || json.Unmarshal(raw, &body) != nil || body == nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Body harus berupa objek JSON")
		return
	}
	fields := map[string]string{}
	var sets []string
	var args []any
	for _, c := range settingCols {
		rv, present := body[c.name]
		if !present {
			continue
		}
		val, msg := parseSetting(c, rv)
		if msg != "" {
			fields[c.name] = msg
			continue
		}
		sets = append(sets, "`"+c.name+"` = ?")
		args = append(args, val)
	}
	if len(fields) > 0 {
		httpx.ValidationError(w, fields)
		return
	}
	if len(sets) > 0 {
		if _, err := h.DB.ExecContext(r.Context(), "UPDATE site_settings SET "+strings.Join(sets, ", ")+" WHERE id = 1", args...); err != nil {
			internalErr(w, err)
			return
		}
	}
	h.AdminGetSettings(w, r)
}

func parseSetting(c settingCol, rv json.RawMessage) (any, string) {
	trimmed := bytes.TrimSpace(rv)
	isNull := bytes.Equal(trimmed, []byte("null"))
	if c.kind == sJSON {
		if isNull {
			return nil, ""
		}
		if len(trimmed) == 0 || (trimmed[0] != '{' && trimmed[0] != '[') {
			return nil, "harus berupa objek atau array JSON"
		}
		return string(trimmed), ""
	}
	var s string
	if !isNull {
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return nil, "harus berupa teks"
		}
	}
	s = strings.TrimSpace(s)
	if s == "" {
		if c.required {
			return nil, "wajib diisi"
		}
		return nil, ""
	}
	if len([]rune(s)) > c.maxLen {
		return nil, "terlalu panjang"
	}
	switch c.kind {
	case sEmail:
		if !validEmail(s) {
			return nil, "harus berupa alamat email yang valid"
		}
	case sHTTPSURL:
		u, err := url.Parse(s)
		if err != nil || u.Scheme != "https" || u.Host == "" {
			return nil, "harus berupa URL https yang valid"
		}
	case sColor:
		if !colorRe.MatchString(s) {
			return nil, "harus berupa warna hex (#RRGGBB)"
		}
	}
	return s, ""
}

func validEmail(s string) bool {
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s {
		return false
	}
	at := strings.LastIndexByte(s, '@')
	return at > 0 && strings.Contains(s[at+1:], ".")
}
