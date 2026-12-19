package fieldnorm

import (
	"regexp"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// IsTokenRune reports whether r belongs to a full_text token: Core 01
// REQ-01-042 splits text into maximal runs of Unicode letters or Unicode
// numbers, and every other code point separates tokens.
func IsTokenRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r)
}

var markedBase = regexp.MustCompile(`[\pL\pN]\pM+`)

// TokenSpelling serializes a folded comparison key as one replayable run
// of letters and numbers (REQ-01-042). Only compose clusters created by
// folding. NFC of the entire key could also join unrelated Hangul jamo.
// The lowercase dotted i has no single lowercase composed equivalent.
func TokenSpelling(key string) string {
	if !markedBase.MatchString(key) {
		return key
	}
	return markedBase.ReplaceAllStringFunc(key, func(cluster string) string {
		if cluster == "i\u0307" {
			return "İ"
		}
		return norm.NFC.String(cluster)
	})
}

// TokenSeparatorPattern is a PostgreSQL regular expression that matches one
// or more code points outside IsTokenRune. Splitting stored text on it gives
// the tokens canonicalTokens gives for the same text, before folding: it is
// built from the Unicode tables IsTokenRune reads, as a bracket expression of
// the token ranges, so the database's locale plays no part.
var TokenSeparatorPattern = sync.OnceValue(func() string {
	var pattern strings.Builder
	pattern.WriteString("[^")
	for low := rune(0); low <= unicode.MaxRune; low++ {
		if !IsTokenRune(low) {
			continue
		}
		high := low
		for high < unicode.MaxRune && IsTokenRune(high+1) {
			high++
		}
		// No letter or number is special inside a bracket expression.
		pattern.WriteRune(low)
		if high > low {
			pattern.WriteByte('-')
			pattern.WriteRune(high)
		}
		low = high
	}
	pattern.WriteString("]+")
	return pattern.String()
})
