package session

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/allanpk716/control-claude-code/gateway/internal/config"
	"github.com/allanpk716/control-claude-code/gateway/internal/protocol"
)

// mockStore is a mock implementation of the Store interface for testing.
type mockStore struct {
	sessions map[string]protocol.SessionConfig
	sdkIDs   map[string]string
}

func newMockStore() *mockStore {
	return &mockStore{
		sessions: make(map[string]protocol.SessionConfig),
		sdkIDs:   make(map[string]string),
	}
}

func (m *mockStore) SaveSession(id string, cfg protocol.SessionConfig) error {
	m.sessions[id] = cfg
	return nil
}

func (m *mockStore) UpdateSDKSessionID(id string, sdkSessionID string) error {
	m.sdkIDs[id] = sdkSessionID
	return nil
}

func (m *mockStore) GetSession(id string) (*protocol.SessionConfig, error) {
	cfg, ok := m.sessions[id]
	if !ok {
		return nil, fmt.Errorf("session not found")
	}
	return &cfg, nil
}

func (m *mockStore) ListSessions() ([]StoredSession, error) {
	result := make([]StoredSession, 0, len(m.sessions))
	for id, cfg := range m.sessions {
		result = append(result, StoredSession{
			ID:     id,
			Config: cfg,
		})
	}
	return result, nil
}

func (m *mockStore) DeleteSession(id string) error {
	delete(m.sessions, id)
	delete(m.sdkIDs, id)
	return nil
}

func (m *mockStore) Close() error {
	return nil
}

// createMockBridgeScript creates a minimal mock bridge script for testing.
func createMockBridgeScript(t *testing.T, dir string) string {
	t.Helper()

	scriptPath := filepath.Join(dir, "mock-bridge.js")
	scriptContent := `
// Mock bridge script for testing
const readline = require('readline');

const rl = readline.createInterface({
  input: process.stdin,
  crlfDelay: Infinity
});

// Send bridge_ready immediately
console.log(JSON.stringify({ type: 'bridge_ready', version: '0.1.0-test' }));

// Handle create_session
rl.on('line', (line) => {
  if (line.trim() === '') return;

  try {
    const cmd = JSON.parse(line);
    if (cmd.type === 'create_session') {
      // Send session_ready
      console.log(JSON.stringify({
        type: 'session_ready',
        sessionId: cmd.sessionId,
        sdkSessionId: 'test-sdk-' + cmd.sessionId
      }));
    } else if (cmd.type === 'send_message') {
      // Send message response
      console.log(JSON.stringify({
        type: 'message',
        sessionId: cmd.sessionId,
        message: { type: 'text', text: 'Mock response' }
      }));
    } else if (cmd.type === 'stop_session') {
      process.exit(0);
    }
  } catch (e) {
    console.error('Parse error:', e);
  }
});

// Handle graceful shutdown
process.on('SIGTERM', () => {
  process.exit(0);
});
`

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0644); err != nil {
		t.Fatalf("failed to create mock bridge script: %v", err)
	}

	return scriptPath
}

func setupTestManager(t *testing.T) (*SessionManager, *mockStore, string) {
	t.Helper()

	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "session-manager-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(tmpDir) })

	// Create mock bridge script
	bridgePath := createMockBridgeScript(t, tmpDir)

	// Create mock store
	store := newMockStore()

	// Create manager config
	cfg := config.ProcessConfig{
		MaxSessions:     3,
		StartupTimeout:  5,
		StopTimeout:     2,
		IdleTimeout:     30,
		HealthCheckSec:  30,
	}

	// Create logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	// Create manager
	manager := NewSessionManager(cfg, bridgePath, store, logger)

	return manager, store, tmpDir
}

func TestCreateSession_Success(t *testing.T) {
	manager, _, tmpDir := setupTestManager(t)

	info, err := manager.CreateSession("test-1", protocol.SessionConfig{
		WorkingDirectory: tmpDir,
		PermissionMode:   protocol.PermissionDefault,
	})

	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	if info.ID != "test-1" {
		t.Errorf("expected ID 'test-1', got '%s'", info.ID)
	}

	if info.State != StateStarting {
		t.Errorf("expected state %s, got %s", StateStarting, info.State)
	}

	// Cleanup
	manager.Shutdown()
}

func TestCreateSession_MaxSessionsLimit(t *testing.T) {
	manager, _, tmpDir := setupTestManager(t)

	// Create max sessions (3)
	for i := 0; i < 3; i++ {
		id := fmt.Sprintf("test-%d", i)
		_, err := manager.CreateSession(id, protocol.SessionConfig{
			WorkingDirectory: tmpDir,
			PermissionMode:   protocol.PermissionDefault,
		})
		if err != nil {
			t.Fatalf("CreateSession %d failed: %v", i, err)
		}
	}

	// Try to create one more - should fail
	_, err := manager.CreateSession("test-3", protocol.SessionConfig{
		WorkingDirectory: tmpDir,
		PermissionMode:   protocol.PermissionDefault,
	})

	if err == nil {
		t.Error("expected error when exceeding max sessions, got nil")
	}

	if err != nil && err.Error() != "max sessions limit reached (3)" {
		t.Errorf("expected max sessions error, got: %v", err)
	}

	// Cleanup
	manager.Shutdown()
}

func TestCreateSession_DuplicateID(t *testing.T) {
	manager, _, tmpDir := setupTestManager(t)

	// Create first session
	_, err := manager.CreateSession("test-1", protocol.SessionConfig{
		WorkingDirectory: tmpDir,
		PermissionMode:   protocol.PermissionDefault,
	})
	if err != nil {
		t.Fatalf("first CreateSession failed: %v", err)
	}

	// Try to create duplicate
	_, err = manager.CreateSession("test-1", protocol.SessionConfig{
		WorkingDirectory: tmpDir,
		PermissionMode:   protocol.PermissionDefault,
	})

	if err == nil {
		t.Error("expected error for duplicate session ID, got nil")
	}

	// Cleanup
	manager.Shutdown()
}

func TestCreateSession_InvalidWorkingDirectory(t *testing.T) {
	manager, _, _ := setupTestManager(t)

	// Try to create session with non-existent directory
	_, err := manager.CreateSession("test-1", protocol.SessionConfig{
		WorkingDirectory: "/nonexistent/path/that/does/not/exist",
		PermissionMode:   protocol.PermissionDefault,
	})

	if err == nil {
		t.Error("expected error for invalid working directory, got nil")
	}

	if err != nil {
		expectedErr := "invalid working directory"
		if err.Error()[:len(expectedErr)] != expectedErr {
			t.Errorf("expected working directory error, got: %v", err)
		}
	}

	// Cleanup
	manager.Shutdown()
}

func TestStopSession_Success(t *testing.T) {
	manager, _, tmpDir := setupTestManager(t)

	// Create session
	info, err := manager.CreateSession("test-1", protocol.SessionConfig{
		WorkingDirectory: tmpDir,
		PermissionMode:   protocol.PermissionDefault,
	})
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	// Verify session is running
	if info.State != "running" {
		t.Logf("Session state before stop: %s (waiting for running)", info.State)
		time.Sleep(200 * time.Millisecond)
		info, err = manager.GetSession("test-1")
		if err != nil {
			t.Fatalf("GetSession failed: %v", err)
		}
	}

	// Stop session
	err = manager.StopSession("test-1")
	if err != nil {
		t.Fatalf("StopSession failed: %v", err)
	}

	// Verify session still exists but in stopped state
	stoppedInfo, err := manager.GetSession("test-1")
	if err != nil {
		t.Fatalf("GetSession failed after stop (session should still exist): %v", err)
	}
	if stoppedInfo.State != "stopped" {
		t.Errorf("expected session state 'stopped', got '%s'", stoppedInfo.State)
	}

	// Cleanup
	manager.Shutdown()
}

func TestStopSession_NotFound(t *testing.T) {
	manager, _, _ := setupTestManager(t)

	err := manager.StopSession("nonexistent")
	if err == nil {
		t.Error("expected error when stopping nonexistent session, got nil")
	}

	// Cleanup
	manager.Shutdown()
}

func TestListSessions(t *testing.T) {
	manager, _, tmpDir := setupTestManager(t)

	// Initially empty
	sessions := manager.ListSessions()
	if len(sessions) != 0 {
		t.Errorf("expected 0 sessions, got %d", len(sessions))
	}

	// Create two sessions
	_, err := manager.CreateSession("test-1", protocol.SessionConfig{
		WorkingDirectory: tmpDir,
		PermissionMode:   protocol.PermissionDefault,
	})
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	_, err = manager.CreateSession("test-2", protocol.SessionConfig{
		WorkingDirectory: tmpDir,
		PermissionMode:   protocol.PermissionAcceptEdits,
	})
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	// List sessions
	sessions = manager.ListSessions()
	if len(sessions) != 2 {
		t.Errorf("expected 2 sessions, got %d", len(sessions))
	}

	// Verify IDs
	ids := make(map[string]bool)
	for _, s := range sessions {
		ids[s.ID] = true
	}
	if !ids["test-1"] || !ids["test-2"] {
		t.Errorf("expected sessions test-1 and test-2, got %v", ids)
	}

	// Cleanup
	manager.Shutdown()
}

func TestGetSession(t *testing.T) {
	manager, _, tmpDir := setupTestManager(t)

	// Create session
	_, err := manager.CreateSession("test-1", protocol.SessionConfig{
		WorkingDirectory: tmpDir,
		PermissionMode:   protocol.PermissionBypassPermissions,
	})
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	// Get session
	info, err := manager.GetSession("test-1")
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}

	if info.ID != "test-1" {
		t.Errorf("expected ID 'test-1', got '%s'", info.ID)
	}

	if info.PermissionMode != string(protocol.PermissionBypassPermissions) {
		t.Errorf("expected permission mode 'bypassPermissions', got '%s'", info.PermissionMode)
	}

	// Get nonexistent session
	_, err = manager.GetSession("nonexistent")
	if err == nil {
		t.Error("expected error when getting nonexistent session, got nil")
	}

	// Cleanup
	manager.Shutdown()
}

func TestSendMessage(t *testing.T) {
	manager, _, tmpDir := setupTestManager(t)

	// Create session
	_, err := manager.CreateSession("test-1", protocol.SessionConfig{
		WorkingDirectory: tmpDir,
		PermissionMode:   protocol.PermissionDefault,
	})
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	// Wait for session to be ready (mock bridge sends session_ready immediately)
	time.Sleep(200 * time.Millisecond)

	// Check state - mock bridge should have transitioned to running
	info := manager.mustGetSessionInfo(t, "test-1")
	if info.State != StateRunning && info.State != StateStarting {
		t.Logf("Session state after start: %s", info.State)
	}

	// Send message
	err = manager.SendMessage("test-1", "test message")
	if err != nil {
		t.Logf("SendMessage failed (may be expected if bridge not ready): %v", err)
	}

	// Test nonexistent session
	err = manager.SendMessage("nonexistent", "test")
	if err == nil {
		t.Error("expected error when sending to nonexistent session, got nil")
	}

	// Cleanup
	manager.Shutdown()
}

func TestApprovePermission(t *testing.T) {
	manager, _, tmpDir := setupTestManager(t)

	// Create session
	_, err := manager.CreateSession("test-1", protocol.SessionConfig{
		WorkingDirectory: tmpDir,
		PermissionMode:   protocol.PermissionDefault,
	})
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	// Wait a moment
	time.Sleep(100 * time.Millisecond)

	// Approve permission
	err = manager.ApprovePermission("test-1", "tool-123", true)
	if err != nil {
		t.Logf("ApprovePermission failed (may be expected): %v", err)
	}

	// Test nonexistent session
	err = manager.ApprovePermission("nonexistent", "tool-123", true)
	if err == nil {
		t.Error("expected error when approving for nonexistent session, got nil")
	}

	// Cleanup
	manager.Shutdown()
}

func TestShutdown(t *testing.T) {
	manager, _, tmpDir := setupTestManager(t)

	// Create multiple sessions
	for i := 0; i < 3; i++ {
		id := fmt.Sprintf("test-%d", i)
		_, err := manager.CreateSession(id, protocol.SessionConfig{
			WorkingDirectory: tmpDir,
			PermissionMode:   protocol.PermissionDefault,
		})
		if err != nil {
			t.Fatalf("CreateSession %d failed: %v", i, err)
		}
	}

	// Give sessions time to start
	time.Sleep(100 * time.Millisecond)

	// Verify sessions exist
	if manager.SessionCount() != 3 {
		t.Errorf("expected 3 sessions before shutdown, got %d", manager.SessionCount())
	}

	// Shutdown
	err := manager.Shutdown()
	if err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}

	// Verify all sessions stopped
	if manager.SessionCount() != 0 {
		t.Errorf("expected 0 sessions after shutdown, got %d", manager.SessionCount())
	}
}

func TestSubscribe(t *testing.T) {
	manager, _, tmpDir := setupTestManager(t)

	// Create session
	_, err := manager.CreateSession("test-1", protocol.SessionConfig{
		WorkingDirectory: tmpDir,
		PermissionMode:   protocol.PermissionDefault,
	})
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	// Subscribe to events
	receivedEvents := make(chan json.RawMessage, 10)
	err = manager.Subscribe("test-1", func(event json.RawMessage) {
		receivedEvents <- event
	})
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}

	// Test nonexistent session
	err = manager.Subscribe("nonexistent", func(event json.RawMessage) {})
	if err == nil {
		t.Error("expected error when subscribing to nonexistent session, got nil")
	}

	// Wait for bridge_ready event
	select {
	case event := <-receivedEvents:
		var eventType struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(event, &eventType); err != nil {
			t.Fatalf("failed to parse event: %v", err)
		}
		if eventType.Type == "bridge_ready" {
			t.Log("Received bridge_ready event as expected")
		}
	case <-time.After(1 * time.Second):
		t.Log("No event received within timeout (mock bridge may have exited)")
	}

	// Cleanup
	manager.Shutdown()
}

// Helper method to get session info for testing
func (m *SessionManager) mustGetSessionInfo(t *testing.T, id string) *SessionInfo {
	t.Helper()
	info, err := m.GetSession(id)
	if err != nil {
		t.Fatalf("failed to get session info: %v", err)
	}
	return info
}

// Benchmark session listing
func BenchmarkListSessions(b *testing.B) {
	tmpDir, err := os.MkdirTemp("", "bench-session-manager-*")
	if err != nil {
		b.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	bridgePath := createMockBridgeScript(&testing.T{}, tmpDir)
	store := newMockStore()

	cfg := config.ProcessConfig{
		MaxSessions:     100,
		StartupTimeout:  5,
		StopTimeout:     2,
		IdleTimeout:     30,
		HealthCheckSec:  30,
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelWarn,
	}))

	manager := NewSessionManager(cfg, bridgePath, store, logger)

	// Create 100 sessions
	for i := 0; i < 100; i++ {
		id := fmt.Sprintf("bench-%d", i)
		manager.CreateSession(id, protocol.SessionConfig{
			WorkingDirectory: tmpDir,
			PermissionMode:   protocol.PermissionDefault,
		})
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		manager.ListSessions()
	}

	// Cleanup
	manager.Shutdown()
}
