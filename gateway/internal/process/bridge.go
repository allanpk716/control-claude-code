package process

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"sync"
	"time"

	"github.com/allanpk716/control-claude-code/gateway/internal/protocol"
)

// BridgeProcess manages a Node.js bridge subprocess.
// It handles starting, communicating with, and stopping the bridge process.
type BridgeProcess struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	stderr io.ReadCloser
	codec  *protocol.Codec
	handle *processHandle

	workDir    string
	bridgePath string
	nodePath   string

	done    chan struct{}
	exitErr error
	mu      sync.RWMutex
	logger  *slog.Logger
}

// BridgeProcessConfig holds configuration for creating a BridgeProcess.
type BridgeProcessConfig struct {
	// BridgePath is the path to the bridge JS entry point.
	// This can be either:
	// - A path extracted from embed.ExtractBridge() (production)
	// - A direct path to sdk-bridge source (development)
	BridgePath string

	// WorkDir is the session working directory passed as cwd to node.
	WorkDir string

	// NodePath is the path to the node executable (default: "node").
	NodePath string

	// Logger is the structured logger for the bridge process.
	Logger *slog.Logger
}

// NewBridgeProcess creates a new BridgeProcess instance.
// The bridge is not started until Start() is called.
func NewBridgeProcess(config BridgeProcessConfig) *BridgeProcess {
	nodePath := config.NodePath
	if nodePath == "" {
		nodePath = "node"
	}

	logger := config.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &BridgeProcess{
		bridgePath: config.BridgePath,
		workDir:    config.WorkDir,
		nodePath:   nodePath,
		done:       make(chan struct{}),
		logger:     logger,
	}
}

// Start starts the bridge process.
// It creates the node subprocess, sets up pipes, and starts the JSON Lines codec.
func (b *BridgeProcess) Start() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.cmd != nil {
		return fmt.Errorf("bridge process already started")
	}

	// Create the command: node <bridgePath>
	b.cmd = exec.Command(b.nodePath, b.bridgePath)
	b.cmd.Dir = b.workDir

	// Set platform-specific process attributes
	setProcAttr(b.cmd)

	// Create stdin/stdout/stderr pipes
	stdin, err := b.cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("create stdin pipe: %w", err)
	}
	b.stdin = stdin

	stdout, err := b.cmd.StdoutPipe()
	if err != nil {
		b.stdin.Close()
		return fmt.Errorf("create stdout pipe: %w", err)
	}
	b.stdout = stdout

	stderr, err := b.cmd.StderrPipe()
	if err != nil {
		b.stdout.Close()
		b.stdin.Close()
		return fmt.Errorf("create stderr pipe: %w", err)
	}
	b.stderr = stderr

	// Create the JSON Lines codec
	b.codec = protocol.NewCodec(b.stdout, b.stdin)

	// Start the command
	if err := b.cmd.Start(); err != nil {
		return fmt.Errorf("start bridge process: %w", err)
	}

	// Create platform-specific process handle (Job Object on Windows)
	b.handle, err = newProcessHandle()
	if err != nil {
		b.cmd.Process.Kill()
		return fmt.Errorf("create process handle: %w", err)
	}

	// Assign the process to the handle (Job Object on Windows)
	if err := b.handle.Assign(b.cmd); err != nil {
		b.handle.Close()
		b.cmd.Process.Kill()
		return fmt.Errorf("assign process to handle: %w", err)
	}

	// Start goroutine to wait for process exit
	go func() {
		b.exitErr = b.cmd.Wait()
		close(b.done)
	}()

	// Start goroutine to log stderr lines
	go b.logStderr()

	b.logger.Info("bridge process started",
		"pid", b.cmd.Process.Pid,
		"bridge_path", b.bridgePath,
		"work_dir", b.workDir)

	return nil
}

// logStderr reads stderr line by line and logs each line as a warning.
func (b *BridgeProcess) logStderr() {
	scanner := bufio.NewScanner(b.stderr)
	for scanner.Scan() {
		b.logger.Warn("bridge stderr", "line", scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		b.logger.Error("stderr scanner error", "error", err)
	}
}

// ReadEvent reads a single JSON-encoded event from the bridge stdout.
// Returns io.EOF when the bridge exits.
func (b *BridgeProcess) ReadEvent() (json.RawMessage, error) {
	b.mu.RLock()
	codec := b.codec
	b.mu.RUnlock()

	if codec == nil {
		return nil, fmt.Errorf("bridge not started")
	}

	return codec.ReadMessage()
}

// WriteCommand writes a command to the bridge stdin.
func (b *BridgeProcess) WriteCommand(cmd any) error {
	b.mu.RLock()
	codec := b.codec
	b.mu.RUnlock()

	if codec == nil {
		return fmt.Errorf("bridge not started")
	}

	return codec.WriteMessage(cmd)
}

// Stop gracefully stops the bridge process.
// It sends a termination signal, waits up to timeout for the process to exit,
// and force-kills if the timeout expires.
func (b *BridgeProcess) Stop(timeout time.Duration) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.cmd == nil || b.cmd.Process == nil {
		return nil // Not started
	}

	b.logger.Info("stopping bridge process", "pid", b.cmd.Process.Pid)

	// Send graceful termination signal
	if err := killProcessGroup(b.cmd); err != nil {
		b.logger.Warn("graceful stop failed", "error", err)
	}

	// Wait for process to exit or timeout
	select {
	case <-b.done:
		// Process exited gracefully
	case <-time.After(timeout):
		// Timeout: force kill
		b.logger.Warn("bridge stop timeout, force killing")
		if err := forceKillProcessGroup(b.cmd); err != nil {
			b.logger.Error("force kill failed", "error", err)
		}
		<-b.done // Wait for exit after force kill
	}

	// Close the process handle (Job Object on Windows)
	if b.handle != nil {
		if err := b.handle.Close(); err != nil {
			b.logger.Warn("close process handle failed", "error", err)
		}
		b.handle = nil
	}

	// Close pipes
	if b.stdin != nil {
		b.stdin.Close()
		b.stdin = nil
	}
	if b.stdout != nil {
		b.stdout.Close()
		b.stdout = nil
	}
	if b.stderr != nil {
		b.stderr.Close()
		b.stderr = nil
	}

	b.cmd = nil
	b.codec = nil

	b.logger.Info("bridge process stopped")

	return b.exitErr
}

// Wait blocks until the bridge process exits.
// Returns the exit error if any.
func (b *BridgeProcess) Wait() error {
	<-b.done
	return b.exitErr
}

// Done returns a channel that closes when the bridge process exits.
func (b *BridgeProcess) Done() <-chan struct{} {
	return b.done
}

// Pid returns the process ID of the bridge process.
// Returns 0 if the process is not started.
func (b *BridgeProcess) Pid() int {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if b.cmd != nil && b.cmd.Process != nil {
		return b.cmd.Process.Pid
	}
	return 0
}

// IsRunning returns true if the bridge process is currently running.
func (b *BridgeProcess) IsRunning() bool {
	select {
	case <-b.done:
		return false
	default:
		return b.Pid() > 0
	}
}

// SendCreateSession sends a create_session command to the bridge.
func (b *BridgeProcess) SendCreateSession(cmd protocol.CreateSessionCmd) error {
	return b.WriteCommand(protocol.BridgeCommand{
		Type:    protocol.CommandCreateSession,
		Payload: mustMarshalJSON(cmd),
	})
}

// SendSendMessage sends a send_message command to the bridge.
func (b *BridgeProcess) SendSendMessage(cmd protocol.SendMessageCmd) error {
	return b.WriteCommand(protocol.BridgeCommand{
		Type:    protocol.CommandSendMessage,
		Payload: mustMarshalJSON(cmd),
	})
}

// SendStopSession sends a stop_session command to the bridge.
func (b *BridgeProcess) SendStopSession(cmd protocol.StopSessionCmd) error {
	return b.WriteCommand(protocol.BridgeCommand{
		Type:    protocol.CommandStopSession,
		Payload: mustMarshalJSON(cmd),
	})
}

// SendAbort sends an abort command to the bridge.
func (b *BridgeProcess) SendAbort(cmd protocol.AbortCmd) error {
	return b.WriteCommand(protocol.BridgeCommand{
		Type:    protocol.CommandAbort,
		Payload: mustMarshalJSON(cmd),
	})
}

// SendApprovePermission sends an approve_permission command to the bridge.
func (b *BridgeProcess) SendApprovePermission(cmd protocol.ApprovePermissionCmd) error {
	return b.WriteCommand(protocol.BridgeCommand{
		Type:    protocol.CommandApprovePermission,
		Payload: mustMarshalJSON(cmd),
	})
}

// SendSetPermissionMode sends a set_permission_mode command to the bridge.
func (b *BridgeProcess) SendSetPermissionMode(cmd protocol.SetPermissionModeCmd) error {
	return b.WriteCommand(protocol.BridgeCommand{
		Type:    protocol.CommandSetPermissionMode,
		Payload: mustMarshalJSON(cmd),
	})
}

// SendAnswerQuestion sends an answer_question command to the bridge.
func (b *BridgeProcess) SendAnswerQuestion(cmd protocol.AnswerQuestionCmd) error {
	return b.WriteCommand(protocol.BridgeCommand{
		Type:    protocol.CommandAnswerQuestion,
		Payload: mustMarshalJSON(cmd),
	})
}

// mustMarshalJSON marshals a value to JSON, panicking on error.
func mustMarshalJSON(v any) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("marshal error: %v", err))
	}
	return data
}

// StopContext stops the bridge process with context support.
// It respects context cancellation and timeout.
func (b *BridgeProcess) StopContext(ctx context.Context) error {
	b.mu.Lock()
	if b.cmd == nil || b.cmd.Process == nil {
		b.mu.Unlock()
		return nil
	}
	b.mu.Unlock()

	// Send graceful termination signal
	b.mu.RLock()
	if b.cmd != nil {
		killProcessGroup(b.cmd)
	}
	b.mu.RUnlock()

	// Wait for process to exit or context cancellation
	select {
	case <-b.done:
		// Process exited gracefully
	case <-ctx.Done():
		// Context cancelled: force kill
		b.mu.RLock()
		b.logger.Warn("bridge stop context cancelled, force killing")
		if b.cmd != nil {
			forceKillProcessGroup(b.cmd)
		}
		b.mu.RUnlock()
		<-b.done
	}

	// Close the process handle
	b.mu.Lock()
	if b.handle != nil {
		b.handle.Close()
		b.handle = nil
	}
	b.mu.Unlock()

	return b.exitErr
}
