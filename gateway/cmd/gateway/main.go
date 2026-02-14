package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/allanpk716/control-claude-code/gateway/internal/api"
	"github.com/allanpk716/control-claude-code/gateway/internal/auth"
	"github.com/allanpk716/control-claude-code/gateway/internal/config"
	"github.com/allanpk716/control-claude-code/gateway/internal/session"
	"github.com/allanpk716/control-claude-code/gateway/internal/startup"
	"github.com/allanpk716/control-claude-code/gateway/internal/store"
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

	// Create data directory if needed
	dataDir := filepath.Dir(cfg.Store.Path)
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		slog.Error("Failed to create data directory", "error", err, "path", dataDir)
		os.Exit(1)
	}

	// Initialize store
	st, err := store.NewStore(cfg.Store.Path)
	if err != nil {
		slog.Error("Failed to initialize store", "error", err)
		os.Exit(1)
	}

	// Initialize key store for JWT
	keyStore := auth.NewSQLiteKeyStore(st.DB())

	// Initialize key manager
	keyManager, err := auth.NewKeyManager(keyStore)
	if err != nil {
		slog.Error("Failed to initialize key manager", "error", err)
		os.Exit(1)
	}

	// Initialize JWT service
	jwtService := auth.NewJWTService(keyManager, "claude-code-gateway")

	// Check if authentication is required based on bind address
	authRequirement := auth.NewAuthRequirement(cfg.BindAddr())
	requireAuth := authRequirement.RequiresAuth()

	// Initialize rate limiter
	lockDuration := time.Duration(cfg.Auth.LockoutDuration) * time.Minute
	rateLimiter := auth.NewAuthRateLimiter(3, time.Minute, lockDuration)
	rateLimiter.StartCleanup(5 * time.Minute)

	slog.Info("Authentication configured",
		"requireAuth", requireAuth,
		"bindAddr", cfg.BindAddr(),
		"lockoutDuration", cfg.Auth.LockoutDuration)

	// Determine bridge path
	bridgePath, bridgeMode := determineBridgePath()

	// Create session manager
	manager := session.NewSessionManager(cfg.Process, bridgePath, st, slog.Default())

	// Restore saved sessions from store
	restoredCount, err := manager.RestoreSessions()
	if err != nil {
		slog.Warn("Failed to restore sessions from store",
			"error", err,
			"fallback", "continuing with empty session list")
		// Don't exit: gateway can run with empty session list
	} else if restoredCount > 0 {
		slog.Info("Restored sessions from previous run",
			"count", restoredCount)
	}

	// Create API handler with auth dependencies
	handler := api.NewHandler(manager, st, jwtService, rateLimiter, requireAuth, slog.Default())

	// Create auth handler for token management
	authHandler := api.NewAuthHandler(jwtService, keyManager, slog.Default())

	// Create router with authentication middleware
	r := api.NewAuthenticatedRouter(jwtService, rateLimiter, requireAuth, slog.Default())

	// Register session and file system routes (protected by auth middleware if requireAuth)
	handler.RegisterRoutes(r)

	// Register auth routes (NOT protected by auth middleware - they have their own localhost check)
	// Auth routes are registered at /api/v1/auth (assumes handler.RegisterRoutes already created /api/v1)
	authHandler.RegisterRoutes(r)

	// Create HTTP server
	server := &http.Server{
		Addr:         cfg.BindAddr(),
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	// Start HTTP server in goroutine
	go func() {
		slog.Info("HTTP server starting", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("HTTP server error", "error", err)
		}
	}()

	// Print startup summary
	printStartupSummary(cfg, checks, bridgeMode, requireAuth)

	slog.Info("Gateway ready",
		"sessions", manager.SessionCount(),
		"bridge_mode", bridgeMode)

	// Set up signal handling for graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Block until signal
	<-ctx.Done()

	// Shutdown gracefully
	slog.Info("Shutting down...")

	// Shutdown HTTP server with 30 second timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Warn("HTTP server shutdown returned error", "error", err)
	}

	// Stop rate limiter cleanup goroutine
	rateLimiter.StopCleanup()

	// Shutdown session manager
	if err := manager.Shutdown(); err != nil {
		slog.Warn("Manager shutdown returned error", "error", err)
	}

	slog.Info("Gateway shutdown complete")
}

// determineBridgePath determines the bridge path based on mode.
// In dev mode, uses the source SDK bridge.
// In production mode, would use extracted embedded files.
func determineBridgePath() (string, string) {
	// Try to find the SDK bridge in development mode
	devPaths := []string{
		"../sdk-bridge/dist/index.js",
		"./sdk-bridge/dist/index.js",
		"../../sdk-bridge/dist/index.js",
	}

	for _, path := range devPaths {
		if _, err := os.Stat(path); err == nil {
			absPath, _ := filepath.Abs(path)
			return absPath, "dev"
		}
	}

	// Fallback to embedded bridge (production)
	// For now, use dev mode path
	absPath, _ := filepath.Abs("./sdk-bridge/dist/index.js")
	return absPath, "production"
}

func printStartupSummary(cfg *config.Config, checks *startup.CheckResult, bridgeMode string, requireAuth bool) {
	fmt.Println()
	fmt.Println("=== Claude Code Gateway ===")
	fmt.Printf("Version: %s\n", gatewayVersion)
	fmt.Printf("HTTP Server: http://%s\n", cfg.BindAddr())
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
	fmt.Printf("  Bridge Mode: %s\n", bridgeMode)
	fmt.Println()
	fmt.Println("Authentication:")
	if requireAuth {
		fmt.Printf("  Auth Required: yes\n")
		fmt.Printf("  Token Generation: localhost only\n")
	} else {
		fmt.Printf("  Auth Required: no (localhost binding)\n")
		fmt.Printf("  Token Generation: localhost only\n")
	}
	fmt.Printf("  Rate Limit: 3 failures / 1 minute\n")
	fmt.Printf("  Lockout Duration: %d minutes\n", cfg.Auth.LockoutDuration)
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
