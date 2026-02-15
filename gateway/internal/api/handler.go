package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/allanpk716/control-claude-code/gateway/internal/auth"
	"github.com/allanpk716/control-claude-code/gateway/internal/protocol"
	"github.com/allanpk716/control-claude-code/gateway/internal/session"
	"github.com/allanpk716/control-claude-code/gateway/internal/store"
	"github.com/allanpk716/control-claude-code/gateway/internal/ws"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Handler handles HTTP requests for session management.
type Handler struct {
	manager   *session.SessionManager
	store     *store.Store
	logger    *slog.Logger
	wsHandler *ws.Handler
}

// NewHandler creates a new Handler instance.
// If logger is nil, slog.Default() is used.
// jwtService, rateLimiter, and requireAuth are used for WebSocket authentication.
func NewHandler(
	sm *session.SessionManager,
	s *store.Store,
	jwtService *auth.JWTService,
	rateLimiter *auth.AuthRateLimiter,
	requireAuth bool,
	logger *slog.Logger,
) *Handler {
	if logger == nil {
		logger = slog.Default()
	}

	// Create WebSocket handler with a function to get session Hub
	wsHandler := ws.NewHandler(
		func(sessionID string) *ws.Hub {
			// Get or create Hub using the session manager
			hub := sm.GetOrCreateWSHub(sessionID, func(sid string) session.WSHub {
				// Factory function to create a new Hub
				hub := ws.NewHub(sid, logger)

				// Create message router with callbacks to session manager
				router := ws.NewMessageRouter(
					sid,
					hub,
					logger,
					func(sessionID string, message string) error {
						return sm.SendMessage(sessionID, message)
					},
					func(sessionID string, toolUseID string, approved bool) error {
						return sm.ApprovePermission(sessionID, toolUseID, approved)
					},
					ws.WithExecuteCommand(func(sessionID string, commandID string, command string) error {
						return sm.ExecuteCommand(sessionID, commandID, command)
					}),
					ws.WithTerminateCommand(func(sessionID string, commandID string) error {
						return sm.TerminateCommand(sessionID, commandID)
					}),
					ws.WithCancelQueuedCommand(func(sessionID string, commandID string) error {
						return sm.CancelQueuedCommand(sessionID, commandID)
					}),
				)

				// Connect the router to the hub
				hub.SetMessageRouter(router)

				return hub
			})

			if hub == nil {
				return nil
			}

			// Type assertion to get the concrete *ws.Hub
			if concreteHub, ok := hub.(*ws.Hub); ok {
				return concreteHub
			}
			return nil
		},
		jwtService,
		rateLimiter,
		requireAuth,
		logger,
	)

	return &Handler{
		manager:   sm,
		store:     s,
		logger:    logger,
		wsHandler: wsHandler,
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

// FileSystemEntry represents a file or directory in a listing.
type FileSystemEntry struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Type     string `json:"type"` // "file" or "directory"
	Size     int64  `json:"size"`
	Modified string `json:"modified"` // RFC3339 timestamp
}

// FileSystemInfo represents information about a file system path.
type FileSystemInfo struct {
	Path     string            `json:"path"`
	Type     string            `json:"type"` // "file" or "directory"
	Size     int64             `json:"size"`
	Modified string            `json:"modified"` // RFC3339 timestamp
	Exists   bool              `json:"exists"`
	Children []FileSystemEntry `json:"children,omitempty"` // For directories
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

// GetSession handles GET /api/v1/sessions/{id} requests.
func (h *Handler) GetSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract session ID from URL
	id := chi.URLParam(r, "id")
	if id == "" {
		h.logger.WarnContext(ctx, "missing session id in URL")
		respondError(w, http.StatusBadRequest, "MISSING_ID", "Session ID is required")
		return
	}

	// Get session from manager
	info, err := h.manager.GetSession(id)
	if err != nil {
		errMsg := err.Error()

		// Check for not found error
		if strings.Contains(errMsg, "not found") {
			h.logger.DebugContext(ctx, "session not found", "id", id)
			respondError(w, http.StatusNotFound, "SESSION_NOT_FOUND", errMsg)
			return
		}

		// Generic error
		h.logger.ErrorContext(ctx, "failed to get session", "id", id, "error", err)
		respondError(w, http.StatusInternalServerError, "SESSION_GET_FAILED", errMsg)
		return
	}

	respondJSON(w, http.StatusOK, toSessionResponse(*info))
}

// DeleteSession handles DELETE /api/v1/sessions/{id} requests.
func (h *Handler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract session ID from URL
	id := chi.URLParam(r, "id")
	if id == "" {
		h.logger.WarnContext(ctx, "missing session id in URL")
		respondError(w, http.StatusBadRequest, "MISSING_ID", "Session ID is required")
		return
	}

	// Delete session via manager (stops and removes from store)
	err := h.manager.DeleteSession(id)
	if err != nil {
		errMsg := err.Error()

		// Check for not found error
		if strings.Contains(errMsg, "not found") {
			h.logger.DebugContext(ctx, "session not found", "id", id)
			respondError(w, http.StatusNotFound, "SESSION_NOT_FOUND", errMsg)
			return
		}

		// Generic error
		h.logger.ErrorContext(ctx, "failed to delete session", "id", id, "error", err)
		respondError(w, http.StatusInternalServerError, "SESSION_DELETE_FAILED", errMsg)
		return
	}

	// Return 204 No Content on success
	w.WriteHeader(http.StatusNoContent)
}

// ApprovePermissionRequest represents the request body for approving/denying permissions.
type ApprovePermissionRequest struct {
	ToolUseID string `json:"toolUseId"`
	Approved  bool   `json:"approved"`
}

// SetPermissionModeRequest represents the request body for setting permission mode.
type SetPermissionModeRequest struct {
	Mode string `json:"mode"`
}

// SlashCommandResponse represents a slash command in API responses.
type SlashCommandResponse struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Placeholder string `json:"placeholder,omitempty"`
}

// ApprovePermission handles POST /api/v1/sessions/{id}/approve requests.
func (h *Handler) ApprovePermission(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract session ID from URL
	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		h.logger.WarnContext(ctx, "missing session id in URL")
		respondError(w, http.StatusBadRequest, "MISSING_ID", "Session ID is required")
		return
	}

	// Decode JSON body
	var req ApprovePermissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.WarnContext(ctx, "failed to decode request", "error", err)
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON in request body")
		return
	}

	// Validate required field: toolUseId
	if req.ToolUseID == "" {
		h.logger.DebugContext(ctx, "missing toolUseId")
		respondError(w, http.StatusBadRequest, "MISSING_FIELD", "toolUseId is required")
		return
	}

	// Approve permission via manager
	err := h.manager.ApprovePermission(sessionID, req.ToolUseID, req.Approved)
	if err != nil {
		errMsg := err.Error()

		// Check for not found error
		if strings.Contains(errMsg, "not found") {
			h.logger.DebugContext(ctx, "session not found", "id", sessionID)
			respondError(w, http.StatusNotFound, "SESSION_NOT_FOUND", errMsg)
			return
		}

		// Check for not running error
		if strings.Contains(errMsg, "cannot approve permission in state") {
			h.logger.DebugContext(ctx, "session not in running state", "id", sessionID)
			respondError(w, http.StatusConflict, "SESSION_NOT_RUNNING", errMsg)
			return
		}

		// Generic error
		h.logger.ErrorContext(ctx, "failed to approve permission", "id", sessionID, "error", err)
		respondError(w, http.StatusInternalServerError, "APPROVE_FAILED", errMsg)
		return
	}

	h.logger.InfoContext(ctx, "permission approved", "id", sessionID, "tool_use_id", req.ToolUseID, "approved", req.Approved)
	respondJSON(w, http.StatusOK, map[string]bool{"approved": true})
}

// AbortSession handles POST /api/v1/sessions/{id}/abort requests.
func (h *Handler) AbortSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract session ID from URL
	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		h.logger.WarnContext(ctx, "missing session id in URL")
		respondError(w, http.StatusBadRequest, "MISSING_ID", "Session ID is required")
		return
	}

	// Abort session via manager
	err := h.manager.Abort(sessionID)
	if err != nil {
		errMsg := err.Error()

		// Check for not found error
		if strings.Contains(errMsg, "not found") {
			h.logger.DebugContext(ctx, "session not found", "id", sessionID)
			respondError(w, http.StatusNotFound, "SESSION_NOT_FOUND", errMsg)
			return
		}

		// Check for not running error
		if strings.Contains(errMsg, "cannot abort in state") {
			h.logger.DebugContext(ctx, "session not in running state", "id", sessionID)
			respondError(w, http.StatusConflict, "SESSION_NOT_RUNNING", errMsg)
			return
		}

		// Generic error
		h.logger.ErrorContext(ctx, "failed to abort session", "id", sessionID, "error", err)
		respondError(w, http.StatusInternalServerError, "ABORT_FAILED", errMsg)
		return
	}

	h.logger.InfoContext(ctx, "session aborted", "id", sessionID)
	respondJSON(w, http.StatusOK, map[string]string{"status": "aborted"})
}

// RestartSession handles POST /api/v1/sessions/{id}/restart requests.
func (h *Handler) RestartSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		h.logger.WarnContext(ctx, "missing session id in URL")
		respondError(w, http.StatusBadRequest, "MISSING_ID", "Session ID is required")
		return
	}

	err := h.manager.RestartSession(sessionID)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "not found") {
			respondError(w, http.StatusNotFound, "SESSION_NOT_FOUND", errMsg)
			return
		}
		if strings.Contains(errMsg, "cannot restart session in state") {
			respondError(w, http.StatusConflict, "INVALID_STATE", errMsg)
			return
		}
		h.logger.ErrorContext(ctx, "failed to restart session", "error", err)
		respondError(w, http.StatusInternalServerError, "RESTART_FAILED", errMsg)
		return
	}

	h.logger.InfoContext(ctx, "session restarted", "id", sessionID)
	respondJSON(w, http.StatusOK, map[string]string{"status": "restarted"})
}

// SetPermissionMode handles PUT /api/v1/sessions/{id}/permission-mode requests.
func (h *Handler) SetPermissionMode(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract session ID from URL
	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		h.logger.WarnContext(ctx, "missing session id in URL")
		respondError(w, http.StatusBadRequest, "MISSING_ID", "Session ID is required")
		return
	}

	// Decode JSON body
	var req SetPermissionModeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.WarnContext(ctx, "failed to decode request", "error", err)
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON in request body")
		return
	}

	// Validate mode - use protocol.PermissionMode values
	validModes := map[string]bool{
		"default":           true,
		"acceptEdits":       true,
		"bypassPermissions": true,
		"plan":              true,
	}
	if !validModes[req.Mode] {
		respondError(w, http.StatusBadRequest, "INVALID_MODE", "Invalid permission mode. Valid modes: default, acceptEdits, bypassPermissions, plan")
		return
	}

	// Update mode via manager
	err := h.manager.SetPermissionMode(sessionID, protocol.PermissionMode(req.Mode))
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "not found") {
			respondError(w, http.StatusNotFound, "SESSION_NOT_FOUND", errMsg)
			return
		}
		if strings.Contains(errMsg, "cannot set permission mode in state") {
			respondError(w, http.StatusConflict, "SESSION_NOT_RUNNING", errMsg)
			return
		}
		h.logger.ErrorContext(ctx, "failed to set permission mode", "error", err)
		respondError(w, http.StatusInternalServerError, "MODE_SET_FAILED", errMsg)
		return
	}

	// Persist to store
	cfg, err := h.store.GetSession(sessionID)
	if err == nil {
		cfg.PermissionMode = protocol.PermissionMode(req.Mode)
		h.store.SaveSession(sessionID, *cfg)
	}

	h.logger.InfoContext(ctx, "permission mode set", "id", sessionID, "mode", req.Mode)
	respondJSON(w, http.StatusOK, map[string]string{"mode": req.Mode})
}

// GetSlashCommands handles GET /api/v1/sessions/{id}/slash-commands requests.
func (h *Handler) GetSlashCommands(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract session ID from URL
	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		h.logger.WarnContext(ctx, "missing session id in URL")
		respondError(w, http.StatusBadRequest, "MISSING_ID", "Session ID is required")
		return
	}

	// Verify session exists
	_, err := h.manager.GetSession(sessionID)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "not found") {
			h.logger.DebugContext(ctx, "session not found", "id", sessionID)
			respondError(w, http.StatusNotFound, "SESSION_NOT_FOUND", errMsg)
			return
		}
		h.logger.ErrorContext(ctx, "failed to get session", "id", sessionID, "error", err)
		respondError(w, http.StatusInternalServerError, "SESSION_GET_FAILED", errMsg)
		return
	}

	// Return built-in commands (future: merge with SDK custom commands)
	commands := []SlashCommandResponse{
		{Name: "/help", Description: "Show available commands"},
		{Name: "/clear", Description: "Clear chat history"},
		{Name: "/commit", Description: "Create a git commit", Placeholder: "<message>"},
		{Name: "/review-pr", Description: "Review a pull request", Placeholder: "<pr-number>"},
		{Name: "/plan", Description: "Enter plan mode"},
		{Name: "/fast", Description: "Toggle fast mode"},
		{Name: "/compact", Description: "Compact conversation history"},
		{Name: "/memory", Description: "Manage memory"},
		{Name: "/permissions", Description: "Manage permissions"},
		{Name: "/init", Description: "Initialize project"},
		{Name: "/mcp", Description: "Manage MCP servers"},
		{Name: "/vim", Description: "Toggle vim mode"},
		{Name: "/doctor", Description: "Run diagnostics"},
		{Name: "/config", Description: "Configure settings"},
		{Name: "/terminal-setup", Description: "Setup terminal integration"},
		{Name: "/sketch", Description: "Create UI sketch"},
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"commands": commands,
	})
}

// QueryFileSystem handles GET /api/v1/fs/* requests.
func (h *Handler) QueryFileSystem(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Extract path from wildcard (everything after /fs/)
	path := chi.URLParam(r, "*")
	if path == "" {
		path = "."
	}

	// Check if path exists
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			h.logger.DebugContext(ctx, "path not found", "path", path)
			respondError(w, http.StatusNotFound, "PATH_NOT_FOUND", "Path does not exist")
			return
		}
		h.logger.ErrorContext(ctx, "failed to stat path", "path", path, "error", err)
		respondError(w, http.StatusInternalServerError, "FS_QUERY_FAILED", err.Error())
		return
	}

	// Build response based on type
	if info.IsDir() {
		// Directory: read contents
		entries, err := os.ReadDir(path)
		if err != nil {
			h.logger.ErrorContext(ctx, "failed to read directory", "path", path, "error", err)
			respondError(w, http.StatusInternalServerError, "FS_QUERY_FAILED", err.Error())
			return
		}

		// Build children list
		children := make([]FileSystemEntry, 0, len(entries))
		for _, entry := range entries {
			childInfo, err := entry.Info()
			if err != nil {
				// Skip entries we can't get info for
				continue
			}

			entryType := "file"
			if entry.IsDir() {
				entryType = "directory"
			}

			fullPath := path
			if path != "." && path != "/" {
				fullPath += "/" + entry.Name()
			} else if path == "." {
				fullPath = entry.Name()
			} else {
				fullPath += entry.Name()
			}

			children = append(children, FileSystemEntry{
				Name:     entry.Name(),
				Path:     fullPath,
				Type:     entryType,
				Size:     childInfo.Size(),
				Modified: childInfo.ModTime().Format(time.RFC3339),
			})
		}

		fsInfo := FileSystemInfo{
			Path:     path,
			Type:     "directory",
			Size:     0,
			Modified: info.ModTime().Format(time.RFC3339),
			Exists:   true,
			Children: children,
		}

		respondJSON(w, http.StatusOK, fsInfo)
	} else {
		// File: return file info
		fsInfo := FileSystemInfo{
			Path:     path,
			Type:     "file",
			Size:     info.Size(),
			Modified: info.ModTime().Format(time.RFC3339),
			Exists:   true,
		}

		respondJSON(w, http.StatusOK, fsInfo)
	}
}

// RegisterRoutes registers all session management routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/sessions", func(r chi.Router) {
			r.Get("/", h.ListSessions)
			r.Post("/", h.CreateSession)

			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", h.GetSession)
				r.Delete("/", h.DeleteSession)
				r.Post("/approve", h.ApprovePermission)
				r.Post("/abort", h.AbortSession)
				r.Post("/restart", h.RestartSession)
				r.Put("/permission-mode", h.SetPermissionMode)
				r.Get("/slash-commands", h.GetSlashCommands)
				// WebSocket endpoint
				r.Get("/ws", h.wsHandler.HandleWebSocket)
			})
		})

		// File system query endpoint
		r.Get("/fs/*", h.QueryFileSystem)
	})
}
