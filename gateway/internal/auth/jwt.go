package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims defines the JWT payload with only standard claims.
type Claims struct {
	jwt.RegisteredClaims
}

// JWTService handles JWT token generation and validation.
type JWTService struct {
	keyManager *KeyManager
	issuer     string
}

// NewJWTService creates a new JWT service.
func NewJWTService(keyManager *KeyManager, issuer string) *JWTService {
	return &JWTService{
		keyManager: keyManager,
		issuer:     issuer,
	}
}

// GenerateToken generates a permanent JWT token for the given subject.
// The token does not expire (permanent token per CONTEXT.md decision).
func (s *JWTService) GenerateToken(subject string) (string, error) {
	now := time.Now()

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,              // iss: issuer
			Subject:   subject,               // sub: subject (user identifier)
			IssuedAt:  jwt.NewNumericDate(now), // iat: issued at
			NotBefore: jwt.NewNumericDate(now), // nbf: not before
			// Note: ExpiresAt is not set - token is permanent per CONTEXT.md
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Set key ID header for key rotation support
	token.Header["kid"] = s.keyManager.CurrentKeyID()

	tokenString, err := token.SignedString(s.keyManager.CurrentKey())
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// ValidateToken validates a JWT token and returns the claims.
func (s *JWTService) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method is HMAC
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		// Get key ID from header
		kid, ok := token.Header["kid"].(string)
		if !ok {
			// Fallback to current key for tokens without kid
			return s.keyManager.CurrentKey(), nil
		}

		// Get key by kid
		key, err := s.keyManager.GetKey(kid)
		if err != nil {
			return nil, fmt.Errorf("unknown key id: %s", kid)
		}

		return key, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenMalformed) {
			return nil, errors.New("invalid token format")
		}
		if errors.Is(err, jwt.ErrTokenSignatureInvalid) {
			return nil, errors.New("invalid token signature")
		}
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, errors.New("invalid claims type")
	}

	return claims, nil
}

// GetKeyInfo returns information about the current signing key.
// This is useful for management APIs.
func (s *JWTService) GetKeyInfo() map[string]interface{} {
	return map[string]interface{}{
		"currentKeyId": s.keyManager.CurrentKeyID(),
		"issuer":       s.issuer,
	}
}
