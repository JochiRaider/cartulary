package reportcomposition

import (
	"errors"
	"net/http"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// rejectionClass is the class of a refusal this NLSpec owns. The class alone
// chooses the HTTP status and error.code (REQ-RC-033a).
type rejectionClass uint8

const (
	classInvalid  rejectionClass = iota // 400 invalid_request
	classNotFound                       // 404 not_found
	classConflict                       // 409 conflict
)

var rejectionAnswers = [...]struct {
	status int
	code   string
}{
	classInvalid:  {http.StatusBadRequest, "invalid_request"},
	classNotFound: {http.StatusNotFound, "not_found"},
	classConflict: {http.StatusConflict, "conflict"},
}

// rejection is a refusal this NLSpec owns: its class and the validation code
// that identifies the condition. A schema rejection names the member and
// reason it can attribute, and a draft refused with findings carries its
// validation summary. Decoders and the store return it; only failure turns
// it into a response.
type rejection struct {
	class   rejectionClass
	code    ValidationCode
	field   string
	reason  string
	limit   int // the bound a composition_limit_exceeded rejection names
	summary *validationSummary
}

func (r *rejection) Error() string { return "reportcomposition: " + r.code.String() }

func reject(class rejectionClass, code ValidationCode) *rejection {
	return &rejection{class: class, code: code}
}

// The refusals that carry nothing but their code.
var (
	// ErrNotFound is composition_not_found: the incident holds no such
	// composition, or no such retained preview source.
	ErrNotFound error = reject(classNotFound, CodeNotFound)
	// ErrPreviewInputRejected is composition_preview_input_invalid: a
	// requested input is unsupported or unavailable. It discloses neither
	// another incident's snapshot nor private renderer details.
	ErrPreviewInputRejected error = reject(classInvalid, CodePreviewInputInvalid)
	// ErrPreviewLimitExceeded is composition_preview_limit_exceeded: the
	// incident already holds its configured number of non-terminal preview
	// Jobs (REQ-RC-034b). The preview port returns it.
	ErrPreviewLimitExceeded error = reject(classConflict, CodePreviewLimitExceeded)

	errVersionNotFound      error = reject(classNotFound, CodeVersionNotFound)
	errDraftVersionConflict error = reject(classConflict, CodeDraftVersionConflict)
	errResourceRetired      error = reject(classConflict, CodeResourceRetired)
	errVersionBound         error = reject(classConflict, CodeVersionBound)
)

// schemaRejection is composition_schema_invalid for a member a decoder can
// name (Table 6-A2's first row).
func schemaRejection(field string, reason string) *rejection {
	return &rejection{class: classInvalid, code: CodeSchemaInvalid, field: field, reason: reason}
}

// limitRejection is composition_limit_exceeded: the member at field holds
// more than its bound (REQ-RC-034b).
func limitRejection(field string, limit int) *rejection {
	return &rejection{class: classInvalid, code: CodeLimitExceeded, field: field, limit: limit}
}

// refusedDraft refuses a draft with its sorted findings: the first one's code
// identifies the condition, and the summary lists them all.
func refusedDraft(findings []compositionFinding) *rejection {
	summary := findingsSummary(nil, findings)
	return &rejection{class: classInvalid, code: findings[0].code, summary: &summary}
}

// unreadableSource refuses a freeze or preview whose stored draft or version
// its readers would reject. The request is well formed; the state it selects
// is not, so the route answers 409 with the source's first validation code,
// as REQ-RC-042 does for a version storage altered, and commits nothing
// (Table 6-A2). The document readers are pure, so any other error they
// return comes from the stored content and is a schema defect.
func unreadableSource(err error) *rejection {
	code := CodeSchemaInvalid
	var invalid *RenderSourceError
	if errors.As(err, &invalid) && invalid.Code != codeNone {
		code = invalid.Code
	}
	return reject(classConflict, code)
}

func (r *rejection) apiError() *httpapi.APIError {
	answer := rejectionAnswers[r.class]
	details := map[string]any{"validation_code": r.code.String()}
	if r.field != "" {
		details["field"] = r.field
	}
	if r.reason != "" {
		details["reason_code"] = r.reason
	}
	if r.code == CodeLimitExceeded {
		details["limit"] = r.limit
	}
	if r.summary != nil {
		details["validation_summary"] = *r.summary
	}
	return &httpapi.APIError{Status: answer.status, Code: answer.code, Details: details}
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
// rejection by its class, a Core answer as it is, and anything else as an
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
