package reportcomposition

import (
	"bytes"

	reportingjson "github.com/JochiRaider/cartulary/internal/modules/reporting/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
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
// the error also holds every finding, in Table 12-D1 order; before that, field
// names the envelope member at fault, when one is.
type RenderSourceError struct {
	Code     ValidationCode
	field    string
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

// sourceSchemas is the set of retained schemas an entry point reads.
type sourceSchemas uint8

const (
	versionSchema sourceSchemas = 1 << iota // CompositionSchemaID, Table 7-A
	previewSchema                           // PreviewSourceSchemaID, Table 6-J
)

// The closed envelope of each schema, in its table's member order.
var (
	versionSourceMembers = []string{"schema_id", "composition_id", "composition_version", "incident_id", "template_id", "template_version", "authored_against_snapshot_id", "deck_ops", "diagram_decls", "authored_texts", "composition_sha256"}
	previewSourceMembers = []string{"schema_id", "source_kind", "incident_id", "composition_id", "draft_version", "composition_version", "preview_source_sha256", "composition_sha256", "template_id", "template_version", "authored_against_snapshot_id", "deck_ops", "diagram_decls", "authored_texts"}
)

// DecodeRenderSource reads Reporting's render input: an immutable version
// for a release or a preview source for a preview. It validates retained
// bytes before consumers project away members, and neither repairs admitted
// content nor consults mutable draft state.
func DecodeRenderSource(raw []byte) (RenderSource, error) {
	return decodeSource(raw, versionSchema|previewSchema, nil)
}

// DecodePreviewSource reads a preview source, and only a preview source.
func DecodePreviewSource(raw []byte) (RenderSource, error) {
	return decodeSource(raw, previewSchema, nil)
}

// decodeVersionSource reads retained bytes of an immutable composition
// document, and only one: a stored version or a release's version (Table
// 12-B, Table 7-A). binding, when given, judges the document against the
// resource that holds it. An inline validation source, which request
// admission has already decoded, goes to readSource directly.
func decodeVersionSource(raw []byte, binding func(RenderSource) ValidationCode) (RenderSource, error) {
	return decodeSource(raw, versionSchema, binding)
}

// decodeSource is the reader of retained bytes: they must be one object in
// canonical form (REQ-RC-040), which it decodes once and hands to readSource.
func decodeSource(raw []byte, schemas sourceSchemas, binding func(RenderSource) ValidationCode) (RenderSource, error) {
	decoded, err := canonicaljson.DecodeStrict(raw)
	if err != nil {
		return RenderSource{}, &RenderSourceError{Code: CodeSchemaInvalid}
	}
	canonical, err := reportingjson.Encode(decoded)
	object, isObject := decoded.(map[string]any)
	if err != nil || !bytes.Equal(raw, canonical) || !isObject {
		return RenderSource{}, &RenderSourceError{Code: CodeSchemaInvalid}
	}
	return readSource(object, schemas, binding)
}

// readSource is the one reader of a source object, retained or inline. Its
// envelope must be one of the entry point's schemas and pass the
// closed-object check; a defect there stops it with one code, naming the
// envelope member when one is at fault. Otherwise it reports every finding of
// the document, the binding to the resource that holds it, and its digests,
// so the binding and digest checks follow schema admission but never hide a
// later stage. Every defect of the source is a *RenderSourceError; any other
// error is a server fault.
func readSource(object map[string]any, schemas sourceSchemas, binding func(RenderSource) ValidationCode) (RenderSource, error) {
	invalid := func(code ValidationCode, field string) (RenderSource, error) {
		return RenderSource{}, &RenderSourceError{Code: code, field: field}
	}
	schema, _ := object["schema_id"].(string)
	var members []string
	switch {
	case schema == CompositionSchemaID && schemas&versionSchema != 0:
		members = versionSourceMembers
	case schema == PreviewSourceSchemaID && schemas&previewSchema != 0:
		members = previewSourceMembers
	default:
		return invalid(CodeSchemaInvalid, "schema_id")
	}
	if _, violation := closedObject(object, "", members...); violation != nil {
		return invalid(CodeSchemaInvalid, violation.field)
	}
	result := RenderSource{SchemaID: schema}
	for _, member := range []struct {
		key    string
		target *string
	}{{"composition_id", &result.CompositionID}, {"incident_id", &result.IncidentID}, {"template_id", &result.TemplateID}, {"template_version", &result.TemplateVersion}} {
		value, ok := identifier(object[member.key])
		if !ok {
			return invalid(CodeSchemaInvalid, member.key)
		}
		*member.target = value
	}
	authoredAgainst, ok := nullableString(object["authored_against_snapshot_id"])
	if !ok || authoredAgainst != nil && !textcontract.ValidIdentifier(*authoredAgainst) {
		return invalid(CodeSchemaInvalid, "authored_against_snapshot_id")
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
				return invalid(CodeSourceInvalid, "")
			}
			draft := int64(version)
			result.DraftVersion = &draft
		} else if result.SourceKind != sourceKindVersion || object["draft_version"] != nil {
			return invalid(CodeSourceInvalid, "")
		}
	}
	if schema == CompositionSchemaID || result.SourceKind == sourceKindVersion {
		version, ok := object["composition_version"].(string)
		sha, shaOK := object["composition_sha256"].(string)
		if !ok || !ValidCompositionVersion(version) {
			return invalid(CodeSchemaInvalid, "composition_version")
		}
		if !shaOK || !sha256HexPattern.MatchString(sha) {
			return invalid(CodeSchemaInvalid, "composition_sha256")
		}
		result.CompositionVersion, result.CompositionSHA256 = &version, &sha
	}
	document, findings := decodeDocument(object["deck_ops"], object["diagram_decls"], object["authored_texts"])
	if len(findings) > 0 && findings[0].code.stage() == stageSchema {
		return RenderSource{}, findingsError(findings)
	}
	result.Document = document
	sourceIssue := func(code ValidationCode) {
		findings = append(findings, issue(code, safeDetails{compositionID: result.CompositionID}))
	}
	if binding != nil {
		if code := binding(result); code != codeNone {
			sourceIssue(code)
		}
	}
	// The object holds decoded values whose numbers were admitted, so encoding
	// it cannot fail; if it does, that is a server fault, not a defect of the
	// source.
	digest, err := objectDigest(object, digestMember)
	if err != nil {
		return RenderSource{}, err
	}
	if object[digestMember] != digest {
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
		digest, err := objectDigest(base, "composition_sha256")
		if err != nil {
			return RenderSource{}, err
		}
		if digest != *result.CompositionSHA256 {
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
// number and digest it is stored under. Every reader of a stored version
// applies it: preview, local validation and the release tuple. Freeze checks
// the bytes it writes with verifyPersistedVersion.
func versionSourceBinding(record resourceRecord, version int64, digest string) func(RenderSource) ValidationCode {
	return func(source RenderSource) ValidationCode {
		if code := compositionResourceBinding(record, source); code != codeNone {
			return code
		}
		if source.CompositionVersion == nil || *source.CompositionVersion != FormatCompositionVersion(version) {
			return CodeIDMismatch
		}
		if source.CompositionSHA256 == nil || *source.CompositionSHA256 != digest {
			return CodeDigestMismatch
		}
		return codeNone
	}
}

// compositionResourceBinding binds a composition document to the resource
// that holds it. Only decodeVersionSource applies it, so the document is
// always a Table 7-A one.
func compositionResourceBinding(record resourceRecord, source RenderSource) ValidationCode {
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
