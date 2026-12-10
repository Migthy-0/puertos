//go:build windows

package ports

import (
	"encoding/csv"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// validatePIDOS refuses the Windows system processes that must never be
// signalled and verifies the process still exists.
func validatePIDOS(pid int) error {
	if pid == 0 {
		return fmt.Errorf("el PID 0 es el proceso inactivo del sistema")
	}
	if pid == 4 {
		return fmt.Errorf("el PID 4 es el proceso System de Windows")
	}
	out, err := exec.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/NH", "/FO", "CSV").Output()
	if err != nil {
		return fmt.Errorf("no se pudo comprobar el proceso %d: %w", pid, err)
	}
	if !tasklistHasPID(string(out), pid) {
		return fmt.Errorf("el proceso %d ya no existe", pid)
	}
	return nil
}

// tasklistHasPID reports whether the CSV output of tasklist contains the pid.
func tasklistHasPID(out string, pid int) bool {
	want := strconv.Itoa(pid)
	r := csv.NewReader(strings.NewReader(out))
	r.FieldsPerRecord = -1
	for {
		rec, err := r.Read()
		if err != nil {
			return false
		}
		if len(rec) > 1 && rec[1] == want {
			return true
		}
	}
}

// signalTerm stops the process tree with taskkill and surfaces stderr honestly.
func signalTerm(pid int) error {
	out, err := exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/T").CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("no se pudo matar el proceso %d: %s", pid, msg)
	}
	return nil
}
