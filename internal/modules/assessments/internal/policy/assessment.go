package policy

import (
	"unicode/utf8"

	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
)

// ViewSchemaID is the public identity of the Assessments view. It is defined
// here once; the module root, the projection contribution and the
// delete-restore source refer to it.
const ViewSchemaID = "cartulary.view.assessments.v1"

const MaxInitialSupportReferences = 64

// RationaleMaxScalars is the length bound of the rationale's string contract,
// multiline_body_v1 (Core 01 REQ-01-491), in Unicode scalar values after
// normalization.
const RationaleMaxScalars = 16384

// NormalizeRationale applies multiline_body_v1 to submitted rationale text:
// CRLF and bare CR become LF, the text is NFC-normalized and trimmed, and LF
// and TAB are the only admitted controls. Unicode format characters are source
// data. It reports false for text that normalizes to empty, holds another C0
// or C1 control, or exceeds RationaleMaxScalars.
func NormalizeRationale(raw string) (string, bool) {
	normalized, valid := fieldnorm.NormalizeNote(raw)
	if !valid || utf8.RuneCountInString(normalized) > RationaleMaxScalars {
		return "", false
	}
	return normalized, true
}

// CanonicalRationale reports whether value is a rationale in its stored form,
// which equals its own normalization. Every path that stores, restores or
// imports a rationale holds it to this one predicate, whatever delivered it.
func CanonicalRationale(value string) bool {
	normalized, valid := NormalizeRationale(value)
	return valid && normalized == value
}

func ValidSubjectType(value string) bool {
	return value == "host" || value == "identity"
}

func ValidState(value string) bool {
	switch value {
	case "unknown", "suspected", "confirmed", "disproven", "cleared":
		return true
	default:
		return false
	}
}

func ConfidenceBand(score *int) (string, bool) {
	switch {
	case score == nil:
		return "unset", true
	case *score >= 0 && *score <= 39:
		return "low", true
	case *score >= 40 && *score <= 69:
		return "medium", true
	case *score >= 70 && *score <= 100:
		return "high", true
	default:
		return "", false
	}
}
