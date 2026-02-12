package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// ContextKey is a type-safe context key for storing values in request context.
type ContextKey string

// ClaimsContextKey is the context key for storing JWT claims.
const ClaimsContextKey ContextKey = "claims"

// AuthMiddleware creates a JWT authentication middleware for chi.
// It validates Bearer tokens from the Authorization header and integrates with rate limiting.
func AuthMiddleware(jwtService *JWTService, rateLimiter *AuthRateLimiter, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			ip := GetRealIP(r)

			// Check if IP is locked due to too many failures
			if rateLimiter.IsLocked(ip) {
				logger.WarnContext(ctx, "auth blocked: IP locked", "ip", ip)
				respondAuthError(w, http.StatusTooManyRequests, "RATE_LIMITED",
					"Too many authentication failures. Please try again later.", rateLimiter.GetLockoutRemaining(ip))
				return
			}

			// Extract token from Authorization header
			tokenString, err := extractToken(r)
			if err != nil {
				logger.DebugContext(ctx, "failed to extract token", "error", err, "ip", ip)
				rateLimiter.RecordFailure(ip)
				respondAuthError(w, http.StatusUnauthorized, "UNAUTHORIZED",
					"Missing or invalid authorization header", 0)
				return
			}

			// Validate token
			claims, err := jwtService.ValidateToken(tokenString)
			if err != nil {
				logger.DebugContext(ctx, "token validation failed", "error", err, "ip", ip)
				rateLimiter.RecordFailure(ip)
				respondAuthError(w, http.StatusUnauthorized, "UNAUTHORIZED",
					"Invalid or expired token", 0)
				return
			}

			// Success: reset failure count and add claims to context
			rateLimiter.ResetFailure(ip)
			ctx = context.WithValue(ctx, ClaimsContextKey, claims)

			logger.DebugContext(ctx, "authentication successful",
				"subject", claims.Subject,
				"ip", ip)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// extractToken extracts the JWT token from the Authorization header.
// Supports "Bearer <token>" format.
func extractToken(r *http.Request) (string, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", errors.New("no authorization header")
	}

	// Parse "Bearer <token>" format
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 {
		return "", errors.New("invalid authorization header format")
	}

	if !strings.EqualFold(parts[0], "Bearer") {
		return "", errors.New("authorization header is not Bearer type")
	}

	if parts[1] == "" {
		return "", errors.New("empty token")
	}

	return parts[1], nil
}

// respondAuthError sends an RFC 7807 formatted authentication error response.
func respondAuthError(w http.ResponseWriter, statusCode int, code, message string, retryAfter time.Duration) {
	w.Header().Set("Content-Type", "application/problem+json")

	if statusCode == http.StatusTooManyRequests && retryAfter > 0 {
		w.Header().Set("Retry-After", fmt.Sprintf("%d", int(retryAfter.Seconds())))
	}

	if statusCode == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}

	w.WriteHeader(statusCode)

	response := map[string]interface{}{
		"type":   "about:blank",
		"title":  "Authentication Error",
		"status": statusCode,
		"detail": message,
		"code":   code,
	}

	if statusCode == http.StatusTooManyRequests && retryAfter > 0 {
		response["retryAfter"] = int(retryAfter.Seconds())
	}

	json.NewEncoder(w).Encode(response)
}

// GetClaimsFromContext retrieves JWT claims from the request context.
// Returns the claims and a boolean indicating if claims were found.
func GetClaimsFromContext(ctx context.Context) (*Claims, bool) {
	claims, ok := ctx.Value(ClaimsContextKey).(*Claims)
	return claims, ok
}

// OptionalAuthMiddleware creates middleware that allows requests through without auth.
// This is used when binding to localhost (auth not required).
func OptionalAuthMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// No authentication required, just pass through
			next.ServeHTTP(w, r)
		})
	}
}
