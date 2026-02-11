package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/allanpk716/control-claude-code/gateway/internal/config"
	"github.com/allanpk716/control-claude-code/gateway/internal/startup"
)

const (
	gatewayVersion = "0.1.0-dev"
	configPath     = "./config.yaml"
)

func main() {
	// Configure structured logging
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// Load configuration
	cfg, err := config.Load(configPath)
	if err != nil {
		slog.Error("Failed to load configuration", "error", err, "path", configPath)
		os.Exit(1)
	}

	slog.Info("Claude Code Gateway starting", "version", gatewayVersion)

	// Run startup checks
	checks := startup.RunChecks()

	// Print startup summary
	printStartupSummary(cfg, checks)

	// Check Node.js requirement
	if !checks.NodeOK {
		slog.Error("Node.js check failed - required for gateway operation")
		for _, err := range checks.Errors {
			if strings.Contains(err, "Node.js") {
				slog.Error(err)
			}
		}
		os.Exit(1)
	}

	// Warn about Claude Code but don't fail
	if !checks.ClaudeOK {
		slog.Warn("Claude Code CLI not found - some features may not work")
		for _, err := range checks.Errors {
			if strings.Contains(err, "Claude") {
				slog.Warn(err)
			}
		}
	}

	slog.Info("Gateway started successfully",
		"bind_addr", cfg.BindAddr(),
		"max_sessions", cfg.Process.MaxSessions,
	)

	// Block until interrupt signal
	// (Session manager will be integrated in future plans)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	slog.Info("Gateway shutting down")
}

func printStartupSummary(cfg *config.Config, checks *startup.CheckResult) {
	fmt.Println()
	fmt.Println("=== Claude Code Gateway ===")
	fmt.Printf("Version: %s\n", gatewayVersion)
	fmt.Printf("Bind Address: %s\n", cfg.BindAddr())
	fmt.Println()
	fmt.Println("Configuration:")
	fmt.Printf("  Max Sessions: %d\n", cfg.Process.MaxSessions)
	fmt.Printf("  Startup Timeout: %d seconds\n", cfg.Process.StartupTimeout)
	fmt.Printf("  Stop Timeout: %d seconds\n", cfg.Process.StopTimeout)
	fmt.Printf("  Idle Timeout: %d minutes\n", cfg.Process.IdleTimeout)
	fmt.Printf("  Health Check Interval: %d seconds\n", cfg.Process.HealthCheckSec)
	fmt.Printf("  Store Path: %s\n", cfg.Store.Path)
	fmt.Printf("  Log Level: %s\n", cfg.Log.Level)
	fmt.Printf("  Log Directory: %s\n", cfg.Log.Dir)
	fmt.Println()
	fmt.Println("Environment Checks:")
	if checks.NodeOK {
		fmt.Printf("  Node.js: %s (OK)\n", checks.NodeVersion)
	} else {
		fmt.Printf("  Node.js: %s (FAILED)\n", checks.NodeVersion)
	}
	if checks.ClaudeOK {
		fmt.Printf("  Claude Code: %s (OK)\n", checks.ClaudeCodeVersion)
	} else {
		fmt.Printf("  Claude Code: Not found (WARNING)\n")
	}
	fmt.Println("===")
	fmt.Println()
}
