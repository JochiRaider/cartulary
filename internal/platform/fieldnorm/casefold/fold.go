// Package casefold provides the Unicode fold shared by the browser table
// generator and field normalization, without generated-contract dependencies.
package casefold

import (
	"golang.org/x/text/cases"
	"strings"
)

// caseFolder is x/text's full case folding, which its documentation states is
// stateless and safe for concurrent use.
var caseFolder = cases.Fold()

// FoldCase is Unicode full case folding (CaseFolding.txt statuses C and F), the
// one fold Cartulary compares text with, in Go and, through PostgreSQL's
// casefold, in SQL. x/text folds a Cherokee capital letter to its small letter,
// but CaseFolding.txt folds each small letter to its capital and leaves the
// capitals as they are: Unicode 8.0 made Cherokee bicameral and kept the
// capitals as the folded form for stability. Folding never yields a Cherokee
// small letter, so each one x/text writes is mapped to its capital.
func FoldCase(value string) string {
	return strings.Map(cherokeeCapital, caseFolder.String(value))
}

// FoldASCIICase maps the letters A to Z to a to z and leaves every other rune as
// it is, so its result depends on no Unicode, Go, libc or PostgreSQL version.
// PostgreSQL derives the same value with lower(... COLLATE "C").
func FoldASCIICase(value string) string {
	return strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, value)
}

// cherokeeCapital maps a Cherokee small letter (U+AB70..U+ABBF and
// U+13F8..U+13FD) to its capital and leaves every other rune as it is.
func cherokeeCapital(r rune) rune {
	switch {
	case r >= 0xAB70 && r <= 0xABBF:
		return r - 0xAB70 + 0x13A0
	case r >= 0x13F8 && r <= 0x13FD:
		return r - 0x13F8 + 0x13F0
	}
	return r
}
