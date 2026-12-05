package auth

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// decodeStrictObject reads a request body that must be exactly one strict JSON
// object (httpapi.DecodeStrictJSONObject). malformed builds the operation
// family's error for a body that is not one.
func decodeStrictObject(reader io.Reader, malformed func() *httpapi.APIError) (map[string]json.RawMessage, *httpapi.APIError) {
	raw, err := httpapi.DecodeStrictJSONObject(reader)
	if err != nil {
		return nil, malformed()
	}
	return raw, nil
}

// malformedAuthRequest is the error of a login, password or TOTP request whose
// body is not one JSON object.
func malformedAuthRequest() *httpapi.APIError {
	return invalidAuthRequest("", "request body must be one JSON object")
}

// malformedEnterpriseAuthRequest is the error of an enterprise sign-in begin
// whose body is not one JSON object.
func malformedEnterpriseAuthRequest() *httpapi.APIError {
	return invalidEnterpriseAuthRequest("", "request_not_object")
}

// malformedMutationPayload is the error of an account, user-administration or
// binding mutation whose body is not one JSON object.
func malformedMutationPayload() *httpapi.APIError {
	return invalidMutationPayload("", "request_not_object")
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
