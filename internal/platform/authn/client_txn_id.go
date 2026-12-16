package authn

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// ClientTxnIDMaxBytes bounds a client_txn_id, the key a route receipt is
// stored under: 128 UTF-8 bytes (Core 01 REQ-01-166b).
const ClientTxnIDMaxBytes = 128

// ValidClientTxnID reports whether value is an admissible client_txn_id:
// valid UTF-8, not blank, at most ClientTxnIDMaxBytes bytes and free of C0
// and C1 controls, read as Unicode Cc like every writable string contract of
// this package. The key's identity is exact, so a caller keeps value as sent:
// never trimmed, case-folded or normalized.
func ValidClientTxnID(value string) bool {
	if !utf8.ValidString(value) || strings.TrimSpace(value) == "" || len(value) > ClientTxnIDMaxBytes {
		return false
	}
	for _, r := range value {
		if unicode.Is(unicode.Cc, r) {
			return false
		}
	}
	return true
}
