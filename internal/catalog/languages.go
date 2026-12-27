package catalog

import "strings"

var Languages = []string{"go", "python", "rust"}

func LanguageName(domain string) string {
	switch domain {
	case "go":
		return "Go"
	case "python":
		return "Python"
	case "rust":
		return "Rust"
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
	default:
		return "", false
	}
}
