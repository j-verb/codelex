package catalog

import "strings"

var Languages = []string{"go", "python", "rust", "sql"}

func LanguageName(domain string) string {
	switch domain {
	case "go":
		return "Go"
	case "python":
		return "Python"
	case "rust":
		return "Rust"
	case "sql":
		return "SQL"
	default:
		return "All languages"
	}
}

func ParseLanguage(value string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "all", "":
		return "", true
	case "go", "golang":
		return "go", true
	case "python", "py":
		return "python", true
	case "rust", "rs":
		return "rust", true
	case "sql":
		return "sql", true
	default:
		return "", false
	}
}

// NextLanguage cycles All and the available catalog domains in display order.
func NextLanguage(domain string) string {
	if domain == "" {
		return Languages[0]
	}
	for i, lang := range Languages {
		if domain == lang && i+1 < len(Languages) {
			return Languages[i+1]
		}
	}
	return ""
}
