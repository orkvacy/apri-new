package main

import (
	"log"
	"net/http"

	"apri/api/internal/config"
	"apri/api/internal/db"
	"apri/api/internal/media"
	"apri/api/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	deps := server.Deps{Cfg: cfg, Storage: media.NewDiskStorage(cfg.StorageDir)}
	if cfg.DatabaseDSN != "" {
		conn, err := db.Open(cfg.DatabaseDSN)
		if err != nil {
			log.Fatalf("database: %v", err)
		}
		defer conn.Close()
		if cfg.AutoMigrate {
			log.Print("AUTO_MIGRATE=true: menjalankan migrasi")
			if err := db.Migrate(conn); err != nil {
				log.Fatalf("migrate: %v", err)
			}
		}
		deps.DB = conn
	}

	if cfg.AutoMigrate && cfg.DatabaseDSN == "" {
		log.Print("peringatan: AUTO_MIGRATE=true tetapi DATABASE_DSN kosong; migrasi dilewati")
	}
	log.Printf("listening on %s (%s)", cfg.HTTPAddr, cfg.AppEnv)
	log.Fatal(http.ListenAndServe(cfg.HTTPAddr, server.NewRouter(deps)))
}
