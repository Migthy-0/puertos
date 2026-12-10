package server

import (
	"embed"
	"io/fs"
	"net/http"
)

// webDist holds the Astro build embedded into the binary.
//
//go:embed all:dist
var webDist embed.FS

// staticHandler serves the embedded frontend build.
func (s *Server) staticHandler() http.Handler {
	sub, err := fs.Sub(webDist, "dist")
	if err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "frontend no compilado: ejecuta `pnpm --dir web build`", http.StatusServiceUnavailable)
		})
	}
	return http.FileServerFS(sub)
}
