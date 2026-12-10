// Package server exposes the HTTP endpoints of the app.
package server

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"openports/internal/ports"
)

// Server holds the HTTP routes.
type Server struct {
	mux *http.ServeMux
}

// New builds the server with all its routes.
func New() *Server {
	s := &Server{mux: http.NewServeMux()}
	s.mux.HandleFunc("GET /api/ports", s.handlePorts)
	s.mux.HandleFunc("POST /api/kill", s.handleKill)
	s.mux.HandleFunc("POST /api/open", s.handleOpen)
	s.mux.Handle("GET /", s.staticHandler())
	return s
}

// ServeHTTP makes Server usable with http.ListenAndServe.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) handlePorts(w http.ResponseWriter, r *http.Request) {
	list, err := ports.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

type killRequest struct {
	PID int `json:"pid"`
}

func (s *Server) handleKill(w http.ResponseWriter, r *http.Request) {
	var req killRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "cuerpo inválido: manda {\"pid\": 1234}")
		return
	}
	if err := ports.Kill(req.PID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "pid": req.PID})
}

type openRequest struct {
	Path string `json:"path"`
}

func (s *Server) handleOpen(w http.ResponseWriter, r *http.Request) {
	var req openRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "cuerpo inválido: manda {\"path\": \"/ruta\"}")
		return
	}
	path := strings.TrimSpace(req.Path)
	if path == "" || !filepath.IsAbs(path) {
		writeError(w, http.StatusBadRequest, "la ruta debe ser absoluta")
		return
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		writeError(w, http.StatusBadRequest, "la ruta no existe o no es una carpeta")
		return
	}
	// xdg-open recibe la ruta como argumento separado, nunca por shell.
	if err := exec.Command("xdg-open", path).Start(); err != nil {
		writeError(w, http.StatusInternalServerError, "no se pudo abrir la carpeta: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": path})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
