// Command migrate-legacy copies content from the old Laravel site (database
// and public-disk files) into the new platform. It is repeatable: rows are
// upserted by slug. Use -dry-run first; it writes nothing and copies no files.
//
// Environment: LEGACY_DSN, DATABASE_DSN, LEGACY_STORAGE_DIR, LEGACY_PUBLIC_DIR
// (optional fallback, Laravel public/), STORAGE_DIR,
// LEGACY_BASE_URL (the old site's public URL, e.g. https://apri.or.id).
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"apri/api/internal/config"
	"apri/api/internal/db"
	"apri/api/internal/legacy"
)

func main() {
	dry := flag.Bool("dry-run", false, "report what would change without writing anything or copying files")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	// STORAGE_DIR has no default here: copying into an unintended directory is hard to undo.
	storageDir := os.Getenv("STORAGE_DIR")
	for name, v := range map[string]string{
		"LEGACY_DSN": cfg.LegacyDSN, "DATABASE_DSN": cfg.DatabaseDSN,
		"LEGACY_STORAGE_DIR": cfg.LegacyStorageDir, "STORAGE_DIR": storageDir,
	} {
		if v == "" {
			log.Fatalf("%s is required", name)
		}
	}
	if cfg.LegacyDSN == cfg.DatabaseDSN {
		log.Fatal("LEGACY_DSN and DATABASE_DSN must differ")
	}
	for name, dir := range map[string]string{"LEGACY_STORAGE_DIR": cfg.LegacyStorageDir, "LEGACY_PUBLIC_DIR": cfg.LegacyPublicDir} {
		if dir == "" {
			continue
		}
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			log.Fatalf("%s %q is not an existing directory (%v)", name, dir, err)
		}
	}
	absStorage, err := filepath.Abs(storageDir)
	if err != nil {
		log.Fatalf("STORAGE_DIR: %v", err)
	}
	fmt.Fprintf(os.Stderr, "new storage dir: %s\n", absStorage)
	if cfg.LegacyBaseURL == "" {
		fmt.Fprintln(os.Stderr, "WARNING: LEGACY_BASE_URL is empty. Absolute links to the old site inside HTML and menus will NOT be rewritten; only relative /storage/ links are.")
	}

	src, err := db.Open(cfg.LegacyDSN)
	if err != nil {
		log.Fatalf("legacy database: %v", err)
	}
	defer src.Close()
	// One pinned connection so the read-only session setting applies to every query.
	src.SetMaxOpenConns(1)
	src.SetMaxIdleConns(1)
	src.SetConnMaxLifetime(0)
	if _, err := src.Exec("SET SESSION TRANSACTION READ ONLY"); err != nil {
		log.Fatalf("legacy database: cannot set read-only session: %v", err)
	}
	dst, err := db.Open(cfg.DatabaseDSN)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer dst.Close()

	files := legacy.DiskCopier{LegacyDir: cfg.LegacyStorageDir, PublicDir: cfg.LegacyPublicDir, NewDir: absStorage}
	rep, err := legacy.Run(context.Background(), src, dst, files, legacy.Options{
		LegacyBaseURL: cfg.LegacyBaseURL, DryRun: *dry,
	})
	rep.Write(os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr)
		log.Fatalf("migration failed: %v", err)
	}
}
