//go:build linux

package ports

import (
	"os/exec"
	"testing"
)

func TestValidatePIDOSRejectsMissing(t *testing.T) {
	// pid_max por defecto en Linux es 4194304; un PID mucho mayor no existe.
	if err := validatePIDOS(999999999); err == nil {
		t.Error("validatePIDOS(999999999) debió fallar por no existir")
	}
}

func TestValidatePIDOSAcceptsOwnChild(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatalf("no pude lanzar el proceso hijo: %v", err)
	}
	defer func() { _ = cmd.Process.Kill() }()

	if err := validatePIDOS(cmd.Process.Pid); err != nil {
		t.Errorf("validatePIDOS(proceso hijo propio) debió pasar, error: %v", err)
	}
}
