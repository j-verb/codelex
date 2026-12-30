package reference_test

import (
	"context"
	"strings"
	"testing"

	"github.com/j-verb/codelex/internal/catalog"
	"github.com/j-verb/codelex/internal/reference"
)

func TestSearch(t *testing.T) {
	ctx := context.Background()
	entries, err := catalog.Entries()
	if err != nil {
		t.Fatal(err)
	}
	idx, err := reference.New(ctx, entries)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()

	tests := []struct {
		query, lang, want string
		first             bool
	}{
		{"os.ReadFile", "go", "os.ReadFile", true},
		{"go.mod", "go", "go.mod", true},
		{"Cargo.toml", "rust", "Cargo.toml", true},
		{"?", "rust", "?", true},
		{"read a file", "go", "os.ReadFile", false},
		{"read a file", "python", "pathlib.Path.read_text", false},
		{"read a file", "rust", "std::fs::read_to_string", false},
		{"create a workspace", "go", "go.work", false},
		{"create a workspace", "python", "venv", false},
		{"create a workspace", "rust", "Cargo workspace", false},
		{"parse json", "go", "json.Unmarshal", false},
		{"parse json", "python", "json.loads", false},
		{"parse json", "rust", "serde_json::from_str", false},
		{"write unit test", "go", "testing.T", false},
		{"install a dependency", "rust", "cargo add", false},
		{"read fil", "go", "os.ReadFile", false},
	}
	for _, tc := range tests {
		t.Run(tc.lang+"/"+tc.query, func(t *testing.T) {
			got, err := idx.Search(ctx, tc.query, tc.lang, 50)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for j, entry := range got {
				if entry.Domain != tc.lang {
					t.Fatalf("unexpected domain %q", entry.Domain)
				}
				if entry.Name == tc.want && (!tc.first || j == 0) {
					found = true
				}
			}
			if !found {
				t.Errorf("expected %q (first=%t), got %v", tc.want, tc.first, got)
			}
		})
	}
	for _, query := range []string{"zzzzunknown", `" OR (NOT*) zzzzunknown`, "how do I", "!!"} {
		got, err := idx.Search(ctx, query, "", 20)
		if err != nil || len(got) != 0 {
			t.Errorf("literal query %q: %v, %v", query, got, err)
		}
	}
	got, err := idx.Search(ctx, "", "rust", 5)
	if err != nil || len(got) != 5 {
		t.Errorf("browse: %v, %v", got, err)
	}
	if _, err := idx.Search(ctx, "", "", 0); err == nil {
		t.Error("invalid limit must fail")
	}
	if _, err := idx.Search(ctx, strings.Repeat("x", 513), "", 5); err == nil {
		t.Error("oversized query must fail")
	}
}

func TestDuplicateIDs(t *testing.T) {
	entry := reference.Entry{ID: "x", Domain: "go", Name: "func", Summary: "test"}
	idx, err := reference.New(context.Background(), []reference.Entry{entry, entry})
	if err == nil {
		idx.Close()
		t.Fatal("duplicate IDs must fail")
	}
}

// Expanded task queries guard against regressions in cross-language relevance.
func TestExpandedTasks(t *testing.T) {
	ctx := context.Background()
	entries, err := catalog.Entries()
	if err != nil {
		t.Fatal(err)
	}
	idx, err := reference.New(ctx, entries)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	all, err := idx.Search(ctx, "", "", 500)
	if err != nil || len(all) != len(entries) {
		t.Fatalf("browse: got %d entries, expected %d; %v", len(all), len(entries), err)
	}
	tests := []struct{ query, lang, want string }{
		{"sort a list", "go", "slices.Sort"},
		{"sort a list", "python", "sorted"},
		{"sort a list", "rust", "slice::sort"},
		{"connect sqlite database", "go", "database/sql"},
		{"connect sqlite database", "python", "sqlite3.connect"},
		{"connect sqlite database", "rust", "rusqlite::Connection"},
		{"read csv", "go", "csv.Reader"},
		{"read csv", "python", "csv.DictReader"},
		{"read csv", "rust", "csv::Reader"},
		{"run external command", "go", "exec.Command"},
		{"run external command", "python", "subprocess.run"},
		{"run external command", "rust", "std::process::Command"},
		{"split text", "go", "strings.Split"},
		{"split text", "python", "str.split"},
		{"split text", "rust", "str::split"},
		{"check file exists", "go", "os.Stat"},
		{"check file exists", "python", "pathlib.Path.exists"},
		{"check file exists", "rust", "Path::try_exists"},
		{"current working directory", "go", "os.Getwd"},
		{"current working directory", "python", "pathlib.Path.cwd"},
		{"current working directory", "rust", "std::env::current_dir"},
		{"create temporary file", "go", "os.CreateTemp"},
		{"create temporary file", "python", "tempfile.TemporaryDirectory"},
		{"create temporary file", "rust", "tempfile::tempdir"},
		{"database transaction commit", "go", "sql.DB.BeginTx"},
		{"database transaction commit", "python", "sqlite3.Connection.commit"},
		{"database transaction commit", "rust", "rusqlite::Connection::transaction"},
		{"database single row query", "go", "sql.DB.QueryRowContext"},
		{"database single row query", "python", "sqlite3.Cursor.fetchone"},
		{"database single row query", "rust", "rusqlite::Connection::query_row"},
		{"replace text", "go", "strings.ReplaceAll"},
		{"replace text", "python", "str.replace"},
		{"replace text", "rust", "str::replace"},
		{"file metadata size", "python", "pathlib.Path.stat"},
		{"file metadata size", "rust", "std::fs::metadata"},
		{"join tables", "sql", "INNER JOIN"},
		{"count rows", "sql", "COUNT"},
		{"create table", "sql", "CREATE TABLE"},
		{"database transaction commit", "sql", "COMMIT"},
		{"list tables", "sql", "SQLite .tables"},
		{"list tables", "sql", "psql list tables"},
		{"stored procedure", "sql", "CREATE PROCEDURE / CALL"},
		{"explain query plan", "sql", "SQLite EXPLAIN QUERY PLAN"},
		{"foreign key", "sql", "FOREIGN KEY"},
		{"running total", "sql", "Running total"},
	}
	for _, tc := range tests {
		t.Run(tc.lang+"/"+tc.query, func(t *testing.T) {
			results, err := idx.Search(ctx, tc.query, tc.lang, 15)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range results {
				if entry.Name == tc.want {
					return
				}
			}
			t.Errorf("expected %s in first 15 results for %q; got %v", tc.want, tc.query, results)
		})
	}
}
