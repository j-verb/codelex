# CodeLex

An offline terminal dictionary for programming and SQL database development. Search for what you want to
accomplish, find the relevant function, package, project file or concept, and
read its definition, syntax and example without leaving your terminal.

CodeLex is a companion to [Linux Explorer](https://github.com/j-verb/linux-explorer).
It uses Go, Bubble Tea, Bubbles, Lip Gloss, and SQLite FTS5. **No AI model, API
key, network service or database server is needed for search.**

## Build

Go 1.23 or newer is required. From the repository root:

```sh
go version
go mod download
mkdir -p build
go build -o build/codelex ./cmd/codelex
go test ./...
go vet ./...
```

The first `go mod download` needs internet access to fetch the pinned modules
recorded in `go.mod` and `go.sum`. Run `go mod tidy` after dependency changes
and review the resulting module files. The pure-Go SQLite driver includes FTS5 and
does not require an external SQLite executable. Python and Rust installations
are not needed to use the reference.

Run build commands from the repository root (the directory containing `go.mod`).
The executable above is `build/codelex`, not a binary under `cmd/codelex`.
When updating an existing checkout, run `git pull --ff-only` and rebuild. If you
prefer the executable in the repository root, use `go build -o codelex ./cmd/codelex`
and launch `./codelex` instead of `./build/codelex`.

### Optional user-local installation

From the repository root after building to `build/codelex`:

```sh
install -Dm755 build/codelex ~/.local/bin/codelex
```

Ensure `~/.local/bin` is on your PATH. Repeat the install after rebuilding
so the command `codelex` uses the newest executable.

## Use

```sh
./build/codelex
./build/codelex --lang go
./build/codelex --lang sql
./build/codelex search "join tables" --lang sql
./build/codelex search "list tables" --lang sql
./build/codelex show "LEFT JOIN" --lang sql
./build/codelex search "create a workspace"
./build/codelex search "handle errors" --lang rust
./build/codelex show os.ReadFile
./build/codelex show go.work
./build/codelex show "Cargo workspace"
./build/codelex compare "write a file"
./build/codelex list --lang python
```

With no arguments, CodeLex opens an interactive dictionary. The language tabs
highlight the active language, and the results and reference panels use
language-specific accents. The reference prioritizes its signature and code
example, and the layout stacks vertically in narrow terminal panes.

| Key | Action |
| --- | --- |
| Type | Update live search |
| Up / Down (Ctrl+P / Ctrl+N) | Select a result |
| Tab | Cycle All, Go, Python, Rust, SQL |
| F3 | Toggle cross-language comparison (top three matches per language) |
| Page Up / Page Down | Scroll the selected reference |
| Esc / Ctrl+C | Quit |

Enter the same task in comparison mode to see independently ranked Go,
Python, Rust and SQL matches. The direct CLI compare command prints detailed
entries in language groups. It is not a promise that every matching
function is interchangeable.

## Catalog

The catalog includes 485 curated entries: 115 Go, 113 Python, 127 Rust, and 130 SQL.
Coverage includes collections, strings, regular expressions, directory
traversal, temporary files, CSV, SQLite, concurrency primitives, error
handling, subprocesses, time, hashing, debugging, testing and developer tools.
The programming-language entries cover parameterized SQL queries, transactions, prepared
statements, nullable values, result iteration, collection operations, text
conversion, file metadata, testing and build tooling.

The SQL tab covers SELECT, joins, CTEs, aggregates, window functions, DML,
schema design, indexes, constraints, transactions, PostgreSQL functions,
procedures, triggers, query plans, SQLite pragmas, and psql/sqlite3 shell tools.
Each SQL entry explicitly labels PostgreSQL + SQLite, PostgreSQL, SQLite,
psql CLI, or sqlite3 CLI, with version notes and warnings where appropriate.
The catalog is a reference only: CodeLex never executes examples or connects
to an external database. SQL examples assume illustrative tables such as
users, orders, products, employees and departments. Command-line examples
are labeled separately from SQL statements.

For a tmux pane dedicated to the database reference, start it with
`./build/codelex --lang sql`. Tab still switches to the other languages.
If you installed CodeLex into `~/.local/bin`, create a dedicated tmux window:

```sh
tmux new-window -n SQL "$HOME/.local/bin/codelex --lang sql"
```

The compact layout supports panes of at least 35 columns by 12 rows; enlarge
the pane if you need more room to read longer examples.
It covers common operations, language constructs, workspace and project files,
dependency tools, standard-library packages, and a few widely used external
crates. Examples and source links are informational, never executed or opened
automatically. Third-party examples identify installation requirements.

Examples are **snippets**, not all standalone programs. Place Go fragments in
a function and add the indicated imports and package declaration; Rust snippets
using `?` need a compatible Result-returning function (for example,
`fn main() -> Result<(), Box<dyn std::error::Error>>` with `Ok(())` at the end).
Python examples are generally usable as scripts. Signatures with ellipses
are abbreviated for reference.

| Source directory | Responsibility |
| --- | --- |
| cmd/codelex | Executable and CLI parsing |
| internal/reference | Domain-agnostic SQLite index and FTS query processing |
| internal/catalog | Embedded, per-language JSON dictionary |
| internal/tui | Terminal search, selection and comparison |

Each language has its own JSON file. A record has a stable ID
(`go:os.ReadFile`, for example), domain, kind, name, package or module,
category, definition, syntax/signature, example, argument notes, keywords,
related entries, caution and documentation URL.

At startup the application seeds an in-memory SQLite FTS5 index from the
embedded files. Search strips common filler words, expands a curated synonym
dictionary, supports prefix matching and English Porter stemming, and uses
weighted BM25 ranking with priority for exact names. The query is safely
tokenized and passed as a parameter. Exact punctuation-only symbols can
also be looked up. Searches may miss unusually phrased questions; shorten
a query or add targeted keywords to improve retrieval.

No local database files are created. Catalog changes are included after
rebuilding the binary.

The search design follows Linux Explorer's Go preview. CodeLex includes its
own adapted implementation for now so you can build it independently of the
Linux Explorer repository. Extracting a single common module can follow
once both interfaces and tests are stable. GPL-3.0 licensing is retained from
Linux Explorer.

## Local verification checklist

- Run the build, unit tests and go vet commands above.
- Search "read a file" using all languages, then use Tab.
- Search for "create a workspace" in Go, Python and Rust.
- Open SQL directly using `--lang sql`; search "join tables", "list tables",
  "database transaction commit", "foreign key", and "running total".
- Verify SQL and Compare tabs remain visible at 35 columns.
- Search "parse JSON" and "install a dependency".
- Compare "write a file" in the terminal and via the CLI.
- Verify exact names, including go.mod, Cargo.toml, os.ReadFile, and `?`.
- Open a project file or package entry, examine its syntax and scroll.
- Check the colored tabs, selection highlight, code blocks and bordered
  panels at wide and narrow terminal sizes. Check scrolling and no-match
  behavior; quit with Esc.
- Repeat search offline.
- Compare "connect sqlite database", "sort a list", "read csv",
  "run external command", "split text", and "check file exists".
- Browse with no query and confirm all 485 entries are accessible.

All 91 shared and SQLite-specific SQL examples are exercised against disposable
in-memory SQLite fixtures in the catalog tests. PostgreSQL-only statements
and external CLI examples require their own environments and are not executed
by CodeLex or this test suite.

The project owner reported successful local builds and tests for the initial
and expanded previews and approved the revised terminal layout. Automated CI
verification is not yet configured. The dictionary is not a full index of
standard libraries or package registries. Future work
includes documentation imports, broader catalog coverage, better search
evaluation, and optional project-language detection. No AI integration is
planned.
