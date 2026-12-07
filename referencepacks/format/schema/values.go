package schema

import (
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
)

// MaxSafeInteger is the largest magnitude a pack number may have. Every JSON
// consumer carries an integer of that size exactly.
const MaxSafeInteger = 9007199254740991

// The functions below read a value that the strict decoder returned. Each is
// the one statement of its rule: the format packages, the producers and the
// application's verifier all call it.

// Object returns a decoded JSON object.
func Object(value any) (map[string]any, bool) { v, ok := value.(map[string]any); return v, ok }

// Exact returns a decoded object that has every named member and no other.
func Exact(value any, names ...string) (map[string]any, bool) {
	m, ok := Object(value)
	if !ok || len(m) != len(names) {
		return nil, false
	}
	for _, name := range names {
		if _, ok := m[name]; !ok {
			return nil, false
		}
	}
	return m, true
}

// Integer returns a decoded number that is an integer from min to max. A
// number written with a fraction, an exponent, a plus sign or a leading zero
// is not an integer, whatever its value, and neither is negative zero.
func Integer(value any, min, max int64) (int64, bool) {
	n, ok := value.(json.Number)
	if !ok {
		return 0, false
	}
	text := n.String()
	if text == "" || strings.ContainsAny(text, ".eE+") || (len(text) > 1 && text[0] == '0') || text == "-0" {
		return 0, false
	}
	v, err := strconv.ParseInt(text, 10, 64)
	return v, err == nil && v >= min && v <= max
}

// SafeNumbers reports whether every number in a decoded value is an integer
// of at most MaxSafeInteger in magnitude.
func SafeNumbers(value any) bool {
	switch v := value.(type) {
	case json.Number:
		_, ok := Integer(v, -MaxSafeInteger, MaxSafeInteger)
		return ok
	case map[string]any:
		for _, child := range v {
			if !SafeNumbers(child) {
				return false
			}
		}
	case []any:
		for _, child := range v {
			if !SafeNumbers(child) {
				return false
			}
		}
	}
	return true
}

// HexBytes decodes a string that writes exactly size bytes in lower-case
// hexadecimal.
func HexBytes(value any, size int) ([]byte, bool) {
	s, ok := value.(string)
	if !ok || len(s) != size*2 || s != strings.ToLower(s) {
		return nil, false
	}
	b, err := hex.DecodeString(s)
	return b, err == nil
}
