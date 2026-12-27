// Package tui presents reference entries without executing their examples.
package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/j-verb/codelex/internal/catalog"
	"github.com/j-verb/codelex/internal/reference"
)

const resultLimit = 500

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	faintStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "240", Dark: "245"})
	activeStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("231")).Background(lipgloss.Color("24"))
	warningStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "130", Dark: "214"})
)

type Model struct {
	index    *reference.Index
	input    textinput.Model
	detail   viewport.Model
	results  []reference.Entry
	selected int
	width    int
	height   int
	err      error
	lang     string
	compare  bool
}

func New(index *reference.Index, lang string) Model {
	input := textinput.New()
	input.Prompt = "Search: "
	input.Placeholder = "read a file"
	input.CharLimit = 512
	input.Width = 65
	input.Focus()
	m := Model{index: index, input: input, detail: viewport.New(60, 15), width: 100, height: 25, lang: lang}
	m.refreshResults()
	return m
}

func (m Model) Init() tea.Cmd { return textinput.Blink }

func (m *Model) refreshResults() {
	m.selected = 0
	m.results = nil
	m.err = nil
	if m.compare {
		for _, lang := range catalog.Languages {
			entries, err := m.index.Search(context.Background(), m.input.Value(), lang, 3)
			if err != nil {
				m.err = err
				m.results = nil
				break
			}
			m.results = append(m.results, entries...)
		}
	} else {
		m.results, m.err = m.index.Search(context.Background(), m.input.Value(), m.lang, resultLimit)
	}
	m.refreshDetail()
}

func (m Model) wide() bool { return m.width >= 85 }

func (m Model) listWidth() int {
	if !m.wide() {
		return max(1, m.width-2)
	}
	return min(44, m.width*2/5)
}

func (m Model) listHeight() int {
	if m.wide() {
		return max(1, m.height-7)
	}
	return min(5, max(1, (m.height-8)/3))
}

func (m *Model) resize() {
	m.input.Width = max(1, min(70, m.width-11))
	width := max(1, m.width-2)
	height := max(1, m.height-8-m.listHeight())
	if m.wide() {
		width = max(1, m.width-m.listWidth()-4)
		height = max(1, m.height-7)
	}
	m.detail.Width = width
	m.detail.Height = height
	m.refreshDetail()
}

func (m *Model) refreshDetail() {
	m.detail.GotoTop()
	if m.err != nil || len(m.results) == 0 {
		m.detail.SetContent("")
		return
	}
	e := m.results[m.selected]
	wrap := lipgloss.NewStyle().Width(max(1, m.detail.Width))
	lines := []string{
		titleStyle.Render(e.Name),
		faintStyle.Render(catalog.LanguageName(e.Domain) + " · " + e.Category + " · " + e.Kind),
		"",
		e.Summary,
		e.Details,
		"",
		titleStyle.Render("Package / module"),
		e.Package,
		"",
		titleStyle.Render("Signature / syntax"),
		e.Signature,
		"",
		titleStyle.Render("Example"),
		e.Usage,
	}
	if len(e.Arguments) > 0 {
		lines = append(lines, "", titleStyle.Render("Arguments / imports"))
		for _, arg := range e.Arguments {
			lines = append(lines, "• "+arg)
		}
	}
	if e.Risk != "" {
		lines = append(lines, "", warningStyle.Render("Note: "+e.Risk))
	}
	if len(e.Related) > 0 {
		lines = append(lines, "", "Related: "+strings.Join(e.Related, ", "))
	}
	if e.Source != "" {
		lines = append(lines, "Reference: "+e.Source)
	}
	var rendered []string
	for _, line := range lines {
		for _, segment := range strings.Split(line, "\n") {
			rendered = append(rendered, wrap.Render(segment))
		}
	}
	m.detail.SetContent(strings.Join(rendered, "\n"))
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resize()
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "up", "ctrl+p":
			if m.selected > 0 {
				m.selected--
				m.refreshDetail()
			}
			return m, nil
		case "down", "ctrl+n":
			if m.selected+1 < len(m.results) {
				m.selected++
				m.refreshDetail()
			}
			return m, nil
		case "pgup":
			m.detail.LineUp(max(1, m.detail.Height-1))
			return m, nil
		case "pgdown":
			m.detail.LineDown(max(1, m.detail.Height-1))
			return m, nil
		case "tab":
			m.compare = false
			switch m.lang {
			case "":
				m.lang = "go"
			case "go":
				m.lang = "python"
			case "python":
				m.lang = "rust"
			default:
				m.lang = ""
			}
			m.refreshResults()
			return m, nil
		case "f3":
			m.compare = !m.compare
			m.refreshResults()
			return m, nil
		case "enter":
			return m, nil
		}
	}
	var cmd tea.Cmd
	before := m.input.Value()
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != before {
		m.refreshResults()
	}
	return m, cmd
}

func (m Model) View() string {
	if m.width < 35 || m.height < 12 {
		return "CodeLex — enlarge terminal to at least 35×12. Esc quits."
	}
	header := titleStyle.Render("CodeLex") + "  " + faintStyle.Render("Offline programming dictionary")
	if m.width < 55 {
		header = titleStyle.Render("CodeLex")
	}
	mode := catalog.LanguageName(m.lang)
	if m.compare {
		mode = "Compare (top 3/language)"
	}
	heading := fmt.Sprintf("%s · %d result(s)", mode, len(m.results))
	if len(m.results) == resultLimit {
		heading += " (limit reached)"
	}
	if m.err != nil {
		heading = warningStyle.Render(m.err.Error())
	} else if len(m.results) == 0 {
		heading = "No matches. Try fewer words or Tab to change language."
	}

	start := 0
	n := m.listHeight()
	if m.selected >= n {
		start = m.selected-n+1
	}
	end := min(len(m.results), start+n)
	rows := make([]string, 0, n)
	for pos := start; pos < end; pos++ {
		entry := m.results[pos]
		name := "[" + catalog.LanguageName(entry.Domain) + "] " + entry.Name
		// Keep long qualified names on one row. Full names appear in details.
		if len([]rune(name)) > m.listWidth()-3 {
			name = string([]rune(name)[:max(1, m.listWidth()-4)]) + "…"
		}
		if pos == m.selected {
			name = activeStyle.Render("> " + name)
		} else {
			name = "  " + name
		}
		rows = append(rows, name)
	}
	for len(rows) < n {
		rows = append(rows, "")
	}
	list := lipgloss.NewStyle().Width(m.listWidth()).Height(n).Render(strings.Join(rows, "\n"))
	body := list + "\n" + m.detail.View()
	if m.wide() {
		body = lipgloss.JoinHorizontal(lipgloss.Top, list, "  ", m.detail.View())
	}
	footer := "↑↓ Select · Tab Language · F3 Compare · PgUp/PgDn Details · Esc Quit"
	if m.width < 65 {
		footer = "↑↓ · Tab Lang · F3 Compare · Esc"
	}
	footer = lipgloss.NewStyle().MaxWidth(m.width-1).Render(footer)
	return strings.Join([]string{header, m.input.View(), heading, body, faintStyle.Render(footer)}, "\n")
}
