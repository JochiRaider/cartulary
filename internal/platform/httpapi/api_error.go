package httpapi

import (
	"net/http"
	"net/url"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
)

type APIError struct {
	Status    int
	Code      string
	Message   string
	Details   map[string]any
	Conflict  any
	Retryable bool
}

func WriteAPIError(w http.ResponseWriter, r *http.Request, apiErr *APIError) {
	if apiErr == nil {
		apiErr = InternalAPIError(nil)
	}
	message := apiErr.Message
	if message == "" {
		message = apiErr.Code
	}
	_ = WriteError(w, r, apiErr.Status, apiErr.Code, message, apiErr.Details)
}

func InternalAPIError(_ error) *APIError {
	return &APIError{
		Status:  http.StatusInternalServerError,
		Code:    "internal_error",
		Message: "internal_error",
		Details: map[string]any{},
	}
}

// NotFound is the concealment response (Core 01 REQ-01-704): status 404, the
// resource's not-found code and empty details. A caller who cannot see an
// incident receives it exactly as for a resource that does not exist.
func NotFound(code string) *APIError {
	return &APIError{Status: http.StatusNotFound, Code: code, Details: map[string]any{}}
}

func SessionRequiredError() *APIError {
	return &APIError{Status: http.StatusUnauthorized, Code: "session_required", Details: map[string]any{}}
}

func CSRFVerificationFailedError() *APIError {
	return &APIError{
		Status:  http.StatusForbidden,
		Code:    "csrf_verification_failed",
		Message: "csrf proof is required for cookie-authenticated state-changing requests",
		Details: map[string]any{},
	}
}

func AuthorizationDeniedCapabilityError(capability string) *APIError {
	details := map[string]any{}
	if capability != "" {
		details["required_capability"] = capability
	}
	return &APIError{
		Status:  http.StatusForbidden,
		Code:    "authorization_denied",
		Message: "authorization denied",
		Details: details,
	}
}

// InvalidMutationPayload is the answer to an inadmissible mutation request:
// status 400, the error code invalid_mutation_payload, the offending field and
// a registered reason. A reason is a generated value, so no caller can answer
// a token that the error registry lacks.
func InvalidMutationPayload(field string, reason mutationreason.Reason) *APIError {
	return InvalidMutationPayloadWith(field, reason, nil)
}

// InvalidMutationPayloadWith adds further details members to the answer of
// InvalidMutationPayload. The field and the reason always come from the
// arguments, and an empty field is left out. The zero Reason is a defect in
// the caller and yields the internal error, never an answer without a
// registered reason.
func InvalidMutationPayloadWith(field string, reason mutationreason.Reason, extra map[string]any) *APIError {
	if reason.IsZero() {
		return InternalAPIError(nil)
	}
	details := make(map[string]any, len(extra)+2)
	for key, value := range extra {
		details[key] = value
	}
	if field != "" {
		details["field"] = field
	}
	details["reason_code"] = reason.String()
	return &APIError{
		Status:  http.StatusBadRequest,
		Code:    mutationreason.ErrorCode,
		Message: "invalid mutation payload",
		Details: details,
	}
}

func ClientTxnConflictError(clientTxnID string) *APIError {
	return &APIError{
		Status:  http.StatusConflict,
		Code:    "client_txn_conflict",
		Message: "client transaction conflicts with an existing request",
		Details: map[string]any{
			"client_txn_id": clientTxnID,
		},
	}
}

func ValidateSingletonReadQuery(query url.Values) *APIError {
	for _, key := range []string{"limit", "cursor_token", "page", "offset", "page_size", "block_size"} {
		if _, ok := query[key]; ok {
			return &APIError{
				Status: http.StatusBadRequest,
				Code:   "invalid_pagination_request",
				Details: map[string]any{
					"reason_code": "pagination_not_supported",
				},
			}
		}
	}
	return nil
}
