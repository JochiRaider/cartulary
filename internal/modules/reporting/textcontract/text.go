// Package textcontract owns the Reporting text rules that other owners apply
// before render: the identifier grammar, the authored-text limits of
// Reporting's template limit table and the diagram label rule of Table 16-B
// and 16-A1. Reporting applies the operative limit its template declares;
// another owner applies the hard limit, which no template can raise.
package textcontract

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// IdentifierMaxScalars bounds a Reporting identifier in Unicode scalar values.
const IdentifierMaxScalars = 128

// ValidIdentifier is Reporting's identifier grammar: 1 to 128 Unicode scalar
// values of valid UTF-8, no leading or trailing whitespace, no C0 or C1
// control, and no '/', '\\' or '#'. Identifiers keep their exact code points;
// a rejected value is never trimmed or folded into an accepted one.
func ValidIdentifier(value string) bool {
	if !utf8.ValidString(value) || value == "" || utf8.RuneCountInString(value) > IdentifierMaxScalars || strings.TrimSpace(value) != value {
		return false
	}
	for _, r := range value {
		if r < 0x20 || r >= 0x7f && r <= 0x9f || r == '/' || r == '\\' || r == '#' {
			return false
		}
	}
	return true
}

// Authored-text limits in Unicode scalar values, per text role.
const (
	AuthoredTitleDefaultLimit = 120
	AuthoredTitleHardLimit    = 120
	AuthoredTextDefaultLimit  = 2000
	AuthoredTextHardLimit     = 5000
	SpeakerNotesDefaultLimit  = 10000
	SpeakerNotesHardLimit     = 25000
)

// Diagram label limits in Unicode scalar values after normalization.
const (
	DiagramLabelDefaultLimit = 120
	DiagramLabelHardLimit    = 240
)

var (
	// ErrLabelConstruct is a label that no Mermaid source may hold.
	ErrLabelConstruct = errors.New("textcontract: invalid diagram label construct")
	// ErrLabelLength is a normalized label longer than the limit applied.
	ErrLabelLength = errors.New("textcontract: diagram label too long")
)

// NormalizeDiagramLabel applies Table 16-B normalization: NFC, then each run
// of whitespace becomes one space. It refuses a label that is not UTF-8 or
// that holds a C0 control other than tab, LF or CR, a C1 control, '<', '>' or
// a code fence (ErrLabelConstruct), and a normalized label of more than limit
// scalar values (ErrLabelLength). It does not truncate.
func NormalizeDiagramLabel(raw string, limit int) (string, error) {
	if !utf8.ValidString(raw) {
		return "", ErrLabelConstruct
	}
	var out strings.Builder
	space := false
	for _, ch := range norm.NFC.String(raw) {
		if (ch < 0x20 && ch != '\n' && ch != '\r' && ch != '\t') || (ch >= 0x7f && ch <= 0x9f) || ch == '<' || ch == '>' {
			return "", ErrLabelConstruct
		}
		if unicode.IsSpace(ch) {
			if !space {
				out.WriteByte(' ')
			}
			space = true
			continue
		}
		space = false
		out.WriteRune(ch)
	}
	label := out.String()
	if strings.Contains(label, "```") {
		return "", ErrLabelConstruct
	}
	if utf8.RuneCountInString(label) > limit {
		return "", ErrLabelLength
	}
	return label, nil
}
