package fieldnorm

import (
	"strings"
	"unicode/utf8"

	"github.com/JochiRaider/cartulary/internal/gen/stringcontracts"
	"golang.org/x/text/unicode/norm"
)

// TextOutcome says what a string contract makes of a text. Its zero value
// admits nothing.
type TextOutcome uint8

const (
	// TextUnregistered answers for the zero Contract.
	TextUnregistered TextOutcome = iota
	// TextValue is text the contract admits.
	TextValue
	// TextEmpty is text that normalizes to empty. Whether that clears the
	// field or is invalid is the contract's and the binding's to decide
	// (REQ-01-488); BoundText and RequiredText apply that rule.
	TextEmpty
	// TextControl is text that is not UTF-8 or holds a control code point the
	// contract rejects, at an edge included.
	TextControl
	// TextLength is text outside the contract's length bounds.
	TextLength
	// TextForm is text that fails the contract's remaining check, such as the
	// form of an email address.
	TextForm
)

// NormalizeContractText applies one registered string contract to text that a
// caller submits, in the one order of REQ-01-488: NFC, line endings, rejection
// of control code points, trimming and collapse, the remaining check, the
// length bound. It returns the normalized text for TextValue and "" for every
// other outcome. Unicode format characters are source data.
//
// Two rules are not this function's. How two values compare belongs to their
// owner. The class rule of an identifier (CheckIdentifierClass) needs the
// bound field, so the binding applies it.
func NormalizeContractText(contract stringcontracts.Contract, raw string) (string, TextOutcome) {
	return normalizeContractText(contract, raw, nfc)
}

// RequiredText applies contract to a binding that admits no empty text. It
// reports false for text the contract refuses and for normalized-empty text.
func RequiredText(contract stringcontracts.Contract, raw string) (string, bool) {
	normalized, outcome := NormalizeContractText(contract, raw)
	return normalized, outcome == TextValue
}

// BoundText applies contract to a binding that may be clearable. A nil text
// with true clears the field: the binding is clearable and raw normalizes to
// empty (REQ-01-488). It reports false for text the contract refuses, and for
// normalized-empty text where the binding or the contract admits none.
func BoundText(contract stringcontracts.Contract, clearable bool, raw string) (*string, bool) {
	normalized, outcome := NormalizeContractText(contract, raw)
	switch outcome {
	case TextValue:
		return &normalized, true
	case TextEmpty:
		return nil, clearable && contract.NormalizedEmpty() != stringcontracts.EmptyInvalid
	default:
		return nil, false
	}
}

// IsStoredText reports whether text is non-empty and is the form that contract
// stores: the contract admits it and leaves it unchanged. A writer that takes a
// stored value as it is holds it to this rule and repairs nothing.
func IsStoredText(contract stringcontracts.Contract, text string) bool {
	normalized, ok := RequiredText(contract, text)
	return ok && normalized != "" && normalized == text
}

// NormalizeLine applies the rules the single-line contracts share to text that
// no string contract binds: a closed token, or an operand that a query
// compares with stored text. It has no length bound and refuses
// normalized-empty text.
func NormalizeLine(raw string) (string, bool) {
	normalized, ok := normalizedForm(stringcontracts.DisplayNameLineV1, raw, nfc)
	return normalized, ok && normalized != ""
}

func normalizeContractText(contract stringcontracts.Contract, raw string, compose func(string) string) (string, TextOutcome) {
	if contract.IsZero() {
		return "", TextUnregistered
	}
	text, ok := normalizedForm(contract, raw, compose)
	if !ok {
		return "", TextControl
	}
	if text == "" && contract.NormalizedEmpty() != stringcontracts.EmptyValue {
		return "", TextEmpty
	}
	if !passesRemainingCheck(contract.RemainingCheck(), text) {
		return "", TextForm
	}
	if length := utf8.RuneCountInString(text); length < contract.MinScalars() || length > contract.MaxScalars() {
		return "", TextLength
	}
	return text, TextValue
}

// normalizedForm applies the steps that change text. It reports false for
// invalid UTF-8 and for a control code point the contract rejects, which it
// looks for before it trims, so trimming never hides one.
func normalizedForm(contract stringcontracts.Contract, raw string, compose func(string) string) (string, bool) {
	if !utf8.ValidString(raw) {
		return "", false
	}
	text := raw
	if contract.NormalizesNFC() {
		text = compose(text)
	}
	if contract.NormalizesLineEndings() {
		text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	}
	if strings.ContainsFunc(text, contract.RejectsControl) {
		return "", false
	}
	if contract.Trims() {
		text = strings.TrimFunc(text, stringcontracts.IsWhitespace)
	}
	if contract.Collapses() {
		text = strings.Join(strings.FieldsFunc(text, stringcontracts.IsWhitespace), " ")
	}
	return text, true
}

func passesRemainingCheck(check stringcontracts.RemainingCheck, text string) bool {
	switch check {
	case stringcontracts.CheckNone, stringcontracts.CheckIdentifierClass:
		return true
	case stringcontracts.CheckEmailAddress:
		local, domain, found := strings.Cut(text, "@")
		return found && local != "" && domain != "" && !strings.Contains(domain, "@") &&
			!strings.ContainsFunc(text, stringcontracts.IsWhitespace)
	case stringcontracts.CheckTimezoneName:
		_, member := stringcontracts.LookupTimezoneName(text)
		return member
	case stringcontracts.CheckNotOnlyWhitespace:
		return strings.TrimFunc(text, stringcontracts.IsWhitespace) != ""
	default:
		return false
	}
}

// combiningGraphemeJoiner is the separator that x/text inserts into a run of
// more than thirty combining marks. It never composes or decomposes, so NFC
// itself leaves the number of them unchanged.
const combiningGraphemeJoiner = "\u034f"

// nfc returns the Unicode NFC of text. The library's form is stream-safe: it
// may hold separators that text did not, which REQ-01-488 forbids and the
// browser's normalization does not add.
func nfc(text string) string {
	normalized := norm.NFC.String(text)
	if strings.Count(normalized, combiningGraphemeJoiner) == strings.Count(text, combiningGraphemeJoiner) {
		return normalized
	}
	return composeScalars(text,
		func(scalar rune) uint8 { return norm.NFC.PropertiesString(string(scalar)).CCC() },
		func(rune) bool { return true },
	)
}
