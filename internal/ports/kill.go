package ports

import (
	"fmt"
	"os"
)

// Kill validates the PID and asks the OS to terminate the process.
func Kill(pid int) error {
	if pid <= 1 {
		return fmt.Errorf("PID %d no es válido", pid)
	}
	if pid == os.Getpid() {
		return fmt.Errorf("no me voy a matar a mí mismo")
	}
	if err := validatePIDOS(pid); err != nil {
		return err
	}
	return signalTerm(pid)
}
