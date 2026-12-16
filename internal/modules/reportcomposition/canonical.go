package reportcomposition

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"

	reportingjson "github.com/JochiRaider/cartulary/internal/modules/reporting/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
)

var (
	compositionVersionPattern = regexp.MustCompile(`^v([1-9][0-9]*)$`)
)

func canonicalJSON(value any) ([]byte, error) {
	return reportingjson.Marshal(value)
}

// decodeCanonical reads bytes that reportingjson.Canonicalize produced. Its
// strict decode has already rejected duplicate members, invalid Unicode and
// unsafe numbers, so a plain decoder that keeps numbers exact reads them.
func decodeCanonical(canonical []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(canonical))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	return value, nil
}

// maxPositiveInteger is the bound of Table 4-C positive_integer, the largest
// integer a JSON reader can hold exactly.
const maxPositiveInteger = 9007199254740991

func hashHex(data []byte) string {
	return hex.EncodeToString(sha256Sum(data))
}

// sha256Sum is the one SHA-256 step: a request hash as the receipt stores it,
// and in hex every composition digest.
func sha256Sum(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}

// FormatCompositionVersion is the Table 4-C vN spelling of an immutable
// version number. Reporting names a version with it.
func FormatCompositionVersion(version int64) string {
	return "v" + strconv.FormatInt(version, 10)
}

// ValidCompositionVersion reports whether value is in the Table 4-C vN
// grammar. A grammatical value may still name no stored version.
func ValidCompositionVersion(value string) bool {
	return compositionVersionPattern.MatchString(value)
}

// selectedCompositionVersion reads a choice of an immutable version, by a
// route's path or body or by a release tuple (Table 4-C vN). ok is false only
// outside the grammar. Versions start at 1, so a grammatical vN beyond the
// representable range selects 0, which names no version: the version lookup
// answers composition_version_not_found once it knows the composition exists.
func selectedCompositionVersion(value string) (version int64, ok bool) {
	matches := compositionVersionPattern.FindStringSubmatch(value)
	if matches == nil {
		return 0, false
	}
	version, err := strconv.ParseInt(matches[1], 10, 64)
	if err != nil {
		return 0, true
	}
	return version, true
}

// versionDocument is cartulary.report_composition.v1 (REQ-RC-040). Its
// digest is computed with CompositionSHA256 empty, which omits the member.
type versionDocument struct {
	SchemaID                  string  `json:"schema_id"`
	CompositionID             string  `json:"composition_id"`
	CompositionVersion        string  `json:"composition_version"`
	CompositionSHA256         string  `json:"composition_sha256,omitempty"`
	IncidentID                string  `json:"incident_id"`
	TemplateID                string  `json:"template_id"`
	TemplateVersion           string  `json:"template_version"`
	AuthoredAgainstSnapshotID *string `json:"authored_against_snapshot_id"`
	Document
}

// previewSourceDocument is cartulary.report_composition_preview_source.v1
// (Table 6-J). Its digest is computed with PreviewSourceSHA256 empty.
type previewSourceDocument struct {
	SchemaID                  string  `json:"schema_id"`
	SourceKind                string  `json:"source_kind"`
	IncidentID                string  `json:"incident_id"`
	CompositionID             string  `json:"composition_id"`
	DraftVersion              *int64  `json:"draft_version"`
	CompositionVersion        *string `json:"composition_version"`
	CompositionSHA256         *string `json:"composition_sha256"`
	TemplateID                string  `json:"template_id"`
	TemplateVersion           string  `json:"template_version"`
	AuthoredAgainstSnapshotID *string `json:"authored_against_snapshot_id"`
	PreviewSourceSHA256       string  `json:"preview_source_sha256,omitempty"`
	Document
}

// seal encodes a document without its digest member, hashes those bytes,
// sets the digest, and encodes the document again (REQ-RC-041).
func seal(document any, setDigest func(string)) (json.RawMessage, string, error) {
	unsealed, err := canonicalJSON(document)
	if err != nil {
		return nil, "", err
	}
	digest := hashHex(unsealed)
	setDigest(digest)
	sealed, err := canonicalJSON(document)
	if err != nil {
		return nil, "", err
	}
	return json.RawMessage(sealed), digest, nil
}

// draftFindings validates a stored draft as the source freeze and preview
// encode from it: its three arrays and the resource members a source
// carries, in the grammar the source reader applies to them.
func draftFindings(record resourceRecord) (Document, []compositionFinding) {
	document, findings := decodeDocument(storedDraftArrays(record.Draft))
	for _, member := range []struct {
		field string
		valid bool
	}{
		{"template_id", textcontract.ValidIdentifier(record.TemplateID)},
		{"template_version", textcontract.ValidIdentifier(record.TemplateVersion)},
		{"authored_against_snapshot_id", record.AuthoredAgainstSnapshotID == nil || textcontract.ValidIdentifier(*record.AuthoredAgainstSnapshotID)},
	} {
		if !member.valid {
			findings = append(findings, issue(CodeSchemaInvalid, safeDetails{compositionID: record.CompositionID.String(), field: member.field}))
		}
	}
	sortCompositionFindings(findings)
	return document, findings
}

// draftDocument reads a resource's stored draft. A draft that fails
// validation is a findings error: freeze and preview refuse it.
func draftDocument(record resourceRecord) (Document, error) {
	document, findings := draftFindings(record)
	if len(findings) > 0 {
		return Document{}, findingsError(findings)
	}
	return document, nil
}

// canonicalComposition is the immutable version freeze creates from a
// resource's draft.
func canonicalComposition(record resourceRecord, compositionVersion int64) (json.RawMessage, string, error) {
	document, err := draftDocument(record)
	if err != nil {
		return nil, "", err
	}
	version := versionDocument{
		SchemaID:                  CompositionSchemaID,
		CompositionID:             record.CompositionID.String(),
		CompositionVersion:        FormatCompositionVersion(compositionVersion),
		IncidentID:                record.IncidentID.String(),
		TemplateID:                record.TemplateID,
		TemplateVersion:           record.TemplateVersion,
		AuthoredAgainstSnapshotID: record.AuthoredAgainstSnapshotID,
		Document:                  document,
	}
	// Freeze verifies these bytes once they are persisted (REQ-RC-042).
	return seal(&version, func(digest string) { version.CompositionSHA256 = digest })
}

// compositionDigest returns the companion-owned digest after excluding only
// the top-level composition digest member. Shape validation remains separate.
func compositionDigest(data []byte) (string, error) {
	return compositionDocumentDigest(data, "composition_sha256")
}

// previewSourceDigest hashes the immutable preview descriptor, not a release.
// Only Composition's own preview reader and writer apply it.
func previewSourceDigest(data []byte) (string, error) {
	return compositionDocumentDigest(data, "preview_source_sha256")
}

func decodeCompositionObject(data []byte) (map[string]any, error) {
	canonical, err := reportingjson.Canonicalize(data)
	if err != nil {
		return nil, err
	}
	value, err := decodeCanonical(canonical)
	if err != nil {
		return nil, err
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("composition document must be an object")
	}
	return object, nil
}

func compositionDocumentDigest(data []byte, member string) (string, error) {
	decoded, err := decodeCompositionObject(data)
	if err != nil {
		return "", err
	}
	return objectDigest(decoded, member)
}

// objectDigest hashes the canonical encoding of a decoded document without
// its digest member. The document holds the strict decoder's values, which
// Reporting's encoder takes directly.
func objectDigest(object map[string]any, member string) (string, error) {
	without := make(map[string]any, len(object))
	for key, value := range object {
		if key != member {
			without[key] = value
		}
	}
	canonical, err := reportingjson.Encode(without)
	if err != nil {
		return "", err
	}
	return hashHex(canonical), nil
}

// previewSource is the immutable preview source of Table 6-J: the draft as it
// stands, or a retained version read and bound to its resource, number and
// digest. A source that fails validation is a findings error.
func previewSource(resource resourceRecord, version *versionRecord, request PreviewRequest) (json.RawMessage, string, *int64, *string, error) {
	source := previewSourceDocument{
		SchemaID:        PreviewSourceSchemaID,
		SourceKind:      request.SourceKind,
		IncidentID:      resource.IncidentID.String(),
		CompositionID:   resource.CompositionID.String(),
		TemplateID:      resource.TemplateID,
		TemplateVersion: resource.TemplateVersion,
	}
	if version == nil {
		document, err := draftDocument(resource)
		if err != nil {
			return nil, "", nil, nil, err
		}
		draftVersion := resource.DraftVersion
		source.DraftVersion, source.AuthoredAgainstSnapshotID, source.Document = &draftVersion, resource.AuthoredAgainstSnapshotID, document
	} else {
		retained, err := decodeVersionSource(version.CanonicalComposition, versionSourceBinding(resource, version.CompositionVersion, version.CompositionSHA256))
		if err != nil {
			return nil, "", nil, nil, err
		}
		source.CompositionVersion, source.CompositionSHA256 = retained.CompositionVersion, retained.CompositionSHA256
		source.AuthoredAgainstSnapshotID, source.Document = retained.AuthoredAgainstSnapshotID, retained.Document
	}
	raw, digest, err := seal(&source, func(digest string) { source.PreviewSourceSHA256 = digest })
	if err != nil {
		return nil, "", nil, nil, err
	}
	return raw, digest, source.DraftVersion, source.CompositionSHA256, nil
}
