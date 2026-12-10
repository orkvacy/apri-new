package config

import (
	"os"
	"strconv"
)

// Config holds runtime settings loaded from environment variables.
type Config struct {
	AppEnv           string
	HTTPAddr         string
	DatabaseDSN      string
	StorageDir       string
	PublicBaseURL    string
	WebOrigin        string
	LegacyDSN        string
	LegacyStorageDir string
	LegacyPublicDir  string
	LegacyBaseURL    string
	// TrustProxy enables X-Forwarded-For/X-Real-IP handling (env TRUST_PROXY).
	// Enable only behind a reverse proxy that overwrites those headers.
	TrustProxy bool
	// AutoMigrate runs db.Migrate on API start (env AUTO_MIGRATE=true).
	AutoMigrate bool
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// Load reads configuration from the environment, applying defaults.
func Load() (Config, error) {
	trustProxy, _ := strconv.ParseBool(os.Getenv("TRUST_PROXY"))
	autoMigrate, _ := strconv.ParseBool(os.Getenv("AUTO_MIGRATE"))
	return Config{
		AppEnv:           getenv("APP_ENV", "development"),
		HTTPAddr:         getenv("HTTP_ADDR", ":8080"),
		DatabaseDSN:      os.Getenv("DATABASE_DSN"),
		StorageDir:       getenv("STORAGE_DIR", "./storage-new"),
		PublicBaseURL:    os.Getenv("PUBLIC_BASE_URL"),
		WebOrigin:        os.Getenv("WEB_ORIGIN"),
		LegacyDSN:        os.Getenv("LEGACY_DSN"),
		LegacyStorageDir: os.Getenv("LEGACY_STORAGE_DIR"),
		LegacyPublicDir:  os.Getenv("LEGACY_PUBLIC_DIR"),
		LegacyBaseURL:    os.Getenv("LEGACY_BASE_URL"),
		TrustProxy:       trustProxy,
		AutoMigrate:      autoMigrate,
	}, nil
}
