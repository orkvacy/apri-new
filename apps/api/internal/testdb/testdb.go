// Package testdb provides a freshly migrated MySQL database for tests.
package testdb

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"apri/api/internal/db"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

// New drops every table in APRI_TEST_DSN, migrates, and returns the handle.
// Tests using it must run serially (go test -p 1).
func New(t *testing.T) *sqlx.DB {
	t.Helper()
	dsn := os.Getenv("APRI_TEST_DSN")
	if dsn == "" {
		t.Fatal("APRI_TEST_DSN not set")
	}
	if err := checkTestDBName(dsn); err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(dsn)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { d.Close() })

	conn, err := d.Connx(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(context.Background(), "SET FOREIGN_KEY_CHECKS=0"); err != nil {
		t.Fatal(err)
	}
	var tables []string
	if err := conn.SelectContext(context.Background(), &tables, "SHOW TABLES"); err != nil {
		t.Fatal(err)
	}
	for _, tb := range tables {
		if _, err := conn.ExecContext(context.Background(), "DROP TABLE `"+tb+"`"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := conn.ExecContext(context.Background(), "SET FOREIGN_KEY_CHECKS=1"); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(d); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return d
}

// checkTestDBName refuses DSNs whose database name does not end in _test,
// since testdb.New drops every table.
func checkTestDBName(dsn string) error {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return fmt.Errorf("parse APRI_TEST_DSN: %w", err)
	}
	if !strings.HasSuffix(cfg.DBName, "_test") {
		return fmt.Errorf("refusing to use database %q: name must end with _test", cfg.DBName)
	}
	return nil
}
