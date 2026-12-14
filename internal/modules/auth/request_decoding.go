package auth

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// admitBody admits the bound operation's JSON body on the platform (Core 01
// REQ-01-715), which answers a body that is not one duplicate-free object with
// the operation's declared malformed-body error, and then decodes its members
// under the operation's own rules.
func admitBody[T any](r *http.Request, decode func(map[string]json.RawMessage) (T, *httpapi.APIError)) (T, *httpapi.APIError) {
	members, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		var zero T
		return zero, apiErr
	}
	return decode(members)
}

func requireInt64(raw map[string]json.RawMessage, field string, target *int64) *httpapi.APIError {
	value, ok := raw[field]
	if !ok {
		return invalidMutationPayload(field, "missing_required_field")
	}
	if string(value) == "null" || json.Unmarshal(value, target) != nil {
		return invalidMutationPayload(field, "field_not_nullable")
	}
	return nil
}

func requireNonEmptyString(raw map[string]json.RawMessage, field string, target *string) *httpapi.APIError {
	value, ok := raw[field]
	if !ok {
		return invalidMutationPayload(field, "missing_required_field")
	}
	if string(value) == "null" || json.Unmarshal(value, target) != nil || strings.TrimSpace(*target) == "" {
		return invalidMutationPayload(field, "field_not_nullable")
	}
	return nil
}

// decodeOptionalReason admits an optional reason_note_v1 member. Omission,
// JSON null and normalized-empty text are all absent (REQ-01-488); a reason
// holding a rejected control or exceeding the bound fails the request.
func decodeOptionalReason(value json.RawMessage) (*string, *httpapi.APIError) {
	if len(value) == 0 || string(value) == "null" {
		return nil, nil
	}
	var raw string
	if err := json.Unmarshal(value, &raw); err != nil {
		return nil, invalidMutationPayload("reason", "field_not_nullable")
	}
	reason, ok := fieldnorm.NormalizeReasonNote(raw)
	if !ok {
		return nil, invalidMutationPayload("reason", "invalid_value")
	}
	if reason == "" {
		return nil, nil
	}
	return &reason, nil
}
