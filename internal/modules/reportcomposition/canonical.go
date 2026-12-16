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
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func formatCompositionVersion(version int64) string {
	return "v" + strconv.FormatInt(version, 10)
}

// selectedCompositionVersion reads a route's choice of an immutable version,
// in its path or its body (Table 4-C vN). ok is false only outside the
// grammar. Versions start at 1, so a grammatical vN beyond the representable
// range selects 0, which names no version: the version lookup answers
// composition_version_not_found once it knows the composition exists.
func selectedCompositionVersion(value string) (version int64, ok bool) {
	if !compositionVersionPattern.MatchString(value) {
		return 0, false
	}
	version, _ = parseCompositionVersion(value)
	return version, true
}

func parseCompositionVersion(value string) (int64, bool) {
	matches := compositionVersionPattern.FindStringSubmatch(value)
	if len(matches) != 2 {
		return 0, false
	}
	parsed, err := strconv.ParseInt(matches[1], 10, 64)
	if err != nil || parsed <= 0 {
		return 0, false
	}
	return parsed, true
}

func canonicalComposition(record resourceRecord, compositionVersion int64) (json.RawMessage, string, error) {
	base := map[string]any{
		"schema_id":                    CompositionSchemaID,
		"composition_id":               record.CompositionID.String(),
		"composition_version":          formatCompositionVersion(compositionVersion),
		"incident_id":                  record.IncidentID.String(),
		"template_id":                  record.TemplateID,
		"template_version":             record.TemplateVersion,
		"authored_against_snapshot_id": record.AuthoredAgainstSnapshotID,
		"deck_ops":                     record.DeckOps,
		"diagram_decls":                record.DiagramDecls,
		"authored_texts":               record.AuthoredTexts,
	}
	if err := materializeCompositionBody(base); err != nil {
		return nil, "", err
	}
	digestBytes, err := canonicalJSON(base)
	if err != nil {
		return nil, "", err
	}
	digest := hashHex(digestBytes)
	base["composition_sha256"] = digest
	canonicalBytes, err := canonicalJSON(base)
	if err != nil {
		return nil, "", err
	}
	// Freeze verifies these bytes once they are persisted (REQ-RC-042).
	return json.RawMessage(canonicalBytes), digest, nil
}

// compositionDigest returns the companion-owned digest after excluding only
// the top-level composition digest member. Shape validation remains separate.
func compositionDigest(data []byte) (string, error) {
	return compositionDocumentDigest(data, "composition_sha256")
}

// PreviewSourceDigest hashes the immutable preview descriptor, not a release.
func PreviewSourceDigest(data []byte) (string, error) {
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
	delete(decoded, member)
	canonical, err := canonicalJSON(decoded)
	if err != nil {
		return "", err
	}
	return hashHex(canonical), nil
}

func previewSource(resource resourceRecord, version *versionRecord, request PreviewRequest) (json.RawMessage, string, *int64, *string, error) {
	var draftVersion *int64
	var compositionVersion any
	var compositionSHA any
	authoredAgainst := resource.AuthoredAgainstSnapshotID
	deckOps := resource.DeckOps
	diagramDecls := resource.DiagramDecls
	authoredTexts := resource.AuthoredTexts
	var compositionSHAPtr *string
	if version == nil {
		draft := resource.DraftVersion
		draftVersion = &draft
		compositionVersion = nil
		compositionSHA = nil
	} else {
		decoded, err := decodeCompositionObject(version.CanonicalComposition)
		if err != nil {
			return nil, "", nil, nil, err
		}
		authoredAgainst = stringPtrFromAny(decoded["authored_against_snapshot_id"])
		deckOps = mustRawFromAny(decoded["deck_ops"])
		diagramDecls = mustRawFromAny(decoded["diagram_decls"])
		authoredTexts = mustRawFromAny(decoded["authored_texts"])
		compositionVersion = formatCompositionVersion(version.CompositionVersion)
		compositionSHA = version.CompositionSHA256
		sha := version.CompositionSHA256
		compositionSHAPtr = &sha
	}
	base := map[string]any{
		"schema_id":                    PreviewSourceSchemaID,
		"source_kind":                  request.SourceKind,
		"incident_id":                  resource.IncidentID.String(),
		"composition_id":               resource.CompositionID.String(),
		"draft_version":                draftVersion,
		"composition_version":          compositionVersion,
		"composition_sha256":           compositionSHA,
		"template_id":                  resource.TemplateID,
		"template_version":             resource.TemplateVersion,
		"authored_against_snapshot_id": authoredAgainst,
		"deck_ops":                     deckOps,
		"diagram_decls":                diagramDecls,
		"authored_texts":               authoredTexts,
	}
	if err := materializeCompositionBody(base); err != nil {
		return nil, "", nil, nil, err
	}
	digestBytes, err := canonicalJSON(base)
	if err != nil {
		return nil, "", nil, nil, err
	}
	digest := hashHex(digestBytes)
	base["preview_source_sha256"] = digest
	canonicalBytes, err := canonicalJSON(base)
	if err != nil {
		return nil, "", nil, nil, err
	}
	return json.RawMessage(canonicalBytes), digest, draftVersion, compositionSHAPtr, nil
}

// int64Value reads an integer member of a document decoded with UseNumber, as
// every composition decoder does.
func int64Value(value any) (int64, bool) {
	number, ok := value.(json.Number)
	if !ok {
		return 0, false
	}
	parsed, err := strconv.ParseInt(number.String(), 10, 64)
	return parsed, err == nil
}

func mustRawFromAny(value any) json.RawMessage {
	encoded, _ := canonicalJSON(value)
	return json.RawMessage(encoded)
}

func stringPtrFromAny(value any) *string {
	parsed, ok := value.(string)
	if !ok {
		return nil
	}
	return &parsed
}
