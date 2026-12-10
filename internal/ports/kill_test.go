package ports

import (
	"os"
	"os/exec"
	"testing"
)

func TestValidatePIDRejectsInvalid(t *testing.T) {
	for _, pid := range []int{0, -1, 1, -100} {
		if err := validatePID(pid); err == nil {
			t.Errorf("validatePID(%d) debió fallar", pid)
		}
	}
}

func TestValidatePIDRejectsSelf(t *testing.T) {
	if err := validatePID(os.Getpid()); err == nil {
		t.Error("validatePID(yo mismo) debió fallar")
	}
}

func TestValidatePIDRejectsMissing(t *testing.T) {
	// pid_max por defecto en Linux es 4194304; un PID mucho mayor no existe.
	if err := validatePID(999999999); err == nil {
		t.Error("validatePID(999999999) debió fallar por no existir")
	}
}

func TestValidatePIDAcceptsOwnChild(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatalf("no pude lanzar el proceso hijo: %v", err)
	}
	defer func() { _ = cmd.Process.Kill() }()

	if err := validatePID(cmd.Process.Pid); err != nil {
		t.Errorf("validatePID(proceso hijo propio) debió pasar, error: %v", err)
	}
}
