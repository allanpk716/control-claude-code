package api

import (
	"log/slog"
	"time"

	"github.com/allanpk716/control-claude-code/gateway/internal/protocol"
	"github.com/allanpk716/control-claude-code/gateway/internal/session"
	"github.com/allanpk716/control-claude-code/gateway/internal/store"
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
