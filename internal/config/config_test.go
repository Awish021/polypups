package config

import (
	"net/url"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	keys := []string{
		"SERVER_PORT",
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"DB_SSLMODE",
		"ADMIN_SEED_USERNAME",
		"ADMIN_SEED_PASSWORD",
	}

	for _, key := range keys {
		t.Setenv(key, "")
	}

	cfg := Load()

	if cfg.Server.Port != "8080" {
		t.Fatalf("expected default server port 8080, got %q", cfg.Server.Port)
	}

	if cfg.Database.Host != "db" {
		t.Fatalf("expected default database host db, got %q", cfg.Database.Host)
	}

	if cfg.Database.Port != "5432" {
		t.Fatalf("expected default database port 5432, got %q", cfg.Database.Port)
	}

	if cfg.Database.User != "postgres" {
		t.Fatalf("expected default database user postgres, got %q", cfg.Database.User)
	}

	if cfg.Database.Password != "postgres" {
		t.Fatalf("expected default database password postgres, got %q", cfg.Database.Password)
	}

	if cfg.Database.Name != "polypups" {
		t.Fatalf("expected default database name polypups, got %q", cfg.Database.Name)
	}

	if cfg.Database.SSLMode != "disable" {
		t.Fatalf("expected default database sslmode disable, got %q", cfg.Database.SSLMode)
	}

	if cfg.Admin.Username != "" {
		t.Fatalf("expected default admin seed username empty, got %q", cfg.Admin.Username)
	}

	if cfg.Admin.Password != "" {
		t.Fatalf("expected default admin seed password empty, got %q", cfg.Admin.Password)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("SERVER_PORT", "9090")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_USER", "admin")
	t.Setenv("DB_PASSWORD", "p@ssword")
	t.Setenv("DB_NAME", "testdb")
	t.Setenv("DB_SSLMODE", "require")
	t.Setenv("UI_ORIGIN", "http://localhost:4173")
	t.Setenv("AUTH_TOKEN_SECRET", "secret-token")
	t.Setenv("AUTH_TOKEN_TTL", "45m")
	t.Setenv("ADMIN_SEED_USERNAME", "seed-admin")
	t.Setenv("ADMIN_SEED_PASSWORD", "seed-password")

	cfg := Load()

	if cfg.Server.Port != "9090" {
		t.Fatalf("expected server port 9090, got %q", cfg.Server.Port)
	}

	if cfg.Database.Host != "127.0.0.1" {
		t.Fatalf("expected host 127.0.0.1, got %q", cfg.Database.Host)
	}

	if cfg.Database.Port != "5433" {
		t.Fatalf("expected port 5433, got %q", cfg.Database.Port)
	}

	if cfg.Database.User != "admin" {
		t.Fatalf("expected user admin, got %q", cfg.Database.User)
	}

	if cfg.Database.Password != "p@ssword" {
		t.Fatalf("expected password p@ssword, got %q", cfg.Database.Password)
	}

	if cfg.Database.Name != "testdb" {
		t.Fatalf("expected name testdb, got %q", cfg.Database.Name)
	}

	if cfg.Database.SSLMode != "require" {
		t.Fatalf("expected sslmode require, got %q", cfg.Database.SSLMode)
	}

	if cfg.Auth.TokenSecret != "secret-token" {
		t.Fatalf("expected token secret secret-token, got %q", cfg.Auth.TokenSecret)
	}

	if cfg.Auth.TokenTTL != 45*time.Minute {
		t.Fatalf("expected token ttl 45m, got %v", cfg.Auth.TokenTTL)
	}

	if cfg.UIOrigin != "http://localhost:4173" {
		t.Fatalf("expected UI origin http://localhost:4173, got %q", cfg.UIOrigin)
	}

	if cfg.Admin.Username != "seed-admin" {
		t.Fatalf("expected admin seed username seed-admin, got %q", cfg.Admin.Username)
	}

	if cfg.Admin.Password != "seed-password" {
		t.Fatalf("expected admin seed password seed-password, got %q", cfg.Admin.Password)
	}
}

func TestDatabaseDSN(t *testing.T) {
	cfg := DatabaseConfig{
		Host:     "db",
		Port:     "5432",
		User:     "user",
		Password: "p@ss word",
		Name:     "polypups",
		SSLMode:  "disable",
	}

	dsn := cfg.DSN()
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("expected valid DSN, got error: %v", err)
	}

	if parsed.Scheme != "postgres" {
		t.Fatalf("expected scheme postgres, got %q", parsed.Scheme)
	}

	if parsed.Host != "db:5432" {
		t.Fatalf("expected host db:5432, got %q", parsed.Host)
	}

	if parsed.Path != "/polypups" {
		t.Fatalf("expected path /polypups, got %q", parsed.Path)
	}

	user := parsed.User.Username()
	if user != "user" {
		t.Fatalf("expected user user, got %q", user)
	}

	password, _ := parsed.User.Password()
	if password != "p@ss word" {
		t.Fatalf("expected password p@ss word, got %q", password)
	}

	if parsed.Query().Get("sslmode") != "disable" {
		t.Fatalf("expected sslmode disable, got %q", parsed.Query().Get("sslmode"))
	}
}
