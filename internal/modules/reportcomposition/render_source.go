package reportcomposition

import (
	"bytes"
	"encoding/json"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
)

// RenderSource is the companion-owned, validated input projection consumed by
// Reporting. A preview descriptor and an immutable version remain distinct.
type RenderSource struct {
	SchemaID            string
	IncidentID          string
	CompositionID       string
	CompositionVersion  *string
	CompositionSHA256   *string
	TemplateID          string
	TemplateVersion     string
	SourceKind          string
	DraftVersion        *int64
	PreviewSourceSHA256 string
	DeckOps             json.RawMessage
	DiagramDecls        json.RawMessage
	AuthoredTexts       json.RawMessage
}

// RenderSourceError reports a source that failed admission with its first
// Table 12-E code.
type RenderSourceError struct {
	Code ValidationCode
}

func newRenderSourceError(code ValidationCode) *RenderSourceError {
	return &RenderSourceError{Code: code}
}

func (e *RenderSourceError) Error() string { return "reportcomposition: " + e.Code.String() }

// DecodeRenderSource validates retained bytes before consumers project away
// members. It neither repairs admitted content nor consults mutable draft state.
func DecodeRenderSource(raw []byte) (RenderSource, error) {
	return decodeBoundRenderSource(raw, nil)
}

// Binding is checked after schema admission and before digest or semantic checks.
// All consumers share this decoder so local validation cannot admit a different body.
func decodeBoundRenderSource(raw []byte, binding func(RenderSource) ValidationCode) (RenderSource, error) {
	invalid := func(code ValidationCode) (RenderSource, error) {
		return RenderSource{}, newRenderSourceError(code)
	}
	object, err := decodeCompositionObject(raw)
	if err != nil {
		return invalid(CodeSchemaInvalid)
	}
	canonical, err := canonicalJSON(object)
	if err != nil || !bytes.Equal(raw, canonical) {
		return invalid(CodeSchemaInvalid)
	}
	schema, _ := object["schema_id"].(string)
	keys := []string{"schema_id", "composition_id", "composition_version", "composition_sha256", "incident_id", "template_id", "template_version", "authored_against_snapshot_id", "deck_ops", "diagram_decls", "authored_texts"}
	if schema == PreviewSourceSchemaID {
		keys = append(keys, "source_kind", "draft_version", "preview_source_sha256")
	} else if schema != CompositionSchemaID {
		return invalid(CodeSchemaInvalid)
	}
	if len(object) != len(keys) || !objectHasOnly(object, keys...) {
		return invalid(CodeSchemaInvalid)
	}
	for _, key := range []string{"composition_id", "incident_id", "template_id", "template_version"} {
		if !validCompositionIdentifier(object[key]) {
			return invalid(CodeSchemaInvalid)
		}
	}
	if object["authored_against_snapshot_id"] != nil && !validCompositionIdentifier(object["authored_against_snapshot_id"]) {
		return invalid(CodeSchemaInvalid)
	}
	for _, key := range []string{"deck_ops", "diagram_decls", "authored_texts"} {
		if _, ok := object[key].([]any); !ok {
			return invalid(CodeSchemaInvalid)
		}
		original, err := canonicalJSON(object[key])
		if err != nil {
			return invalid(CodeSchemaInvalid)
		}
		materialized, err := materializeCompositionArray(original, key)
		if err != nil || !bytes.Equal(original, materialized) {
			return invalid(CodeSchemaInvalid)
		}
	}
	result := RenderSource{
		SchemaID: schema, IncidentID: object["incident_id"].(string), CompositionID: object["composition_id"].(string),
		TemplateID: object["template_id"].(string), TemplateVersion: object["template_version"].(string),
		DeckOps: mustRawFromAny(object["deck_ops"]), DiagramDecls: mustRawFromAny(object["diagram_decls"]), AuthoredTexts: mustRawFromAny(object["authored_texts"]),
	}
	digestMember := "composition_sha256"
	if schema == PreviewSourceSchemaID {
		digestMember = "preview_source_sha256"
		result.SourceKind, _ = object["source_kind"].(string)
		result.PreviewSourceSHA256, _ = object[digestMember].(string)
		if result.SourceKind == "draft" {
			version, ok := int64Value(object["draft_version"])
			if !ok || version < 1 || version > maxPositiveInteger || object["composition_version"] != nil || object["composition_sha256"] != nil {
				return invalid(CodeSourceInvalid)
			}
			result.DraftVersion = &version
		} else if result.SourceKind != "version" || object["draft_version"] != nil {
			return invalid(CodeSourceInvalid)
		}
	}
	if schema == CompositionSchemaID || result.SourceKind == "version" {
		version, ok := object["composition_version"].(string)
		sha, shaOK := object["composition_sha256"].(string)
		if !ok || !validCompositionIdentifier(version) || !compositionVersionPattern.MatchString(version) || !shaOK || !sha256HexPattern.MatchString(sha) {
			return invalid(CodeSchemaInvalid)
		}
		result.CompositionVersion, result.CompositionSHA256 = &version, &sha
	}
	findings := draftFindings(result.DeckOps, result.DiagramDecls, result.AuthoredTexts)
	if len(findings) > 0 && findings[0].code.stage() == stageSchema {
		return invalid(findings[0].code)
	}
	if binding != nil {
		if code := binding(result); code != codeNone {
			return invalid(code)
		}
	}
	digest, err := compositionDocumentDigest(raw, digestMember)
	if err != nil || object[digestMember] != digest {
		return invalid(CodeDigestMismatch)
	}
	if result.SourceKind == "version" {
		// A version preview must bind the immutable document, not merely a
		// self-consistent preview containing an unrelated composition digest.
		base := make(map[string]any, len(object)-3)
		for key, value := range object {
			if key != "source_kind" && key != "draft_version" && key != "preview_source_sha256" {
				base[key] = value
			}
		}
		base["schema_id"] = CompositionSchemaID
		delete(base, "composition_sha256")
		encoded, err := canonicalJSON(base)
		if err != nil || hashHex(encoded) != *result.CompositionSHA256 {
			return invalid(CodeDigestMismatch)
		}
	}
	if len(findings) > 0 {
		return invalid(findings[0].code)
	}
	return result, nil
}

// validCompositionIdentifier is Reporting's identifier grammar, which Table
// 4-C imports, applied to a decoded JSON value.
func validCompositionIdentifier(value any) bool {
	text, ok := value.(string)
	return ok && textcontract.ValidIdentifier(text)
}

func sameOptionalString(a, b *string) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}
func sameOptionalInt64(a, b *int64) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

// versionSourceBinding binds a version document to the resource, version
// number and digest it is stored under. Freeze applies it to the bytes it is
// about to acknowledge and local validation to the bytes it reads back.
func versionSourceBinding(record resourceRecord, version int64, digest string) func(RenderSource) ValidationCode {
	return func(source RenderSource) ValidationCode {
		if code := compositionResourceBinding(record, source); code != codeNone {
			return code
		}
		if source.CompositionVersion == nil || *source.CompositionVersion != formatCompositionVersion(version) {
			return CodeIDMismatch
		}
		if source.CompositionSHA256 == nil || *source.CompositionSHA256 != digest {
			return CodeDigestMismatch
		}
		return codeNone
	}
}

func compositionResourceBinding(record resourceRecord, source RenderSource) ValidationCode {
	if source.SchemaID != CompositionSchemaID {
		return CodeSourceInvalid
	}
	if source.IncidentID != record.IncidentID.String() {
		return CodeIncidentMismatch
	}
	if source.CompositionID != record.CompositionID.String() {
		return CodeIDMismatch
	}
	if source.TemplateID != record.TemplateID || source.TemplateVersion != record.TemplateVersion {
		return CodeTemplateMismatch
	}
	return codeNone
}
