package auth

import (
	"net/http"
	"strings"
	"sync"
	"time"
)

// AuthRateLimiter tracks authentication failures and locks IPs after threshold.
type AuthRateLimiter struct {
	mu           sync.RWMutex
	failures     map[string]*failureRecord // IP -> failures
	maxFailures  int                       // 3 per CONTEXT.md
	window       time.Duration             // 1 minute per CONTEXT.md
	lockDuration time.Duration             // configurable
	stopCleanup  chan struct{}             // signal to stop cleanup goroutine
}

// failureRecord stores authentication failure information for an IP.
type failureRecord struct {
	count       int
	firstFail   time.Time
	lockedUntil time.Time
}

// NewAuthRateLimiter creates a new authentication rate limiter.
// maxFailures: maximum allowed failures within the window (e.g., 3)
// window: time window for counting failures (e.g., 1 minute)
// lockDuration: how long to lock the IP after exceeding threshold
func NewAuthRateLimiter(maxFailures int, window, lockDuration time.Duration) *AuthRateLimiter {
	return &AuthRateLimiter{
		failures:     make(map[string]*failureRecord),
		maxFailures:  maxFailures,
		window:       window,
		lockDuration: lockDuration,
		stopCleanup:  make(chan struct{}),
	}
}

// RecordFailure records an authentication failure for the given IP.
// If the failure count exceeds the threshold within the window, the IP is locked.
func (rl *AuthRateLimiter) RecordFailure(ip string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	record, exists := rl.failures[ip]

	if !exists || now.Sub(record.firstFail) > rl.window {
		// New window or first failure
		rl.failures[ip] = &failureRecord{
			count:     1,
			firstFail: now,
		}
		return
	}

	// Increment within window
	record.count++

	// Check if we need to lock
	if record.count >= rl.maxFailures && record.lockedUntil.IsZero() {
		record.lockedUntil = now.Add(rl.lockDuration)
	}
}

// IsLocked checks if the given IP is currently locked.
func (rl *AuthRateLimiter) IsLocked(ip string) bool {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	record, exists := rl.failures[ip]
	if !exists {
		return false
	}

	if record.lockedUntil.IsZero() {
		return false
	}

	// Check if lockout period has expired
	if time.Now().Before(record.lockedUntil) {
		return true
	}

	return false
}

// ResetFailure clears the failure record for the given IP.
// Should be called after successful authentication.
func (rl *AuthRateLimiter) ResetFailure(ip string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.failures, ip)
}

// StartCleanup starts a goroutine that periodically removes expired records.
// This prevents memory leaks from accumulating stale failure records.
// Call StopCleanup when the rate limiter is no longer needed.
func (rl *AuthRateLimiter) StartCleanup(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				rl.cleanup()
			case <-rl.stopCleanup:
				return
			}
		}
	}()
}

// StopCleanup stops the cleanup goroutine.
func (rl *AuthRateLimiter) StopCleanup() {
	close(rl.stopCleanup)
}

// cleanup removes expired records from the failures map.
func (rl *AuthRateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	for ip, record := range rl.failures {
		// Remove records that are outside the window AND not locked
		// OR locked but lockout period has expired
		windowExpired := now.Sub(record.firstFail) > rl.window
		lockExpired := !record.lockedUntil.IsZero() && now.After(record.lockedUntil)

		if (windowExpired && record.lockedUntil.IsZero()) || lockExpired {
			delete(rl.failures, ip)
		}
	}
}

// GetLockoutRemaining returns the remaining lockout duration for an IP.
// Returns 0 if the IP is not locked.
func (rl *AuthRateLimiter) GetLockoutRemaining(ip string) time.Duration {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	record, exists := rl.failures[ip]
	if !exists || record.lockedUntil.IsZero() {
		return 0
	}

	remaining := time.Until(record.lockedUntil)
	if remaining < 0 {
		return 0
	}
	return remaining
}

// GetRealIP extracts the real client IP from a request.
// It uses X-Real-IP header (set by chi middleware.RealIP) with RemoteAddr fallback.
func GetRealIP(r *http.Request) string {
	// Priority: X-Real-IP header (set by chi middleware.RealIP)
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}

	// Fallback: extract from RemoteAddr (format: host:port)
	if idx := strings.LastIndex(r.RemoteAddr, ":"); idx != -1 {
		return r.RemoteAddr[:idx]
	}

	return r.RemoteAddr
}
