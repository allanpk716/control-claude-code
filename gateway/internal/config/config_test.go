package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Server.Host != "127.0.0.1" {
		t.Errorf("expected default host '127.0.0.1', got '%s'", cfg.Server.Host)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("expected default port 8080, got %d", cfg.Server.Port)
	}
	if cfg.Process.MaxSessions != 5 {
		t.Errorf("expected default max_sessions 5, got %d", cfg.Process.MaxSessions)
	}
	if cfg.Process.StartupTimeout != 30 {
		t.Errorf("expected default startup_timeout_seconds 30, got %d", cfg.Process.StartupTimeout)
	}
	if cfg.Process.StopTimeout != 10 {
		t.Errorf("expected default stop_timeout_seconds 10, got %d", cfg.Process.StopTimeout)
	}
	if cfg.Process.IdleTimeout != 30 {
		t.Errorf("expected default idle_timeout_minutes 30, got %d", cfg.Process.IdleTimeout)
	}
	if cfg.Process.HealthCheckSec != 30 {
		t.Errorf("expected default health_check_seconds 30, got %d", cfg.Process.HealthCheckSec)
	}
	if cfg.Store.Path != "./data/gateway.db" {
		t.Errorf("expected default store path './data/gateway.db', got '%s'", cfg.Store.Path)
	}
	if cfg.Log.Level != "info" {
		t.Errorf("expected default log level 'info', got '%s'", cfg.Log.Level)
	}
	if cfg.Log.Dir != "./logs" {
		t.Errorf("expected default log dir './logs', got '%s'", cfg.Log.Dir)
	}
}

func TestLoad_NonExistentFile(t *testing.T) {
	cfg, err := Load("/non/existent/path/config.yaml")
	if err != nil {
		t.Errorf("expected no error for non-existent file, got %v", err)
	}
	if cfg == nil {
		t.Fatal("expected config to be returned even when file doesn't exist")
	}
	// Verify defaults are returned
	if cfg.Server.Host != "127.0.0.1" {
		t.Errorf("expected default host when file missing, got '%s'", cfg.Server.Host)
	}
}

func TestLoad_PartialYAML(t *testing.T) {
	// Create a temporary config file with only some values
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	yamlContent := `
server:
  host: "0.0.0.0"
process:
  max_sessions: 10
`
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	// Custom values should be applied
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("expected host '0.0.0.0' from YAML, got '%s'", cfg.Server.Host)
	}
	if cfg.Process.MaxSessions != 10 {
		t.Errorf("expected max_sessions 10 from YAML, got %d", cfg.Process.MaxSessions)
	}

	// Default values should remain for unspecified fields
	if cfg.Server.Port != 8080 {
		t.Errorf("expected default port 8080 for unspecified field, got %d", cfg.Server.Port)
	}
	if cfg.Process.StartupTimeout != 30 {
		t.Errorf("expected default startup_timeout 30 for unspecified field, got %d", cfg.Process.StartupTimeout)
	}
}

func TestLoad_ValidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	yamlContent := `
server:
  host: "192.168.1.1"
  port: 9000
process:
  max_sessions: 3
  startup_timeout_seconds: 60
  stop_timeout_seconds: 20
  idle_timeout_minutes: 60
  health_check_seconds: 15
store:
  path: "/var/lib/gateway/db.sqlite"
log:
  level: "debug"
  dir: "/var/log/gateway"
`
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if cfg.Server.Host != "192.168.1.1" {
		t.Errorf("expected host '192.168.1.1', got '%s'", cfg.Server.Host)
	}
	if cfg.Server.Port != 9000 {
		t.Errorf("expected port 9000, got %d", cfg.Server.Port)
	}
	if cfg.Process.MaxSessions != 3 {
		t.Errorf("expected max_sessions 3, got %d", cfg.Process.MaxSessions)
	}
	if cfg.Process.StartupTimeout != 60 {
		t.Errorf("expected startup_timeout 60, got %d", cfg.Process.StartupTimeout)
	}
	if cfg.Process.StopTimeout != 20 {
		t.Errorf("expected stop_timeout 20, got %d", cfg.Process.StopTimeout)
	}
	if cfg.Process.IdleTimeout != 60 {
		t.Errorf("expected idle_timeout 60, got %d", cfg.Process.IdleTimeout)
	}
	if cfg.Process.HealthCheckSec != 15 {
		t.Errorf("expected health_check_seconds 15, got %d", cfg.Process.HealthCheckSec)
	}
	if cfg.Store.Path != "/var/lib/gateway/db.sqlite" {
		t.Errorf("expected store path '/var/lib/gateway/db.sqlite', got '%s'", cfg.Store.Path)
	}
	if cfg.Log.Level != "debug" {
		t.Errorf("expected log level 'debug', got '%s'", cfg.Log.Level)
	}
	if cfg.Log.Dir != "/var/log/gateway" {
		t.Errorf("expected log dir '/var/log/gateway', got '%s'", cfg.Log.Dir)
	}
}

func TestBindAddr(t *testing.T) {
	cfg := DefaultConfig()
	expected := "127.0.0.1:8080"
	if cfg.BindAddr() != expected {
		t.Errorf("expected bind addr '%s', got '%s'", expected, cfg.BindAddr())
	}

	cfg.Server.Host = "0.0.0.0"
	cfg.Server.Port = 3000
	expected = "0.0.0.0:3000"
	if cfg.BindAddr() != expected {
		t.Errorf("expected bind addr '%s', got '%s'", expected, cfg.BindAddr())
	}
}
