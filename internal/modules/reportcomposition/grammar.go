package reportcomposition

import (
	"encoding/json"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The scalar contracts of Table 4-C and the Reporting scalars REQ-RC-019a
// imports. Each is a pure test of a decoded value; its caller names the
// member that fails.

// maxFiniteInteger is the magnitude bound of Reporting finite_integer.
const maxFiniteInteger = 9007199254740991

// finiteInteger reads a Reporting finite_integer: a JSON integer token in its
// shortest decimal spelling, without fraction, exponent or "-0", of
// magnitude at most 2^53-1. The strict decoder keeps the token as written.
func finiteInteger(value any) (int64, bool) {
	number, isNumber := value.(json.Number)
	if !isNumber {
		return 0, false
	}
	parsed, err := strconv.ParseInt(number.String(), 10, 64)
	if err != nil || parsed < -maxFiniteInteger || parsed > maxFiniteInteger || strconv.FormatInt(parsed, 10) != number.String() {
		return 0, false
	}
	return parsed, true
}

// validLocalID is Table 4-C local_id: 1 to 64 characters from A-Z, a-z,
// 0-9, "_" and "-".
func validLocalID(value string) bool {
	if value == "" || len(value) > 64 {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !('A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

// validDiagramRef is Table 4-C diagram_ref: 1 to 128 Unicode scalar values
// without controls or whitespace.
func validDiagramRef(value string) bool {
	if value == "" || utf8.RuneCountInString(value) > 128 {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// validLineText is Table 4-C line_text: a string without C0 or C1 controls.
func validLineText(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// validBlockText is Table 4-C block_text: a string whose only controls are
// LF and HT.
func validBlockText(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return false
		}
	}
	return true
}

// validInlineText is Table 4-C inline_text: block_text on one line, with at
// least one scalar value. HT is its only control.
func validInlineText(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) && r != '\t' {
			return false
		}
	}
	return true
}

// validItemText is the inline_text of a badge, a swatch or a strip segment:
// at most 200 scalar values.
func validItemText(value string) bool {
	return validInlineText(value) && scalarCount(value) <= maxItemText
}

// validIdentifier is Reporting identifier (Reporting Table 8-A): 1 to 128
// Unicode scalar values, no C0 or C1 control, no leading or trailing
// whitespace, and no "/", "\" or "#".
func validIdentifier(value string) bool {
	if value == "" || utf8.RuneCountInString(value) > 128 || strings.TrimSpace(value) != value {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) || r == '/' || r == '\\' || r == '#' {
			return false
		}
	}
	return true
}

// validSHA256Hex is Reporting sha256_hex: exactly 64 lowercase hexadecimal
// characters.
func validSHA256Hex(value string) bool {
	if len(value) != 64 {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !('0' <= c && c <= '9' || 'a' <= c && c <= 'f') {
			return false
		}
	}
	return true
}

// scalarCount is a string's length in Unicode scalar values, the unit of
// every text bound of §§7 and 13.
func scalarCount(value string) int {
	return utf8.RuneCountInString(value)
}
