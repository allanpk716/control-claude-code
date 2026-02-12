package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/allanpk716/control-claude-code/gateway/internal/auth"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// AuthHandler handles authentication-related API endpoints.
type AuthHandler struct {
	jwtService *auth.JWTService
	keyManager *auth.KeyManager
	logger     *slog.Logger
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(jwtService *auth.JWTService, keyManager *auth.KeyManager, logger *slog.Logger) *AuthHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &AuthHandler{
		jwtService: jwtService,
		keyManager: keyManager,
		logger:     logger.With("component", "auth_handler"),
	}
}

// GenerateTokenRequest represents the request body for token generation.
type GenerateTokenRequest struct {
	Subject string `json:"subject"` // Optional: specify subject, defaults to UUID
}

// GenerateTokenResponse represents the response for token generation.
type GenerateTokenResponse struct {
	Token    string `json:"token"`
	Subject  string `json:"subject"`
	Type     string `json:"type"`
	IssuedAt string `json:"issuedAt"`
}

// GenerateToken handles POST /api/v1/auth/tokens.
// Only accessible from localhost.
func (h *AuthHandler) GenerateToken(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Check if request is from localhost
	if !auth.IsLocalhostRequest(r) {
		h.logger.WarnContext(ctx, "token generation blocked: not from localhost",
			"ip", auth.GetRealIP(r))
		respondError(w, http.StatusForbidden, "FORBIDDEN",
			"Token generation is only allowed from localhost")
		return
	}

	// Parse optional request body
	var req GenerateTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Body is optional, ignore decode errors
		req.Subject = ""
	}

	// Generate subject as UUID if not provided
	subject := req.Subject
	if subject == "" {
		subject = uuid.New().String()
	}

	// Generate token
	token, err := h.jwtService.GenerateToken(subject)
	if err != nil {
		h.logger.ErrorContext(ctx, "failed to generate token", "error", err)
		respondError(w, http.StatusInternalServerError, "TOKEN_GENERATION_FAILED",
			"Failed to generate token")
		return
	}

	h.logger.InfoContext(ctx, "token generated", "subject", subject)

	response := GenerateTokenResponse{
		Token:    token,
		Subject:  subject,
		Type:     "Bearer",
		IssuedAt: time.Now().Format(time.RFC3339),
	}

	respondJSON(w, http.StatusCreated, response)
}

// KeyStatusResponse represents key status information.
type KeyStatusResponse struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
}

// ListTokensResponse represents the response for listing tokens.
type ListTokensResponse struct {
	Message     string             `json:"message"`
	CurrentKey  KeyStatusResponse  `json:"currentKey"`
	PreviousKey *KeyStatusResponse `json:"previousKey,omitempty"`
}

// ListTokens handles GET /api/v1/auth/tokens.
// Returns key status information (stateless design, can't list actual tokens).
func (h *AuthHandler) ListTokens(w http.ResponseWriter, r *http.Request) {
	// Check if request is from localhost
	if !auth.IsLocalhostRequest(r) {
		respondError(w, http.StatusForbidden, "FORBIDDEN",
			"This endpoint is only accessible from localhost")
		return
	}

	// Build response with current key info
	keyInfo := h.jwtService.GetKeyInfo()
	currentKeyID, _ := keyInfo["currentKeyId"].(string)

	response := ListTokensResponse{
		Message: "Token management is stateless. Tokens validated against active keys.",
		CurrentKey: KeyStatusResponse{
			ID:     currentKeyID,
			Status: "active",
		},
	}

	// Note: We could add previous key info if KeyManager exposes it
	// For now, keeping it simple

	respondJSON(w, http.StatusOK, response)
}

// RotateKeyResponse represents the response for key rotation.
type RotateKeyResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// RotateKey handles POST /api/v1/auth/keys/rotate.
// Triggers a key rotation, creating a new signing key.
func (h *AuthHandler) RotateKey(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Check if request is from localhost
	if !auth.IsLocalhostRequest(r) {
		respondError(w, http.StatusForbidden, "FORBIDDEN",
			"Key rotation is only allowed from localhost")
		return
	}

	// Perform key rotation
	if err := h.keyManager.RotateKey(); err != nil {
		h.logger.ErrorContext(ctx, "key rotation failed", "error", err)
		respondError(w, http.StatusInternalServerError, "KEY_ROTATION_FAILED",
			"Failed to rotate key")
		return
	}

	h.logger.InfoContext(ctx, "key rotated successfully")

	response := RotateKeyResponse{
		Status:  "rotated",
		Message: "New key generated. Previous tokens remain valid until their key is revoked.",
	}

	respondJSON(w, http.StatusOK, response)
}

// RegisterRoutes registers authentication routes on the given router.
// These routes should NOT have auth middleware applied (they have their own localhost check).
func (h *AuthHandler) RegisterRoutes(r chi.Router) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/tokens", h.GenerateToken)
		r.Get("/tokens", h.ListTokens)
		r.Post("/keys/rotate", h.RotateKey)
	})
}
