package ports

import (
	"os"
	"testing"
)

func TestKillRejectsInvalidPID(t *testing.T) {
	for _, pid := range []int{0, -1, 1, -100} {
		if err := Kill(pid); err == nil {
			t.Errorf("Kill(%d) debió fallar", pid)
		}
	}
}

func TestKillRejectsSelf(t *testing.T) {
	if err := Kill(os.Getpid()); err == nil {
		t.Error("Kill(yo mismo) debió fallar")
	}
}
