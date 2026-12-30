package tui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/j-verb/codelex/internal/catalog"
	"github.com/j-verb/codelex/internal/reference"
)

func TestNavigationAndFilters(t *testing.T) {
	entries, err := catalog.Entries()
	if err != nil {
		t.Fatal(err)
	}
	idx, err := reference.New(context.Background(), entries)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()

	m := New(idx, "")
	update := func(msg tea.Msg) {
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	update(tea.WindowSizeMsg{Width: 100, Height: 25})
	update(tea.KeyMsg{Type: tea.KeyDown})
	if m.selected != 1 {
		t.Fatal("expected down to move selection")
	}
	update(tea.KeyMsg{Type: tea.KeyTab})
	if m.lang != "go" || m.selected != 0 {
		t.Fatal("expected Go filter and reset selection")
	}
	update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("read a file")})
	if len(m.results) == 0 || m.results[0].Domain != "go" {
		t.Fatal("expected Go search results")
	}
	update(tea.KeyMsg{Type: tea.KeyF3})
	domains := map[string]bool{}
	for _, e := range m.results {
		domains[e.Domain] = true
	}
	if !m.compare || !domains["go"] || !domains["python"] || !domains["rust"] || len(m.results) > 3*len(catalog.Languages) {
		t.Fatalf("compare should return up to 3 per language including the programming languages: %v", domains)
	}
	update(tea.KeyMsg{Type: tea.KeyTab})
	if m.compare || m.lang != "python" {
		t.Fatal("expected Python filter outside compare mode")
	}
	update(tea.WindowSizeMsg{Width: 20, Height: 10})
	if !strings.Contains(m.View(), "enlarge terminal") {
		t.Fatal("expected resize hint")
	}
	update(tea.WindowSizeMsg{Width: 50, Height: 20})
	if m.wide() {
		t.Fatal("expected stacked layout")
	}
}

func TestSQLTab(t *testing.T) {
	entries, err := catalog.Entries()
	if err != nil {
		t.Fatal(err)
	}
	idx, err := reference.New(context.Background(), entries)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	m := New(idx, "")
	for _, expected := range []string{"go", "python", "rust", "sql"} {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
		m = next.(Model)
		if m.lang != expected {
			t.Fatalf("Tab: want %s, got %s", expected, m.lang)
		}
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("LEFT JOIN")})
	m = next.(Model)
	if len(m.results) == 0 || m.results[0].Name != "LEFT JOIN" || m.results[0].Domain != "sql" {
		t.Fatalf("SQL search did not find exact JOIN: %v", m.results)
	}
	for _, result := range m.results {
		if result.Domain != "sql" {
			t.Fatalf("wrong domain: %s", result.Domain)
		}
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = next.(Model)
	if m.lang != "" {
		t.Fatal("SQL should cycle back to All")
	}
}
