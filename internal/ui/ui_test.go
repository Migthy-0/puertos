package ui

import (
	"strings"
	"testing"
	"time"

	"openports/internal/ports"
)

func sample() []ports.Port {
	return []ports.Port{
		{Port: 4321, Protocol: "tcp", PID: 10, Process: "node", Cwd: "/home/migthy/proyectos/blog", IsDev: true, IsMine: true},
		{Port: 1433, Protocol: "tcp", PID: 20, Process: "pasta", Cwd: "/home/migthy/.local/share/containers", IsDev: true, IsMine: true},
		{Port: 22, Protocol: "tcp", PID: 30, Process: "sshd", Cwd: "/usr/lib", IsDev: false, IsMine: false},
	}
}

func TestVisibleFiltersByQuery(t *testing.T) {
	m := New()
	m.all = sample()

	m.filter.SetValue("4321")
	if got := m.visible(); len(got) != 1 || got[0].Port != 4321 {
		t.Fatalf("filtro por puerto: esperaba solo 4321, obtuve %+v", got)
	}

	m.filter.SetValue("pasta")
	if got := m.visible(); len(got) != 1 || got[0].Process != "pasta" {
		t.Fatalf("filtro por proceso: esperaba solo pasta, obtuve %+v", got)
	}

	m.filter.SetValue("blog")
	if got := m.visible(); len(got) != 1 || got[0].Port != 4321 {
		t.Fatalf("filtro por carpeta: esperaba solo 4321, obtuve %+v", got)
	}
}

func TestVisibleDevOnly(t *testing.T) {
	m := New()
	m.all = sample()
	m.devOnly = true
	got := m.visible()
	if len(got) != 2 {
		t.Fatalf("devOnly: esperaba 2, obtuve %d", len(got))
	}
	for _, p := range got {
		if !p.IsDev {
			t.Errorf("devOnly incluyó un puerto no-dev: %+v", p)
		}
	}
}

func TestViewRenders(t *testing.T) {
	m := New()
	m.all = sample()
	m.lastRefresh = time.Now()

	out := m.View()
	for _, want := range []string{"4321", "node", "sshd", "dev", "último refresco"} {
		if !strings.Contains(out, want) {
			t.Errorf("View() no contiene %q", want)
		}
	}

	m.screen = viewConfirm
	m.confirmPort = sample()[0]
	confirm := m.View()
	if !strings.Contains(confirm, "¿Matar este proceso?") {
		t.Error("confirmView() no muestra el título")
	}
	if !strings.Contains(confirm, "node") {
		t.Error("confirmView() no muestra el proceso")
	}
}
