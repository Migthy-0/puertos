package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"openports/internal/ports"
)

// Calm purple palette that reads well on dark terminals.
var (
	colAccent = lipgloss.Color("141")
	colGroup  = lipgloss.Color("99")
	colDim    = lipgloss.Color("245")
	colFaint  = lipgloss.Color("240")
	colBorder = lipgloss.Color("238")
	colSelBg  = lipgloss.Color("57")
	colSelFg  = lipgloss.Color("255")
	colDevBg  = lipgloss.Color("42")
	colDevFg  = lipgloss.Color("235")
	colWarn   = lipgloss.Color("214")
	colDanger = lipgloss.Color("203")

	stTitle  = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	stSub    = lipgloss.NewStyle().Foreground(colDim)
	stDim    = lipgloss.NewStyle().Foreground(colDim)
	stFaint  = lipgloss.NewStyle().Foreground(colFaint)
	stPort   = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	stGroup  = lipgloss.NewStyle().Bold(true).Foreground(colGroup)
	stDev    = lipgloss.NewStyle().Bold(true).Foreground(colDevFg).Background(colDevBg)
	stRoot   = lipgloss.NewStyle().Foreground(colWarn)
	stDanger = lipgloss.NewStyle().Bold(true).Foreground(colDanger)
	stMarker = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	stCrit   = lipgloss.NewStyle().Bold(true).Foreground(colSelFg).Background(colDanger)
	stInfra  = lipgloss.NewStyle().Bold(true).Foreground(colDevFg).Background(colWarn)

	stFrame = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colBorder).
		Padding(1, 2)
)

const (
	defaultBoxWidth = 96
	minBoxWidth     = 46
)

// View renders the whole screen.
func (m Model) View() string {
	if m.screen == viewConfirm {
		return m.confirmView()
	}

	inner := m.innerWidth()
	lines := []string{
		m.headerLine(inner),
		m.rule(inner),
		m.filterLine(inner),
		"",
	}
	if m.errMsg != "" {
		lines = append(lines, stDanger.Render(padRight(truncate("! "+m.errMsg, inner), inner)))
	}
	lines = append(lines, m.listLines(inner)...)
	lines = append(lines, "", m.rule(inner), m.footerLine(inner))
	return stFrame.Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

// boxWidth is the total width of the rounded frame.
func (m Model) boxWidth() int {
	w := m.width
	if w <= 0 {
		return defaultBoxWidth
	}
	w-- // leave a column of breathing room
	if w < minBoxWidth {
		w = minBoxWidth
	}
	return w
}

// innerWidth is the usable text width inside the frame.
func (m Model) innerWidth() int {
	w := m.boxWidth() - 6 // 2 border columns + 4 padding columns
	if w < 24 {
		w = 24
	}
	return w
}

func (m Model) rule(inner int) string {
	return stFaint.Render(strings.Repeat("─", inner))
}

func (m Model) elapsedLabel() string {
	if m.lastRefresh.IsZero() {
		return "—"
	}
	return formatAgo(time.Since(m.lastRefresh))
}

func formatAgo(d time.Duration) string {
	total := int(d.Seconds())
	if total < 60 {
		return fmt.Sprintf("%ds", total)
	}
	return fmt.Sprintf("%dm %ds", total/60, total%60)
}

func (m Model) headerLine(inner int) string {
	right := stFaint.Render("último refresco hace ") + stTitle.Render(m.elapsedLabel())
	left := stTitle.Render("puertos") + "  " + stSub.Render("qué está escuchando en tu compu")

	gap := inner - visibleWidth(left) - visibleWidth(right)
	if gap < 1 {
		left = stTitle.Render("puertos")
		gap = inner - visibleWidth(left) - visibleWidth(right)
	}
	if gap < 1 {
		return padRight(truncate(left, inner), inner)
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m Model) filterLine(inner int) string {
	var left string
	if m.filterOn || m.filter.Value() != "" {
		left = m.filter.View()
	} else {
		left = stFaint.Render("/  filtrar por puerto, proceso o proyecto")
	}

	if m.devOnly {
		pill := stDev.Render(" solo dev ")
		if gap := inner - visibleWidth(left) - visibleWidth(pill); gap >= 1 {
			return left + strings.Repeat(" ", gap) + pill
		}
	}
	return padRight(truncate(left, inner), inner)
}

func (m Model) footerLine(inner int) string {
	keys := "↑↓ mover · enter matar · o abrir carpeta · r refrescar · / filtrar · d solo dev · q salir"
	return stFaint.Render(padRight(truncate(keys, inner), inner))
}

// listBudget is how many lines the list may use so the frame never overflows.
func (m Model) listBudget() int {
	if m.height <= 0 {
		return 60
	}
	chrome := 4 + 7 // border + vertical padding, then header/rule/filter/blank/blank/rule/footer
	if m.errMsg != "" {
		chrome++
	}
	budget := m.height - chrome
	if budget < 3 {
		budget = 3
	}
	return budget
}

type displayLine struct {
	text  string
	index int // position in the visible list, or -1 for a group header
}

func (m Model) listLines(inner int) []string {
	if m.loading && len(m.all) == 0 {
		return []string{stDim.Render("  cargando…")}
	}

	visible := m.visible()
	if len(visible) == 0 {
		return []string{stFaint.Render("  no hay puertos que coincidan")}
	}

	selected := m.selectedIndex(len(visible))

	var all []displayLine
	all = append(all, displayLine{text: tableHeader(inner), index: -1}, displayLine{text: "", index: -1})
	lastKey := "\x00none"
	for i, p := range visible {
		key := groupKey(p)
		if key != lastKey {
			if lastKey != "\x00none" {
				all = append(all, displayLine{text: "", index: -1})
			}
			all = append(all, displayLine{text: groupHeader(p, inner), index: -1})
			lastKey = key
		}
		all = append(all, displayLine{text: dataRow(p, i == selected, inner), index: i})
	}

	offset := 0
	if budget := m.listBudget(); len(all) > budget {
		for i, l := range all {
			if l.index == selected {
				if i >= budget {
					offset = i - budget + 1
				}
				break
			}
		}
		// Keep the group header in view when it is close to the window.
		head := offset
		for head > 0 && all[head].index != -1 {
			head--
		}
		if offset-head < 3 && offset-head > 0 {
			offset = head
		}
		all = all[offset:]
		if len(all) > budget {
			all = all[:budget]
		}
	}

	out := make([]string, 0, len(all))
	for _, l := range all {
		out = append(out, l.text)
	}
	return out
}

// tableHeader is the single column legend shown above the list.
func tableHeader(inner int) string {
	processW, commandW, tagsW := columnWidths(inner)

	line := "  " + padRight("PUERTO", 10) + " " + padRight("PROCESO", processW)
	if commandW > 0 {
		line += " " + padRight("COMANDO", commandW)
	}
	line += " " + padLeft("PID", 8) + " " + padRight("", tagsW)

	return stFaint.Render(padRight(truncate(line, inner), inner))
}

func groupHeader(p ports.Port, inner int) string {
	key := groupKey(p)
	name := "sin proyecto"
	pathLabel := ""

	if key != "" {
		name = filepath.Base(key)
		if key == "/" {
			name, pathLabel = "/", "raíz del sistema"
		} else {
			pathLabel = tildeHome(key)
		}
		if pathLabel == name {
			pathLabel = ""
		}
	}

	head := stGroup.Render("▸ " + name)
	if pathLabel != "" {
		head += "  " + stFaint.Render(pathLabel)
	}
	return padRight(truncate(head, inner), inner)
}

type segment struct {
	text  string
	style lipgloss.Style
}

// columnWidths splits the row into the fixed columns and the flexible
// command column, shrinking gracefully on narrow terminals.
func columnWidths(inner int) (processW, commandW, tagsW int) {
	processW = 20
	switch {
	case inner < 66:
		processW = 10
	case inner < 74:
		processW = 12
	case inner < 88:
		processW = 16
	}

	tagsW = 12
	if inner < 70 {
		tagsW = 8
	}

	// marker(2) port(10) gap(1) process gap(1) command gap(1) pid(8) gap(1) tags
	fixed := 2 + 10 + 1 + processW + 1 + 1 + 8 + 1 + tagsW
	commandW = inner - fixed
	if commandW < 5 {
		commandW = 0
	}
	return processW, commandW, tagsW
}

func dataRow(p ports.Port, selected bool, inner int) string {
	processW, commandW, tagsW := columnWidths(inner)

	base := lipgloss.NewStyle()
	if selected {
		base = lipgloss.NewStyle().Foreground(colSelFg)
	}

	marker := "  "
	if selected {
		marker = "▌ "
	}

	process := p.Process
	if process == "" {
		process = "(sin permiso)"
	}

	pid := "—"
	if p.PID > 0 {
		pid = fmt.Sprintf("%d", p.PID)
	}

	var tags []string
	if p.IsDev {
		tags = append(tags, stDev.Render("dev"))
	}
	switch p.Risk {
	case ports.RiskCritical:
		tags = append(tags, stCrit.Render("crítico"))
	case ports.RiskInfra:
		tags = append(tags, stInfra.Render("infra"))
	}
	tagStr := strings.Join(tags, " ")

	segs := []segment{
		{marker, stMarker},
		{padRight(fmt.Sprintf("%d/%s", p.Port, p.Protocol), 10), stPort},
		{" ", base},
		{padRight(truncate(process, processW), processW), base},
	}
	if commandW > 0 {
		segs = append(segs,
			segment{" ", base},
			segment{padRight(truncate(p.Command, commandW), commandW), stDim},
		)
	}
	segs = append(segs,
		segment{" ", base},
		segment{padLeft(truncate(pid, 8), 8), stDim},
		segment{" ", base},
		segment{padLeft(truncate(tagStr, tagsW), tagsW), base},
	)

	var b strings.Builder
	total := 0
	for _, s := range segs {
		st := s.style
		if selected {
			st = st.Background(colSelBg)
		}
		b.WriteString(st.Render(s.text))
		total += visibleWidth(s.text)
	}
	if total < inner {
		filler := strings.Repeat(" ", inner-total)
		if selected {
			b.WriteString(base.Background(colSelBg).Render(filler))
		} else {
			b.WriteString(filler)
		}
	}
	return b.String()
}

func (m Model) confirmView() string {
	p := m.confirmPort
	inner := m.innerWidth()
	if inner > 62 {
		inner = 62
	}

	kv := func(k, v string) string {
		return stFaint.Render(padLeft(k, 9)) + "  " + padRight(truncate(v, inner-11), inner-11)
	}

	lines := []string{
		stDanger.Render("¿Matar este proceso?"),
		stFaint.Render(strings.Repeat("─", inner)),
		"",
		kv("proceso", processLabel(p)),
		kv("pid", fmt.Sprint(p.PID)),
		kv("puerto", fmt.Sprintf("%d %s", p.Port, p.Protocol)),
	}
	if p.Command != "" {
		lines = append(lines, kv("comando", p.Command))
	}
	if p.Cwd != "" {
		lines = append(lines, kv("carpeta", tildeHome(p.Cwd)))
	}
	if p.Unit != "" {
		lines = append(lines, kv("servicio", p.Unit))
	}
	if p.Risk != ports.RiskNone {
		lines = append(lines, kv("riesgo", riskLabel(p)))
	}

	// The warning grows with the consequence of stopping the process.
	switch {
	case p.Risk == ports.RiskCritical:
		service := "es un servicio del sistema"
		if p.Unit != "" {
			service = "es el servicio " + p.Unit
		}
		lines = append(lines,
			"",
			stDanger.Render(padRight(truncate("! "+service+": podrías tumbar la red, tu sesión o el equipo", inner), inner)),
		)
	case p.Risk == ports.RiskInfra:
		lines = append(lines,
			"",
			stRoot.Render(padRight(truncate("! da red a tus contenedores: tus contenedores podrían quedarse sin red", inner), inner)),
		)
	case !p.IsMine:
		lines = append(lines,
			"",
			stRoot.Render(padRight(truncate("! este proceso es de otro usuario, matarlo puede afectar tu sistema", inner), inner)),
		)
	}

	confirmLabel := "[y] sí, matar"
	if p.Risk == ports.RiskCritical {
		confirmLabel = "[y] matar de todas formas"
	}

	lines = append(lines,
		"",
		stDanger.Render(confirmLabel)+"   "+stFaint.Render("[n/esc] cancelar"),
		stFaint.Render("se envía SIGTERM; el proceso puede tardar un momento en cerrar"),
	)
	box := stFrame.Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
	}
	return box
}

func processLabel(p ports.Port) string {
	if p.Process == "" {
		return "(sin permiso)"
	}
	return p.Process
}

// riskLabel is the human explanation of the risk tier.
func riskLabel(p ports.Port) string {
	switch p.Risk {
	case ports.RiskCritical:
		return "crítico · " + p.RiskReason
	case ports.RiskInfra:
		return "infraestructura · " + p.RiskReason
	default:
		return "seguro de detener"
	}
}

// tildeHome shortens paths under the user's home directory.
func tildeHome(path string) string {
	home := homeDir()
	if home == "" {
		return path
	}
	if path == home {
		return "~"
	}
	if strings.HasPrefix(path, home+"/") {
		return "~" + strings.TrimPrefix(path, home)
	}
	return path
}

// visibleWidth is the display width of a string, ignoring ANSI escapes.
func visibleWidth(s string) int {
	w := 0
	inEsc := false
	for _, r := range s {
		if inEsc {
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		if r == 0x1b {
			inEsc = true
			continue
		}
		w += runewidth.RuneWidth(r)
	}
	return w
}

// truncate cuts s to at most width display columns, keeping ANSI escapes
// intact and marking the cut with an ellipsis.
func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if visibleWidth(s) <= width {
		return s
	}

	var b strings.Builder
	w := 0
	inEsc := false
	for _, r := range s {
		if inEsc {
			b.WriteRune(r)
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		if r == 0x1b {
			inEsc = true
			b.WriteRune(r)
			continue
		}
		rw := runewidth.RuneWidth(r)
		if w+rw > width-1 {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	b.WriteString("…")
	b.WriteString("\x1b[0m")
	return b.String()
}

func padRight(s string, width int) string {
	if w := visibleWidth(s); w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

func padLeft(s string, width int) string {
	if w := visibleWidth(s); w < width {
		return strings.Repeat(" ", width-w) + s
	}
	return s
}
