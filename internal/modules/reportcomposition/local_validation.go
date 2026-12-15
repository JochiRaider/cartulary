package reportcomposition

import (
	"encoding/json"
	"errors"

	"github.com/google/uuid"
)

// Local-authoring summaries (summary v2) for the three validate sources. They
// read no request or transport state, so the route adapter only selects the
// source and writes the result. Each source states its own composition
// metadata: a draft names no version, an inline document names the version it
// declares once it is admitted, and a retained version always names its stored
// version and digest.

func validationSummaryForResource(record ResourceRecord) map[string]any {
	summary := validateDraft(record.DeckOps, record.DiagramDecls, record.AuthoredTexts)
	summary["composition_id"] = record.CompositionID.String()
	return summary
}

func validationSummaryForVersion(record ResourceRecord, version VersionRecord) map[string]any {
	source, err := decodeBoundRenderSource(version.CanonicalComposition, func(source RenderSource) validationCode {
		if code := compositionResourceBinding(record, source); code != codeNone {
			return code
		}
		if source.CompositionID != version.CompositionID.String() || source.CompositionVersion == nil || *source.CompositionVersion != formatCompositionVersion(version.CompositionVersion) {
			return codeIDMismatch
		}
		return codeNone
	})
	summary := map[string]any{"validation_scope": "local_authoring", "valid": true, "stage": nil, "issues": []map[string]any{}}
	code := codeNone
	if err != nil {
		code = renderSourceFailureCode(err)
	} else if source.CompositionSHA256 == nil || *source.CompositionSHA256 != version.CompositionSHA256 {
		code = codeDigestMismatch
	}
	if code != codeNone {
		summary = invalidLocalSummary(version.CompositionID, code)
	}
	summary["composition_id"] = version.CompositionID.String()
	summary["composition_version"] = formatCompositionVersion(version.CompositionVersion)
	summary["composition_sha256"] = version.CompositionSHA256
	return summary
}

func validateInlineComposition(record ResourceRecord, raw json.RawMessage) map[string]any {
	source, err := decodeBoundRenderSource(raw, func(source RenderSource) validationCode {
		return compositionResourceBinding(record, source)
	})
	if err != nil {
		// An inline document that fails admission names no version or digest.
		summary := invalidLocalSummary(record.CompositionID, renderSourceFailureCode(err))
		summary["composition_version"] = nil
		summary["composition_sha256"] = nil
		return summary
	}
	return map[string]any{
		"validation_scope":    "local_authoring",
		"valid":               true,
		"stage":               nil,
		"issues":              []map[string]any{},
		"composition_id":      record.CompositionID.String(),
		"composition_version": *source.CompositionVersion,
		"composition_sha256":  *source.CompositionSHA256,
	}
}

// invalidLocalSummary reports a source that fails admission at one code
// before its findings can be listed. The caller adds the source's version
// metadata.
func invalidLocalSummary(compositionID uuid.UUID, code validationCode) map[string]any {
	return map[string]any{
		"validation_scope": "local_authoring",
		"valid":            false,
		"stage":            code.stage().String(),
		"issues":           []map[string]any{issue(code, map[string]any{"composition_id": compositionID.String()}).public()},
		"composition_id":   compositionID.String(),
	}
}

// renderSourceFailureCode is the validation code of a failed source admission.
func renderSourceFailureCode(err error) validationCode {
	var invalid *RenderSourceError
	if errors.As(err, &invalid) && invalid.code != codeNone {
		return invalid.code
	}
	return codeSchemaInvalid
}

func summaryValid(summary map[string]any) bool {
	valid, _ := summary["valid"].(bool)
	return valid
}
