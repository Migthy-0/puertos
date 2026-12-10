package ports

import (
	"fmt"
	"os"
	"path/filepath"
)

// OpenDir opens the directory in the user's file manager. The path is
// validated (absolute, exists, directory) and passed to the platform opener
// as a separate argument, never through a shell.
func OpenDir(path string) error {
	if path == "" || !filepath.IsAbs(path) {
		return fmt.Errorf("la ruta debe ser absoluta")
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("la ruta no existe o no es una carpeta")
	}
	return openWithSystem(path)
}
