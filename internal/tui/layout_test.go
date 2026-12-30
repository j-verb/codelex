package tui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/j-verb/codelex/internal/catalog"
	"github.com/j-verb/codelex/internal/reference"
)

func TestLayoutFitsTerminal(t *testing.T) {
	entries, err := catalog.Entries()
	if err != nil {
		t.Fatal(err)
	}
	idx, err := reference.New(context.Background(), entries)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()

	m := New(idx, "go")
	m.input.SetValue("os.ReadFile")
	m.refreshResults()
	for _, size := range []struct{ width, height int }{
		{120, 32}, {100, 25}, {80, 24}, {60, 24}, {45, 18}, {35, 12},
	} {
		model, _ := m.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
		m = model.(Model)
		view := m.View()
		if lipgloss.Width(view) > size.width || lipgloss.Height(view) > size.height {
			t.Errorf("terminal %dx%d: view overflow %dx%d", size.width, size.height, lipgloss.Width(view), lipgloss.Height(view))
		}
		for _, label := range []string{"CodeLex", "Results", "Reference", "os.ReadFile"} {
			if !strings.Contains(view, label) {
				t.Errorf("terminal %dx%d: missing %q", size.width, size.height, label)
			}
		}
		if size.width >= 100 && size.height >= 25 {
			if !strings.Contains(view, "Signature") || !strings.Contains(view, "Example") {
				t.Errorf("terminal %dx%d: primary reference content isn't visible", size.width, size.height)
			}
		}
	}
}

func TestCodeWrapRetainsContents(t *testing.T) {
	const input = "    long_qualified_identifier(42)"
	rows := hardWrap(input, 10)
	if strings.Join(rows, "") != input {
		t.Fatal("code wrapping changed the sample")
	}
	for _, row := range rows {
		if lipgloss.Width(row) > 10 {
			t.Fatal("code wrap exceeds width")
		}
	}
}

func TestSQLLayoutFitsTmuxPane(t *testing.T) {
	entries, err := catalog.Entries()
	if err != nil {
		t.Fatal(err)
	}
	idx, err := reference.New(context.Background(), entries)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	m := New(idx, "sql")
	m.input.SetValue("LEFT JOIN")
	m.refreshResults()
	for _, size := range []struct{ width, height int }{
		{35, 12}, {40, 20}, {45, 18}, {60, 24}, {80, 24}, {120, 32},
	} {
		next, _ := m.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
		m = next.(Model)
		view := m.View()
		if lipgloss.Width(view) > size.width || lipgloss.Height(view) > size.height {
			t.Errorf("pane %dx%d: overflow %dx%d", size.width, size.height, lipgloss.Width(view), lipgloss.Height(view))
		}
		for _, label := range []string{"SQL", "LEFT JOIN", "Results", "Reference"} {
			if !strings.Contains(view, label) {
				t.Errorf("pane %dx%d missing %s", size.width, size.height, label)
			}
		}
		compareLabel := "Compare"
		if size.width < 45 {
			compareLabel = "Cmp"
		}
		if !strings.Contains(view, compareLabel) {
			t.Errorf("pane %dx%d missing %s tab", size.width, size.height, compareLabel)
		}
	}
}
