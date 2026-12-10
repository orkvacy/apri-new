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
	for name, v := range map[string]string{
		"LEGACY_DSN": cfg.LegacyDSN, "DATABASE_DSN": cfg.DatabaseDSN, "LEGACY_STORAGE_DIR": cfg.LegacyStorageDir,
	} {
		if v == "" {
			log.Fatalf("%s is required", name)
		}
	}
	if cfg.LegacyDSN == cfg.DatabaseDSN {
		log.Fatal("LEGACY_DSN and DATABASE_DSN must differ")
	}
	if _, err := os.Stat(cfg.LegacyStorageDir); err != nil {
		log.Fatalf("LEGACY_STORAGE_DIR: %v", err)
	}
	src, err := db.Open(cfg.LegacyDSN)
	if err != nil {
		log.Fatalf("legacy database: %v", err)
	}
	defer src.Close()
	dst, err := db.Open(cfg.DatabaseDSN)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer dst.Close()

	files := legacy.DiskCopier{LegacyDir: cfg.LegacyStorageDir, PublicDir: cfg.LegacyPublicDir, NewDir: cfg.StorageDir}
	rep, err := legacy.Run(context.Background(), src, dst, files, legacy.Options{
		LegacyBaseURL: cfg.LegacyBaseURL, DryRun: *dry,
	})
	rep.Write(os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr)
		log.Fatalf("migration failed: %v", err)
	}
}
