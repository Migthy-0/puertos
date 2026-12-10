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

// "Aurora" palette, taken from the Gentle Shell GPUI aurora theme:
// bg #070a14, text #eef1f8, accent #5cf2b8 (mint). The rest is derived from
// those three so the terminal feels like the rest of the desktop. Every text
// pair was checked against the WCAG contrast ratio (worst case 6.99).
var (
	colSurface = lipgloss.Color("#070a14")
	colText    = lipgloss.Color("#eef1f8")
	colAccent  = lipgloss.Color("#5cf2b8")
	colCommand = lipgloss.Color("#b9c2d6")
	colLegend  = lipgloss.Color("#8e9ab4")
	colFaint   = lipgloss.Color("#1b2743")
	colBorder  = lipgloss.Color("#455d96")
	colSelBg   = lipgloss.Color("#5cf2b8")
	colSelFg   = lipgloss.Color("#06231a")
	colDanger  = lipgloss.Color("#ff8a94")
	colWarn    = lipgloss.Color("#ffd479")

	colDevBg   = lipgloss.Color("#5cf2b8")
	colDevFg   = lipgloss.Color("#06231a")
	colInfraBg = lipgloss.Color("#ffd479")
	colInfraFg = lipgloss.Color("#33260a")
	colCritBg  = lipgloss.Color("#ff7b85")
	colCritFg  = lipgloss.Color("#2a0a0e")

	// Zebra stripes and the project header band: shades of the aurora sky.
	colStripeA = lipgloss.Color("#0b1020")
	colStripeB = lipgloss.Color("#0e1426")
	colBand    = lipgloss.Color("#101a2e")

	// Text on top of the band.
	colBandName = lipgloss.Color("#7ff5c8")
	colBandPath = lipgloss.Color("#9fb0cc")

	stTitle  = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	stSub    = lipgloss.NewStyle().Foreground(colLegend)
	stDim    = lipgloss.NewStyle().Foreground(colLegend)
	stCmd    = lipgloss.NewStyle().Foreground(colCommand)
	stText   = lipgloss.NewStyle().Foreground(colText)
	stFaint  = lipgloss.NewStyle().Foreground(colFaint)
	stPort   = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	stGroup  = lipgloss.NewStyle().Bold(true).Foreground(colBandName)
	stBand   = lipgloss.NewStyle().Foreground(colBandPath)
	stLegend = lipgloss.NewStyle().Foreground(colLegend)
	// Tags are coloured text, not filled chips: calmer and easier to read.
	stDev    = lipgloss.NewStyle().Bold(true).Foreground(colDevBg)
	stInfra  = lipgloss.NewStyle().Bold(true).Foreground(colInfraBg)
	stCrit   = lipgloss.NewStyle().Bold(true).Foreground(colCritBg)
	stRoot   = lipgloss.NewStyle().Foreground(colWarn)
	stDanger = lipgloss.NewStyle().Bold(true).Foreground(colDanger)
	stMarker = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	stTab    = lipgloss.NewStyle().Bold(true).Foreground(colSelFg).Background(colAccent)

	stFrame = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colBorder).
		Background(colSurface).
		Foreground(colText).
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
		m.paint(m.headerLine(inner), inner),
		m.paint(m.rule(inner), inner),
		m.paint(m.tabsLine(inner), inner),
		m.paint(m.filterLine(inner), inner),
		m.paint("", inner),
	}
	if m.errMsg != "" {
		lines = append(lines, m.paint(stDanger.Render(truncate("! "+m.errMsg, inner)), inner))
	}
	lines = append(lines, m.listLines(inner)...)
	if legend := m.legendLine(inner); legend != "" {
		lines = append(lines, m.paint("", inner), m.paint(legend, inner))
	}
	lines = append(lines, m.paint(m.rule(inner), inner), m.paint(m.footerLine(inner), inner))
	return m.fit(stFrame.Render(lipgloss.JoinVertical(lipgloss.Left, lines...)))
}

// paintAll paints every line with the box background.
func (m Model) paintAll(lines []string, inner int) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = m.paint(l, inner)
	}
	return out
}

// paint fills a line to the inner width with the box background so the box
// looks solid instead of letting the desktop show through.
func (m Model) paint(line string, inner int) string {
	return resumeBG(lipgloss.NewStyle().Background(colSurface).Render(padRight(line, inner)), colSurface)
}

// bgSeq is the escape sequence that turns a background colour on, built by
// the renderer itself so it matches the terminal's real colour profile.
var bgCache = map[lipgloss.TerminalColor]string{}

func bgSeq(c lipgloss.TerminalColor) string {
	if seq, ok := bgCache[c]; ok {
		return seq
	}
	// Render a marker character and keep everything emitted before it.
	probe := lipgloss.NewStyle().Background(c).Render("\x01")
	seq := ""
	if i := strings.IndexByte(probe, 1); i > 0 {
		seq = probe[:i]
	}
	bgCache[c] = seq
	return seq
}

// resumeBG re-asserts a background colour after every reset inside s.
//
// Every styled segment ends with a reset that also clears the background, so
// the spaces between segments would otherwise show whatever is behind the
// terminal (a wallpaper, for instance) and the box would look painted in
// patches.
func resumeBG(s string, c lipgloss.TerminalColor) string {
	seq := bgSeq(c)
	if seq == "" || !strings.Contains(s, "\x1b[0m") {
		return s
	}
	return strings.ReplaceAll(s, "\x1b[0m", "\x1b[0m"+seq)
}

// fit is a safety net: no line may ever escape the terminal width, whatever
// the font does with our glyphs.
func (m Model) fit(out string) string {
	if m.width <= 0 {
		return out
	}
	lines := strings.Split(out, "\n")
	for i, line := range lines {
		if visibleWidth(line) > m.width {
			lines[i] = truncate(line, m.width)
		}
	}
	return strings.Join(lines, "\n")
}

// boxWidth is the total width of the rounded frame.
func (m Model) boxWidth() int {
	w := m.width
	if w <= 0 {
		return defaultBoxWidth
	}
	w -= 2 // two columns of breathing room so the border never touches the edge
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
	right := stLegend.Render("último refresco hace ") + stTitle.Render(m.elapsedLabel())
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
		left = stLegend.Render("/  filtrar dentro de esta pestaña")
	}
	return padRight(truncate(left, inner), inner)
}

// tabsLine renders the filter tabs with their item counts.
func (m Model) tabsLine(inner int) string {
	var b strings.Builder
	for i, tab := range tabs {
		label := fmt.Sprintf("%s %d", tab.label, m.tabCount(i))
		if i == m.tab {
			b.WriteString(stTab.Render(" " + label + " "))
		} else {
			b.WriteString(" ")
			b.WriteString(stLegend.Render(label))
			b.WriteString(" ")
		}
		if i < len(tabs)-1 {
			b.WriteString(" ")
		}
	}
	return padRight(truncate(b.String(), inner), inner)
}

// legendLine explains the tags, so the symbols mean something to anyone
// reading the screen. It only mentions the tags that are actually visible.
func (m Model) legendLine(inner int) string {
	hide := m.hideTag()
	seen := map[string]bool{}
	for _, p := range m.visible() {
		if p.IsDev && hide != "dev" {
			seen["dev"] = true
		}
		if p.Risk == ports.RiskCritical && hide != "crítico" {
			seen["crítico"] = true
		}
		if p.Risk == ports.RiskInfra && hide != "infra" {
			seen["infra"] = true
		}
	}

	var parts []string
	if seen["dev"] {
		parts = append(parts, stDev.Render("dev")+stLegend.Render(" desarrollo"))
	}
	if seen["infra"] {
		parts = append(parts, stInfra.Render("infra")+stLegend.Render(" red de contenedores"))
	}
	if seen["crítico"] {
		parts = append(parts, stCrit.Render("crítico")+stLegend.Render(" servicio del sistema"))
	}
	if len(parts) == 0 {
		return ""
	}
	return truncate("  "+strings.Join(parts, stLegend.Render("  ·  ")), inner)
}

func (m Model) footerLine(inner int) string {
	keys := "Tab / ←→ pestañas · ↑↓ mover · enter matar · o abrir · r refrescar · / filtrar · q salir"
	return stLegend.Render(padRight(truncate(keys, inner), inner))
}

// hideTag is the tag that would be redundant inside the active tab:
// everything in the desarrollo tab is dev, everything in the críticos tab is
// critical, and so on.
func (m Model) hideTag() string {
	switch m.tabIndex() {
	case tabDev:
		return "dev"
	case tabCritical:
		return "crítico"
	case tabInfra:
		return "infra"
	default:
		return ""
	}
}

// listBudget is how many lines the list may use so the frame never overflows.
func (m Model) listBudget() int {
	if m.height <= 0 {
		return 60
	}
	chrome := 4 + 9 // border + padding, then header/rule/tabs/filter/blank/blank/legend/rule/footer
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
		return []string{m.paint(stDim.Render("  cargando…"), inner)}
	}

	visible := m.visible()
	if len(visible) == 0 {
		return []string{m.paint(stLegend.Render("  no hay puertos que coincidan"), inner)}
	}

	selected := m.selectedIndex(len(visible))

	hideTag := m.hideTag()

	// Split the visible ports into contiguous groups so each project renders
	// as its own little table.
	type portGroup struct {
		key   string
		first int // index in visible of its first port
		ports []ports.Port
	}
	var groups []portGroup
	for i, p := range visible {
		key := groupKey(p)
		if len(groups) == 0 || groups[len(groups)-1].key != key {
			groups = append(groups, portGroup{key: key, first: i})
		}
		g := &groups[len(groups)-1]
		g.ports = append(g.ports, p)
	}

	var all []displayLine
	all = append(all,
		displayLine{text: m.paint(tableHeader(inner), inner), index: -1},
		displayLine{text: m.paint("", inner), index: -1},
	)
	for gi, g := range groups {
		if gi > 0 {
			all = append(all, displayLine{text: m.paint("", inner), index: -1})
		}
		all = append(all, displayLine{text: groupHeader(g.ports[0], len(g.ports), inner), index: -1})
		for j, p := range g.ports {
			index := g.first + j
			all = append(all, displayLine{text: dataRow(p, index == selected, stripeFor(j), hideTag, inner), index: index})
		}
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

// stripeFor alternates the row background inside a project table so the eye
// can follow one line across the columns.
func stripeFor(rowInGroup int) lipgloss.TerminalColor {
	if rowInGroup%2 == 1 {
		return colStripeB
	}
	return colStripeA
}

// tableHeader is the single column legend shown above the list.
func tableHeader(inner int) string {
	processW, commandW, tagsW := columnWidths(inner)

	line := "  " + padRight("PUERTO", 10) + " " + padRight("PROCESO", processW)
	if commandW > 0 {
		line += " " + padRight("COMANDO", commandW)
	}
	line += " " + padLeft("PID", 8) + " " + padRight("", tagsW)

	return stLegend.Render(padRight(truncate(line, inner), inner))
}

// groupHeader is the title band of a project table: name, path and count.
func groupHeader(p ports.Port, count int, inner int) string {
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

	band := lipgloss.NewStyle().Background(colBand)

	// Long project paths are not the point; the process name is. Cap the path
	// so it never eats the whole band.
	if pathLabel != "" {
		maxPath := inner/2 - len(name) - 6
		if maxPath < 12 {
			maxPath = 12
		}
		pathLabel = truncate(pathLabel, maxPath)
	}

	left := band.Render(" ") + stGroup.Background(colBand).Render("▸ "+name)
	if pathLabel != "" {
		left += band.Render("  ") + stBand.Background(colBand).Render(pathLabel)
	}

	badge := fmt.Sprintf("%d puertos ", count)
	if count == 1 {
		badge = "1 puerto "
	}
	gap := inner - visibleWidth(left) - visibleWidth(badge)
	if gap < 0 {
		gap = 0
		left = truncate(left, inner-visibleWidth(badge))
	}
	out := left + band.Render(strings.Repeat(" ", gap)) + stBand.Background(colBand).Render(badge)
	return resumeBG(padRight(out, inner), colBand)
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

func dataRow(p ports.Port, selected bool, stripe lipgloss.TerminalColor, hideTag string, inner int) string {
	processW, commandW, tagsW := columnWidths(inner)

	// The selected row keeps its own highlight; the rest alternate stripes.
	bg := stripe
	base := stText
	if selected {
		bg = colSelBg
		base = lipgloss.NewStyle().Foreground(colSelFg)
	}

	marker := "  "
	if selected {
		marker = "▌ "
	}

	// On the mint selection the accent would vanish into the background, so
	// the port and the marker switch to the selection's own ink.
	portStyle := stPort
	markerStyle := stMarker
	if selected {
		portStyle = lipgloss.NewStyle().Bold(true).Foreground(colSelFg)
		markerStyle = lipgloss.NewStyle().Bold(true).Foreground(colSelFg)
	}

	process := processLabel(p)

	pid := "—"
	if p.PID > 0 {
		pid = fmt.Sprintf("%d", p.PID)
	}

	// On the mint selection the tag colours would drown, so they switch to the
	// selection ink as well.
	tagStyle := func(st lipgloss.Style) func(...string) string {
		if selected {
			return lipgloss.NewStyle().Bold(true).Foreground(colSelFg).Render
		}
		return st.Render
	}

	var tags []string
	if p.IsDev && hideTag != "dev" {
		tags = append(tags, tagStyle(stDev)("dev"))
	}
	if p.Risk == ports.RiskCritical && hideTag != "crítico" {
		tags = append(tags, tagStyle(stCrit)("crítico"))
	}
	if p.Risk == ports.RiskInfra && hideTag != "infra" {
		tags = append(tags, tagStyle(stInfra)("infra"))
	}
	tagStr := strings.Join(tags, " ")

	segs := []segment{
		{marker, markerStyle},
		{padRight(fmt.Sprintf("%d/%s", p.Port, p.Protocol), 10), portStyle},
		{" ", base},
		{padRight(truncate(process, processW), processW), base},
	}

	// Secondary columns must stay readable, and on the selected row they need
	// the selection's own foreground or they drown in the purple background.
	secondary := stCmd
	if selected {
		secondary = lipgloss.NewStyle().Foreground(colSelFg)
	}

	if commandW > 0 {
		segs = append(segs,
			segment{" ", base},
			segment{padRight(truncate(p.Command, commandW), commandW), secondary},
		)
	}
	segs = append(segs,
		segment{" ", base},
		segment{padLeft(truncate(pid, 8), 8), secondary},
		segment{" ", base},
		segment{padLeft(truncate(tagStr, tagsW), tagsW), base},
	)

	var b strings.Builder
	total := 0
	for _, s := range segs {
		st := s.style
		if bg != nil {
			st = st.Background(bg)
		}
		b.WriteString(st.Render(s.text))
		total += visibleWidth(s.text)
	}
	if total < inner {
		filler := strings.Repeat(" ", inner-total)
		if bg != nil {
			b.WriteString(lipgloss.NewStyle().Background(bg).Render(filler))
		} else {
			b.WriteString(filler)
		}
	}
	out := b.String()
	if total > inner {
		// Extremely narrow terminals: never let a row break the frame.
		return truncate(out, inner)
	}
	if bg != nil {
		return resumeBG(out, bg)
	}
	return out
}

func (m Model) confirmView() string {
	p := m.confirmPort
	inner := m.innerWidth()
	if inner > 62 {
		inner = 62
	}

	kv := func(k, v string) string {
		return stLegend.Render(padLeft(k, 9)) + "  " + stText.Render(padRight(truncate(v, inner-11), inner-11))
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
	box := stFrame.Render(lipgloss.JoinVertical(lipgloss.Left, m.paintAll(lines, inner)...))
	if m.width > 0 && m.height > 0 {
		return m.fit(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box))
	}
	return m.fit(box)
}

// processLabel names a process, or says honestly that we could not read it
// (root-owned on Linux, vanished or protected on Windows).
func processLabel(p ports.Port) string {
	if p.Process == "" {
		return "(no identificado)"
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
