package config

import (
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"
)

func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DB_PASSWORD", "a")
	t.Setenv("DB_USERNAME", "b")
}

func unsetEnv(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatalf("unset %s: %v", k, err)
		}
	}
}

func TestLoad_InvalidPort(t *testing.T) {

	t.Setenv("HTTP_PORT", "abc")

	_, err := Load()

	if err == nil {
		t.Fatal("Expected error for invalid HTTP_PORT, got nil")
	}

	if !strings.Contains(err.Error(), "HTTP_PORT") {
		t.Fatalf("Expected error message to contain 'invalid HTTP_PORT', got: %v", err)
	}
}

func TestLoad_LimitedPortRange(t *testing.T) {

	t.Setenv("HTTP_PORT", "70000")

	_, err := Load()

	if err == nil {
		t.Fatal("Expected error for port 70000, got nil")
	}

	if !strings.Contains(err.Error(), "HTTP_PORT") {
		t.Fatalf("Expected error message to contain 'invalid HTTP_PORT', got: %v", err)
	}
}

func TestLoad_ValidPort(t *testing.T) {

	setRequiredEnv(t)

	t.Setenv("HTTP_PORT", "8080")

	cfg, err := Load()

	if err != nil {
		t.Fatalf("Expected no error for valid HTTP_PORT, got: %v", err)
	}

	if cfg.HTTP.Port != "8080" {
		t.Error("Expected port is 8080")
	}
}

func TestLoad_InvalidEnv(t *testing.T) {
	t.Setenv("APP_ENV", "prod")

	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for invalid APP_ENV, got nil")
	}

	if !strings.Contains(err.Error(), "APP_ENV") {
		t.Fatalf("Expected error message to contain 'invalid APP_ENV', got: %v", err)
	}
}

func TestLoad_InvalidLogLevel(t *testing.T) {
	t.Setenv("LOG_LEVEL", "invalid")

	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for invalid LOG_LEVEL, got nil")
	}

	if !strings.Contains(err.Error(), "LOG_LEVEL") {
		t.Fatalf("Expected error message to contain 'invalid LOG_LEVEL', got: %v", err)
	}
}

func TestLoad_InvalidLogFormat(t *testing.T) {
	t.Setenv("LOG_FORMAT", "invalid")
	_, err := Load()
	if err == nil {
		t.Fatal("Expected error for invalid LOG_FORMAT, got nil")
	}

	if !strings.Contains(err.Error(), "LOG_FORMAT") {
		t.Fatalf("Expected error message to contain 'invalid LOG_FORMAT', got: %v", err)
	}
}

func TestLoad_ValidLogLevel(t *testing.T) {

	setRequiredEnv(t)

	t.Setenv("LOG_LEVEL", "debug")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Expected no error for valid LOG_LEVEL, got: %v", err)
	}

	if cfg.Log.Level != slog.LevelDebug {
		t.Fatalf("Level = %v, want DEBUG", cfg.Log.Level)
	}
}

func TestLoad_ValidLogFormat(t *testing.T) {
	setRequiredEnv(t)

	t.Setenv("LOG_FORMAT", "text")
	cfg, err := Load()

	if err != nil {
		t.Fatalf("Expected no error for valid LOG_FORMAT, got: %v", err)
	}

	if cfg.Log.Format != "text" {
		t.Fatalf("Invalid format level got: %s", cfg.Log.Format)
	}
}

func TestLoad_MissingDBPassword(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("DB_PASSWORD", "")

	_, err := Load()

	if err == nil {
		t.Fatalf("Load() error = %v, want error for DB_PASSWORD", err)
	}

	if !strings.Contains(err.Error(), "DB_PASSWORD") {
		t.Fatalf("Expected error message to contain 'invalid DB_PASSWORD', got: %v", err)
	}
}

func TestLoad_MissingDBUsername(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("DB_USERNAME", "")

	_, err := Load()

	if err == nil {
		t.Fatalf("Load() error = %v, want error for DB_USERNAME", err)
	}

	if !strings.Contains(err.Error(), "DB_USERNAME") {
		t.Fatalf("Expected error message to contain 'invalid DB_USERNAME', got: %v", err)
	}
}

func TestLoad_DBDefaults(t *testing.T) {
	setRequiredEnv(t)
	unsetEnv(t, "DB_HOST", "DB_PORT", "DB_NAME", "DB_SSLMODE", "DB_MAX_CONNS", "DB_CONNECT_TIMEOUT")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Expected no error got: %v", err)
	}

	if cfg.DB.Host != "localhost" {
		t.Errorf("DB Host got = %s, want = %s", cfg.DB.Host, "localhost")
	}

	if cfg.DB.Port != "5432" {
		t.Errorf("DB Port got = %s, want = %s", cfg.DB.Port, "5432")
	}

	if cfg.DB.SSLMode != "require" {
		t.Errorf("DB SSL Mode got = %s, want = %s", cfg.DB.SSLMode, "require")
	}

	if cfg.DB.MaxConns != 10 {
		t.Errorf("DB SSL MaxConns got = %d, want = %d", cfg.DB.MaxConns, 10)
	}

	duration := 5 * time.Second

	if cfg.DB.ConnectTimeout != duration {
		t.Errorf("DB ConnectTimeout got = %v, want = %v", cfg.DB.ConnectTimeout, duration)
	}
}

func TestLoad_InvalidSslMode(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("DB_SSLMODE", "abc")

	_, err := Load()

	if err == nil {
		t.Fatalf("Load() error = %v, want error for DB_SSLMODE", err)
	}

	if !strings.Contains(err.Error(), "DB_SSLMODE") {
		t.Fatalf("Expected error message to contain 'invalid DB_SSLMODE', got: %v", err)
	}
}

func TestLoad_InvalidDBMaxConns(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("DB_MAX_CONNS", "0")

	_, err := Load()

	if err == nil {
		t.Fatalf("Load() error = %v, want error for DB_MAX_CONNS", err)
	}

	if !strings.Contains(err.Error(), "DB_MAX_CONNS") {
		t.Fatalf("Expected error message to contain 'invalid DB_MAX_CONNS', got: %v", err)
	}
}
