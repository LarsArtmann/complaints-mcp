package domain

import "strings"

// FirstNonBlank returns value unless it is blank, in which case it returns
// fallback. A value is blank when it is empty or only whitespace.
func FirstNonBlank(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}

	return value
}

// NormalizeText folds text for duplicate detection: it is case folded and
// its whitespace is collapsed.
func NormalizeText(text string) string {
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}

// Shorten abbreviates text to at most limit runes. Abbreviated text ends
// with an ellipsis.
func Shorten(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}

	return strings.TrimSpace(string(runes[:limit])) + "..."
}
