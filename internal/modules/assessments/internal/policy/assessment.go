package policy

import (
	"github.com/JochiRaider/cartulary/internal/gen/stringcontracts"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
)

// ViewSchemaID is the public identity of the Assessments view. It is defined
// here once; the module root, the projection contribution and the
// delete-restore source refer to it.
const ViewSchemaID = "cartulary.view.assessments.v1"

const MaxInitialSupportReferences = 64

// NormalizeRationale admits submitted rationale text under its string
// contract, multiline_body_v1 (Core 01 REQ-01-491). A rationale is required, so
// text that normalizes to empty is refused.
func NormalizeRationale(raw string) (string, bool) {
	return fieldnorm.RequiredText(stringcontracts.MultilineBodyV1, raw)
}

// CanonicalRationale reports whether value is a rationale in its stored form.
// Every path that stores, restores or imports a rationale holds it to this one
// predicate, whatever delivered it.
func CanonicalRationale(value string) bool {
	return fieldnorm.IsStoredText(stringcontracts.MultilineBodyV1, value)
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
