package auth

import (
	"net"
	"net/http"
)

// AuthRequirement determines if authentication is required based on bind address.
type AuthRequirement struct {
	bindAddr string
}

// NewAuthRequirement creates a new auth requirement checker.
func NewAuthRequirement(bindAddr string) *AuthRequirement {
	return &AuthRequirement{bindAddr: bindAddr}
}

// RequiresAuth checks if authentication is required based on the bind address.
// Returns false for localhost addresses (127.0.0.1, ::1, localhost).
// Returns true for 0.0.0.0, ::, or any non-loopback IP.
func (ar *AuthRequirement) RequiresAuth() bool {
	host, _, err := net.SplitHostPort(ar.bindAddr)
	if err != nil {
		// Parse failure: conservatively require auth
		return true
	}

	// Check for localhost string variants
	switch host {
	case "127.0.0.1", "::1", "localhost":
		return false
	case "0.0.0.0", "::":
		// Binding to all interfaces requires auth
		return true
	default:
		// Check if it's a loopback IP address
		ip := net.ParseIP(host)
		if ip != nil && ip.IsLoopback() {
			return false
		}
		// Any other address requires auth
		return true
	}
}

// BindAddr returns the configured bind address.
func (ar *AuthRequirement) BindAddr() string {
	return ar.bindAddr
}

// IsLocalhostRequest checks if the request originates from localhost.
// This is used to protect the token generation API (localhost only).
func IsLocalhostRequest(r *http.Request) bool {
	ip := GetRealIP(r)

	// Check for common localhost representations
	if ip == "127.0.0.1" || ip == "::1" {
		return true
	}

	// Try parsing as IP and check if loopback
	parsedIP := net.ParseIP(ip)
	if parsedIP != nil && parsedIP.IsLoopback() {
		return true
	}

	return false
}
