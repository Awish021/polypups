package config

import (
	"net"
	"net/url"
	"os"
	"time"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Auth     AuthConfig
	Admin    AdminSeedConfig
	UIOrigin string
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type AuthConfig struct {
	TokenSecret string
	TokenTTL    time.Duration
}

type AdminSeedConfig struct {
	Username string
	Password string
}

func Load() Config {
	return Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "db"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			Name:     getEnv("DB_NAME", "polypups"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Auth: AuthConfig{
			TokenSecret: getEnv("AUTH_TOKEN_SECRET", "polypups-local-secret"),
			TokenTTL:    getEnvDuration("AUTH_TOKEN_TTL", 15*time.Minute),
		},
		Admin: AdminSeedConfig{
			Username: getEnv("ADMIN_SEED_USERNAME", ""),
			Password: getEnv("ADMIN_SEED_PASSWORD", ""),
		},
		UIOrigin: getEnv("UI_ORIGIN", "http://localhost:4173"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return fallback
}

func (d DatabaseConfig) DSN() string {
	addr := net.JoinHostPort(d.Host, d.Port)
	parsed := &url.URL{
		Scheme: "postgres",
		Host:   addr,
		Path:   d.Name,
	}
	if d.User != "" {
		parsed.User = url.UserPassword(d.User, d.Password)
	}
	q := parsed.Query()
	q.Set("sslmode", d.SSLMode)
	parsed.RawQuery = q.Encode()
	return parsed.String()
}
