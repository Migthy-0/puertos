//go:build linux

package ports

import (
	"fmt"
	"os"
	"syscall"
)

// validatePIDOS checks the OS-specific safety rules for signalling a process:
// it must exist under /proc and belong to the current user.
func validatePIDOS(pid int) error {
	if _, err := os.Stat(fmt.Sprintf("/proc/%d", pid)); err != nil {
		return fmt.Errorf("el proceso %d ya no existe", pid)
	}
	if !ownedByMe(pid) {
		return fmt.Errorf("el proceso %d no es tuyo: no tengo permiso para matarlo", pid)
	}
	return nil
}

// signalTerm sends SIGTERM to the process.
func signalTerm(pid int) error {
	if err := syscall.Kill(pid, syscall.SIGTERM); err != nil {
		return fmt.Errorf("no se pudo matar el proceso %d: %w", pid, err)
	}
	return nil
}
