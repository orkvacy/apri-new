package media

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net/http"
	"path"
	"strings"
	"time"

	"apri/api/internal/auth"
	"apri/api/internal/httpx"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
)

// MaxUploadBytes is the largest accepted file (10 MB).
const MaxUploadBytes = 10 << 20

// typeInfo describes an allowed upload type.
type typeInfo struct {
	mime  string
	check func(head []byte) bool
}

var allowed = map[string]typeInfo{
	"jpg":  {"image/jpeg", sniffIs("image/jpeg")},
	"jpeg": {"image/jpeg", sniffIs("image/jpeg")},
	"png":  {"image/png", sniffIs("image/png")},
	"gif":  {"image/gif", sniffIs("image/gif")},
	"webp": {"image/webp", sniffIs("image/webp")},
	"pdf":  {"application/pdf", sniffIs("application/pdf")},
	"svg":  {"image/svg+xml", isSVG},
	"doc":  {"application/msword", func(h []byte) bool { return bytes.HasPrefix(h, []byte("\xD0\xCF\x11\xE0\xA1\xB1\x1A\xE1")) }},
	"docx": {"application/vnd.openxmlformats-officedocument.wordprocessingml.document", func(h []byte) bool { return bytes.HasPrefix(h, []byte("PK\x03\x04")) }},
}

func sniffIs(mime string) func([]byte) bool {
	return func(h []byte) bool { return http.DetectContentType(h) == mime }
}

func isSVG(h []byte) bool {
	h = bytes.TrimPrefix(h, []byte("\xEF\xBB\xBF"))
	h = bytes.TrimLeft(h, " \t\r\n")
	l := bytes.ToLower(h)
	if bytes.HasPrefix(l, []byte("<svg")) {
		return true
	}
	return bytes.HasPrefix(l, []byte("<?xml")) && bytes.Contains(l, []byte("<svg"))
}

// blockedInner are extensions that must not appear as an inner extension
// (x.php.jpg), a classic double-extension trick.
var blockedInner = map[string]bool{
	"php": true, "phtml": true, "php3": true, "php4": true, "php5": true, "phar": true,
	"exe": true, "sh": true, "bat": true, "cmd": true, "js": true, "html": true, "htm": true,
	"asp": true, "aspx": true, "jsp": true, "cgi": true, "pl": true, "py": true,
}

// extOf returns the lowercase final extension and whether the name is safe
// with regard to inner extensions.
func extOf(name string) (ext string, ok bool) {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	parts := strings.Split(strings.ToLower(name), ".")
	if len(parts) < 2 {
		return "", false
	}
	for _, p := range parts[1 : len(parts)-1] {
		if blockedInner[p] {
			return "", false
		}
	}
	return parts[len(parts)-1], true
}

// Handler serves uploads and files.
type Handler struct {
	DB      *sqlx.DB
	Storage Storage
}

func fileTypeError(w http.ResponseWriter) {
	httpx.Error(w, http.StatusBadRequest, "file_type",
		"Tipe file tidak diizinkan (jpg, jpeg, png, webp, gif, svg, pdf, doc, docx)")
}

// Upload handles POST /api/admin/media (multipart field "file").
func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadBytes+(1<<20))
	file, hdr, err := r.FormFile("file")
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			tooLarge(w)
			return
		}
		httpx.Error(w, http.StatusBadRequest, "bad_request", "Field file wajib diisi (multipart)")
		return
	}
	defer file.Close()
	if hdr.Size > MaxUploadBytes {
		tooLarge(w)
		return
	}

	ext, ok := extOf(hdr.Filename)
	info, known := allowed[ext]
	if !ok || !known {
		fileTypeError(w)
		return
	}
	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		httpx.Error(w, http.StatusBadRequest, "bad_request", "File tidak dapat dibaca")
		return
	}
	head = head[:n]
	if !info.check(head) {
		fileTypeError(w)
		return
	}

	rnd := make([]byte, 16)
	if _, err := rand.Read(rnd); err != nil {
		internal(w, err)
		return
	}
	rel := time.Now().UTC().Format("2006/01") + "/" + hex.EncodeToString(rnd) + "." + ext
	body := io.LimitReader(io.MultiReader(bytes.NewReader(head), file), MaxUploadBytes+1)
	cr := &countReader{r: body}
	if err := h.Storage.Save(r.Context(), rel, cr); err != nil {
		internal(w, err)
		return
	}
	if cr.n > MaxUploadBytes {
		_ = h.Storage.Delete(rel)
		tooLarge(w)
		return
	}
	var uploader any
	if u, ok := auth.CurrentUser(r); ok {
		uploader = u.ID
	}
	name := path.Base(strings.ReplaceAll(hdr.Filename, "\\", "/"))
	if len(name) > 255 {
		name = name[:255]
	}
	if _, err := h.DB.ExecContext(r.Context(),
		`INSERT INTO media_assets (path, original_name, mime, size_bytes, uploaded_by) VALUES (?,?,?,?,?)`,
		rel, name, info.mime, cr.n, uploader); err != nil {
		_ = h.Storage.Delete(rel)
		internal(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"url": "/media/" + rel, "path": rel, "mime": info.mime, "size": cr.n,
	})
}

func tooLarge(w http.ResponseWriter) {
	httpx.Error(w, http.StatusRequestEntityTooLarge, "too_large", "Ukuran file maksimal 10 MB")
}

func internal(w http.ResponseWriter, err error) {
	log.Printf("media: %v", err)
	httpx.Error(w, http.StatusInternalServerError, "internal", "Terjadi kesalahan")
}

type countReader struct {
	r io.Reader
	n int64
}

func (c *countReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

// AdminRoutes registers POST /media on the admin router.
func (h *Handler) AdminRoutes(r chi.Router) { r.Post("/media", h.Upload) }
