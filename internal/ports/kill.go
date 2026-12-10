package ports

import (
	"fmt"
	"os"
	"syscall"
)

// validatePID checks that pid is a safe target to signal.
func validatePID(pid int) error {
	if pid <= 1 {
		return fmt.Errorf("PID %d no es válido", pid)
	}
	if pid == os.Getpid() {
		return fmt.Errorf("no me voy a matar a mí mismo")
	}
	if _, err := os.Stat(fmt.Sprintf("/proc/%d", pid)); err != nil {
		return fmt.Errorf("el proceso %d ya no existe", pid)
	}
	if !ownedByMe(pid) {
		return fmt.Errorf("el proceso %d no es tuyo: no tengo permiso para matarlo", pid)
	}
	return nil
}

// Kill validates the PID and sends SIGTERM to the process.
func Kill(pid int) error {
	if err := validatePID(pid); err != nil {
		return err
	}
	if err := syscall.Kill(pid, syscall.SIGTERM); err != nil {
		return fmt.Errorf("no se pudo matar el proceso %d: %w", pid, err)
	}
	return nil
}
