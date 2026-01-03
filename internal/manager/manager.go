package manager

import (
	"fmt"
	"os"
	"syscall"
	"time"
)

const killGracePeriod = 500 * time.Millisecond

// Kill attempts to gracefully terminate a process, force-killing if needed
func Kill(pid int) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("process %d not found: %w", pid, err)
	}

	// Send SIGTERM for graceful shutdown
	if err := proc.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("failed to send SIGTERM to %d: %w", pid, err)
	}

	// Wait grace period
	time.Sleep(killGracePeriod)

	// Check if still alive
	if isAlive(pid) {
		// Force kill
		if err := proc.Signal(syscall.SIGKILL); err != nil {
			return fmt.Errorf("failed to send SIGKILL to %d: %w", pid, err)
		}
	}

	return nil
}

// ForceKill immediately kills a process with SIGKILL
func ForceKill(pid int) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("process %d not found: %w", pid, err)
	}

	if err := proc.Signal(syscall.SIGKILL); err != nil {
		return fmt.Errorf("failed to send SIGKILL to %d: %w", pid, err)
	}

	return nil
}

// isAlive checks if a process is still running
func isAlive(pid int) bool {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	// Signal 0 checks if process exists without sending actual signal
	err = proc.Signal(syscall.Signal(0))
	return err == nil
}
