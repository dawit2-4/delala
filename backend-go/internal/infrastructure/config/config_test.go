package config

import (
	"strings"
	"testing"
)

func TestLoad_ProductionRejectsWeakSecret(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "change-me-to-a-long-random-secret-value")
	t.Setenv("DATABASE_PASSWORD", "some-password")
	t.Setenv("FRONTEND_URL", "https://example.com")
	if _, err := Load(); err == nil {
		t.Fatal("expected production config with placeholder JWT secret to fail")
	}

	t.Setenv("JWT_SECRET", strings.Repeat("a", 40))
	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected strong secret to pass: %v", err)
	}
	if !cfg.IsProduction() {
		t.Fatal("expected production mode")
	}

	t.Setenv("DATABASE_PASSWORD", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected missing database password to fail in production")
	}
}

func TestLoad_SeedDemoDataFlag(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("SEED_DEMO_DATA", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.SeedDemoData {
		t.Fatal("demo seed must be off by default")
	}

	t.Setenv("SEED_DEMO_DATA", "true")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !cfg.SeedDemoData {
		t.Fatal("SEED_DEMO_DATA=true must enable demo seed")
	}

	t.Setenv("SEED_DEMO_DATA", "not-a-bool")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.SeedDemoData {
		t.Fatal("invalid SEED_DEMO_DATA value must fall back to off")
	}
}

func TestLoad_DevelopmentGeneratesEphemeralSecret(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("JWT_SECRET", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("development config should load: %v", err)
	}
	if len(cfg.JWT.Secret) < 32 {
		t.Fatal("expected an ephemeral secret to be generated")
	}
	found := false
	for _, origin := range cfg.CORSOrigins {
		if origin == "http://localhost:3000" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected localhost CORS origin in development")
	}
}
