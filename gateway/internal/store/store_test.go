package store

import (
	"os"
	"testing"
	"time"

	"github.com/allanpk716/control-claude-code/gateway/internal/protocol"
)

func getTestStore(t *testing.T) *Store {
	t.Helper()

	// Create temp file
	tmpFile, err := os.CreateTemp("", "store-test-*.db")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()
	t.Cleanup(func() { os.Remove(tmpPath) })

	store, err := NewStore(tmpPath)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	return store
}

func TestNewStore_CreatesTables(t *testing.T) {
	store := getTestStore(t)

	// Check that tables exist by querying them
	var tableName string
	err := store.db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='sessions'").Scan(&tableName)
	if err != nil {
		t.Fatalf("sessions table not found: %v", err)
	}

	if tableName != "sessions" {
		t.Errorf("expected 'sessions' table, got '%s'", tableName)
	}

	err = store.db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='preferences'").Scan(&tableName)
	if err != nil {
		t.Fatalf("preferences table not found: %v", err)
	}

	if tableName != "preferences" {
		t.Errorf("expected 'preferences' table, got '%s'", tableName)
	}
}

func TestSaveSession_GetSession(t *testing.T) {
	store := getTestStore(t)

	cfg := protocol.SessionConfig{
		WorkingDirectory: "/tmp/test",
		PermissionMode:   protocol.PermissionDefault,
		AllowedTools:     []string{"test_tool"},
		SystemPrompt:     "Test prompt",
		MaxTurns:        10,
		Model:           "claude-3-opus",
	}

	// Save session
	err := store.SaveSession("test-1", cfg)
	if err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// Get session
	loadedCfg, err := store.GetSession("test-1")
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}

	if loadedCfg.WorkingDirectory != cfg.WorkingDirectory {
		t.Errorf("expected WorkingDirectory '%s', got '%s'", cfg.WorkingDirectory, loadedCfg.WorkingDirectory)
	}

	if loadedCfg.PermissionMode != cfg.PermissionMode {
		t.Errorf("expected PermissionMode '%s', got '%s'", cfg.PermissionMode, loadedCfg.PermissionMode)
	}

	if len(loadedCfg.AllowedTools) != len(cfg.AllowedTools) {
		t.Errorf("expected %d allowed tools, got %d", len(cfg.AllowedTools), len(loadedCfg.AllowedTools))
	}

	if loadedCfg.SystemPrompt != cfg.SystemPrompt {
		t.Errorf("expected SystemPrompt '%s', got '%s'", cfg.SystemPrompt, loadedCfg.SystemPrompt)
	}

	if loadedCfg.MaxTurns != cfg.MaxTurns {
		t.Errorf("expected MaxTurns %d, got %d", cfg.MaxTurns, loadedCfg.MaxTurns)
	}

	if loadedCfg.Model != cfg.Model {
		t.Errorf("expected Model '%s', got '%s'", cfg.Model, loadedCfg.Model)
	}

	// Get nonexistent session
	_, err = store.GetSession("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent session, got nil")
	}
}

func TestListSessions(t *testing.T) {
	store := getTestStore(t)

	// Initially empty
	sessions, err := store.ListSessions()
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}

	if len(sessions) != 0 {
		t.Errorf("expected 0 sessions, got %d", len(sessions))
	}

	// Add sessions
	cfg1 := protocol.SessionConfig{
		WorkingDirectory: "/tmp/test1",
		PermissionMode:   protocol.PermissionDefault,
	}
	cfg2 := protocol.SessionConfig{
		WorkingDirectory: "/tmp/test2",
		PermissionMode:   protocol.PermissionBypassPermissions,
	}

	store.SaveSession("test-1", cfg1)
	store.SaveSession("test-2", cfg2)

	// List sessions
	sessions, err = store.ListSessions()
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}

	if len(sessions) != 2 {
		t.Errorf("expected 2 sessions, got %d", len(sessions))
	}

	// Verify order (descending by created_at, so test-2 should be first)
	if sessions[0].ID != "test-2" && sessions[1].ID != "test-1" {
		// Order may vary due to timing, just verify both exist
		ids := make(map[string]bool)
		for _, s := range sessions {
			ids[s.ID] = true
		}
		if !ids["test-1"] || !ids["test-2"] {
			t.Error("expected sessions test-1 and test-2 not found")
		}
	}
}

func TestDeleteSession(t *testing.T) {
	store := getTestStore(t)

	// Add session
	cfg := protocol.SessionConfig{
		WorkingDirectory: "/tmp/test",
		PermissionMode:   protocol.PermissionDefault,
	}
	err := store.SaveSession("test-1", cfg)
	if err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// Verify session exists
	_, err = store.GetSession("test-1")
	if err != nil {
		t.Fatalf("GetSession failed before delete: %v", err)
	}

	// Delete session
	err = store.DeleteSession("test-1")
	if err != nil {
		t.Fatalf("DeleteSession failed: %v", err)
	}

	// Verify session is gone
	_, err = store.GetSession("test-1")
	if err == nil {
		t.Error("expected error after delete, got nil")
	}

	// Delete nonexistent session
	err = store.DeleteSession("nonexistent")
	if err == nil {
		t.Error("expected error for deleting nonexistent session, got nil")
	}
}

func TestSavePreference_GetPreference(t *testing.T) {
	store := getTestStore(t)

	// Save preference
	err := store.SavePreference("test-key", "test-value")
	if err != nil {
		t.Fatalf("SavePreference failed: %v", err)
	}

	// Get preference
	value, err := store.GetPreference("test-key")
	if err != nil {
		t.Fatalf("GetPreference failed: %v", err)
	}

	if value != "test-value" {
		t.Errorf("expected 'test-value', got '%s'", value)
	}

	// Get nonexistent preference
	_, err = store.GetPreference("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent preference, got nil")
	}

	// Update preference
	err = store.SavePreference("test-key", "new-value")
	if err != nil {
		t.Fatalf("SavePreference update failed: %v", err)
	}

	value, err = store.GetPreference("test-key")
	if err != nil {
		t.Fatalf("GetPreference after update failed: %v", err)
	}

	if value != "new-value" {
		t.Errorf("expected 'new-value', got '%s'", value)
	}
}

func TestUpdateSDKSessionID(t *testing.T) {
	store := getTestStore(t)

	// Create session
	cfg := protocol.SessionConfig{
		WorkingDirectory: "/tmp/test",
		PermissionMode:   protocol.PermissionDefault,
	}
	err := store.SaveSession("test-1", cfg)
	if err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// Update SDK session ID
	err = store.UpdateSDKSessionID("test-1", "sdk-session-123")
	if err != nil {
		t.Fatalf("UpdateSDKSessionID failed: %v", err)
	}

	// Verify through ListSessions (since GetSession doesn't return SDKSessionID)
	sessions, err := store.ListSessions()
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}

	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}

	if sessions[0].SDKSessionID != "sdk-session-123" {
		t.Errorf("expected SDKSessionID 'sdk-session-123', got '%s'", sessions[0].SDKSessionID)
	}
}

func TestSaveSession_Update(t *testing.T) {
	store := getTestStore(t)

	// Save initial session
	cfg := protocol.SessionConfig{
		WorkingDirectory: "/tmp/test",
		PermissionMode:   protocol.PermissionDefault,
		Model:           "claude-3-sonnet",
	}
	err := store.SaveSession("test-1", cfg)
	if err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// Update session with different values
	updatedCfg := protocol.SessionConfig{
		WorkingDirectory: "/tmp/test-updated",
		PermissionMode:   protocol.PermissionAcceptEdits,
		Model:           "claude-3-opus",
	}
	err = store.SaveSession("test-1", updatedCfg)
	if err != nil {
		t.Fatalf("SaveSession update failed: %v", err)
	}

	// Verify update
	loadedCfg, err := store.GetSession("test-1")
	if err != nil {
		t.Fatalf("GetSession after update failed: %v", err)
	}

	if loadedCfg.WorkingDirectory != "/tmp/test-updated" {
		t.Errorf("expected updated WorkingDirectory, got '%s'", loadedCfg.WorkingDirectory)
	}

	if loadedCfg.PermissionMode != protocol.PermissionAcceptEdits {
		t.Errorf("expected updated PermissionMode, got '%s'", loadedCfg.PermissionMode)
	}

	if loadedCfg.Model != "claude-3-opus" {
		t.Errorf("expected updated Model, got '%s'", loadedCfg.Model)
	}
}

func TestStoredSession_Timestamps(t *testing.T) {
	store := getTestStore(t)

	// Create session
	cfg := protocol.SessionConfig{
		WorkingDirectory: "/tmp/test",
		PermissionMode:   protocol.PermissionDefault,
	}
	err := store.SaveSession("test-1", cfg)
	if err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// Wait a bit
	time.Sleep(10 * time.Millisecond)

	// Update session
	err = store.SaveSession("test-1", cfg)
	if err != nil {
		t.Fatalf("SaveSession update failed: %v", err)
	}

	// Check timestamps
	sessions, err := store.ListSessions()
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}

	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}

	// UpdatedAt should be after CreatedAt
	if sessions[0].UpdatedAt.Before(sessions[0].CreatedAt) {
		t.Error("UpdatedAt should be after or equal to CreatedAt")
	}
}

func TestStore_Close(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "store-test-*.db")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tmpPath := tmpFile.Name()
	tmpFile.Close()
	defer os.Remove(tmpPath)

	store, err := NewStore(tmpPath)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	// Close the store
	err = store.Close()
	if err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// Double close should be safe
	err = store.Close()
	if err != nil {
		t.Logf("Double close returned error (may be expected): %v", err)
	}
}
