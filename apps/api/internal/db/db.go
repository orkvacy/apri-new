// Package db opens the MySQL connection and runs embedded migrations.
package db

import (
	"errors"
	"fmt"
	"strings"

	"apri/api/migrations"

	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	migmysql "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jmoiron/sqlx"
)

// Open connects to MySQL, appending parseTime, charset, loc, time_zone (session
// UTC so CURRENT_TIMESTAMP matches loc=UTC) and
// multiStatements (needed by migrations) when absent.
func Open(dsn string) (*sqlx.DB, error) {
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	for _, p := range []string{"parseTime=true", "charset=utf8mb4", "loc=UTC", "time_zone=%27%2B00%3A00%27", "multiStatements=true"} {
		key := p[:strings.Index(p, "=")+1]
		if !strings.Contains(dsn, key) {
			dsn += sep + p
			sep = "&"
		}
	}
	d, err := sqlx.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := d.Ping(); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

func newMigrate(d *sqlx.DB) (*migrate.Migrate, error) {
	drv, err := migmysql.WithInstance(d.DB, &migmysql.Config{})
	if err != nil {
		return nil, err
	}
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return nil, err
	}
	return migrate.NewWithInstance("iofs", src, "mysql", drv)
}

// Migrate applies all pending up migrations. The DB must come from Open.
func Migrate(d *sqlx.DB) error {
	m, err := newMigrate(d)
	if err != nil {
		return err
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	// schema_migrations is created by golang-migrate with the server default
	// collation; align it with the rest of the schema.
	_, err = d.Exec("ALTER TABLE schema_migrations CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
	return err
}

// MigrateDown reverts all migrations.
func MigrateDown(d *sqlx.DB) error {
	m, err := newMigrate(d)
	if err != nil {
		return err
	}
	if err := m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}

// RequireTestDatabase refuses DSNs whose database name does not end in _test.
// Use it before any destructive operation (drop/truncate) on a database.
func RequireTestDatabase(dsn string) error {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return fmt.Errorf("parse DSN: %w", err)
	}
	if !strings.HasSuffix(cfg.DBName, "_test") {
		return fmt.Errorf("refusing to use database %q: name must end with _test", cfg.DBName)
	}
	return nil
}
