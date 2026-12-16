package reportcomposition

import (
	"encoding/json"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
)

func validateAuthoredTexts(raw json.RawMessage, roles map[string]string) []compositionFinding {
	items, issues := decodeObjectArray(raw, "authored_texts")
	if len(issues) > 0 {
		return attributeCompositionFindings(issues, 2, -1)
	}
	issues = append(issues, duplicateIDIssuesFromItems(items, "authored_text_id", "authored_text_id", 2)...)
	for index, item := range items {
		issue := compositionIssueAt(2, index)
		if !objectHasOnly(item, "authored_text_id", "text_role", "body", "disclosure_partition_ref") {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"field": "authored_texts"}))
			continue
		}
		id, _ := item["authored_text_id"].(string)
		role, _ := item["text_role"].(string)
		body, bodyOK := item["body"].(string)
		partition, _ := item["disclosure_partition_ref"].(string)
		if !validCompositionIdentifier(id) || !bodyOK || !validAuthoredDisclosurePartition(partition) || !validTextRole(role) {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"authored_text_id": id}))
			continue
		}
		roles[id] = role
		if code := validateAuthoredBody(role, body); code != codeNone {
			issues = append(issues, issue(code, map[string]any{"authored_text_id": id}))
		}
	}
	return issues
}

// Authoring validates the Reporting-owned grammar, not Party existence or
// recipient eligibility. Those require the independently frozen render input.
func validAuthoredDisclosurePartition(ref string) bool {
	if ref == "public" || ref == "internal_only" {
		return true
	}
	segment, ok := strings.CutPrefix(ref, "party:")
	if !ok || !utf8.ValidString(segment) || utf8.RuneCountInString(segment) < 1 || utf8.RuneCountInString(segment) > 128 {
		return false
	}
	for _, r := range segment {
		if unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune(":/\\#", r) {
			return false
		}
	}
	return true
}

func validTextRole(role string) bool {
	switch role {
	case "title_override", "speaker_notes", "authored_text":
		return true
	default:
		return false
	}
}

func validateAuthoredBody(role string, body string) ValidationCode {
	if !utf8.ValidString(body) || strings.TrimSpace(body) == "" {
		if role == "title_override" {
			return CodeAuthoredTitleLimitExceeded
		}
		return CodeAuthoredTextLimitExceeded
	}
	for _, r := range body {
		if r == '\r' || r == '\t' || r == 0 || (r < 0x20 && r != '\n') || (r >= 0x7f && r <= 0x9f) {
			if role == "title_override" {
				return CodeAuthoredTitleLimitExceeded
			}
			return CodeAuthoredTextLimitExceeded
		}
		if role == "title_override" && r == '\n' {
			return CodeAuthoredTitleLimitExceeded
		}
	}
	// Reporting's hard limits: no template can admit more, and Reporting
	// applies the operative limit its template declares (Table 9-B).
	length := utf8.RuneCountInString(body)
	if role == "title_override" && length > textcontract.AuthoredTitleHardLimit {
		return CodeAuthoredTitleLimitExceeded
	}
	if role == "authored_text" && length > textcontract.AuthoredTextHardLimit {
		return CodeAuthoredTextLimitExceeded
	}
	if role == "speaker_notes" && length > textcontract.SpeakerNotesHardLimit {
		return CodeAuthoredTextLimitExceeded
	}
	if malformedSubjectPlaceholder(body) {
		return CodeAuthoredSubjectRefUnresolved
	}
	return codeNone
}

func malformedSubjectPlaceholder(body string) bool {
	offset := 0
	for {
		relativeStart := strings.Index(body[offset:], "{{subject:")
		if relativeStart < 0 {
			return false
		}
		start := offset + relativeStart
		end := strings.Index(body[start:], "}}")
		if end < 0 {
			return true
		}
		inner := body[start+len("{{subject:") : start+end]
		if strings.TrimSpace(inner) == "" {
			return true
		}
		offset = start + end + len("}}")
	}
}
