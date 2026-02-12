package api

import (
	"log/slog"
	"time"

	"github.com/allanpk716/control-claude-code/gateway/internal/auth"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter creates a new chi router with standard middleware stack.
func NewRouter() *chi.Mux {
	r := chi.NewRouter()

	// Standard middleware in recommended order
	r.Use(middleware.RequestID)            // Add request ID to context
	r.Use(middleware.RealIP)               // Set real IP from X-Forwarded-For header
	r.Use(middleware.Logger)               // Log HTTP requests
	r.Use(middleware.Recoverer)            // Recover from panics
	r.Use(middleware.CleanPath)            // Clean path slashes
	r.Use(middleware.Timeout(60 * time.Second)) // Request timeout

	return r
}

// NewAuthenticatedRouter creates a new chi router with standard middleware
// and optional authentication middleware.
// If requireAuth is true, auth middleware is applied to all routes.
func NewAuthenticatedRouter(
	jwtService *auth.JWTService,
	rateLimiter *auth.AuthRateLimiter,
	requireAuth bool,
	logger *slog.Logger,
) *chi.Mux {
	r := chi.NewRouter()

	// Standard middleware in recommended order
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.CleanPath)
	r.Use(middleware.Timeout(60 * time.Second))

	// Apply auth middleware if required
	if requireAuth {
		r.Use(auth.AuthMiddleware(jwtService, rateLimiter, logger))
	}

	return r
}

// RegisterRoutes registers all API routes on the given router using the provided handler.
func RegisterRoutes(r chi.Router, handler *Handler) {
	handler.RegisterRoutes(r)
}
