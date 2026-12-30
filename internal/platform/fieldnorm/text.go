package fieldnorm

import (
	"github.com/JochiRaider/cartulary/internal/gen/stringcontracts"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm/casefold"
)

// TextComparison identifies the ordering in workbook and candidate cursors.
const TextComparison = "fold.v1"

// FoldCase applies the same Unicode default fold as the generated browser table.
func FoldCase(value string) string { return casefold.FoldCase(value) }

// TextSortKey is the REQ-01-488 comparison substrate for labels: Unicode NFC
// normalization followed by locale-independent Unicode case folding. Callers
// compare keys bytewise (Unicode scalar order); no locale collation applies.
func TextSortKey(value string) string {
	return FoldCase(nfc(value))
}

// NormalizeTagLabel applies tag_label_v1 (REQ-01-494) and returns the stored
// label and the key that decides whether two labels are one tag.
func NormalizeTagLabel(raw string) (string, string, bool) {
	label, ok := RequiredText(stringcontracts.TagLabelV1, raw)
	if !ok {
		return "", "", false
	}
	return label, TextSortKey(label), true
}

func IsCanonicalTagLabel(label, comparison string) bool {
	source, key, ok := NormalizeTagLabel(label)
	return ok && source == label && key == comparison
}

func AutoResolutionCandidateText(raw string) (string, bool) {
	normalized, ok := RequiredText(stringcontracts.MentionTokenTextV1, raw)
	if !ok {
		return "", false
	}
	return FoldCase(normalized), true
}

func NormalizeIdentifier(identifierClass string, raw string) (string, bool) {
	normalized, ok := normalizeEntityIdentifier(raw)
	if !ok {
		return "", false
	}
	switch identifierClass {
	case "aad_device_id", "fqdn", "hostname", "aad_object_id", "upn", "email", "sam_account_name":
		return entityUnicode().Lowercase.apply(normalized), true
	case "sid":
		return entityUnicode().SIDUppercase.apply(normalized), true
	default:
		return "", false
	}
}
