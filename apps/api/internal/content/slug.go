package content

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/gosimple/slug"
	"github.com/jmoiron/sqlx"
)

// maxSlugLen leaves room for a "-NN" suffix inside the VARCHAR(191) column.
const maxSlugLen = 180

// Slugify returns a lowercase ASCII slug with words joined by '-'.
// Non-Latin characters are transliterated; '&' is dropped (not "and").
func Slugify(s string) string {
	s = strings.ReplaceAll(s, "&", " ")
	out := slug.Make(s)
	if len(out) > maxSlugLen {
		out = out[:maxSlugLen]
		if i := strings.LastIndexByte(out, '-'); i > 0 {
			out = out[:i]
		}
		out = strings.Trim(out, "-")
	}
	return out
}

// UniqueSlug returns base, or base-2, base-3, … — the first one not used by
// another row of table (rows with id = excludeID are ignored). table must be a
// trusted identifier (from the registry), never user input.
func UniqueSlug(db *sqlx.DB, table, base string, excludeID int64) (string, error) {
	return uniqueSlug(db, table, base, excludeID)
}

type getter interface {
	Get(dest any, query string, args ...any) error
}

func uniqueSlug(q getter, table, base string, excludeID int64) (string, error) {
	if base == "" {
		base = "item"
	}
	query := "SELECT id FROM `" + table + "` WHERE slug = ? AND id <> ? LIMIT 1"
	for n := 1; n < 10000; n++ {
		cand := base
		if n > 1 {
			cand = fmt.Sprintf("%s-%d", base, n)
		}
		var id int64
		err := q.Get(&id, query, cand, excludeID)
		if errors.Is(err, sql.ErrNoRows) {
			return cand, nil
		}
		if err != nil {
			return "", err
		}
	}
	return "", fmt.Errorf("no free slug for %q", base)
}
