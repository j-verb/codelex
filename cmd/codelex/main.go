package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/j-verb/codelex/internal/catalog"
	"github.com/j-verb/codelex/internal/reference"
	"github.com/j-verb/codelex/internal/tui"
)

const usage = `CodeLex — offline programming dictionary

Usage:
  codelex [--lang go|python|rust|sql]       Interactive search
  codelex search QUERY [--lang LANG]    Search by goal, package, name
  codelex show NAME [--lang LANG]       Show exact reference(s)
  codelex compare QUERY                 Compare top results per language
  codelex list [--lang LANG]            List dictionary entries
  codelex help                          Show this help

Examples:
  codelex search "create a workspace"
  codelex search "parse JSON" --lang go
  codelex show os.ReadFile
  codelex --lang sql
  codelex search "join tables" --lang sql
  codelex compare "write a file"
`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "codelex:", err)
		os.Exit(1)
	}
}

// Language filters can precede or follow the query.
func parseArgs(args []string) (rest []string, lang string, err error) {
	seen := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		var value string
		switch {
		case arg == "--lang" || arg == "-l":
			if i+1 >= len(args) {
				return nil, "", fmt.Errorf("%s needs a language", arg)
			}
			i++
			value = args[i]
		case strings.HasPrefix(arg, "--lang="):
			value = strings.TrimPrefix(arg, "--lang=")
		default:
			rest = append(rest, arg)
			continue
		}
		if seen {
			return nil, "", fmt.Errorf("only one language filter is allowed")
		}
		seen = true
		var ok bool
		lang, ok = catalog.ParseLanguage(value)
		if !ok || value == "" {
			return nil, "", fmt.Errorf("unknown language %q (choose go, python, rust, sql or all)", value)
		}
	}
	return rest, lang, nil
}

func run(args []string, out io.Writer) error {
	args, lang, err := parseArgs(args)
	if err != nil {
		return err
	}
	cmd := "interactive"
	query := ""
	if len(args) != 0 {
		cmd = args[0]
		query = strings.TrimSpace(strings.Join(args[1:], " "))
		switch cmd {
		case "help", "--help", "-h":
			_, err := fmt.Fprint(out, usage)
			return err
		case "search", "show", "compare":
			if query == "" {
				return fmt.Errorf("%s requires a query or name", cmd)
			}
			if cmd == "compare" && lang != "" {
				return fmt.Errorf("compare searches all languages; omit --lang")
			}
		case "list":
			if len(args) != 1 {
				return fmt.Errorf("list takes no query")
			}
		default:
			return fmt.Errorf("unknown command %q; see --help", cmd)
		}
	}

	entries, err := catalog.Entries()
	if err != nil {
		return err
	}
	ctx := context.Background()
	index, err := reference.New(ctx, entries)
	if err != nil {
		return err
	}
	defer index.Close()

	switch cmd {
	case "interactive":
		_, err := tea.NewProgram(tui.New(index, lang), tea.WithAltScreen(), tea.WithOutput(out)).Run()
		return err
	case "list":
		results, err := index.Search(ctx, "", lang, 500)
		if err != nil {
			return err
		}
		return printList(out, results)
	case "search":
		results, err := index.Search(ctx, query, lang, 15)
		if err != nil {
			return err
		}
		return printList(out, results)
	case "show":
		found := false
		for _, e := range entries {
			if strings.EqualFold(e.Name, query) && (lang == "" || e.Domain == lang) {
				found = true
				if err := writeEntry(out, e); err != nil {
					return err
				}
			}
		}
		if !found {
			return fmt.Errorf("no exact entry for %q; try search", query)
		}
	case "compare":
		// Rank each language independently so one language never crowds out another.
		for _, language := range catalog.Languages {
			if _, err := fmt.Fprintf(out, "\n=== %s ===\n", catalog.LanguageName(language)); err != nil {
				return err
			}
			results, err := index.Search(ctx, query, language, 3)
			if err != nil {
				return err
			}
			if len(results) == 0 {
				if _, err := fmt.Fprintln(out, "No relevant entry in the starter catalog."); err != nil {
					return err
				}
				continue
			}
			for _, entry := range results {
				if err := writeEntry(out, entry); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func printList(out io.Writer, entries []reference.Entry) error {
	if len(entries) == 0 {
		_, err := fmt.Fprintln(out, "No matches. Try a shorter query or another language.")
		return err
	}
	for _, e := range entries {
		if _, err := fmt.Fprintf(out, "[%s] %s — %s\n  %s\n", catalog.LanguageName(e.Domain), e.Name, e.Kind, e.Summary); err != nil {
			return err
		}
	}
	return nil
}

func writeEntry(out io.Writer, e reference.Entry) error {
	var b strings.Builder
	fmt.Fprintf(&b, "[%s] %s — %s\n%s\n%s\n\nPackage/module: %s\nSignature/syntax:\n%s\n\nExample:\n%s\n",
		catalog.LanguageName(e.Domain), e.Name, e.Category, e.Summary, e.Details, e.Package, e.Signature, e.Usage)
	if len(e.Arguments) != 0 {
		b.WriteString("\nArguments / imports:\n")
		for _, arg := range e.Arguments {
			fmt.Fprintf(&b, "  %s\n", arg)
		}
	}
	if e.Risk != "" {
		fmt.Fprintf(&b, "\nNote: %s\n", e.Risk)
	}
	if len(e.Related) != 0 {
		fmt.Fprintf(&b, "Related: %s\n", strings.Join(e.Related, ", "))
	}
	fmt.Fprintf(&b, "Reference: %s\n\n", e.Source)
	_, err := fmt.Fprint(out, b.String())
	return err
}
