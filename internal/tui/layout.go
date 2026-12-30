package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/j-verb/codelex/internal/catalog"
	"github.com/j-verb/codelex/internal/reference"
)

var (
	brandStyle = lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.AdaptiveColor{Light: "#087853", Dark: "#54D6A1"})
	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#52616D", Dark: "#A1AEBB"})
	borderStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#A7B5BC", Dark: "#405261"})
	sectionStyle = brandStyle
	tabStyle     = lipgloss.NewStyle().Padding(0, 1).
			Foreground(lipgloss.AdaptiveColor{Light: "#40515C", Dark: "#B5C0C9"})
	activeTabStyle = lipgloss.NewStyle().Padding(0, 1).Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.AdaptiveColor{Light: "#087853", Dark: "#17664C"})
	selectedStyle = lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.AdaptiveColor{Light: "#123A48", Dark: "#E8F7FF"}).
			Background(lipgloss.AdaptiveColor{Light: "#D9EAF0", Dark: "#20475D"})
	codeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#1B3547", Dark: "#DAE8F2"}).
			Background(lipgloss.AdaptiveColor{Light: "#EDF2F5", Dark: "#17232E"})
	noteStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#8A5115", Dark: "#F4C77D"})
)

func languageStyle(domain string) lipgloss.Style {
	switch domain {
	case "go":
		return lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.AdaptiveColor{Light: "#087B9C", Dark: "#5BC9EA"})
	case "python":
		return lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.AdaptiveColor{Light: "#836000", Dark: "#F2D16B"})
	case "rust":
		return lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.AdaptiveColor{Light: "#A94E26", Dark: "#F49C68"})
	case "sql":
		return lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.AdaptiveColor{Light: "#7033A8", Dark: "#C8A0FF"})
	default:
		return brandStyle
	}
}

func languageTag(domain string) string {
	switch domain {
	case "go":
		return "GO"
	case "python":
		return "PY"
	case "rust":
		return "RS"
	case "sql":
		return "SQL"
	default:
		return "--"
	}
}

// layout measures content in terminal cells. Bordered panels allocate four
// horizontal cells for edges and spacing and two rows for their borders.
type layout struct {
	sideBySide bool
	compact    bool
	leftWidth  int
	rightWidth int
	listRows   int
	detailRows int
}

func (m Model) geometry() layout {
	w, h := max(1, m.width), max(1, m.height)
	compact := w < 45 || h < 18
	// Title, tabs, search and footer. The bordered search is three rows.
	chrome := 6
	if compact {
		chrome = 4
	}
	body := max(1, h-chrome)
	l := layout{compact: compact, leftWidth: w, rightWidth: w}
	if !compact && w >= 78 {
		l.sideBySide = true
		l.leftWidth = min(42, max(27, w*36/100))
		l.rightWidth = w - l.leftWidth - 1
		l.listRows = max(1, body-2)
		l.detailRows = l.listRows
		return l
	}

	edges := 4
	if compact {
		edges = 2 // one heading for each unbordered panel
	}
	available := max(2, body-edges)
	l.listRows = max(1, min(4, available/3))
	l.detailRows = max(1, available-l.listRows)
	return l
}

func (l layout) innerWidth(width int) int {
	if l.compact {
		return max(1, width)
	}
	return max(1, width-4)
}

func (m Model) wide() bool { return m.geometry().sideBySide }

func (m *Model) resize() {
	l := m.geometry()
	if l.compact {
		m.input.Prompt = "Search › "
	} else {
		m.input.Prompt = "› "
	}
	m.input.Width = max(1, l.innerWidth(m.width)-lipgloss.Width(m.input.Prompt)-1)
	m.detail.Width = l.innerWidth(l.rightWidth)
	m.detail.Height = l.detailRows
	m.refreshDetail()
}

// Fit styled text to a single terminal row without adding another line.
func fitRow(s string, width int) string {
	width = max(1, width)
	s = lipgloss.NewStyle().MaxWidth(width).MaxHeight(1).Render(s)
	return s + strings.Repeat(" ", max(0, width-lipgloss.Width(s)))
}

// Ellipsize unstyled names by display width rather than byte or rune count.
func shorten(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	if width == 1 {
		return "…"
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		size := lipgloss.Width(string(r))
		if n+size > width-1 {
			break
		}
		b.WriteRune(r)
		n += size
	}
	return b.String() + "…"
}

// drawPanel has a measured outer width and a fixed number of content rows.
func drawPanel(width, rows int, heading, content string, compact bool) string {
	width = max(1, width)
	lines := strings.Split(content, "\n")
	result := make([]string, 0, rows+2)
	if compact {
		result = append(result, fitRow(sectionStyle.Render(shorten(heading, width)), width))
	} else {
		heading = shorten(heading, width-6)
		fill := strings.Repeat("─", max(0, width-5-lipgloss.Width(heading)))
		result = append(result, borderStyle.Render("╭─ ")+sectionStyle.Render(heading)+borderStyle.Render(" "+fill+"╮"))
	}
	for i := 0; i < rows; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		if compact {
			result = append(result, fitRow(line, width))
		} else {
			result = append(result, borderStyle.Render("│")+" "+fitRow(line, width-4)+" "+borderStyle.Render("│"))
		}
	}
	if !compact {
		result = append(result, borderStyle.Render("╰"+strings.Repeat("─", width-2)+"╯"))
	}
	return strings.Join(result, "\n")
}

// hardWrap preserves spaces and every character of a code sample. A long
// line wraps at the viewport boundary instead of disappearing off screen.
func hardWrap(line string, width int) []string {
	width = max(1, width)
	line = strings.ReplaceAll(line, "\t", "    ")
	var rows []string
	var b strings.Builder
	n := 0
	for _, r := range line {
		size := lipgloss.Width(string(r))
		if n > 0 && n+size > width {
			rows = append(rows, b.String())
			b.Reset()
			n = 0
		}
		b.WriteRune(r)
		n += size
	}
	return append(rows, b.String())
}

func codeBlock(s string, width int) string {
	var rows []string
	for _, line := range strings.Split(s, "\n") {
		for _, part := range hardWrap(line, max(1, width-2)) {
			rows = append(rows, codeStyle.Width(width).Render(" "+part))
		}
	}
	return strings.Join(rows, "\n")
}

func wrapText(s string, width int) string {
	width = max(1, width)
	// Prose gets word wrapping; long identifiers and URLs must also remain
	// readable when no whitespace provides an appropriate break.
	var rows []string
	for _, line := range strings.Split(s, "\n") {
		wrapped := lipgloss.NewStyle().Width(width).Render(line)
		for _, part := range strings.Split(wrapped, "\n") {
			rows = append(rows, hardWrap(strings.TrimRight(part, " "), width)...)
		}
	}
	return strings.Join(rows, "\n")
}

// Render the key information first so that the syntax and usage example are
// visible without navigating past longer prose.
func entryDetail(e reference.Entry, width int) string {
	lang := languageStyle(e.Domain)
	meta := catalog.LanguageName(e.Domain) + " · " + e.Category + " · " + e.Kind
	if e.Package != "" {
		meta += "  /  " + e.Package
	}
	rows := []string{
		lang.Render(wrapText(e.Name, width)),
		mutedStyle.Render(wrapText(meta, width)),
		"",
		wrapText(e.Summary, width),
	}
	if e.Signature != "" {
		rows = append(rows, "", sectionStyle.Render("Signature / syntax"), codeBlock(e.Signature, width))
	}
	if e.Usage != "" {
		rows = append(rows, "", sectionStyle.Render("Example"), codeBlock(e.Usage, width))
	}
	if e.Risk != "" {
		rows = append(rows, "", noteStyle.Render(wrapText("Note: "+e.Risk, width)))
	}
	if e.Details != "" {
		rows = append(rows, "", sectionStyle.Render("Details"), wrapText(e.Details, width))
	}
	if len(e.Arguments) > 0 {
		rows = append(rows, "", sectionStyle.Render("Arguments / imports"))
		for _, arg := range e.Arguments {
			rows = append(rows, wrapText("• "+arg, width))
		}
	}
	if len(e.Related) > 0 {
		rows = append(rows, "", sectionStyle.Render("Related"), wrapText(strings.Join(e.Related, ", "), width))
	}
	if e.Source != "" {
		rows = append(rows, "", sectionStyle.Render("Documentation"), mutedStyle.Render(wrapText(e.Source, width)))
	}
	return strings.Join(rows, "\n")
}

func (m *Model) refreshDetail() {
	m.detail.GotoTop()
	width := max(1, m.detail.Width)
	switch {
	case m.err != nil:
		m.detail.SetContent(noteStyle.Render(wrapText(m.err.Error(), width)))
	case len(m.results) == 0:
		m.detail.SetContent(mutedStyle.Render(wrapText("No matches. Try fewer words or switch languages with Tab.", width)))
	default:
		m.detail.SetContent(entryDetail(m.results[m.selected], width))
	}
}

func (m Model) tabs() string {
	keys := append([]string{""}, catalog.Languages...)
	keys = append(keys, "compare")
	labels := []string{"All"}
	for _, lang := range catalog.Languages {
		label := catalog.LanguageName(lang)
		if m.width < 55 {
			switch lang {
			case "python":
				label = "Py"
			case "rust":
				label = "Rs"
			}
		}
		labels = append(labels, label)
	}
	if m.width < 45 {
		labels = append(labels, "Cmp")
	} else {
		labels = append(labels, "Compare")
	}
	items := make([]string, 0, len(labels))
	for i, label := range labels {
		active := (!m.compare && keys[i] == m.lang) || (m.compare && keys[i] == "compare")
		if active {
			items = append(items, activeTabStyle.Render(label))
		} else {
			items = append(items, tabStyle.Render(label))
		}
	}
	return strings.Join(items, " ")
}

func (m Model) resultContent(l layout) string {
	width := l.innerWidth(l.leftWidth)
	start := max(0, m.selected-l.listRows+1)
	end := min(len(m.results), start+l.listRows)
	rows := make([]string, 0, l.listRows)
	for pos := start; pos < end; pos++ {
		entry := m.results[pos]
		tag := languageTag(entry.Domain)
		name := shorten(entry.Name, width-3-lipgloss.Width(tag))
		if pos == m.selected {
			rows = append(rows, selectedStyle.Width(width).Render("› "+tag+" "+name))
		} else {
			rows = append(rows, "  "+languageStyle(entry.Domain).Render(tag)+" "+name)
		}
	}
	if len(m.results) == 0 {
		return mutedStyle.Render("No results")
	}
	return strings.Join(rows, "\n")
}

func (m Model) View() string {
	if m.width < 35 || m.height < 12 {
		return "CodeLex — enlarge terminal to at least 35×12. Esc quits."
	}
	l := m.geometry()
	header := brandStyle.Render("CodeLex")
	if m.width >= 50 {
		header += "  " + mutedStyle.Render("Offline programming dictionary")
	}

	search := fitRow(m.input.View(), m.width)
	if !l.compact {
		search = drawPanel(m.width, 1, "Search", m.input.View(), false)
	}
	resultHeading := fmt.Sprintf("Results · %d", len(m.results))
	if len(m.results) > 0 {
		resultHeading = fmt.Sprintf("Results · %d/%d", m.selected+1, len(m.results))
	}
	if len(m.results) == resultLimit {
		resultHeading += "+"
	}
	left := drawPanel(l.leftWidth, l.listRows, resultHeading, m.resultContent(l), l.compact)
	right := drawPanel(l.rightWidth, l.detailRows, "Reference", m.detail.View(), l.compact)
	body := left + "\n" + right
	if l.sideBySide {
		body = lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right)
	}
	footer := "↑↓ Select  ·  Tab Language  ·  F3 Compare  ·  PgUp/PgDn Scroll  ·  Esc Quit"
	if m.width < 78 {
		footer = "↑↓ Select · Tab Lang · F3 Compare · PgUp/Dn · Esc"
	}
	if m.width < 50 {
		footer = "↑↓ · Tab · F3 · PgUp/Dn · Esc"
	}
	return strings.Join([]string{
		fitRow(header, m.width),
		fitRow(m.tabs(), m.width),
		search,
		body,
		fitRow(mutedStyle.Render(footer), m.width),
	}, "\n")
}
