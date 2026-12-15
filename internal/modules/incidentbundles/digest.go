package incidentbundles

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
)

// hashBytes returns the SHA-256 digest of data.
func hashBytes(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}

// hashHex returns the lowercase hexadecimal SHA-256 digest of data.
func hashHex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// isLowerHexSHA256 reports whether value is a SHA-256 digest written as 64
// lowercase hexadecimal characters, the only digest spelling bundles carry.
func isLowerHexSHA256(value string) bool {
	return len(value) == sha256.Size*2 && strings.Trim(value, "0123456789abcdef") == ""
}

// canonicalStringSet returns the distinct non-empty values in ascending order.
// The result is never nil.
func canonicalStringSet(values []string) []string {
	seen := map[string]struct{}{}
	for _, value := range values {
		if value != "" {
			seen[value] = struct{}{}
		}
	}
	result := make([]string, 0, len(seen))
	for value := range seen {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
