// Package catalog embeds curated Go, Python, Rust, and SQL documentation records.
package catalog

import (
	"embed"
	"encoding/json"
	"fmt"

	"github.com/j-verb/codelex/internal/reference"
)

//go:embed go.json python.json rust.json sql.json
var dictionary embed.FS

func Entries() ([]reference.Entry, error) {
	var entries []reference.Entry
	for _, lang := range Languages {
		raw, err := dictionary.ReadFile(lang + ".json")
		if err != nil {
			return nil, fmt.Errorf("read %s dictionary: %w", lang, err)
		}
		var records []reference.Entry
		if err := json.Unmarshal(raw, &records); err != nil {
			return nil, fmt.Errorf("decode %s dictionary: %w", lang, err)
		}
		for _, record := range records {
			if record.Domain != lang {
				return nil, fmt.Errorf("entry %q in wrong domain", record.ID)
			}
		}
		entries = append(entries, records...)
	}
	return entries, nil
}
