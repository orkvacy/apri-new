package legacy

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ErrMissing means the legacy file does not exist (or its path is unusable).
var ErrMissing = errors.New("legacy file not found")

// FileCopier copies a file of the legacy public disk into the new storage.
type FileCopier interface {
	// Copy copies <legacy dir>/<relPath> to <new storage>/<relPath> and returns
	// its public URL ("/media/<relPath>"). A missing source returns an error
	// wrapping ErrMissing.
	Copy(relPath string) (newURL string, err error)
}

// existsChecker is optionally implemented by a FileCopier; a dry run uses it
// to report missing files without copying anything.
type existsChecker interface {
	Exists(relPath string) bool
}

// DiskCopier copies between two directories on the local filesystem.
type DiskCopier struct {
	LegacyDir string // Laravel storage/app/public
	PublicDir string // optional Laravel public/ dir, tried when LegacyDir lacks the file
	NewDir    string // new STORAGE_DIR
}

// servableExt are the extensions the new site serves (mirrors internal/media).
var servableExt = map[string]bool{
	"jpg": true, "jpeg": true, "png": true, "webp": true, "gif": true,
	"svg": true, "pdf": true, "doc": true, "docx": true,
}

// executableExt must not appear as an inner extension (x.php.jpg).
var executableExt = map[string]bool{
	"php": true, "phtml": true, "phar": true, "cgi": true, "asp": true, "aspx": true, "jsp": true,
	"sh": true, "exe": true, "js": true, "html": true, "htm": true, "htaccess": true,
}

// Servable reports whether rel has an allowed media extension and no
// executable inner extension. Only such files are ever copied.
func Servable(rel string) bool {
	name := strings.ToLower(rel[strings.LastIndex(rel, "/")+1:])
	parts := strings.Split(name, ".")
	if len(parts) < 2 || !servableExt[parts[len(parts)-1]] {
		return false
	}
	for _, p := range parts[:len(parts)-1] {
		if executableExt[p] {
			return false
		}
	}
	return !strings.HasPrefix(name, ".")
}

// validRel mirrors media.validRel: clean, relative, slash-separated, no traversal.
func validRel(rel string) bool {
	if rel == "" || strings.HasPrefix(rel, "/") || strings.ContainsAny(rel, "\\\x00") {
		return false
	}
	for _, seg := range strings.Split(rel, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	return true
}

// srcPath returns the first existing regular file for rel (storage dir first,
// then public dir). When none exists it returns the storage path and false.
func (c DiskCopier) srcPath(rel string) (string, os.FileInfo, bool) {
	first := filepath.Join(c.LegacyDir, filepath.FromSlash(rel))
	for _, dir := range []string{c.LegacyDir, c.PublicDir} {
		if dir == "" {
			continue
		}
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() {
			return p, fi, true
		}
	}
	return first, nil, false
}

// Exists reports whether the legacy file exists and is a regular file.
func (c DiskCopier) Exists(rel string) bool {
	if !validRel(rel) {
		return false
	}
	_, _, ok := c.srcPath(rel)
	return ok
}

// Copy implements FileCopier. An existing destination file of the same size is
// left untouched, so reruns are cheap and idempotent.
func (c DiskCopier) Copy(rel string) (string, error) {
	if !validRel(rel) {
		return "", fmt.Errorf("%w: invalid path %q", ErrMissing, rel)
	}
	if !Servable(rel) {
		return "", fmt.Errorf("%w: extension not allowed: %s", ErrMissing, rel)
	}
	url := "/media/" + rel
	srcFile, sfi, ok := c.srcPath(rel)
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrMissing, rel)
	}
	dst := filepath.Join(c.NewDir, filepath.FromSlash(rel))
	if dfi, err := os.Stat(dst); err == nil && dfi.Size() == sfi.Size() {
		return url, nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", err
	}
	in, err := os.Open(srcFile)
	if err != nil {
		return "", err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".migrate-*")
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(tmp, in); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return "", err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	if err := os.Rename(tmp.Name(), dst); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return url, nil
}
