package config

import "testing"

func TestAutoMigrate(t *testing.T) {
	for val, want := range map[string]bool{"": false, "false": false, "true": true, "1": true} {
		t.Setenv("AUTO_MIGRATE", val)
		cfg, _ := Load()
		if cfg.AutoMigrate != want {
			t.Errorf("AUTO_MIGRATE=%q: got %v want %v", val, cfg.AutoMigrate, want)
		}
	}
}
