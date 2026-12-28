package admission

import (
	"errors"
	"net/http"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

type MutationAPIErrorContext struct {
	ClientTxnID            string
	NoEffectiveChangeField string
}

// ClassifyMutationAPIError maps Timeline mutation errors to stable API envelopes.
func ClassifyMutationAPIError(err error, context MutationAPIErrorContext) (*httpapi.APIError, bool) {
	if err == nil {
		return nil, false
	}

	var sameFieldConflict *timeline.SameFieldConflictError
	var rowConflict *timeline.RowVersionConflictError
	var transitionErr *timeline.IllegalTransitionError
	var invalidCollection *timeline.InvalidCollectionActionError

	switch {
	case errors.As(err, &invalidCollection):
		return httpapi.InvalidMutationPayload(invalidCollection.FieldKey, mutationreason.InvalidValue), true
	case errors.Is(err, authn.ErrClientTxnConflict):
		return httpapi.ClientTxnConflictError(context.ClientTxnID), true
	case errors.Is(err, timeline.ErrIncidentClosed):
		return incidentClosedError(), true
	case errors.Is(err, timeline.ErrRecordNotFound):
		return httpapi.NotFound("incident_not_found"), true
	case errors.Is(err, timeline.ErrRecordDeleted):
		return recordDeletedUseRestoreError(), true
	case errors.As(err, &sameFieldConflict):
		return sameFieldConflictAPIError(sameFieldConflict), true
	case errors.As(err, &rowConflict):
		// Only the typed conflict carries the record and both versions
		// REQ-01-075 requires; a bare sentinel is never a classification.
		return rowVersionConflictError(rowConflict.Details()), true
	case errors.Is(err, timeline.ErrProfileVersionExhausted):
		return httpapi.InvalidMutationPayload("base_profile_version", mutationreason.InvalidValue), true
	case errors.As(err, &transitionErr):
		return illegalTransitionError(transitionErr), true
	case errors.Is(err, timeline.ErrNoEffectiveChange):
		field := context.NoEffectiveChangeField
		if field == "" {
			field = "changes"
		}
		return httpapi.InvalidMutationPayload(field, mutationreason.NoEffectiveChange), true
	default:
		return nil, false
	}
}

func recordDeletedUseRestoreError() *httpapi.APIError {
	return &httpapi.APIError{
		Status:  http.StatusConflict,
		Code:    "record_deleted_use_restore",
		Message: "record deleted use restore",
		Details: map[string]any{},
	}
}

func sameFieldConflictAPIError(err *timeline.SameFieldConflictError) *httpapi.APIError {
	var conflict any
	if err != nil {
		conflict = err.Conflict.PublicValue()
	}
	return &httpapi.APIError{
		Status:   http.StatusConflict,
		Code:     "same_field_conflict",
		Message:  "same field conflict",
		Details:  map[string]any{},
		Conflict: conflict,
	}
}

func incidentClosedError() *httpapi.APIError {
	return &httpapi.APIError{Status: http.StatusConflict, Code: "incident_closed", Message: "incident closed", Details: map[string]any{}}
}

func rowVersionConflictError(details ...map[string]any) *httpapi.APIError {
	payload := map[string]any{}
	if len(details) > 0 && details[0] != nil {
		payload = details[0]
	}
	return &httpapi.APIError{Status: http.StatusConflict, Code: "row_version_conflict", Details: payload}
}

// illegalTransitionError renders the complete REQ-01-231 details. Only a typed
// transition error reaches here; an untyped invariant failure falls through to
// internal_error (REQ-03-109a).
func illegalTransitionError(transitionErr *timeline.IllegalTransitionError) *httpapi.APIError {
	// A record type without the machine has no persisted state: null, never "".
	var fromStatus any
	if transitionErr.FromStatus != "" {
		fromStatus = transitionErr.FromStatus
	}
	return &httpapi.APIError{
		Status:  http.StatusConflict,
		Code:    "illegal_transition",
		Message: "illegal transition",
		Details: map[string]any{
			"from_status":     fromStatus,
			"to_status":       transitionErr.ToStatus,
			"violated_guards": append([]string{}, transitionErr.ViolatedGuards...),
			"reason_code":     transitionErr.ReasonCode,
		},
	}
}

func internalAPIError(err error) *httpapi.APIError {
	return &httpapi.APIError{
		Status:  http.StatusInternalServerError,
		Code:    "internal_error",
		Message: err.Error(),
		Details: map[string]any{},
	}
}
