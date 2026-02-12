package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config is the main configuration structure for the gateway.
type Config struct {
	Server  ServerConfig  `yaml:"server"`
	Process ProcessConfig `yaml:"process"`
	Store   StoreConfig   `yaml:"store"`
	Log     LogConfig     `yaml:"log"`
	Auth    AuthConfig    `yaml:"auth"`
}

// ServerConfig holds the HTTP server configuration.
type ServerConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	ReadTimeout  int    `yaml:"read_timeout_seconds"`
	WriteTimeout int    `yaml:"write_timeout_seconds"`
}

// ProcessConfig holds the process management configuration.
type ProcessConfig struct {
	MaxSessions     int `yaml:"max_sessions"`
	StartupTimeout  int `yaml:"startup_timeout_seconds"`
	StopTimeout     int `yaml:"stop_timeout_seconds"`
	IdleTimeout     int `yaml:"idle_timeout_minutes"`
	HealthCheckSec  int `yaml:"health_check_seconds"`
}

// StoreConfig holds the persistent storage configuration.
type StoreConfig struct {
	Path string `yaml:"path"`
}

// LogConfig holds the logging configuration.
type LogConfig struct {
	Level string `yaml:"level"`
	Dir   string `yaml:"dir"`
}

// AuthConfig holds the authentication configuration.
type AuthConfig struct {
	LockoutDuration int `yaml:"lockout_duration_minutes"` // Lockout duration in minutes
}

// BindAddr returns the formatted bind address (host:port).
func (c *Config) BindAddr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host:         "127.0.0.1",
			Port:         8080,
			ReadTimeout:  30,
			WriteTimeout: 30,
		},
		Process: ProcessConfig{
			MaxSessions:     5,
			StartupTimeout:  30,
			StopTimeout:     10,
			IdleTimeout:     30,
			HealthCheckSec:  30,
		},
		Store: StoreConfig{
			Path: "./data/gateway.db",
		},
		Log: LogConfig{
			Level: "info",
			Dir:   "./logs",
		},
		Auth: AuthConfig{
			LockoutDuration: 30,
		},
	}
}

// Load reads the YAML configuration file and merges it with defaults.
// If the file doesn't exist, it returns defaults with no error.
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil // File doesn't exist, use defaults
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return cfg, nil
}
