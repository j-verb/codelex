package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	tests := []struct {
		args []string
		want []string
	}{
		{[]string{"--help"}, []string{"compare QUERY"}},
		{[]string{"show", "go.work"}, []string{"go work init", "Signature/syntax"}},
		{[]string{"show", "os.ReadFile", "--lang", "go"}, []string{"os.ReadFile", "[]byte"}},
		{[]string{"--lang=python", "search", "parse JSON"}, []string{"json.loads"}},
		{[]string{"compare", "write a file"}, []string{"=== Go ===", "=== Python ===", "=== Rust ===", "=== SQL ==="}},
		{[]string{"list", "--lang", "rust"}, []string{"Cargo.toml"}},
		{[]string{"list", "--lang", "sql"}, []string{"CREATE TABLE", "PostgreSQL CREATE TRIGGER", "SQLite CREATE TRIGGER"}},
		{[]string{"show", "LEFT JOIN", "--lang", "sql"}, []string{"PostgreSQL + SQLite", "LEFT JOIN orders"}},
		{[]string{"search", "list tables", "--lang", "sql"}, []string{"psql list tables", "SQLite .tables"}},
		{[]string{"compare", "database transaction commit"}, []string{"=== SQL ===", "COMMIT"}},
		{[]string{"search", "zzzzunknown"}, []string{"No matches"}},
	}
	for _, tc := range tests {
		var out bytes.Buffer
		if err := run(tc.args, &out); err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		for _, want := range tc.want {
			if !strings.Contains(out.String(), want) {
				t.Errorf("%v: missing %q", tc.args, want)
			}
		}
	}
}

func TestBadCLI(t *testing.T) {
	for _, args := range [][]string{
		{"--lang"}, {"--lang", "java"}, {"search"}, {"show", "nonexistent"},
		{"compare", "read file", "--lang", "rust"}, {"list", "extra"},
		{"--lang", "go", "--lang", "rust"},
	} {
		var out bytes.Buffer
		if err := run(args, &out); err == nil {
			t.Errorf("expected error for %v", args)
		}
	}
}
