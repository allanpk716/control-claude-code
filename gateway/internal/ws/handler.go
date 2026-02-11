package ws

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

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
}

// NewHandler creates a new WebSocket Handler.
// The getSessionHub function is used to get or create a Hub for a session.
func NewHandler(getSessionHub func(sessionID string) *Hub, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}

	return &Handler{
		getSessionHub: getSessionHub,
		logger:        logger.With("component", "ws_handler"),
	}
}

// HandleWebSocket handles the WebSocket HTTP upgrade request.
// It upgrades the HTTP connection to WebSocket and registers the client
// with the session's Hub.
//
// Route: GET /api/v1/sessions/{id}/ws
func (h *Handler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract session ID from URL
	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		h.logger.WarnContext(ctx, "missing session id in URL")
		respondWSError(w, http.StatusBadRequest, "MISSING_ID", "Session ID is required")
		return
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

// respondWSError sends a WebSocket error response in JSON format.
// This is used before the connection is upgraded to WebSocket.
func respondWSError(w http.ResponseWriter, code int, errorCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	response := WSErrorResponse{
		Error: WSErrorDetail{
			Code:    errorCode,
			Message: message,
		},
	}

	json.NewEncoder(w).Encode(response)
}

// WSErrorResponse represents an error response for WebSocket endpoint.
type WSErrorResponse struct {
	Error WSErrorDetail `json:"error"`
}

// WSErrorDetail contains error details.
type WSErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
