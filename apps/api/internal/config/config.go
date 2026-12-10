package config

import "os"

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
	LegacyBaseURL    string
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// Load reads configuration from the environment, applying defaults.
func Load() (Config, error) {
	return Config{
		AppEnv:           getenv("APP_ENV", "development"),
		HTTPAddr:         getenv("HTTP_ADDR", ":8080"),
		DatabaseDSN:      os.Getenv("DATABASE_DSN"),
		StorageDir:       getenv("STORAGE_DIR", "./storage-new"),
		PublicBaseURL:    os.Getenv("PUBLIC_BASE_URL"),
		WebOrigin:        os.Getenv("WEB_ORIGIN"),
		LegacyDSN:        os.Getenv("LEGACY_DSN"),
		LegacyStorageDir: os.Getenv("LEGACY_STORAGE_DIR"),
		LegacyBaseURL:    os.Getenv("LEGACY_BASE_URL"),
	}, nil
}
