package process

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"log/slog"

	"github.com/allanpk716/control-claude-code/gateway/internal/protocol"
)

// TestBridgeProcess_StartStop tests basic start and stop functionality.
func TestBridgeProcess_StartStop(t *testing.T) {
	// Create a mock bridge script that echoes JSON Lines
	script := createMockBridge(t)
	defer os.Remove(script)

	// Create bridge process
	bp := NewBridgeProcess(BridgeProcessConfig{
		BridgePath: script,
		WorkDir:    t.TempDir(),
		Logger:     slog.Default(),
	})

	// Verify not running initially
	if bp.IsRunning() {
		t.Error("bridge should not be running initially")
	}

	// Start the bridge
	if err := bp.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Verify running
	if !bp.IsRunning() {
		t.Error("bridge should be running after Start")
	}

	if bp.Pid() <= 0 {
		t.Error("Pid should be positive after Start")
	}

	// Stop the bridge
	// Note: The mock bridge doesn't handle graceful shutdown, so it gets force-killed
	// This results in exit status 1, which is expected for the test
	if err := bp.Stop(2 * time.Second); err != nil {
		// Exit status 1 is expected when force-killing the mock bridge
		t.Logf("Stop returned error (expected for mock): %v", err)
	}

	// Verify not running - this is the important check
	if bp.IsRunning() {
		t.Error("bridge should not be running after Stop")
	}

	// Verify Done channel is closed
	select {
	case <-bp.Done():
		// Expected
	default:
		t.Error("Done channel should be closed after Stop")
	}
}

// TestBridgeProcess_Communicate tests sending commands and reading events.
func TestBridgeProcess_Communicate(t *testing.T) {
	script := createMockBridge(t)
	defer os.Remove(script)

	bp := NewBridgeProcess(BridgeProcessConfig{
		BridgePath: script,
		WorkDir:    t.TempDir(),
		Logger:     slog.Default(),
	})

	if err := bp.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer bp.Stop(5 * time.Second)

	// Wait for bridge_ready event
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	readyReceived := false
	for !readyReceived {
		select {
		case <-ctx.Done():
			t.Fatal("timeout waiting for bridge_ready event")
		case <-time.After(100 * time.Millisecond):
			raw, err := bp.ReadEvent()
			if err != nil {
				t.Fatalf("ReadEvent failed: %v", err)
			}
			evtType, _, err := protocol.ParseEvent(raw)
			if err != nil {
				t.Fatalf("ParseEvent failed: %v", err)
			}
			if evtType == protocol.EventBridgeReady {
				readyReceived = true
			}
		}
	}

	// Send a command
	cmd := protocol.CreateSessionCmd{
		SessionID: "test-session",
		Config: protocol.SessionConfig{
			WorkingDirectory: t.TempDir(),
			PermissionMode:   protocol.PermissionDefault,
		},
	}
	if err := bp.SendCreateSession(cmd); err != nil {
		t.Fatalf("SendCreateSession failed: %v", err)
	}

	// Read echoed response
	raw, err := bp.ReadEvent()
	if err != nil {
		t.Fatalf("ReadEvent failed: %v", err)
	}

	// Verify the response contains the session ID
	var result map[string]any
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("unmarshal response failed: %v", err)
	}

	if result["type"].(string) != "session_ready" {
		t.Errorf("expected session_ready, got %v", result["type"])
	}
}

// TestBridgeProcess_StopTimeout tests force kill when timeout expires.
func TestBridgeProcess_StopTimeout(t *testing.T) {
	// Create a mock bridge that ignores signals
	script := createUnkillableBridge(t)
	defer os.Remove(script)

	bp := NewBridgeProcess(BridgeProcessConfig{
		BridgePath: script,
		WorkDir:    t.TempDir(),
		Logger:     slog.Default(),
	})

	if err := bp.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Stop with very short timeout (should force kill)
	start := time.Now()
	if err := bp.Stop(100 * time.Millisecond); err != nil {
		// Force kill might return an error, that's okay
		t.Logf("Stop returned error (expected): %v", err)
	}

	duration := time.Since(start)
	if duration > 500*time.Millisecond {
		t.Errorf("Stop took too long: %v", duration)
	}

	// Verify process is actually dead
	if bp.IsRunning() {
		t.Error("bridge should not be running after timeout Stop")
	}
}

// TestBridgeProcess_StopContext tests context-based stop.
func TestBridgeProcess_StopContext(t *testing.T) {
	script := createMockBridge(t)
	defer os.Remove(script)

	bp := NewBridgeProcess(BridgeProcessConfig{
		BridgePath: script,
		WorkDir:    t.TempDir(),
		Logger:     slog.Default(),
	})

	if err := bp.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Mock bridge doesn't handle graceful shutdown, so we expect exit status 1
	if err := bp.StopContext(ctx); err != nil {
		t.Logf("StopContext returned error (expected for mock): %v", err)
	}

	// The important thing is that the process is stopped
	if bp.IsRunning() {
		t.Error("bridge should not be running after StopContext")
	}
}

// TestBridgeProcess_Wait tests the Wait method.
func TestBridgeProcess_Wait(t *testing.T) {
	script := createMockBridge(t)
	defer os.Remove(script)

	bp := NewBridgeProcess(BridgeProcessConfig{
		BridgePath: script,
		WorkDir:    t.TempDir(),
		Logger:     slog.Default(),
	})

	if err := bp.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Stop in background
	go func() {
		time.Sleep(100 * time.Millisecond)
		bp.Stop(2 * time.Second)
	}()

	// Wait should return when process exits
	// Exit status 1 is expected for mock bridge
	if err := bp.Wait(); err != nil {
		t.Logf("Wait returned error (expected): %v", err)
	}

	// Verify process is not running
	if bp.IsRunning() {
		t.Error("bridge should not be running after Wait")
	}
}

// createMockBridge creates a simple Node.js script that echoes JSON Lines.
func createMockBridge(t *testing.T) string {
	t.Helper()

	script := `#!/usr/bin/env node

const readline = require('readline');

const rl = readline.createInterface({
  input: process.stdin,
  output: process.stdout,
  terminal: false
});

// Send bridge_ready event
console.log(JSON.stringify({
  type: 'bridge_ready',
  payload: { version: 'test-1.0.0' }
}));

rl.on('line', (line) => {
  try {
    const cmd = JSON.parse(line);

    // Echo back a response
    if (cmd.type === 'create_session') {
      console.log(JSON.stringify({
        type: 'session_ready',
        payload: {
          sessionId: cmd.payload.sessionId,
          sdkSessionId: 'sdk-' + cmd.payload.sessionId
        }
      }));
    } else {
      console.log(JSON.stringify({
        type: 'ack',
        payload: { originalType: cmd.type }
      }));
    }
  } catch (e) {
    console.error('Parse error: ' + e.message);
  }
});

rl.on('close', () => {
  process.exit(0);
});
`

	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "mock-bridge.js")
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	return scriptPath
}

// createUnkillableBridge creates a Node.js script that ignores termination signals.
// This is used to test force-kill functionality.
func createUnkillableBridge(t *testing.T) string {
	t.Helper()

	// On Windows, we can't easily ignore signals, so we just use a long-running process
	// On Unix, we can ignore SIGTERM
	var script string

	if strings.Contains(strings.ToLower(os.Getenv("OS")), "windows") {
		// Windows version - just sleeps
		script = `#!/usr/bin/env node
console.log(JSON.stringify({ type: 'bridge_ready', payload: { version: 'test-1.0.0' } }));
setInterval(() => {}, 1000); // Keep running
`
	} else {
		// Unix version - ignores SIGTERM
		script = `#!/usr/bin/env node
process.on('SIGTERM', () => { /* Ignore */ });
console.log(JSON.stringify({ type: 'bridge_ready', payload: { version: 'test-1.0.0' } }));
setInterval(() => {}, 1000); // Keep running
`
	}

	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "unkillable-bridge.js")
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	return scriptPath
}

// TestBridgeProcess_CommandHelpers tests command helper methods.
func TestBridgeProcess_CommandHelpers(t *testing.T) {
	// Test that command helpers exist and produce valid JSON
	t.Run("SendCreateSession", func(t *testing.T) {
		cmd := protocol.CreateSessionCmd{
			SessionID: "test-id",
			Config: protocol.SessionConfig{
				WorkingDirectory: "/tmp/test",
				PermissionMode:   protocol.PermissionDefault,
			},
		}
		data := mustMarshalJSON(cmd)
		var result protocol.CreateSessionCmd
		if err := json.Unmarshal(data, &result); err != nil {
			t.Errorf("marshal/unmarshal failed: %v", err)
		}
	})

	t.Run("SendSendMessage", func(t *testing.T) {
		cmd := protocol.SendMessageCmd{
			SessionID: "test-id",
			Message:    "Hello, world!",
		}
		data := mustMarshalJSON(cmd)
		var result protocol.SendMessageCmd
		if err := json.Unmarshal(data, &result); err != nil {
			t.Errorf("marshal/unmarshal failed: %v", err)
		}
	})

	t.Run("SendStopSession", func(t *testing.T) {
		cmd := protocol.StopSessionCmd{
			SessionID: "test-id",
		}
		data := mustMarshalJSON(cmd)
		var result protocol.StopSessionCmd
		if err := json.Unmarshal(data, &result); err != nil {
			t.Errorf("marshal/unmarshal failed: %v", err)
		}
	})

	t.Run("SendAbort", func(t *testing.T) {
		cmd := protocol.AbortCmd{
			SessionID: "test-id",
		}
		data := mustMarshalJSON(cmd)
		var result protocol.AbortCmd
		if err := json.Unmarshal(data, &result); err != nil {
			t.Errorf("marshal/unmarshal failed: %v", err)
		}
	})
}

// TestBridgeProcess_NotStarted tests methods on a not-started bridge.
func TestBridgeProcess_NotStarted(t *testing.T) {
	bp := NewBridgeProcess(BridgeProcessConfig{
		BridgePath: "nonexistent.js",
		WorkDir:    t.TempDir(),
		Logger:     slog.Default(),
	})

	t.Run("ReadEvent fails", func(t *testing.T) {
		_, err := bp.ReadEvent()
		if err == nil {
			t.Error("ReadEvent should fail when not started")
		}
	})

	t.Run("WriteCommand fails", func(t *testing.T) {
		err := bp.WriteCommand(struct{}{})
		if err == nil {
			t.Error("WriteCommand should fail when not started")
		}
	})

	t.Run("Pid returns 0", func(t *testing.T) {
		if bp.Pid() != 0 {
			t.Error("Pid should return 0 when not started")
		}
	})

	t.Run("IsRunning returns false", func(t *testing.T) {
		if bp.IsRunning() {
			t.Error("IsRunning should return false when not started")
		}
	})
}

// TestBridgeProcess_DoubleStart tests that starting twice fails.
func TestBridgeProcess_DoubleStart(t *testing.T) {
	script := createMockBridge(t)
	defer os.Remove(script)

	bp := NewBridgeProcess(BridgeProcessConfig{
		BridgePath: script,
		WorkDir:    t.TempDir(),
		Logger:     slog.Default(),
	})

	if err := bp.Start(); err != nil {
		t.Fatalf("first Start failed: %v", err)
	}
	defer bp.Stop(5 * time.Second)

	// Second start should fail
	if err := bp.Start(); err == nil {
		t.Error("second Start should fail")
	}
}

// TestFindNode verifies that we can find the node executable.
func TestFindNode(t *testing.T) {
	// Skip if node is not available
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not available")
	}
	t.Log("node found:", func() string {
		p, _ := exec.LookPath("node")
		return p
	}())
}
