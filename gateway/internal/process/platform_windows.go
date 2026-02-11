//go:build windows

package process

import (
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// setProcAttr configures the command to create a new process in a way
// that allows it to be assigned to a Job Object.
// We use CREATE_BREAKAWAY_FROM_JOB to allow the process to break away
// from any parent job, then we can assign it to our own Job Object.
func setProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_BREAKAWAY_FROM_JOB | windows.CREATE_NEW_PROCESS_GROUP,
	}
}

// killProcessGroup sends a graceful termination signal.
// On Windows, we rely on the Job Object KILL_ON_JOB_CLOSE behavior.
func killProcessGroup(cmd *exec.Cmd) error {
	// Job Object handles cleanup when handle is closed
	return nil
}

// forceKillProcessGroup forcefully terminates the process.
func forceKillProcessGroup(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	// Try graceful termination first via Process.Kill
	if err := cmd.Process.Kill(); err != nil {
		// Fallback: open process handle and terminate directly
		handle, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
		if err != nil {
			return err
		}
		defer windows.CloseHandle(handle)
		err = windows.TerminateProcess(handle, 1)
		if err != nil {
			return err
		}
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
// Note: This may fail if the process is already in another job object.
// In that case, we log a warning but continue without job object management.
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

	// Try to assign the process to the job object
	// This may fail with ERROR_ACCESS_DENIED if the process is already in a job
	err = windows.AssignProcessToJobObject(h.handle, handle)
	if err != nil {
		// If assignment fails, the process will be managed by normal process termination
		// This is acceptable for most cases
		if err == windows.ERROR_ACCESS_DENIED {
			// Process might already be in a job (e.g., when running under certain services)
			// We'll manage termination manually in forceKillProcessGroup
			return nil
		}
		return err
	}

	return nil
}

// Close closes the Job Object handle.
// Due to KILL_ON_JOB_CLOSE, this will terminate all processes in the job.
func (h *processHandle) Close() error {
	if h.handle == 0 || h.handle == windows.InvalidHandle {
		return nil
	}
	err := windows.CloseHandle(h.handle)
	h.handle = 0
	return err
}
