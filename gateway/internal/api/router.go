package api

import (
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter creates a new chi router with standard middleware stack
func NewRouter() *chi.Mux {
	r := chi.NewRouter()

	// Standard middleware in recommended order
	r.Use(middleware.RequestID)   // Add request ID to context
	r.Use(middleware.RealIP)      // Set real IP from X-Forwarded-For header
	r.Use(middleware.Logger)      // Log HTTP requests
	r.Use(middleware.Recoverer)   // Recover from panics
	r.Use(middleware.CleanPath)   // Clean path slashes
	r.Use(middleware.Timeout(60 * time.Second)) // Request timeout

	return r
}

// RegisterRoutes registers all API routes on the given router using the provided handler.
func RegisterRoutes(r chi.Router, handler *Handler) {
	handler.RegisterRoutes(r)
}
