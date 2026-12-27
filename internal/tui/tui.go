// Package tui presents reference entries without executing their examples.
package tui

import (
	"context"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/j-verb/codelex/internal/catalog"
	"github.com/j-verb/codelex/internal/reference"
)

const resultLimit = 500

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
	input.Prompt = "› "
	input.PromptStyle = brandStyle
	input.PlaceholderStyle = mutedStyle
	input.Placeholder = "What do you want to do? e.g. read a file"
	input.CharLimit = 512
	input.Width = 65
	input.Focus()
	m := Model{index: index, input: input, detail: viewport.New(1, 1), width: 100, height: 25, lang: lang}
	m.resize()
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

