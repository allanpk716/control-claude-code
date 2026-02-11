package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/allanpk716/control-claude-code/gateway/internal/protocol"
	"github.com/allanpk716/control-claude-code/gateway/internal/session"
	"github.com/allanpk716/control-claude-code/gateway/internal/store"
	"github.com/google/uuid"
)

// Handler handles HTTP requests for session management.
type Handler struct {
	manager *session.SessionManager
	store   *store.Store
	logger  *slog.Logger
}

// NewHandler creates a new Handler instance.
// If logger is nil, slog.Default() is used.
func NewHandler(sm *session.SessionManager, s *store.Store, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}

	return &Handler{
		manager: sm,
		store:   s,
		logger:  logger,
	}
}

// sessionResponse represents a session in API responses with camelCase JSON fields.
type sessionResponse struct {
	SessionID       string `json:"sessionId"`
	State           string `json:"state"`
	WorkDir         string `json:"workDir"`
	PermissionMode  string `json:"permissionMode"`
	SDKSessionID    string `json:"sdkSessionId"`
	CreatedAt       string `json:"createdAt"`
	IsActive        bool   `json:"isActive"`
	Error           string `json:"error,omitempty"`
}

// toSessionResponse converts a SessionInfo to a sessionResponse with camelCase JSON fields.
func toSessionResponse(info session.SessionInfo) sessionResponse {
	// isActive is true if state is "running" or "idle"
	isActive := info.State == session.StateRunning || info.State == session.StateIdle

	return sessionResponse{
		SessionID:      info.ID,
		State:          string(info.State),
		WorkDir:        info.WorkDir,
		PermissionMode: info.PermissionMode,
		SDKSessionID:   info.SDKSessionID,
		CreatedAt:      info.CreatedAt.Format(time.RFC3339),
		IsActive:       isActive,
		Error:          info.Error,
	}
}

// CreateSessionRequest represents the request body for creating a session.
type CreateSessionRequest struct {
	WorkingDirectory string   `json:"workingDirectory"`
	PermissionMode   string   `json:"permissionMode,omitempty"`
	AllowedTools     []string `json:"allowedTools,omitempty"`
	SystemPrompt     string   `json:"systemPrompt,omitempty"`
	MaxTurns         int      `json:"maxTurns,omitempty"`
	Model            string   `json:"model,omitempty"`
}

// toSessionConfig converts CreateSessionRequest to protocol.SessionConfig.
func (r *CreateSessionRequest) toSessionConfig() protocol.SessionConfig {
	permissionMode := protocol.PermissionDefault
	if r.PermissionMode != "" {
		permissionMode = protocol.PermissionMode(r.PermissionMode)
	}

	return protocol.SessionConfig{
		WorkingDirectory: r.WorkingDirectory,
		PermissionMode:   permissionMode,
		AllowedTools:     r.AllowedTools,
		SystemPrompt:     r.SystemPrompt,
		MaxTurns:         r.MaxTurns,
		Model:            r.Model,
	}
}

// CreateSession handles POST /api/v1/sessions requests.
func (h *Handler) CreateSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Decode JSON body
	var req CreateSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.WarnContext(ctx, "failed to decode request", "error", err)
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON in request body")
		return
	}

	// Validate required field: workingDirectory
	if req.WorkingDirectory == "" {
		h.logger.DebugContext(ctx, "missing working directory")
		respondError(w, http.StatusBadRequest, "MISSING_FIELD", "workingDirectory is required")
		return
	}

	// Generate session ID
	sessionID := uuid.New().String()

	// Build session config
	config := req.toSessionConfig()

	// Create session via manager
	info, err := h.manager.CreateSession(sessionID, config)
	if err != nil {
		errMsg := err.Error()

		// Check for specific error types by message content
		// SessionManager returns specific error messages
		if strings.Contains(errMsg, "max sessions limit") {
			h.logger.WarnContext(ctx, "max sessions reached", "error", err)
			respondError(w, http.StatusBadRequest, "MAX_SESSIONS", errMsg)
			return
		}
		if strings.Contains(errMsg, "already exists") {
			h.logger.WarnContext(ctx, "session already exists", "id", sessionID)
			respondError(w, http.StatusConflict, "SESSION_EXISTS", errMsg)
			return
		}

		// Generic error
		h.logger.ErrorContext(ctx, "failed to create session", "error", err)
		respondError(w, http.StatusInternalServerError, "SESSION_CREATE_FAILED", errMsg)
		return
	}

	h.logger.InfoContext(ctx, "session created", "id", sessionID)
	respondJSON(w, http.StatusCreated, toSessionResponse(*info))
}


// ListSessions handles GET /api/v1/sessions requests.
func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
	// Parse pagination parameters
	pagination := parsePagination(r)

	// Get all sessions from manager
	sessions := h.manager.ListSessions()

	// Convert to response format
	responses := make([]sessionResponse, len(sessions))
	for i, sess := range sessions {
		responses[i] = toSessionResponse(sess)
	}

	// Apply pagination
	total := len(responses)
	startIdx := (pagination.Page - 1) * pagination.Limit
	endIdx := startIdx + pagination.Limit

	// Bounds checking
	if startIdx < 0 {
		startIdx = 0
	}
	if startIdx >= total {
		startIdx = total
	}
	if endIdx > total {
		endIdx = total
	}

	// Slice for pagination
	var pagedSessions []sessionResponse
	if startIdx < endIdx {
		pagedSessions = responses[startIdx:endIdx]
	} else {
		pagedSessions = []sessionResponse{}
	}

	// Calculate total pages
	totalPages := (total + pagination.Limit - 1) / pagination.Limit
	if totalPages == 0 {
		totalPages = 1
	}

	// Build paginated response
	response := PaginatedResponse{
		Data: pagedSessions,
		Pagination: &PaginationInfo{
			Page:       pagination.Page,
			Limit:      pagination.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}

	respondJSON(w, http.StatusOK, response)
}

