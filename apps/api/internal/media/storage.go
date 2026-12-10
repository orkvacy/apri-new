// Package media stores and serves uploaded files.
package media

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Storage abstracts the file store so it can be swapped (e.g. for S3) later.
// relPath is always slash-separated and relative, e.g. "2026/12/abc.png".
type Storage interface {
	Save(ctx context.Context, relPath string, r io.Reader) error
	Open(relPath string) (io.ReadSeekCloser, error)
	Delete(relPath string) error
}

// ErrInvalidPath is returned for paths that escape the storage root.
var ErrInvalidPath = errors.New("media: invalid path")

type diskStorage struct{ root string }

// NewDiskStorage stores files below root on the local filesystem.
func NewDiskStorage(root string) Storage { return &diskStorage{root: root} }

// validRel reports whether rel is a clean relative slash path without
// traversal segments.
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

func (s *diskStorage) abs(rel string) (string, error) {
	if !validRel(rel) {
		return "", ErrInvalidPath
	}
	return filepath.Join(s.root, filepath.FromSlash(rel)), nil
}

func (s *diskStorage) Save(ctx context.Context, rel string, r io.Reader) error {
	p, err := s.abs(rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, &ctxReader{ctx, r}); err != nil {
		f.Close()
		os.Remove(p)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(p)
		return err
	}
	return nil
}

func (s *diskStorage) Open(rel string) (io.ReadSeekCloser, error) {
	p, err := s.abs(rel)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !st.Mode().IsRegular() {
		f.Close()
		return nil, fmt.Errorf("media: %w", fs.ErrNotExist)
	}
	return f, nil
}

func (s *diskStorage) Delete(rel string) error {
	p, err := s.abs(rel)
	if err != nil {
		return err
	}
	return os.Remove(p)
}

type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c *ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}
