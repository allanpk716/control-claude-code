//go:build !windows

package process

import (
	"os/exec"
	"syscall"
)

// setProcAttr configures the command to run in its own process group.
// This ensures that when we kill the process group, all child processes
// are also terminated. Setpgid creates a new process group with the
// child as the leader. Pdeathsig ensures the child receives SIGTERM
// if the parent dies unexpectedly.
func setProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid:   true,
		Pdeathsig: syscall.SIGTERM,
	}
}

// killProcessGroup sends SIGTERM to the process group.
// On Unix, killing the negative PGID terminates the entire process group.
func killProcessGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	pgid, err := syscall.Getpgid(cmd.Process.Pid)
	if err != nil {
		return err
	}
	// Kill the entire process group with SIGTERM
	return syscall.Kill(-pgid, syscall.SIGTERM)
}

// forceKillProcessGroup sends SIGKILL to the process group.
// Use this when graceful termination fails.
func forceKillProcessGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	pgid, err := syscall.Getpgid(cmd.Process.Pid)
	if err != nil {
		return err
	}
	// Force kill the entire process group
	return syscall.Kill(-pgid, syscall.SIGKILL)
}

// processHandle is a no-op on Unix (Job Objects are Windows-only).
type processHandle struct{}

// newProcessHandle returns an empty handle (no-op on Unix).
func newProcessHandle() (*processHandle, error) {
	return &processHandle{}, nil
}

// Assign is a no-op on Unix (Job Objects are Windows-only).
func (h *processHandle) Assign(cmd *exec.Cmd) error {
	return nil
}

// Close is a no-op on Unix.
func (h *processHandle) Close() error {
	return nil
}
