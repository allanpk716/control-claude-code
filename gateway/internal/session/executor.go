package session

import (
	"bufio"
	"context"
	"io"
	"log/slog"
	"os/exec"
	"sync"
	"time"

	"github.com/google/uuid"
)

// CommandExecutor manages shell command execution for a session.
type CommandExecutor struct {
	mu       sync.RWMutex
	commands map[string]*runningCommand
	logger   *slog.Logger
	workDir  string
	onOutput func(commandID, output string, isComplete bool, exitCode int)
}

type runningCommand struct {
	id      string
	command string
	ctx     context.Context
	cancel  context.CancelFunc
	cmd     *exec.Cmd
	done    chan struct{}
}

// NewCommandExecutor creates a new command executor.
func NewCommandExecutor(workDir string, logger *slog.Logger, onOutput func(commandID, output string, isComplete bool, exitCode int)) *CommandExecutor {
	return &CommandExecutor{
		commands: make(map[string]*runningCommand),
		logger:   logger.With("component", "command_executor"),
		workDir:  workDir,
		onOutput: onOutput,
	}
}

// Execute runs a shell command and streams output.
// It returns the command ID for tracking.
func (e *CommandExecutor) Execute(commandID string, command string) error {
	ctx, cancel := context.WithCancel(context.Background())

	rc := &runningCommand{
		id:      commandID,
		command: command,
		ctx:     ctx,
		cancel:  cancel,
		done:    make(chan struct{}),
	}

	e.mu.Lock()
	e.commands[commandID] = rc
	e.mu.Unlock()

	// Execute command in shell (use cmd.exe on Windows, sh on Unix)
	rc.cmd = exec.CommandContext(ctx, "cmd", "/c", command)
	rc.cmd.Dir = e.workDir

	// Capture stdout and stderr
	stdout, err := rc.cmd.StdoutPipe()
	if err != nil {
		e.logger.Error("failed to create stdout pipe", "error", err, "commandId", commandID)
		e.cleanup(commandID)
		return err
	}
	stderr, err := rc.cmd.StderrPipe()
	if err != nil {
		e.logger.Error("failed to create stderr pipe", "error", err, "commandId", commandID)
		e.cleanup(commandID)
		return err
	}

	// Start command
	if err := rc.cmd.Start(); err != nil {
		e.logger.Error("failed to start command", "error", err, "commandId", commandID)
		e.cleanup(commandID)
		return err
	}

	// Stream output in goroutine
	go e.streamOutput(commandID, stdout, stderr, rc)

	return nil
}

// ExecuteWithID runs a shell command and streams output.
// It generates a new UUID for the command ID.
func (e *CommandExecutor) ExecuteWithID(command string) string {
	commandID := uuid.New().String()
	if err := e.Execute(commandID, command); err != nil {
		return ""
	}
	return commandID
}

func (e *CommandExecutor) streamOutput(commandID string, stdout, stderr io.Reader, rc *runningCommand) {
	defer close(rc.done)
	defer e.cleanup(commandID)

	// Combine stdout and stderr
	scanner := bufio.NewScanner(io.MultiReader(stdout, stderr))
	for scanner.Scan() {
		select {
		case <-rc.ctx.Done():
			// Command was terminated
			if e.onOutput != nil {
				e.onOutput(commandID, "Command terminated\n", true, -1)
			}
			return
		default:
			line := scanner.Text()
			if e.onOutput != nil {
				e.onOutput(commandID, line+"\n", false, 0)
			}
		}
	}

	// Wait for command to complete
	var exitCode int
	if err := rc.cmd.Wait(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = 1
		}
	}

	// Send completion notification
	if e.onOutput != nil {
		e.onOutput(commandID, "", true, exitCode)
	}
}

// Terminate stops a running command.
func (e *CommandExecutor) Terminate(commandID string) bool {
	e.mu.RLock()
	rc, exists := e.commands[commandID]
	e.mu.RUnlock()

	if !exists {
		return false
	}

	rc.cancel()

	// Wait for command to finish gracefully or kill after timeout
	select {
	case <-rc.done:
		// Command finished gracefully
	case <-time.After(5 * time.Second):
		// Force kill if still running
		if rc.cmd != nil && rc.cmd.Process != nil {
			rc.cmd.Process.Kill()
		}
	}

	return true
}

func (e *CommandExecutor) cleanup(commandID string) {
	e.mu.Lock()
	delete(e.commands, commandID)
	e.mu.Unlock()
}

// GetRunningCommands returns list of running command IDs.
func (e *CommandExecutor) GetRunningCommands() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()

	ids := make([]string, 0, len(e.commands))
	for id := range e.commands {
		ids = append(ids, id)
	}
	return ids
}

// IsRunning checks if a command is currently running.
// If commandID is empty string, returns true if any command is running.
func (e *CommandExecutor) IsRunning(commandID string) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if commandID == "" {
		return len(e.commands) > 0
	}
	_, exists := e.commands[commandID]
	return exists
}

// SetOnOutput sets the output callback function.
func (e *CommandExecutor) SetOnOutput(onOutput func(commandID, output string, isComplete bool, exitCode int)) {
	e.onOutput = onOutput
}
