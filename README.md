# CodeLex

An offline terminal dictionary for programming. Search for what you want to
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

## Use

```sh
./build/codelex
./build/codelex --lang go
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
| Tab | Cycle All, Go, Python, Rust |
| F3 | Toggle cross-language comparison (top three matches per language) |
| Page Up / Page Down | Scroll the selected reference |
| Esc / Ctrl+C | Quit |

Enter the same task in comparison mode to see independently ranked Go,
Python, and Rust matches. The direct CLI compare command prints detailed
entries in language groups. It is not a promise that every matching
function is interchangeable.

## Catalog

The expanded catalog includes 355 curated entries: 115 Go, 113 Python, 127 Rust.
Coverage includes collections, strings, regular expressions, directory
traversal, temporary files, CSV, SQLite, concurrency primitives, error
handling, subprocesses, time, hashing, debugging, testing and developer tools.
The latest 99 entries extend parameterized SQL queries, transactions, prepared
statements, nullable values, result iteration, collection operations, text
conversion, file metadata, testing and build tooling. These are language-specific
database APIs, not a separate SQL-language catalog.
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
- Search for "create a workspace" in each language.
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
- Browse with no query and confirm all 355 entries are accessible.

The project owner reported successful local builds and tests for the initial
and expanded previews and approved the revised terminal layout. Automated CI
verification is not yet configured. The dictionary is not a full index of
standard libraries or package registries. Future work
includes documentation imports, broader catalog coverage, better search
evaluation, and optional project-language detection. No AI integration is
planned.
