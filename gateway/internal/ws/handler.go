package ws

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/allanpk716/control-claude-code/gateway/internal/auth"
	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
)

// Upgrader is the WebSocket upgrader with configured settings.
// It allows all origins (CheckOrigin returns true) which will be
// secured in Phase 4 with proper origin validation.
var Upgrader = websocket.Upgrader{
	ReadBufferSize:   1024,
	WriteBufferSize:  1024,
	HandshakeTimeout: 10 * time.Second,
	CheckOrigin: func(r *http.Request) bool {
		// TODO: Phase 4 - Implement proper origin validation
		return true
	},
}

// Handler handles WebSocket HTTP upgrade requests.
type Handler struct {
	// getSessionHub is a function that returns the Hub for a session.
	// This is injected to avoid circular dependency with session package.
	getSessionHub func(sessionID string) *Hub
	// logger for handler operations
	logger *slog.Logger
	// jwtService for token validation (optional - nil means no auth required)
	jwtService *auth.JWTService
	// rateLimiter for authentication failures (optional - nil means no rate limiting)
	rateLimiter *auth.AuthRateLimiter
	// requireAuth determines if authentication is required
	requireAuth bool
}

// NewHandler creates a new WebSocket Handler.
// The getSessionHub function is used to get or create a Hub for a session.
// If requireAuth is true, jwtService and rateLimiter must be provided.
func NewHandler(
	getSessionHub func(sessionID string) *Hub,
	jwtService *auth.JWTService,
	rateLimiter *auth.AuthRateLimiter,
	requireAuth bool,
	logger *slog.Logger,
) *Handler {
	if logger == nil {
		logger = slog.Default()
	}

	return &Handler{
		getSessionHub: getSessionHub,
		logger:        logger.With("component", "ws_handler"),
		jwtService:    jwtService,
		rateLimiter:   rateLimiter,
		requireAuth:   requireAuth,
	}
}

// HandleWebSocket handles the WebSocket HTTP upgrade request.
// It upgrades the HTTP connection to WebSocket and registers the client
// with the session's Hub.
//
// Route: GET /api/v1/sessions/{id}/ws
// Authentication: If requireAuth is true, token must be provided via ?token=xxx query parameter
func (h *Handler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ip := auth.GetRealIP(r)

	// Extract session ID from URL
	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		h.logger.WarnContext(ctx, "missing session id in URL")
		respondWSError(w, http.StatusBadRequest, "MISSING_ID", "Session ID is required")
		return
	}

	// Authentication check (if required)
	if h.requireAuth {
		// Check rate limiter
		if h.rateLimiter != nil && h.rateLimiter.IsLocked(ip) {
			h.logger.WarnContext(ctx, "WebSocket auth blocked: IP locked",
				"sessionId", sessionID, "ip", ip)
			respondWSErrorWithRetry(w, http.StatusTooManyRequests, "RATE_LIMITED",
				"Too many authentication failures", h.rateLimiter.GetLockoutRemaining(ip))
			return
		}

		// Extract token from query parameter
		tokenString := r.URL.Query().Get("token")
		if tokenString == "" {
			h.logger.DebugContext(ctx, "WebSocket auth: no token provided",
				"sessionId", sessionID, "ip", ip)
			if h.rateLimiter != nil {
				h.rateLimiter.RecordFailure(ip)
			}
			respondWSError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication token required")
			return
		}

		// Validate token
		claims, err := h.jwtService.ValidateToken(tokenString)
		if err != nil {
			h.logger.DebugContext(ctx, "WebSocket auth: token validation failed",
				"sessionId", sessionID, "ip", ip, "error", err)
			if h.rateLimiter != nil {
				h.rateLimiter.RecordFailure(ip)
			}
			respondWSError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired token")
			return
		}

		// Authentication successful - reset failure count
		if h.rateLimiter != nil {
			h.rateLimiter.ResetFailure(ip)
		}

		h.logger.InfoContext(ctx, "WebSocket authenticated",
			"sessionId", sessionID, "subject", claims.Subject, "ip", ip)
	}

	// Get the session's Hub
	hub := h.getSessionHub(sessionID)
	if hub == nil {
		h.logger.DebugContext(ctx, "session not found", "sessionId", sessionID)
		respondWSError(w, http.StatusNotFound, "SESSION_NOT_FOUND", "Session not found")
		return
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := Upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.ErrorContext(ctx, "failed to upgrade connection",
			"sessionId", sessionID, "error", err)
		// Upgrade already sends the error response
		return
	}

	// Create new client
	client := NewClient(conn, sessionID, h.logger)

	h.logger.InfoContext(ctx, "WebSocket connection established",
		"sessionId", sessionID,
		"clientId", client.ID())

	// Register client with the hub (this starts the pumps)
	hub.Register(client)
}

// respondWSError sends a WebSocket error response in RFC 7807-like JSON format.
// This is used before the connection is upgraded to WebSocket.
func respondWSError(w http.ResponseWriter, code int, errorCode, message string) {
	w.Header().Set("Content-Type", "application/problem+json")

	if code == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}

	w.WriteHeader(code)

	response := WSErrorResponse{
		Type:   "about:blank",
		Title:  "WebSocket Error",
		Status: code,
		Detail: message,
		Code:   errorCode,
	}

	json.NewEncoder(w).Encode(response)
}

// respondWSErrorWithRetry sends a WebSocket error response with Retry-After header.
func respondWSErrorWithRetry(w http.ResponseWriter, code int, errorCode, message string, retryAfter time.Duration) {
	w.Header().Set("Content-Type", "application/problem+json")

	if retryAfter > 0 {
		w.Header().Set("Retry-After", fmt.Sprintf("%d", int(retryAfter.Seconds())))
	}

	w.WriteHeader(code)

	response := WSErrorResponse{
		Type:       "about:blank",
		Title:      "WebSocket Error",
		Status:     code,
		Detail:     message,
		Code:       errorCode,
		RetryAfter: int(retryAfter.Seconds()),
	}

	json.NewEncoder(w).Encode(response)
}

// WSErrorResponse represents an RFC 7807 style error response for WebSocket endpoint.
type WSErrorResponse struct {
	Type       string `json:"type"`
	Title      string `json:"title"`
	Status     int    `json:"status"`
	Detail     string `json:"detail"`
	Code       string `json:"code"`
	RetryAfter int    `json:"retryAfter,omitempty"`
}
