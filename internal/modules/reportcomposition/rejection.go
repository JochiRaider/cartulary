package reportcomposition

import (
	"errors"
	"net/http"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// rejectionCodes are the three error.code values a rejection this NLSpec owns
// may use, chosen by status (REQ-RC-033a).
var rejectionCodes = map[int]string{
	http.StatusBadRequest: "invalid_request",
	http.StatusNotFound:   "not_found",
	http.StatusConflict:   "conflict",
}

// rejection is a refusal this NLSpec owns: the validation code that
// identifies the condition, which alone chooses the status and error.code,
// and the Table 15-B details it carries. Decoders and the store return it;
// only failure turns it into a response.
type rejection struct {
	code ValidationCode
	// field is the member path the rejection names, without values; empty
	// when the condition is not attributable to one member.
	field string
	// limit is the bound a composition_limit_exceeded rejection names.
	limit int
	// currentDraftVersion is the deck's draft_version a
	// composition_draft_version_conflict rejection names.
	currentDraftVersion int64
}

func (r *rejection) Error() string { return "reportcomposition: " + r.code.String() }

// The refusals that carry nothing but their code.
var (
	// ErrNotFound is composition_not_found: the incident holds no such deck.
	ErrNotFound error = &rejection{code: CodeNotFound}

	errResourceRetired error = &rejection{code: CodeResourceRetired}
	errDigestMismatch  error = &rejection{code: CodeDigestMismatch}

	errExportNotFound        error = &rejection{code: CodeExportNotFound}
	errExportEmpty           error = &rejection{code: CodeExportEmpty}
	errExportLimitExceeded   error = &rejection{code: CodeExportLimitExceeded}
	errExportStorageExceeded error = &rejection{code: CodeExportStorageExceeded}
)

// schemaRejection is composition_schema_invalid for the member at field, or
// for the body as a whole when field is empty (Table 6-A2's first row).
func schemaRejection(field string) *rejection {
	return &rejection{code: CodeSchemaInvalid, field: field}
}

// duplicateRejection is composition_duplicate_id for the repeated slide_id
// or block_id at field (REQ-RC-038).
func duplicateRejection(field string) *rejection {
	return &rejection{code: CodeDuplicateID, field: field}
}

// limitRejection is composition_limit_exceeded: the member at field holds
// more than limit, or, with no field, the canonical document exceeds its
// bound (REQ-RC-150).
func limitRejection(field string, limit int) *rejection {
	return &rejection{code: CodeLimitExceeded, field: field, limit: limit}
}

// draftVersionConflict is composition_draft_version_conflict with the deck's
// current draft_version, which the builder merges against (REQ-RC-022).
func draftVersionConflict(current int64) *rejection {
	return &rejection{code: CodeDraftVersionConflict, currentDraftVersion: current}
}

// apiError is the rejection's response: its code in error.details.code and
// the Table 15-B keys it carries, and no others (REQ-RC-171).
func (r *rejection) apiError() *httpapi.APIError {
	status := r.code.status()
	details := map[string]any{"code": r.code.String()}
	if r.field != "" {
		details["field"] = r.field
	}
	switch r.code {
	case CodeLimitExceeded:
		details["limit"] = r.limit
	case CodeDraftVersionConflict:
		details["current_draft_version"] = r.currentDraftVersion
	}
	return &httpapi.APIError{Status: status, Code: rejectionCodes[status], Details: details}
}

// coreError carries a Core-owned answer, such as an admission denial, a body
// admission failure or client_txn_conflict, through an operation unchanged.
type coreError struct{ answer *httpapi.APIError }

func (e coreError) Error() string { return "reportcomposition: " + e.answer.Code }

func core(answer *httpapi.APIError) error {
	if answer == nil {
		return nil
	}
	return coreError{answer: answer}
}

// failure is the one mapping of an operation's error to its response: a
// rejection by its code, a Core answer as it is, and anything else as an
// internal error.
func failure(err error) *httpapi.APIError {
	var rejected *rejection
	var owned coreError
	switch {
	case errors.As(err, &rejected):
		return rejected.apiError()
	case errors.As(err, &owned):
		return owned.answer
	default:
		return httpapi.InternalAPIError(err)
	}
}
