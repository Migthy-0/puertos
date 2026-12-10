package ports

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// OpenDir opens the directory in the user's file manager via xdg-open.
// The path is validated (absolute, exists, directory) and passed as a
// separate argument, never through a shell.
func OpenDir(path string) error {
	if path == "" || !filepath.IsAbs(path) {
		return fmt.Errorf("la ruta debe ser absoluta")
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("la ruta no existe o no es una carpeta")
	}
	if err := exec.Command("xdg-open", path).Start(); err != nil {
		return fmt.Errorf("no se pudo abrir la carpeta: %w", err)
	}
	return nil
}
