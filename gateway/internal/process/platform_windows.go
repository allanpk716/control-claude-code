//go:build windows

package process

import (
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// setProcAttr configures the command to create a new process group.
// This is required for the Job Object to properly manage the process.
func setProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_NEW_PROCESS_GROUP,
	}
}

// killProcessGroup sends a graceful termination signal.
// On Windows, this uses the Job Object's KILL_ON_JOB_CLOSE behavior
// which will terminate all processes in the job when the job handle is closed.
func killProcessGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	// Send Ctrl+Break event or try to terminate gracefully
	// For simplicity, we use TerminateProcess which is the Windows equivalent of SIGKILL
	// The graceful shutdown will be handled by the Job Object closing
	return windows.TerminateProcess(windows.Handle(cmd.Process.Pid), 0)
}

// forceKillProcessGroup forcefully terminates the process.
func forceKillProcessGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	if err := cmd.Process.Kill(); err != nil {
		return windows.TerminateProcess(windows.Handle(cmd.Process.Pid), 0)
	}
	return nil
}

// processHandle wraps a Windows Job Object.
type processHandle struct {
	handle windows.Handle
}

// newProcessHandle creates a new Job Object configured to kill all
// processes when the job handle is closed (KILL_ON_JOB_CLOSE).
// This prevents orphaned child processes when the parent dies.
func newProcessHandle() (*processHandle, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, err
	}

	h := &processHandle{handle: job}

	// Configure the job object to kill all processes when the last handle is closed
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
		},
	}

	_, err = windows.SetInformationJobObject(
		job,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	)

	if err != nil {
		h.Close()
		return nil, err
	}

	return h, nil
}

// Assign adds the process to the Job Object.
func (h *processHandle) Assign(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}

	// Open a handle to the process with PROCESS_SET_QUOTA and PROCESS_TERMINATE access
	handle, err := windows.OpenProcess(
		windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE,
		false,
		uint32(cmd.Process.Pid),
	)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(handle)

	// Assign the process to the job object
	return windows.AssignProcessToJobObject(h.handle, handle)
}

// Close closes the Job Object handle, which will terminate all
// processes in the job due to KILL_ON_JOB_CLOSE.
func (h *processHandle) Close() error {
	if h.handle == 0 {
		return nil
	}
	return windows.CloseHandle(h.handle)
}
