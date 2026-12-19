package reportcomposition

import (
	"net/http"
	"testing"
)

// TestCompositionValidationCodesFollowTable15A_Unit holds the declared codes
// to Table 15-A, transcribed here, both ways: every declared code carries its
// table token and status, and every table code is declared. Each rejection's
// response carries error.code by status (REQ-RC-033a) and only the Table 15-B
// keys its code takes (REQ-RC-171).
func TestCompositionValidationCodesFollowTable15A_Unit(t *testing.T) {
	table15A := map[string]int{
		"composition_schema_invalid":          http.StatusBadRequest,
		"composition_duplicate_id":            http.StatusBadRequest,
		"composition_limit_exceeded":          http.StatusBadRequest,
		"composition_not_found":               http.StatusNotFound,
		"composition_export_not_found":        http.StatusNotFound,
		"composition_draft_version_conflict":  http.StatusConflict,
		"composition_resource_retired":        http.StatusConflict,
		"composition_digest_mismatch":         http.StatusConflict,
		"composition_export_empty":            http.StatusConflict,
		"composition_export_limit_exceeded":   http.StatusConflict,
		"composition_export_storage_exceeded": http.StatusConflict,
	}
	if codeNone.String() != "" || codeNone.status() != 0 {
		t.Fatalf("codeNone has token %q and status %d", codeNone.String(), codeNone.status())
	}
	seen := map[string]bool{}
	for code := codeNone + 1; int(code) < len(validationCodes); code++ {
		token := code.String()
		status, ok := table15A[token]
		switch {
		case !ok:
			t.Errorf("code %d declares %q, which Table 15-A does not define", code, token)
		case seen[token]:
			t.Errorf("code %d repeats %q", code, token)
		case code.status() != status:
			t.Errorf("%s has status %d, Table 15-A gives %d", token, code.status(), status)
		}
		seen[token] = true
	}
	for token := range table15A {
		if !seen[token] {
			t.Errorf("Table 15-A defines %q, which no code declares", token)
		}
	}
	if ValidationCode(len(validationCodes)).String() != "" {
		t.Fatal("an undeclared code has a token")
	}

	errorCodes := map[int]string{http.StatusBadRequest: "invalid_request", http.StatusNotFound: "not_found", http.StatusConflict: "conflict"}
	for _, tc := range []struct {
		err     error
		details map[string]any
	}{
		{schemaRejection("document.slides[0].title"), map[string]any{"code": "composition_schema_invalid", "field": "document.slides[0].title"}},
		{schemaRejection(""), map[string]any{"code": "composition_schema_invalid"}},
		{duplicateRejection("document.slides[1].slide_id"), map[string]any{"code": "composition_duplicate_id", "field": "document.slides[1].slide_id"}},
		{limitRejection("document.slides", maxSlides), map[string]any{"code": "composition_limit_exceeded", "field": "document.slides", "limit": maxSlides}},
		{limitRejection("", maxDocumentBytes), map[string]any{"code": "composition_limit_exceeded", "limit": maxDocumentBytes}},
		{ErrNotFound, map[string]any{"code": "composition_not_found"}},
		{draftVersionConflict(4), map[string]any{"code": "composition_draft_version_conflict", "current_draft_version": int64(4)}},
		{errResourceRetired, map[string]any{"code": "composition_resource_retired"}},
		{errDigestMismatch, map[string]any{"code": "composition_digest_mismatch"}},
		{errExportStorageExceeded, map[string]any{"code": "composition_export_storage_exceeded"}},
	} {
		answer := answerOf(tc.err)
		rejected := rejectionOf(tc.err)
		if answer.Status != rejected.code.status() || answer.Code != errorCodes[answer.Status] {
			t.Errorf("%s answers %d %s", rejected.code, answer.Status, answer.Code)
		}
		if len(answer.Details) != len(tc.details) {
			t.Errorf("%s details = %#v, want %#v", rejected.code, answer.Details, tc.details)
			continue
		}
		for key, want := range tc.details {
			if answer.Details[key] != want {
				t.Errorf("%s details[%s] = %#v, want %#v", rejected.code, key, answer.Details[key], want)
			}
		}
	}
}
