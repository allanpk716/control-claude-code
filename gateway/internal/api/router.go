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

// RegisterRoutes registers all API routes on the given router
// This function will be expanded in plan 02-02 with session routes
func RegisterRoutes(r chi.Router) {
	// API v1 route group
	r.Route("/api/v1", func(r chi.Router) {
		// Session routes will be registered in 02-02
		// r.Route("/sessions", func(r chi.Router) {
		//     r.Get("/", listSessions)
		//     r.Post("/", createSession)
		//
		//     r.Route("/{id}", func(r chi.Router) {
		//         r.Get("/", getSession)
		//         r.Delete("/", deleteSession)
		//         r.Post("/approve", approvePermission)
		//         r.Post("/abort", abortSession)
		//     })
		// })
	})
}
