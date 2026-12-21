package config

import (
	"strings"
	"testing"
)

func TestLoad_ProductionRejectsWeakSecret(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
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

func TestLoad_PortPrecedence(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DATABASE_URL", "")

	t.Setenv("PORT", "")
	t.Setenv("SERVER_PORT", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Server.Port != 8080 {
		t.Fatalf("default port = %d, want 8080", cfg.Server.Port)
	}

	t.Setenv("SERVER_PORT", "9090")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Server.Port != 9090 {
		t.Fatalf("SERVER_PORT port = %d, want 9090", cfg.Server.Port)
	}

	// PORT (injected by Render) wins over SERVER_PORT.
	t.Setenv("PORT", "10000")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Server.Port != 10000 {
		t.Fatalf("PORT port = %d, want 10000", cfg.Server.Port)
	}
}

func TestLoad_DatabaseURL(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", strings.Repeat("b", 40))
	t.Setenv("FRONTEND_URL", "https://example.com")
	t.Setenv("DATABASE_PASSWORD", "")
	t.Setenv("DATABASE_SSL_MODE", "")

	// DATABASE_URL alone satisfies the production database requirement.
	t.Setenv("DATABASE_URL", "postgres://delala_user:s3cret@db.internal:5432/delala")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load with DATABASE_URL: %v", err)
	}
	if got := cfg.Database.ConnectionString(); got != "postgres://delala_user:s3cret@db.internal:5432/delala" {
		t.Fatalf("connection string = %q, want DATABASE_URL unchanged", got)
	}

	// An explicit DATABASE_SSL_MODE is appended when the URL has none.
	t.Setenv("DATABASE_SSL_MODE", "require")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := cfg.Database.ConnectionString(); !strings.Contains(got, "sslmode=require") {
		t.Fatalf("connection string = %q, want sslmode=require appended", got)
	}

	// A sslmode already in the URL wins over DATABASE_SSL_MODE.
	t.Setenv("DATABASE_URL", "postgresql://delala_user:s3cret@db.internal/delala?sslmode=verify-full")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := cfg.Database.ConnectionString(); !strings.Contains(got, "sslmode=verify-full") || strings.Contains(got, "sslmode=require") {
		t.Fatalf("connection string = %q, want URL sslmode preserved", got)
	}

	// Invalid DATABASE_URL values are rejected without leaking the value.
	for _, bad := range []string{
		"mysql://user:pass@host/db",
		"postgres://user:pass@/db",
		"postgres://user:pass@host",
		"not a url",
	} {
		t.Setenv("DATABASE_URL", bad)
		if _, err := Load(); err == nil {
			t.Fatalf("expected DATABASE_URL %q to be rejected", bad)
		} else if strings.Contains(err.Error(), "pass") {
			t.Fatalf("error must not leak credentials: %v", err)
		}
	}
}

func TestConnectionString_DiscreteFieldsUnchanged(t *testing.T) {
	d := DatabaseConfig{
		Host: "postgres", Port: "5432", User: "delala_user",
		Password: "p@ss word", Name: "delala", SSLMode: "disable",
	}
	want := "host='postgres' port='5432' user='delala_user' password='p@ss word' dbname='delala' sslmode='disable'"
	if got := d.ConnectionString(); got != want {
		t.Fatalf("connection string = %q, want %q", got, want)
	}
}
