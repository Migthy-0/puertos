//go:build linux

package ports

import (
	"fmt"
	"os/exec"
)

// openWithSystem opens the directory with xdg-open, passing the path as a
// separate argument so the shell never interprets it.
func openWithSystem(path string) error {
	if err := exec.Command("xdg-open", path).Start(); err != nil {
		return fmt.Errorf("no se pudo abrir la carpeta: %w", err)
	}
	return nil
}
