package database

import (
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// NormalizeSearch returns the common form for search prefixes and indexed names.
func NormalizeSearch(value string) string {
	folded := cases.Fold().String(norm.NFKD.String(value))
	plain := strings.Map(func(r rune) rune {
		if unicode.IsMark(r) {
			return -1
		}
		return r
	}, norm.NFKD.String(folded))
	return strings.Join(strings.Fields(plain), " ")
}
