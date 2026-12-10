package main

import (
	"log"
	"net/http"

	"apri/api/internal/config"
	"apri/api/internal/server"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	deps := server.Deps{Cfg: cfg}
	if cfg.DatabaseDSN != "" {
		db, err := sqlx.Connect("mysql", cfg.DatabaseDSN)
		if err != nil {
			log.Fatalf("database: %v", err)
		}
		defer db.Close()
		deps.DB = db
	}

	log.Printf("listening on %s (%s)", cfg.HTTPAddr, cfg.AppEnv)
	log.Fatal(http.ListenAndServe(cfg.HTTPAddr, server.NewRouter(deps)))
}
