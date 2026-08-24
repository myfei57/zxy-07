package token

import (
	"strings"
	"unicode"
)

// Tokenize splits text into normalized lower-case terms.
func Tokenize(text string) []string {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		t := strings.ToLower(f)
		if t == "" {
			continue
		}
		out = append(out, t)
	}
	return out
}

// Counts maps each term to its frequency in a document.
func Counts(text string) map[string]int {
	counts := make(map[string]int)
	for _, t := range Tokenize(text) {
		counts[t]++
	}
	return counts
}
