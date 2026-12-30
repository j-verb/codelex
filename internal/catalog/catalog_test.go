package catalog

import (
	"strings"
	"testing"
)

func TestCatalog(t *testing.T) {
	entries, err := Entries()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	counts := map[string]int{}
	for _, e := range entries {
		if seen[e.ID] {
			t.Errorf("duplicate ID: %s", e.ID)
		}
		seen[e.ID] = true
		counts[e.Domain]++
		if e.ID != e.Domain+":"+e.Name || e.Category == "" || e.Kind == "" ||
			e.Package == "" || e.Signature == "" || e.Summary == "" ||
			e.Usage == "" || !strings.HasPrefix(e.Source, "https://") {
			t.Errorf("incomplete record: %q", e.ID)
		}
	}
	minimum := map[string]int{"go": 115, "python": 113, "rust": 127, "sql": 130}
	for _, lang := range Languages {
		if counts[lang] < minimum[lang] {
			t.Errorf("%s has only %d entries", lang, counts[lang])
		}
	}
}
