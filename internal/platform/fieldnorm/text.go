package fieldnorm

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm/casefold"
	"golang.org/x/text/unicode/norm"
)

// TextComparison identifies the ordering in workbook and candidate cursors.
const TextComparison = "fold.v1"

// FoldCase applies the same Unicode default fold as the generated browser table.
func FoldCase(value string) string { return casefold.FoldCase(value) }

// TextSortKey is the REQ-01-488 comparison substrate for labels: Unicode NFC
// normalization followed by locale-independent Unicode case folding. Callers
// compare keys bytewise (Unicode scalar order); no locale collation applies.
func TextSortKey(value string) string {
	return FoldCase(norm.NFC.String(value))
}

// NormalizeAliasText implements alias_text_v1. Alias text intentionally rejects
// only the C0/C1 ranges owned by the public contract; other Unicode format
// characters are not broadened into an undocumented rejection class.
func NormalizeAliasText(raw string) (string, bool) {
	normalized := norm.NFC.String(strings.TrimFunc(raw, unicode.IsSpace))
	if normalized == "" {
		return "", false
	}
	count := 0
	for _, r := range normalized {
		if r <= '\u001f' || (r >= '\u007f' && r <= '\u009f') {
			return "", false
		}
		count++
		if count > 256 {
			return "", false
		}
	}
	return normalized, true
}

// NormalizeLine applies the shared single-line rules of display_name_line_v1
// and the contracts that reuse them (REQ-01-489..REQ-01-493): NFC, trimmed
// Unicode whitespace, interior whitespace preserved, and every C0/C1 control
// rejected. Unicode format characters such as ZWNJ and ZWJ remain source data.
// Callers enforce their contract's length bound.
func NormalizeLine(raw string) (string, bool) {
	normalized := norm.NFC.String(strings.TrimFunc(raw, unicode.IsSpace))
	if normalized == "" {
		return "", false
	}
	for _, r := range normalized {
		if unicode.Is(unicode.Cc, r) {
			return "", false
		}
	}
	return normalized, true
}

// LineContractMaxScalars returns the length bound, in Unicode scalar values
// after normalization, of a single-line string contract that
// NormalizeContractLine serves, and whether it serves the contract.
func LineContractMaxScalars(contractID string) (int, bool) {
	switch contractID {
	case "display_name_line_v1": // REQ-01-489
		return 256, true
	case "single_line_title_v1": // REQ-01-490
		return 512, true
	case "entity_identifier_text_v1": // REQ-01-495a
		return 256, true
	case "email_address_v1": // REQ-01-497
		return 320, true
	default:
		return 0, false
	}
}

// NormalizeContractLine normalizes text under the named single-line string
// contract: the NormalizeLine rules, the contract's length bound, and for
// email_address_v1 no interior whitespace and exactly one "@" between
// non-empty parts. It reports false for text the contract rejects, for text
// that normalizes to empty, and for a contract it does not serve. What empty
// input means, a clear or an invalid value, is the binding's to decide
// (REQ-01-488), so a caller settles that before calling. Comparison forms,
// such as the folded email or an identifier's claim key, are not this
// function's.
func NormalizeContractLine(contractID string, raw string) (string, bool) {
	limit, served := LineContractMaxScalars(contractID)
	if !served {
		return "", false
	}
	normalized, ok := NormalizeLine(raw)
	if !ok || utf8.RuneCountInString(normalized) > limit {
		return "", false
	}
	if contractID == "email_address_v1" {
		if strings.IndexFunc(normalized, unicode.IsSpace) >= 0 {
			return "", false
		}
		local, domain, found := strings.Cut(normalized, "@")
		if !found || local == "" || domain == "" || strings.Contains(domain, "@") {
			return "", false
		}
	}
	return normalized, true
}

// NormalizeTagOperand rejects controls before trimming (REQ-01-494).
// Replayed comparison keys can be longer than the source label.
func NormalizeTagOperand(raw string) (string, bool) {
	if strings.IndexFunc(raw, unicode.IsControl) >= 0 {
		return "", false
	}
	label := norm.NFC.String(strings.TrimFunc(raw, unicode.IsSpace))
	return label, label != ""
}

func NormalizeTagLabel(raw string) (string, string, bool) {
	label, ok := NormalizeTagOperand(raw)
	if !ok || countRunes(label) > 64 {
		return "", "", false
	}
	return label, TextSortKey(label), true
}

func IsCanonicalTagLabel(label, comparison string) bool {
	source, key, ok := NormalizeTagLabel(label)
	return ok && source == label && key == comparison
}

func countRunes(value string) int {
	count := 0
	for range value {
		count++
	}
	return count
}

// ReasonNoteMaxScalars is the reason_note_v1 length bound (REQ-01-496).
const ReasonNoteMaxScalars = 4096

// NormalizeMultiline applies the rules multiline_body_v1 and reason_note_v1
// share (REQ-01-491, REQ-01-496). CRLF and bare CR become LF; every C0/C1
// control other than LF and TAB is then rejected before trimming, so trimming
// cannot hide a boundary control; the text is NFC-normalized and trimmed of
// Unicode whitespace. Unicode format characters such as ZWNJ and ZWJ remain
// source data. The result may be empty; callers own requiredness and their
// contract's length bound.
func NormalizeMultiline(raw string) (string, bool) {
	text := strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n", "\n"), "\r", "\n")
	for _, r := range text {
		if r != '\n' && r != '\t' && unicode.Is(unicode.Cc, r) {
			return "", false
		}
	}
	return strings.TrimFunc(norm.NFC.String(text), unicode.IsSpace), true
}

// NormalizeNote applies NormalizeMultiline to a required multiline_body_v1
// value: normalized-empty text is rejected. Callers enforce the length bound.
func NormalizeNote(raw string) (string, bool) {
	normalized, ok := NormalizeMultiline(raw)
	if !ok || normalized == "" {
		return "", false
	}
	return normalized, true
}

// NormalizeReasonNote applies reason_note_v1 (REQ-01-496): NormalizeMultiline
// and at most ReasonNoteMaxScalars. Normalized-empty text is returned as
// valid; the binding decides between clear-to-null and rejection
// (REQ-01-488). A rejected control or an over-long reason returns false, and
// callers must reject the request rather than drop the reason.
func NormalizeReasonNote(raw string) (string, bool) {
	normalized, ok := NormalizeMultiline(raw)
	if !ok || utf8.RuneCountInString(normalized) > ReasonNoteMaxScalars {
		return "", false
	}
	return normalized, true
}

func NormalizeMentionToken(raw string) (string, bool) {
	normalized := norm.NFC.String(raw)
	if normalized == "" {
		return "", false
	}

	var builder strings.Builder
	builder.Grow(len(normalized))

	runeCount := 0
	wroteToken := false
	pendingSpace := false

	for _, r := range normalized {
		if unicode.Is(unicode.Cc, r) {
			return "", false
		}
		if unicode.IsSpace(r) {
			if wroteToken {
				pendingSpace = true
			}
			continue
		}
		if pendingSpace {
			builder.WriteByte(' ')
			runeCount++
			pendingSpace = false
			if runeCount > 256 {
				return "", false
			}
		}
		builder.WriteRune(r)
		runeCount++
		if runeCount > 256 {
			return "", false
		}
		wroteToken = true
	}

	mentionToken := builder.String()
	if mentionToken == "" {
		return "", false
	}
	return mentionToken, true
}

func AutoResolutionCandidateText(raw string) (string, bool) {
	normalized, ok := NormalizeMentionToken(raw)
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
