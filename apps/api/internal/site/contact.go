package site

import (
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"

	"apri/api/internal/httpx"

	"github.com/go-chi/chi/v5"
)

// PublicContact handles POST /api/public/contact.
func (h *Handler) PublicContact(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name    string `json:"name"`
		Email   string `json:"email"`
		Phone   string `json:"phone"`
		Subject string `json:"subject"`
		Message string `json:"message"`
		Website string `json:"website"` // honeypot
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Body JSON tidak valid")
		return
	}
	if strings.TrimSpace(in.Website) != "" {
		httpx.JSON(w, http.StatusCreated, map[string]bool{"ok": true})
		return
	}
	in.Name, in.Email, in.Phone = strings.TrimSpace(in.Name), strings.TrimSpace(in.Email), strings.TrimSpace(in.Phone)
	in.Subject, in.Message = strings.TrimSpace(in.Subject), strings.TrimSpace(in.Message)
	f := map[string]string{}
	check := func(field, v string, max int, required bool) {
		if v == "" && required {
			f[field] = "wajib diisi"
		} else if len([]rune(v)) > max {
			f[field] = "maksimal " + strconv.Itoa(max) + " karakter"
		}
	}
	check("name", in.Name, 255, true)
	check("phone", in.Phone, 50, false)
	check("subject", in.Subject, 255, true)
	check("message", in.Message, 5000, true)
	if in.Email == "" {
		f["email"] = "wajib diisi"
	} else if len(in.Email) > 255 || !validEmail(in.Email) {
		f["email"] = "harus berupa alamat email yang valid"
	}
	if len(f) > 0 {
		httpx.ValidationError(w, f)
		return
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	var phone any
	if in.Phone != "" {
		phone = in.Phone
	}
	if _, err := h.DB.ExecContext(r.Context(),
		`INSERT INTO contact_messages (name,email,phone,subject,message,ip) VALUES (?,?,?,?,?,?)`,
		in.Name, in.Email, phone, in.Subject, in.Message, ip); err != nil {
		internalErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

type contactMessage struct {
	ID        int64   `json:"id" db:"id"`
	Name      string  `json:"name" db:"name"`
	Email     string  `json:"email" db:"email"`
	Phone     *string `json:"phone" db:"phone"`
	Subject   *string `json:"subject" db:"subject"`
	Message   string  `json:"message" db:"message"`
	IP        *string `json:"ip" db:"ip"`
	IsRead    bool    `json:"is_read" db:"is_read"`
	CreatedAt string  `json:"created_at" db:"created_at"`
}

// AdminListContacts handles GET /api/admin/contact-messages[?page&per_page&is_read].
func (h *Handler) AdminListContacts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	per, _ := strconv.Atoi(q.Get("per_page"))
	if per < 1 || per > 100 {
		per = 20
	}
	where, args := "", []any{}
	switch q.Get("is_read") {
	case "1", "true":
		where = " WHERE is_read = 1"
	case "0", "false":
		where = " WHERE is_read = 0"
	}
	var total int
	if err := h.DB.GetContext(r.Context(), &total, "SELECT COUNT(*) FROM contact_messages"+where, args...); err != nil {
		internalErr(w, err)
		return
	}
	items := []contactMessage{}
	rows, err := h.DB.QueryxContext(r.Context(),
		"SELECT id,name,email,phone,subject,message,ip,is_read,DATE_FORMAT(created_at,'%Y-%m-%dT%H:%i:%sZ') AS created_at FROM contact_messages"+
			where+" ORDER BY id DESC LIMIT ? OFFSET ?", append(args, per, (page-1)*per)...)
	if err != nil {
		internalErr(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var m contactMessage
		if err := rows.StructScan(&m); err != nil {
			internalErr(w, err)
			return
		}
		items = append(items, m)
	}
	httpx.JSONPage(w, items, httpx.PageMeta{Page: page, PerPage: per, Total: total})
}

// AdminMarkRead handles PUT /api/admin/contact-messages/{id}/read.
func (h *Handler) AdminMarkRead(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.Error(w, http.StatusNotFound, "not_found", "Data tidak ditemukan")
		return
	}
	var exists int
	if err := h.DB.GetContext(r.Context(), &exists, "SELECT COUNT(*) FROM contact_messages WHERE id = ?", id); err != nil {
		internalErr(w, err)
		return
	}
	if exists == 0 {
		httpx.Error(w, http.StatusNotFound, "not_found", "Data tidak ditemukan")
		return
	}
	if _, err := h.DB.ExecContext(r.Context(), "UPDATE contact_messages SET is_read = 1 WHERE id = ?", id); err != nil {
		internalErr(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"id": id, "is_read": true})
}
