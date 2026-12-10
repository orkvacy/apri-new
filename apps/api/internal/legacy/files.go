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
	NewDir    string // new STORAGE_DIR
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

func (c DiskCopier) srcPath(rel string) string {
	return filepath.Join(c.LegacyDir, filepath.FromSlash(rel))
}

// Exists reports whether the legacy file exists and is a regular file.
func (c DiskCopier) Exists(rel string) bool {
	if !validRel(rel) {
		return false
	}
	fi, err := os.Stat(c.srcPath(rel))
	return err == nil && fi.Mode().IsRegular()
}

// Copy implements FileCopier. An existing destination file of the same size is
// left untouched, so reruns are cheap and idempotent.
func (c DiskCopier) Copy(rel string) (string, error) {
	if !validRel(rel) {
		return "", fmt.Errorf("%w: invalid path %q", ErrMissing, rel)
	}
	url := "/media/" + rel
	sfi, err := os.Stat(c.srcPath(rel))
	if err != nil || !sfi.Mode().IsRegular() {
		if err == nil || errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("%w: %s", ErrMissing, rel)
		}
		return "", err
	}
	dst := filepath.Join(c.NewDir, filepath.FromSlash(rel))
	if dfi, err := os.Stat(dst); err == nil && dfi.Size() == sfi.Size() {
		return url, nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", err
	}
	in, err := os.Open(c.srcPath(rel))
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
