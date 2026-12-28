package artifacts

import (
	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/artifacts/internal/sourcecatalog"
	"strings"
)

type ValidationError struct {
	Field      string
	ReasonCode mutationreason.Reason
}

func (e *ValidationError) Error() string {
	return "artifacts: invalid mutation request"
}

func validateCreateParams(params createParams) error {
	if _, ok := lookupArtifactSourceSurface(params.ViewSchemaID); !ok {
		return &ValidationError{Field: "view_schema_id", ReasonCode: mutationreason.UnsupportedViewSchema}
	}
	values := params.Values
	for fieldKey, value := range values {
		policy, ok := lookupArtifactSourceField(fieldKey)
		if !ok || policy.ViewSchemaID != params.ViewSchemaID ||
			policy.Kind != sourcecatalog.FieldKindDirect || (!policy.View.Writable && !policy.View.CreateWritable) {
			return &ValidationError{Field: fieldKey, ReasonCode: mutationreason.UnsupportedFieldKey}
		}
		if err := validateArtifactDirectValue(policy, value); err != nil {
			return err
		}
	}
	switch params.ViewSchemaID {
	case NotesViewSchemaID:
		if !hasText(values, "note.title") && !hasText(values, "note.body") {
			return &ValidationError{Field: "payload", ReasonCode: mutationreason.MinimumCreateSignalMissing}
		}
	case CommLogViewSchemaID:
		for _, field := range []string{"comm_log.comm_type", "comm_log.audience", "comm_log.channel_or_meeting", "comm_log.summary"} {
			if !hasText(values, field) {
				return &ValidationError{Field: field, ReasonCode: mutationreason.MissingRequiredField}
			}
		}
		if !validText(values, "comm_log.comm_type", validCommType) {
			return &ValidationError{Field: "comm_log.comm_type", ReasonCode: mutationreason.InvalidValue}
		}
	case HandoffViewSchemaID:
		if !hasUUID(values, "handoff.incoming_owner_user_id") {
			return &ValidationError{Field: "handoff.incoming_owner_user_id", ReasonCode: mutationreason.MissingRequiredField}
		}
		if !hasText(values, "handoff.current_state_summary") {
			return &ValidationError{Field: "handoff.current_state_summary", ReasonCode: mutationreason.MissingRequiredField}
		}
	case StatusReviewViewSchemaID:
		if !hasText(values, "status_review.current_state_summary") {
			return &ValidationError{Field: "status_review.current_state_summary", ReasonCode: mutationreason.MissingRequiredField}
		}
	case LessonViewSchemaID:
		if !hasText(values, "lesson.summary") {
			return &ValidationError{Field: "lesson.summary", ReasonCode: mutationreason.MissingRequiredField}
		}
		if value, ok := values["lesson.closure_state"]; ok && !validClosureState(derefText(value.Text)) {
			return &ValidationError{Field: "lesson.closure_state", ReasonCode: mutationreason.InvalidValue}
		}
	case FindingsViewSchemaID:
		if !hasText(values, "finding.statement") {
			return &ValidationError{Field: "finding.statement", ReasonCode: mutationreason.MissingRequiredField}
		}
		if value, ok := values["finding.kind"]; ok && !validFindingKind(derefText(value.Text)) {
			return &ValidationError{Field: "finding.kind", ReasonCode: mutationreason.InvalidValue}
		}
		if value, ok := values["finding.state"]; ok && !validFindingState(derefText(value.Text)) {
			return &ValidationError{Field: "finding.state", ReasonCode: mutationreason.InvalidValue}
		}
		if value, ok := values["finding.confidence_score"]; ok && value.Number != nil && !validConfidenceScore(*value.Number) {
			return &ValidationError{Field: "finding.confidence_score", ReasonCode: mutationreason.InvalidValue}
		}
	case InvestigativeQueriesViewSchemaID:
		for _, field := range []string{"investigative_query.platform", "investigative_query.purpose", "investigative_query.query_text"} {
			if !hasText(values, field) {
				return &ValidationError{Field: field, ReasonCode: mutationreason.MissingRequiredField}
			}
		}
	case ForensicKeywordsViewSchemaID:
		for _, field := range []string{"forensic_keyword.pattern", "forensic_keyword.reason"} {
			if !hasText(values, field) {
				return &ValidationError{Field: field, ReasonCode: mutationreason.MissingRequiredField}
			}
		}
		if value, ok := values["forensic_keyword.match_mode"]; ok && !validForensicKeywordMatchMode(derefText(value.Text)) {
			return &ValidationError{Field: "forensic_keyword.match_mode", ReasonCode: mutationreason.InvalidValue}
		}
	}
	return nil
}

func validateDirectPatchChange(fieldKey string, value fieldValue) error {
	policy, ok := lookupArtifactSourceField(fieldKey)
	if !ok || policy.Kind != sourcecatalog.FieldKindDirect || (!policy.View.Writable && !policy.View.CreateWritable) {
		return &ValidationError{Field: fieldKey, ReasonCode: mutationreason.UnsupportedFieldKey}
	}
	if err := validateArtifactDirectValue(policy, value); err != nil {
		return err
	}
	if fieldKey == "finding.confidence_score" && value.Number != nil && !validConfidenceScore(*value.Number) {
		return &ValidationError{Field: fieldKey, ReasonCode: mutationreason.InvalidValue}
	}
	if value.Text == nil {
		return nil
	}
	switch fieldKey {
	case "comm_log.comm_type":
		if !validCommType(*value.Text) {
			return &ValidationError{Field: fieldKey, ReasonCode: mutationreason.InvalidValue}
		}
	case "lesson.closure_state":
		if *value.Text != "open" && *value.Text != "closed" {
			return &ValidationError{Field: fieldKey, ReasonCode: mutationreason.InvalidValue}
		}
	case "finding.kind":
		if *value.Text != "finding" && *value.Text != "hypothesis" {
			return &ValidationError{Field: fieldKey, ReasonCode: mutationreason.InvalidValue}
		}
	case "finding.state":
		if *value.Text != "open" && *value.Text != "closed" {
			return &ValidationError{Field: fieldKey, ReasonCode: mutationreason.InvalidValue}
		}
	case "forensic_keyword.match_mode":
		if *value.Text != "literal" && *value.Text != "regex" {
			return &ValidationError{Field: fieldKey, ReasonCode: mutationreason.InvalidValue}
		}
	}
	return nil
}

func validCommType(value string) bool {
	switch value {
	case "meeting", "notification", "approval", "briefing", "handoff":
		return true
	default:
		return false
	}
}

func validClosureState(value string) bool {
	switch value {
	case "open", "closed", "":
		return true
	default:
		return false
	}
}

func validFindingKind(value string) bool {
	switch value {
	case "finding", "hypothesis", "":
		return true
	default:
		return false
	}
}

func validFindingState(value string) bool {
	switch value {
	case "open", "closed", "":
		return true
	default:
		return false
	}
}

func validForensicKeywordMatchMode(value string) bool {
	switch value {
	case "literal", "regex", "":
		return true
	default:
		return false
	}
}

func validConfidenceScore(value int64) bool {
	return value >= 0 && value <= 100
}

func hasText(values map[string]fieldValue, field string) bool {
	value, ok := values[field]
	return ok && value.Text != nil && strings.TrimSpace(*value.Text) != ""
}

func hasUUID(values map[string]fieldValue, field string) bool {
	value, ok := values[field]
	return ok && value.UUID != nil
}

func validText(values map[string]fieldValue, field string, predicate func(string) bool) bool {
	value, ok := values[field]
	if !ok || value.Text == nil {
		return false
	}
	return predicate(*value.Text)
}

func derefText(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
