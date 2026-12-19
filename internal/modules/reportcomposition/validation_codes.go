package reportcomposition

import "net/http"

// ValidationCode is a Table 15-A validation code. The set is closed: a
// decoder, store error or error envelope names one of the constants below,
// never a free string, and each constant carries the token and status Table
// 15-A assigns it (REQ-RC-171).
type ValidationCode uint8

const (
	codeNone ValidationCode = iota // no defect; never emitted
	CodeSchemaInvalid
	CodeDuplicateID
	CodeLimitExceeded
	CodeNotFound
	CodeExportNotFound
	CodeDraftVersionConflict
	CodeResourceRetired
	CodeDigestMismatch
	CodeExportEmpty
	CodeExportLimitExceeded
	CodeExportStorageExceeded
)

var validationCodes = [...]struct {
	token  string
	status int
}{
	codeNone:                  {"", 0},
	CodeSchemaInvalid:         {"composition_schema_invalid", http.StatusBadRequest},
	CodeDuplicateID:           {"composition_duplicate_id", http.StatusBadRequest},
	CodeLimitExceeded:         {"composition_limit_exceeded", http.StatusBadRequest},
	CodeNotFound:              {"composition_not_found", http.StatusNotFound},
	CodeExportNotFound:        {"composition_export_not_found", http.StatusNotFound},
	CodeDraftVersionConflict:  {"composition_draft_version_conflict", http.StatusConflict},
	CodeResourceRetired:       {"composition_resource_retired", http.StatusConflict},
	CodeDigestMismatch:        {"composition_digest_mismatch", http.StatusConflict},
	CodeExportEmpty:           {"composition_export_empty", http.StatusConflict},
	CodeExportLimitExceeded:   {"composition_export_limit_exceeded", http.StatusConflict},
	CodeExportStorageExceeded: {"composition_export_storage_exceeded", http.StatusConflict},
}

// String is the code's Table 15-A token.
func (code ValidationCode) String() string {
	if int(code) >= len(validationCodes) {
		return ""
	}
	return validationCodes[code].token
}

// status is the HTTP status Table 15-A gives the code.
func (code ValidationCode) status() int {
	if int(code) >= len(validationCodes) {
		return 0
	}
	return validationCodes[code].status
}
