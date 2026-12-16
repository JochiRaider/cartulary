package reportcomposition

import (
	"bytes"

	reportingjson "github.com/JochiRaider/cartulary/internal/modules/reporting/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
)

// RenderSource is the companion-owned, validated input projection consumed by
// Reporting. A preview descriptor and an immutable version remain distinct.
type RenderSource struct {
	SchemaID                  string
	IncidentID                string
	CompositionID             string
	CompositionVersion        *string
	CompositionSHA256         *string
	TemplateID                string
	TemplateVersion           string
	AuthoredAgainstSnapshotID *string
	SourceKind                string
	DraftVersion              *int64
	PreviewSourceSHA256       string
	// Document is the source's body, decoded once by the reader. Reporting
	// reads its arrays directly.
	Document
}

// RenderSourceError reports a source that failed admission. Code is its first
// Table 12-E code. When the source was read far enough to judge its document,
// the error also holds every finding, in Table 12-D1 order.
type RenderSourceError struct {
	Code     ValidationCode
	findings []compositionFinding
}

func newRenderSourceError(code ValidationCode) *RenderSourceError {
	return &RenderSourceError{Code: code}
}

// findingsError reports sorted, non-empty findings.
func findingsError(findings []compositionFinding) *RenderSourceError {
	return &RenderSourceError{Code: findings[0].code, findings: findings}
}

func (e *RenderSourceError) Error() string { return "reportcomposition: " + e.Code.String() }

// DecodeRenderSource validates retained bytes before consumers project away
// members. It neither repairs admitted content nor consults mutable draft state.
func DecodeRenderSource(raw []byte) (RenderSource, error) {
	return decodeBoundRenderSource(raw, nil)
}

// decodeBoundRenderSource is the one reader of a retained source: an
// immutable version or a preview source. Its envelope must be exactly the
// schema's closed member set in canonical form (REQ-RC-040); a defect there
// stops it with one code. Otherwise it reports every finding of the document,
// the binding to the resource that holds it, and its digests, so the binding
// and digest checks follow schema admission but never hide a later stage.
func decodeBoundRenderSource(raw []byte, binding func(RenderSource) ValidationCode) (RenderSource, error) {
	invalid := func(code ValidationCode) (RenderSource, error) {
		return RenderSource{}, newRenderSourceError(code)
	}
	canonical, err := reportingjson.Canonicalize(raw)
	if err != nil || !bytes.Equal(raw, canonical) {
		return invalid(CodeSchemaInvalid)
	}
	decoded, err := decodeCanonical(raw)
	object, isObject := decoded.(map[string]any)
	if err != nil || !isObject {
		return invalid(CodeSchemaInvalid)
	}
	schema, _ := object["schema_id"].(string)
	keys := []string{"schema_id", "composition_id", "composition_version", "composition_sha256", "incident_id", "template_id", "template_version", "authored_against_snapshot_id", "deck_ops", "diagram_decls", "authored_texts"}
	if schema == PreviewSourceSchemaID {
		keys = append(keys, "source_kind", "draft_version", "preview_source_sha256")
	} else if schema != CompositionSchemaID {
		return invalid(CodeSchemaInvalid)
	}
	if !hasMembers(object, keys...) {
		return invalid(CodeSchemaInvalid)
	}
	result := RenderSource{SchemaID: schema}
	for key, target := range map[string]*string{"composition_id": &result.CompositionID, "incident_id": &result.IncidentID, "template_id": &result.TemplateID, "template_version": &result.TemplateVersion} {
		value, ok := identifier(object[key])
		if !ok {
			return invalid(CodeSchemaInvalid)
		}
		*target = value
	}
	authoredAgainst, ok := nullableString(object["authored_against_snapshot_id"])
	if !ok || authoredAgainst != nil && !textcontract.ValidIdentifier(*authoredAgainst) {
		return invalid(CodeSchemaInvalid)
	}
	result.AuthoredAgainstSnapshotID = authoredAgainst
	digestMember := "composition_sha256"
	if schema == PreviewSourceSchemaID {
		digestMember = "preview_source_sha256"
		result.SourceKind, _ = object["source_kind"].(string)
		result.PreviewSourceSHA256, _ = object[digestMember].(string)
		if result.SourceKind == sourceKindDraft {
			version, ok := integer(object["draft_version"])
			if !ok || version < 1 || version > maxPositiveInteger || object["composition_version"] != nil || object["composition_sha256"] != nil {
				return invalid(CodeSourceInvalid)
			}
			draft := int64(version)
			result.DraftVersion = &draft
		} else if result.SourceKind != sourceKindVersion || object["draft_version"] != nil {
			return invalid(CodeSourceInvalid)
		}
	}
	if schema == CompositionSchemaID || result.SourceKind == sourceKindVersion {
		version, ok := object["composition_version"].(string)
		sha, shaOK := object["composition_sha256"].(string)
		if !ok || !compositionVersionPattern.MatchString(version) || !shaOK || !sha256HexPattern.MatchString(sha) {
			return invalid(CodeSchemaInvalid)
		}
		result.CompositionVersion, result.CompositionSHA256 = &version, &sha
	}
	document, findings := decodeDocument(object["deck_ops"], object["diagram_decls"], object["authored_texts"])
	if len(findings) > 0 && findings[0].code.stage() == stageSchema {
		return RenderSource{}, findingsError(findings)
	}
	result.Document = document
	sourceIssue := func(code ValidationCode) {
		findings = append(findings, issue(code, map[string]any{"composition_id": result.CompositionID}))
	}
	if binding != nil {
		if code := binding(result); code != codeNone {
			sourceIssue(code)
		}
	}
	if digest, err := objectDigest(object, digestMember); err != nil || object[digestMember] != digest {
		sourceIssue(CodeDigestMismatch)
	} else if result.SourceKind == sourceKindVersion {
		// A version preview must bind the immutable document, not merely a
		// self-consistent preview containing an unrelated composition digest.
		base := make(map[string]any, len(object)-3)
		for key, value := range object {
			if key != "source_kind" && key != "draft_version" && key != "preview_source_sha256" {
				base[key] = value
			}
		}
		base["schema_id"] = CompositionSchemaID
		if digest, err := objectDigest(base, "composition_sha256"); err != nil || digest != *result.CompositionSHA256 {
			sourceIssue(CodeDigestMismatch)
		}
	}
	if len(findings) > 0 {
		sortCompositionFindings(findings)
		return RenderSource{}, findingsError(findings)
	}
	return result, nil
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
