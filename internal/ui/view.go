package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"openports/internal/ports"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("141"))
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	helpStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	selStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("255")).Background(lipgloss.Color("57"))
	devStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)
	portStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("141")).Bold(true)
	warnStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	dangerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Bold(true)
	groupStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("99")).Bold(true)
)

func (m Model) View() string {
	if m.screen == viewConfirm {
		return m.confirmView()
	}

	var b strings.Builder
	b.WriteString(titleStyle.Render(" puertos "))
	b.WriteString(dimStyle.Render("qué está escuchando en tu compu"))
	b.WriteString("\n")
	b.WriteString(m.filter.View())
	b.WriteString("\n")
	b.WriteString(lastRefreshLine(m))
	b.WriteString("\n")

	if m.errMsg != "" {
		b.WriteString(dangerStyle.Render(" ! " + m.errMsg))
		b.WriteString("\n")
	}

	b.WriteString(m.listView())
	b.WriteString("\n")
	b.WriteString(m.footer())
	return b.String()
}

func lastRefreshLine(m Model) string {
	if m.lastRefresh.IsZero() {
		return dimStyle.Render("  aún no has refrescado")
	}
	return dimStyle.Render("  último refresco hace: ") + portStyle.Render(formatAgo(time.Since(m.lastRefresh)))
}

func formatAgo(d time.Duration) string {
	total := int(d.Seconds())
	if total < 60 {
		return fmt.Sprintf("%ds", total)
	}
	return fmt.Sprintf("%dm %ds", total/60, total%60)
}

func (m Model) listView() string {
	if m.loading {
		return dimStyle.Render("  cargando…")
	}
	visible := m.visible()
	if len(visible) == 0 {
		return dimStyle.Render("  no hay puertos que coincidan")
	}

	var b strings.Builder
	lastCwd := ""
	idx := 0
	for _, p := range visible {
		if p.Cwd != lastCwd {
			if lastCwd != "" {
				b.WriteString("\n")
			}
			label := p.Cwd
			if label == "" {
				label = "sin directorio identificado"
			}
			b.WriteString("  " + groupStyle.Render("▸ "+label) + "\n")
			lastCwd = p.Cwd
		}
		line := renderRow(p)
		if idx == m.selected {
			line = selStyle.Render("> " + line)
		} else {
			line = "  " + line
		}
		b.WriteString(line + "\n")
		idx++
	}
	return strings.TrimRight(b.String(), "\n")
}

func renderRow(p ports.Port) string {
	var b strings.Builder
	b.WriteString(portStyle.Render(pad(fmt.Sprintf("%d/%s", p.Port, p.Protocol), 9)))
	b.WriteString(" ")
	b.WriteString(pad(procLabel(p), 22))
	b.WriteString(" ")
	b.WriteString(dimStyle.Render(pad(p.Cwd, 38)))
	b.WriteString(" ")
	if p.PID > 0 {
		b.WriteString(dimStyle.Render(fmt.Sprintf("pid %d", p.PID)))
	} else {
		b.WriteString(dimStyle.Render("—"))
	}
	if p.IsDev {
		b.WriteString(devStyle.Render("  dev"))
	}
	if !p.IsMine {
		b.WriteString(warnStyle.Render("  !"))
	}
	return b.String()
}

func procLabel(p ports.Port) string {
	if p.Process == "" {
		return "(sin permiso)"
	}
	return p.Process
}

func pad(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return s + strings.Repeat(" ", n-len(s))
}

func (m Model) footer() string {
	parts := []string{
		"↑/↓ mover", "enter matar", "o abrir carpeta", "r refrescar", "/ filtrar", "d solo dev", "q salir",
	}
	return helpStyle.Render(strings.Join(parts, " · "))
}

func (m Model) confirmView() string {
	p := m.confirmPort
	var b strings.Builder
	b.WriteString(dangerStyle.Render("¿Matar este proceso?"))
	b.WriteString("\n\n")
	b.WriteString(fmt.Sprintf("  proceso  %s\n", p.Process))
	b.WriteString(fmt.Sprintf("  pid      %d\n", p.PID))
	b.WriteString(fmt.Sprintf("  puerto   %d %s\n", p.Port, p.Protocol))
	if p.Command != "" {
		b.WriteString(fmt.Sprintf("  comando  %s\n", p.Command))
	}
	if p.Cwd != "" {
		b.WriteString(fmt.Sprintf("  carpeta  %s\n", p.Cwd))
	}
	if !p.IsMine || p.IsSystem {
		who := "de otro usuario"
		if p.IsSystem {
			who = "del sistema"
		}
		b.WriteString("\n" + warnStyle.Render(fmt.Sprintf("  ! este proceso es %s: matarlo puede afectar tu sistema", who)))
	}
	b.WriteString("\n\n")
	b.WriteString(dangerStyle.Render("  [y] sí, matar"))
	b.WriteString(dimStyle.Render("     [n/esc] cancelar"))
	return b.String()
}
