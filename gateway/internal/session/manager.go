package session

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/allanpk716/control-claude-code/gateway/internal/config"
	"github.com/allanpk716/control-claude-code/gateway/internal/process"
	"github.com/allanpk716/control-claude-code/gateway/internal/protocol"
)

// Store is the interface for session persistence.
// This is defined here to avoid circular dependencies.
type Store interface {
	SaveSession(id string, cfg protocol.SessionConfig) error
	UpdateSDKSessionID(id string, sdkSessionID string) error
	GetSession(id string) (*protocol.SessionConfig, error)
	ListSessions() ([]StoredSession, error)
	DeleteSession(id string) error
	Close() error
}

// StoredSession represents a stored session from the database.
type StoredSession struct {
	ID           string
	Config       protocol.SessionConfig
	SDKSessionID string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// SessionManager manages multiple Claude Code sessions.
type SessionManager struct {
	sessions      map[string]*Session
	config        config.ProcessConfig
	bridgeBasePath string
	store         Store
	logger        *slog.Logger
	mu            sync.RWMutex
}

// NewSessionManager creates a new SessionManager.
func NewSessionManager(
	cfg config.ProcessConfig,
	bridgePath string,
	store Store,
	logger *slog.Logger,
) *SessionManager {
	if logger == nil {
		logger = slog.Default()
	}

	return &SessionManager{
		sessions:      make(map[string]*Session),
		config:        cfg,
		bridgeBasePath: bridgePath,
		store:         store,
		logger:        logger,
	}
}

// CreateSession creates and starts a new session.
func (m *SessionManager) CreateSession(id string, sessionCfg protocol.SessionConfig) (*SessionInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check session count limit
	if len(m.sessions) >= m.config.MaxSessions {
		return nil, fmt.Errorf("max sessions limit reached (%d)", m.config.MaxSessions)
	}

	// Check for duplicate ID
	if _, exists := m.sessions[id]; exists {
		return nil, fmt.Errorf("session %s already exists", id)
	}

	// Validate working directory
	if err := validateWorkingDirectory(sessionCfg.WorkingDirectory); err != nil {
		return nil, fmt.Errorf("invalid working directory: %w", err)
	}

	m.logger.Info("creating session",
		"id", id,
		"work_dir", sessionCfg.WorkingDirectory,
		"permission_mode", sessionCfg.PermissionMode)

	// Create bridge process config
	bridgeCfg := process.BridgeProcessConfig{
		BridgePath: m.bridgeBasePath,
		WorkDir:    sessionCfg.WorkingDirectory,
		NodePath:   "",
		Logger:     m.logger,
	}

	// Create session
	startupTimeout := time.Duration(m.config.StartupTimeout) * time.Second
	sess := NewSession(id, sessionCfg, bridgeCfg, startupTimeout, m.logger)

	// Start session
	if err := sess.Start(); err != nil {
		return nil, fmt.Errorf("failed to start session: %w", err)
	}

	// Add to sessions map
	m.sessions[id] = sess

	// Persist session config to store
	if m.store != nil {
		if err := m.store.SaveSession(id, sessionCfg); err != nil {
			m.logger.Warn("failed to save session to store", "error", err)
			// Don't fail session creation if store fails
		}
	}

	m.logger.Info("session created", "id", id, "total_sessions", len(m.sessions))

	// Return session info
	info := sess.Info()
	return &info, nil
}

// StopSession stops a running session.
// The session remains in the sessions map in Stopped state.
// To fully remove a session, use DeleteSession instead.
func (m *SessionManager) StopSession(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	sess, exists := m.sessions[id]
	if !exists {
		return fmt.Errorf("session %s not found", id)
	}

	m.logger.Info("stopping session", "id", id)

	// Stop the session with configured timeout
	stopTimeout := time.Duration(m.config.StopTimeout) * time.Second
	if err := sess.Stop(stopTimeout); err != nil {
		m.logger.Warn("session stop returned error", "id", id, "error", err)
	}

	// Note: Session remains in map in Stopped state
	// Store entry is preserved for session restoration

	m.logger.Info("session stopped", "id", id, "state", sess.stateMachine.Current())

	return nil
}

// DeleteSession fully removes a session from the manager and store.
// This is different from StopSession which leaves the session in Stopped state.
func (m *SessionManager) DeleteSession(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	sess, exists := m.sessions[id]
	if !exists {
		return fmt.Errorf("session %s not found", id)
	}

	m.logger.Info("deleting session", "id", id)

	// Stop the session first if running
	currentState := sess.stateMachine.Current()
	if currentState != StateStopped && currentState != StateError {
		stopTimeout := time.Duration(m.config.StopTimeout) * time.Second
		if err := sess.Stop(stopTimeout); err != nil {
			m.logger.Warn("session stop returned error", "id", id, "error", err)
		}
	}

	// Remove from store
	if m.store != nil {
		if err := m.store.DeleteSession(id); err != nil {
			m.logger.Warn("failed to delete session from store", "error", err)
		}
	}

	// Remove from sessions map
	delete(m.sessions, id)

	m.logger.Info("session deleted", "id", id, "remaining_sessions", len(m.sessions))

	return nil
}

// RestartSession restarts a session in error or stopped state.
// It terminates all running commands, clears command queue and history,
// waits for cleanup, then creates a fresh session.
func (m *SessionManager) RestartSession(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	sess, exists := m.sessions[id]
	if !exists {
		return fmt.Errorf("session %s not found", id)
	}

	currentState := sess.stateMachine.Current()
	if currentState != StateError && currentState != StateStopped {
		return fmt.Errorf("cannot restart session in state %s", currentState)
	}

	m.logger.Info("restarting session", "id", id, "from_state", currentState)

	// STEP 1: Terminate all running commands and clear queue
	// This ensures no orphaned processes before creating new session
	if err := sess.TerminateAllCommands(); err != nil {
		m.logger.Warn("failed to terminate commands during restart", "error", err)
		// Continue with restart anyway
	}

	// STEP 2: Get the original config
	originalConfig := sess.config

	// STEP 3: Stop the old session completely
	stopTimeout := time.Duration(m.config.StopTimeout) * time.Second
	sess.Stop(stopTimeout)

	// STEP 4: Create new session with same ID and config (fresh history)
	bridgeCfg := process.BridgeProcessConfig{
		BridgePath: m.bridgeBasePath,
		WorkDir:    originalConfig.WorkingDirectory,
		NodePath:   "",
		Logger:     m.logger,
	}

	startupTimeout := time.Duration(m.config.StartupTimeout) * time.Second
	newSess := NewSession(id, originalConfig, bridgeCfg, startupTimeout, m.logger)
	// Note: NewSession creates fresh commandQueue and commandExecutor
	// Command history is not preserved - session starts fresh

	// Handle resume if we have an SDK session ID
	if sess.sdkSessionID != "" {
		m.logger.Info("resuming from previous SDK session", "sdk_session_id", sess.sdkSessionID)
		// TODO: Send resume_session command to bridge when SDK supports it
	}

	// STEP 5: Start new session
	if err := newSess.Start(); err != nil {
		return fmt.Errorf("failed to start restarted session: %w", err)
	}

	// STEP 6: Replace in sessions map
	m.sessions[id] = newSess

	// Update store with restarted session info
	if m.store != nil {
		if err := m.store.SaveSession(id, originalConfig); err != nil {
			m.logger.Warn("failed to update session in store", "error", err)
		}
	}

	m.logger.Info("session restarted", "id", id, "note", "command history cleared")

	return nil
}

// GetSession returns information about a session.
func (m *SessionManager) GetSession(id string) (*SessionInfo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	sess, exists := m.sessions[id]
	if !exists {
		return nil, fmt.Errorf("session %s not found", id)
	}

	info := sess.Info()
	return &info, nil
}

// ListSessions returns all active sessions.
func (m *SessionManager) ListSessions() []SessionInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]SessionInfo, 0, len(m.sessions))
	for _, sess := range m.sessions {
		info := sess.Info()
		result = append(result, info)
	}

	return result
}

// SendMessage sends a message to a session.
func (m *SessionManager) SendMessage(sessionID string, message string) error {
	m.mu.RLock()
	sess, exists := m.sessions[sessionID]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("session %s not found", sessionID)
	}

	if err := sess.SendMessage(message); err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil
}

// ApprovePermission approves or denies a permission request.
func (m *SessionManager) ApprovePermission(sessionID string, toolUseID string, approved bool) error {
	m.mu.RLock()
	sess, exists := m.sessions[sessionID]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("session %s not found", sessionID)
	}

	if err := sess.ApprovePermission(toolUseID, approved); err != nil {
		return fmt.Errorf("failed to approve permission: %w", err)
	}

	return nil
}

// ExecuteCommand executes a shell command in the session's working directory.
func (m *SessionManager) ExecuteCommand(sessionID string, commandID string, command string) error {
	m.mu.RLock()
	sess, exists := m.sessions[sessionID]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("session %s not found", sessionID)
	}

	if err := sess.ExecuteCommand(commandID, command); err != nil {
		return fmt.Errorf("failed to execute command: %w", err)
	}

	return nil
}

// TerminateCommand terminates a running shell command.
func (m *SessionManager) TerminateCommand(sessionID string, commandID string) error {
	m.mu.RLock()
	sess, exists := m.sessions[sessionID]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("session %s not found", sessionID)
	}

	if err := sess.TerminateCommand(commandID); err != nil {
		return fmt.Errorf("failed to terminate command: %w", err)
	}

	return nil
}

// CancelQueuedCommand cancels a queued command.
func (m *SessionManager) CancelQueuedCommand(sessionID string, commandID string) error {
	m.mu.RLock()
	sess, exists := m.sessions[sessionID]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("session %s not found", sessionID)
	}

	return sess.CancelQueuedCommand(commandID)
}

// Abort aborts the current operation in a session.
func (m *SessionManager) Abort(sessionID string) error {
	m.mu.RLock()
	sess, exists := m.sessions[sessionID]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("session %s not found", sessionID)
	}

	if err := sess.Abort(); err != nil {
		return fmt.Errorf("failed to abort: %w", err)
	}

	return nil
}

// SetPermissionMode sets the permission mode for a session.
func (m *SessionManager) SetPermissionMode(sessionID string, mode protocol.PermissionMode) error {
	m.mu.RLock()
	sess, exists := m.sessions[sessionID]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("session %s not found", sessionID)
	}

	if err := sess.SetPermissionMode(mode); err != nil {
		return fmt.Errorf("failed to set permission mode: %w", err)
	}

	return nil
}

// Subscribe adds an event subscriber for a session.
func (m *SessionManager) Subscribe(sessionID string, fn func(json.RawMessage)) error {
	m.mu.RLock()
	sess, exists := m.sessions[sessionID]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("session %s not found", sessionID)
	}

	sess.Subscribe(fn)
	return nil
}

// Shutdown stops all sessions and closes resources.
func (m *SessionManager) Shutdown() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.logger.Info("shutting down session manager", "active_sessions", len(m.sessions))

	// Stop all sessions with configured timeout
	stopTimeout := time.Duration(m.config.StopTimeout) * time.Second
	for id, sess := range m.sessions {
		m.logger.Info("stopping session", "id", id)
		if err := sess.Stop(stopTimeout); err != nil {
			m.logger.Warn("session stop returned error", "id", id, "error", err)
		}
	}

	// Clear sessions map
	m.sessions = make(map[string]*Session)

	// Close store
	if m.store != nil {
		if err := m.store.Close(); err != nil {
			m.logger.Warn("failed to close store", "error", err)
		}
	}

	m.logger.Info("session manager shutdown complete")

	return nil
}

// restoredSession wraps a restored session with its stored creation time.
type restoredSession struct {
	session   *Session
	createdAt time.Time
}

// RestoreSessions restores sessions from the store.
// Returns the count of restored sessions and any error.
// Restored sessions are in Stopped state (not running).
func (m *SessionManager) RestoreSessions() (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.store == nil {
		return 0, fmt.Errorf("store not initialized")
	}

	// Get all stored sessions
	stored, err := m.store.ListSessions()
	if err != nil {
		return 0, fmt.Errorf("failed to list sessions from store: %w", err)
	}

	count := 0
	for _, ss := range stored {
		// Create a session in stopped state
		sess := m.createStoppedSession(ss.ID, ss.Config, ss.SDKSessionID, ss.CreatedAt)
		if sess != nil {
			m.sessions[ss.ID] = sess
			count++
		}
	}

	if count > 0 {
		m.logger.Info("restored sessions from store", "count", count)
	}

	return count, nil
}

// createStoppedSession creates a session in Stopped state from stored config.
// This is used by RestoreSessions to recreate sessions without starting the bridge process.
func (m *SessionManager) createStoppedSession(id string, cfg protocol.SessionConfig, sdkSessionID string, createdAt time.Time) *Session {
	// Create bridge config (not started)
	bridgeCfg := process.BridgeProcessConfig{
		BridgePath: m.bridgeBasePath,
		WorkDir:    cfg.WorkingDirectory,
		NodePath:   "",
		Logger:     m.logger,
	}

	startupTimeout := time.Duration(m.config.StartupTimeout) * time.Second
	sess := NewSession(id, cfg, bridgeCfg, startupTimeout, m.logger)

	// Set the session directly to stopped state
	sess.stateMachine.forceSetState(StateStopped)

	// Set stored SDK session ID if present
	if sdkSessionID != "" {
		sess.sdkSessionID = sdkSessionID
	}

	// Override created at time with stored time
	sess.createdAt = createdAt

	return sess
}

// RestoredCount returns the number of restored sessions.
// This is a convenience method to query after RestoreSessions.
func (m *SessionManager) RestoredCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	count := 0
	for _, sess := range m.sessions {
		if sess.stateMachine.Current() == StateStopped {
			count++
		}
	}
	return count
}

// SessionCount returns the current number of active sessions.
func (m *SessionManager) SessionCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.sessions)
}

// GetOrCreateWSHub gets or creates a WebSocket Hub for a session.
// Returns nil if the session doesn't exist.
// The hubFactory function is called to create a new Hub if one doesn't exist.
func (m *SessionManager) GetOrCreateWSHub(sessionID string, hubFactory func(sessionID string) WSHub) WSHub {
	m.mu.RLock()
	sess, exists := m.sessions[sessionID]
	m.mu.RUnlock()

	if !exists {
		return nil
	}

	// Check if Hub already exists
	existingHub := sess.GetWSHub()
	if existingHub != nil {
		return existingHub
	}

	// Create new Hub using factory
	m.mu.Lock()
	// Double-check after acquiring write lock
	if sess.GetWSHub() != nil {
		m.mu.Unlock()
		return sess.GetWSHub()
	}

	newHub := hubFactory(sessionID)
	if newHub != nil {
		sess.SetWSHub(newHub)
	}
	m.mu.Unlock()

	return newHub
}

// RegisterWSClient registers a WebSocket client with a session's Hub.
// Returns false if the session doesn't exist.
func (m *SessionManager) RegisterWSClient(sessionID string, client interface{}) bool {
	m.mu.RLock()
	sess, exists := m.sessions[sessionID]
	m.mu.RUnlock()

	if !exists {
		return false
	}

	return sess.RegisterWSClient(client)
}

// validateWorkingDirectory validates that the working directory exists and is a directory.
func validateWorkingDirectory(path string) error {
	if path == "" {
		return fmt.Errorf("working directory cannot be empty")
	}

	// Convert to absolute path
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	// Check if path exists
	info, err := os.Stat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("working directory does not exist: %s", absPath)
		}
		return fmt.Errorf("failed to stat working directory: %w", err)
	}

	// Check if it's a directory
	if !info.IsDir() {
		return fmt.Errorf("working directory is not a directory: %s", absPath)
	}

	return nil
}
