//go:build windows

package ports

import (
	"fmt"
	"os/exec"
)

// openWithSystem opens the directory with Explorer. The exit code is ignored:
// Explorer may return non-zero even after opening the folder successfully.
func openWithSystem(path string) error {
	if err := exec.Command("explorer", path).Start(); err != nil {
		return fmt.Errorf("no se pudo abrir la carpeta: %w", err)
	}
	return nil
}
