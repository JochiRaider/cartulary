package reportcomposition

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	reportingjson "github.com/JochiRaider/cartulary/internal/modules/reporting/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/outputcontract"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/projectionrefcontract"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

var sha256HexPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

func decodeCreateDraftRequest(raw map[string]json.RawMessage) (createDraftRequest, error) {
	apiErr := admitCanonicalMembers(raw)
	if apiErr != nil {
		return createDraftRequest{}, apiErr
	}
	allowed := map[string]struct{}{
		"client_txn_id":                {},
		"template_id":                  {},
		"template_version":             {},
		"authored_against_snapshot_id": {},
		"deck_ops":                     {},
		"diagram_decls":                {},
		"authored_texts":               {},
	}
	if apiErr := rejectUnknown(raw, allowed); apiErr != nil {
		return createDraftRequest{}, apiErr
	}
	request := createDraftRequest{Arrays: documentArrays{DeckOps: []any{}, DiagramDecls: []any{}, AuthoredTexts: []any{}}}
	if request.ClientTxnID, apiErr = requiredString(raw, "client_txn_id", clientTxnIDScalar); apiErr != nil {
		return createDraftRequest{}, apiErr
	}
	if request.TemplateID, apiErr = requiredString(raw, "template_id", identifierScalar); apiErr != nil {
		return createDraftRequest{}, apiErr
	}
	if request.TemplateVersion, apiErr = requiredString(raw, "template_version", identifierScalar); apiErr != nil {
		return createDraftRequest{}, apiErr
	}
	if value, ok := raw["authored_against_snapshot_id"]; ok {
		request.AuthoredAgainstSnapshotID, apiErr = nullableIdentifierValue(value, "authored_against_snapshot_id")
		if apiErr != nil {
			return createDraftRequest{}, apiErr
		}
	}
	if apiErr := decodeDocumentArrays(raw, &request.Arrays); apiErr != nil {
		return createDraftRequest{}, apiErr
	}
	normalized, err := normalizedRequest(map[string]any{
		"client_txn_id":                request.ClientTxnID,
		"template_id":                  request.TemplateID,
		"template_version":             request.TemplateVersion,
		"authored_against_snapshot_id": request.AuthoredAgainstSnapshotID,
		"deck_ops":                     request.Arrays.DeckOps,
		"diagram_decls":                request.Arrays.DiagramDecls,
		"authored_texts":               request.Arrays.AuthoredTexts,
	})
	if err != nil {
		return createDraftRequest{}, err
	}
	request.Normalized = normalized
	return request, nil
}

func decodeUpdateDraftRequest(raw map[string]json.RawMessage) (updateDraftRequest, error) {
	apiErr := admitCanonicalMembers(raw)
	if apiErr != nil {
		return updateDraftRequest{}, apiErr
	}
	allowed := map[string]struct{}{
		"client_txn_id":                {},
		"base_draft_version":           {},
		"authored_against_snapshot_id": {},
		"deck_ops":                     {},
		"diagram_decls":                {},
		"authored_texts":               {},
	}
	if apiErr := rejectUnknown(raw, allowed); apiErr != nil {
		return updateDraftRequest{}, apiErr
	}
	var request updateDraftRequest
	if request.ClientTxnID, apiErr = requiredString(raw, "client_txn_id", clientTxnIDScalar); apiErr != nil {
		return updateDraftRequest{}, apiErr
	}
	if request.BaseDraftVersion, apiErr = requiredPositiveInteger(raw, "base_draft_version"); apiErr != nil {
		return updateDraftRequest{}, apiErr
	}
	if value, ok := raw["authored_against_snapshot_id"]; ok {
		request.AuthoredAgainstPresent = true
		request.AuthoredAgainstSnapshotID, apiErr = nullableIdentifierValue(value, "authored_against_snapshot_id")
		if apiErr != nil {
			return updateDraftRequest{}, apiErr
		}
	}
	if apiErr := decodeDocumentArrays(raw, &request.Arrays); apiErr != nil {
		return updateDraftRequest{}, apiErr
	}
	normalized, err := normalizedRequest(map[string]any{
		"client_txn_id":                request.ClientTxnID,
		"base_draft_version":           request.BaseDraftVersion,
		"authored_against_snapshot_id": request.AuthoredAgainstSnapshotID,
		"authored_against_present":     request.AuthoredAgainstPresent,
		"deck_ops":                     request.Arrays.DeckOps,
		"diagram_decls":                request.Arrays.DiagramDecls,
		"authored_texts":               request.Arrays.AuthoredTexts,
	})
	if err != nil {
		return updateDraftRequest{}, err
	}
	request.Normalized = normalized
	return request, nil
}

func decodeDraftVersionRequest(raw map[string]json.RawMessage) (draftVersionRequest, error) {
	apiErr := admitCanonicalMembers(raw)
	if apiErr != nil {
		return draftVersionRequest{}, apiErr
	}
	allowed := map[string]struct{}{
		"client_txn_id":      {},
		"base_draft_version": {},
	}
	if apiErr := rejectUnknown(raw, allowed); apiErr != nil {
		return draftVersionRequest{}, apiErr
	}
	var request draftVersionRequest
	if request.ClientTxnID, apiErr = requiredString(raw, "client_txn_id", clientTxnIDScalar); apiErr != nil {
		return draftVersionRequest{}, apiErr
	}
	if request.BaseDraftVersion, apiErr = requiredPositiveInteger(raw, "base_draft_version"); apiErr != nil {
		return draftVersionRequest{}, apiErr
	}
	normalized, err := normalizedRequest(map[string]any{
		"client_txn_id":      request.ClientTxnID,
		"base_draft_version": request.BaseDraftVersion,
	})
	if err != nil {
		return draftVersionRequest{}, err
	}
	request.Normalized = normalized
	return request, nil
}

func decodeValidateRequest(raw map[string]json.RawMessage) (validateRequest, error) {
	apiErr := admitCanonicalMembers(raw)
	if apiErr != nil {
		return validateRequest{}, apiErr
	}
	allowed := map[string]struct{}{
		"source_kind":         {},
		"composition_version": {},
		"inline_composition":  {},
	}
	if apiErr := rejectUnknown(raw, allowed); apiErr != nil {
		return validateRequest{}, apiErr
	}
	request := validateRequest{SourceKind: sourceKindDraft}
	if value, ok := raw["source_kind"]; ok {
		if request.SourceKind, apiErr = sourceKind(value); apiErr != nil {
			return validateRequest{}, apiErr
		}
	}
	if value, ok := raw["composition_version"]; ok {
		version, apiErr := compositionVersionValue(value, "composition_version")
		if apiErr != nil {
			return validateRequest{}, apiErr
		}
		request.CompositionVersion = &version
	}
	if value, ok := raw["inline_composition"]; ok {
		if bytesEqualJSONNull(value) {
			return validateRequest{}, schemaRejection("inline_composition", "field_not_nullable")
		}
		parsed, apiErr := requiredObject(value, "inline_composition")
		if apiErr != nil {
			return validateRequest{}, apiErr
		}
		// requiredObject admitted a canonical object. Should the strict
		// decoder still refuse it, the inline validator reports the defect.
		inline, _ := canonicaljson.DecodeStrict(parsed)
		document, _ := inline.(map[string]any)
		if r := documentBounds("inline_composition.", document["deck_ops"], document["diagram_decls"], document["authored_texts"]); r != nil {
			return validateRequest{}, r
		}
		request.InlineComposition = &parsed
	}
	if !validValidateSourceSelection(request) {
		return validateRequest{}, reject(classInvalid, CodeSourceInvalid)
	}
	return request, nil
}

func decodePreviewRequest(raw map[string]json.RawMessage) (PreviewRequest, error) {
	apiErr := admitCanonicalMembers(raw)
	if apiErr != nil {
		return PreviewRequest{}, apiErr
	}
	allowed := map[string]struct{}{
		"client_txn_id":                 {},
		"source_kind":                   {},
		"composition_version":           {},
		"snapshot_id":                   {},
		"derivation_version":            {},
		"template_id":                   {},
		"template_version":              {},
		"redaction_profile_id":          {},
		"redaction_profile_version":     {},
		"redaction_profile_sha256":      {},
		"render_environment_profile_id": {},
		"output_kind":                   {},
		"output_options":                {},
		"recipient_partition_refs":      {},
		"graph_projection_refs":         {},
	}
	if apiErr := rejectUnknown(raw, allowed); apiErr != nil {
		return PreviewRequest{}, apiErr
	}
	request := PreviewRequest{
		SourceKind:             sourceKindDraft,
		RecipientPartitionRefs: cloneRaw(emptyJSONArray),
		GraphProjectionRefs:    cloneRaw(emptyJSONArray),
	}
	members := []struct {
		name    string
		grammar scalar
		target  *string
	}{
		{"client_txn_id", clientTxnIDScalar, &request.ClientTxnID},
		{"snapshot_id", identifierScalar, &request.SnapshotID},
		{"derivation_version", identifierScalar, &request.DerivationVersion},
		{"template_id", identifierScalar, &request.TemplateID},
		{"template_version", identifierScalar, &request.TemplateVersion},
		{"redaction_profile_id", identifierScalar, &request.RedactionProfileID},
		{"redaction_profile_version", identifierScalar, &request.RedactionProfileVersion},
		{"redaction_profile_sha256", sha256HexScalar, &request.RedactionProfileSHA256},
		{"render_environment_profile_id", identifierScalar, &request.RenderEnvironmentProfile},
		{"output_kind", nonblankScalar, &request.OutputKind},
	}
	for _, member := range members {
		if *member.target, apiErr = requiredString(raw, member.name, member.grammar); apiErr != nil {
			return PreviewRequest{}, apiErr
		}
	}
	if !outputcontract.ValidOutputKind(request.OutputKind) {
		return PreviewRequest{}, schemaRejection("output_kind", "unsupported_output_kind")
	}
	if value, ok := raw["source_kind"]; ok {
		if request.SourceKind, apiErr = sourceKind(value); apiErr != nil {
			return PreviewRequest{}, apiErr
		}
	}
	if value, ok := raw["composition_version"]; ok {
		version, apiErr := compositionVersionValue(value, "composition_version")
		if apiErr != nil {
			return PreviewRequest{}, apiErr
		}
		request.CompositionVersion = &version
	}
	if !validPreviewSourceSelection(request) {
		return PreviewRequest{}, reject(classInvalid, CodeSourceInvalid)
	}
	options, optionsErr := outputcontract.Materialize(raw["output_options"], request.OutputKind, outputcontract.ReleaseScopeInternalDraft)
	if optionsErr != nil {
		return PreviewRequest{}, schemaRejection("output_options", optionsErr.ReasonCode)
	}
	request.OutputOptions = options
	if value, ok := raw["recipient_partition_refs"]; ok {
		request.RecipientPartitionRefs, apiErr = requiredArray(value, "recipient_partition_refs")
		if apiErr != nil {
			return PreviewRequest{}, apiErr
		}
	}
	if !rawArrayEmpty(request.RecipientPartitionRefs) {
		return PreviewRequest{}, schemaRejection("recipient_partition_refs", "invalid_value")
	}
	if value, ok := raw["graph_projection_refs"]; ok {
		request.GraphProjectionRefs, apiErr = requiredArray(value, "graph_projection_refs")
		if apiErr != nil {
			return PreviewRequest{}, apiErr
		}
	}
	if apiErr := validateGraphRefs(request.GraphProjectionRefs); apiErr != nil {
		return PreviewRequest{}, apiErr
	}
	normalized, err := normalizedRequest(map[string]any{
		"client_txn_id":                 request.ClientTxnID,
		"source_kind":                   request.SourceKind,
		"composition_version":           optionalCompositionVersion(request.CompositionVersion),
		"snapshot_id":                   request.SnapshotID,
		"derivation_version":            request.DerivationVersion,
		"template_id":                   request.TemplateID,
		"template_version":              request.TemplateVersion,
		"redaction_profile_id":          request.RedactionProfileID,
		"redaction_profile_version":     request.RedactionProfileVersion,
		"redaction_profile_sha256":      request.RedactionProfileSHA256,
		"render_environment_profile_id": request.RenderEnvironmentProfile,
		"output_kind":                   request.OutputKind,
		"output_options":                request.OutputOptions,
		"recipient_partition_refs":      request.RecipientPartitionRefs,
		"graph_projection_refs":         request.GraphProjectionRefs,
	})
	if err != nil {
		return PreviewRequest{}, err
	}
	request.Normalized = normalized
	return request, nil
}

// admitCanonicalMembers admits each member value of a body that platform
// admission admitted (Core 01 REQ-01-715) as Reporting canonical JSON, before
// encoding/json can normalize a forbidden numeric spelling. Members are checked
// in name order, so the first failure is deterministic.
func admitCanonicalMembers(raw map[string]json.RawMessage) *rejection {
	for _, field := range slices.Sorted(maps.Keys(raw)) {
		if _, err := reportingjson.Canonicalize(raw[field]); err != nil {
			return schemaRejection(field, "invalid_value")
		}
	}
	return nil
}

// rejectUnknown names the first unknown member in byte order, so a request
// with several reports the same one every time.
func rejectUnknown(raw map[string]json.RawMessage, allowed map[string]struct{}) *rejection {
	for _, key := range slices.Sorted(maps.Keys(raw)) {
		if _, ok := allowed[key]; !ok {
			return schemaRejection(key, "unknown_field")
		}
	}
	return nil
}

// nulFreeBody applies REQ-RC-019d to an admitted body: no member name or
// string value at any depth holds U+0000, which no draft, route receipt or
// response can store. It runs before any other member validation and names
// the first top-level member, in name order, whose value holds one; U+0000 in
// a top-level member name is not attributable.
func nulFreeBody(body map[string]json.RawMessage) *rejection {
	for _, name := range slices.Sorted(maps.Keys(body)) {
		if strings.ContainsRune(name, 0) {
			return schemaRejection("", "invalid_value")
		}
		if holdsNUL(body[name]) {
			return schemaRejection(name, "invalid_value")
		}
	}
	return nil
}

// holdsNUL reports whether a member name or string in an admitted JSON value
// holds U+0000. JSON text can carry U+0000 only as the escape \u0000, so a
// value without that byte sequence is read no further.
func holdsNUL(value json.RawMessage) bool {
	if !bytes.Contains(value, []byte(`\u0000`)) {
		return false
	}
	decoder := json.NewDecoder(bytes.NewReader(value))
	decoder.UseNumber()
	for {
		token, err := decoder.Token()
		if err != nil {
			// The body was admitted as one JSON object, so the only error is
			// the end of the value.
			return false
		}
		if text, ok := token.(string); ok && strings.ContainsRune(text, 0) {
			return true
		}
	}
}

// Request scalars. Each member decodes through the grammar its table's type
// names: Reporting's identifier and sha256_hex, which Table 4-C imports, and
// Table 4-C's positive_integer and composition_version. A failure names the
// member.

// scalar is the grammar of a string member. It is a closed value, not a
// decoder function, so every member's grammar is visible at its call site.
type scalar uint8

const (
	// nonblankScalar holds a non-whitespace character; a closed value set,
	// where a member has one, is checked by its caller.
	nonblankScalar scalar = iota
	// clientTxnIDScalar is the Core 01 idempotency key, kept exactly as sent.
	clientTxnIDScalar
	identifierScalar
	sha256HexScalar
)

func (grammar scalar) decode(value json.RawMessage, field string) (string, *rejection) {
	if bytesEqualJSONNull(value) {
		return "", schemaRejection(field, "field_not_nullable")
	}
	var parsed string
	if err := json.Unmarshal(value, &parsed); err != nil {
		return "", schemaRejection(field, "invalid_value")
	}
	valid := strings.TrimSpace(parsed) != ""
	switch grammar {
	case identifierScalar:
		valid = textcontract.ValidIdentifier(parsed)
	case sha256HexScalar:
		valid = sha256HexPattern.MatchString(parsed)
	}
	if !valid {
		return "", schemaRejection(field, "invalid_value")
	}
	return parsed, nil
}

// requiredMember is a member that must be present and not null.
func requiredMember(raw map[string]json.RawMessage, field string) (json.RawMessage, *rejection) {
	value, ok := raw[field]
	if !ok {
		return nil, schemaRejection(field, "missing_required_field")
	}
	if bytesEqualJSONNull(value) {
		return nil, schemaRejection(field, "field_not_nullable")
	}
	return value, nil
}

func requiredString(raw map[string]json.RawMessage, field string, grammar scalar) (string, *rejection) {
	value, apiErr := requiredMember(raw, field)
	if apiErr != nil {
		return "", apiErr
	}
	return grammar.decode(value, field)
}

func requiredPositiveInteger(raw map[string]json.RawMessage, field string) (int64, *rejection) {
	value, apiErr := requiredMember(raw, field)
	if apiErr != nil {
		return 0, apiErr
	}
	return positiveIntegerValue(value, field)
}

func nullableIdentifierValue(value json.RawMessage, field string) (*string, *rejection) {
	if bytesEqualJSONNull(value) {
		return nil, nil
	}
	parsed, apiErr := identifierScalar.decode(value, field)
	if apiErr != nil {
		return nil, apiErr
	}
	return &parsed, nil
}

// positiveIntegerValue is Table 4-C positive_integer: a JSON number that is
// an integer in [1, maxPositiveInteger], spelled without a fraction or
// exponent.
func positiveIntegerValue(value json.RawMessage, field string) (int64, *rejection) {
	invalid := schemaRejection(field, "invalid_positive_integer")
	if bytesEqualJSONNull(value) {
		return 0, schemaRejection(field, "field_not_nullable")
	}
	decoder := json.NewDecoder(bytes.NewReader(value))
	decoder.UseNumber()
	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		return 0, invalid
	}
	number, ok := decoded.(json.Number)
	if !ok {
		return 0, invalid
	}
	parsed, err := strconv.ParseInt(number.String(), 10, 64)
	if err != nil || parsed < 1 || parsed > maxPositiveInteger {
		return 0, invalid
	}
	return parsed, nil
}

// compositionVersionValue is Table 4-C composition_version, vN.
func compositionVersionValue(value json.RawMessage, field string) (int64, *rejection) {
	parsed, apiErr := nonblankScalar.decode(value, field)
	if apiErr != nil {
		return 0, apiErr
	}
	version, ok := selectedCompositionVersion(parsed)
	if !ok {
		return 0, schemaRejection(field, "invalid_value")
	}
	return version, nil
}

// sourceKind is a Table 12-B1 source kind. An unknown kind is a closed-token
// violation (Table 6-A2's first row); a known kind with the wrong members, or
// inline on preview, is the caller's composition_source_invalid.
func sourceKind(value json.RawMessage) (string, *rejection) {
	kind, apiErr := nonblankScalar.decode(value, "source_kind")
	if apiErr != nil {
		return "", apiErr
	}
	switch kind {
	case sourceKindDraft, sourceKindVersion, sourceKindInline:
		return kind, nil
	}
	return "", schemaRejection("source_kind", "invalid_value")
}

// normalizedRequest is the canonical idempotency form of a decoded request.
// Its members were admitted as canonical JSON and sit at the depth they had
// in the body, and the encoder admits every nesting the decoder admits, so a
// failure here is a server fault, not a client error.
func normalizedRequest(members map[string]any) ([]byte, error) {
	return canonicalJSON(members)
}

func requiredArray(value json.RawMessage, field string) (json.RawMessage, *rejection) {
	if bytesEqualJSONNull(value) {
		return nil, schemaRejection(field, "field_not_nullable")
	}
	var parsed []any
	if err := json.Unmarshal(value, &parsed); err != nil {
		return nil, schemaRejection(field, "invalid_value")
	}
	canonical, err := reportingjson.Canonicalize(value)
	if err != nil {
		return nil, schemaRejection(field, "invalid_value")
	}
	return json.RawMessage(canonical), nil
}

// decodeDocumentArrays decodes the document arrays a create or update body
// supplies, leaving absent ones as they are. Each must be a non-null array;
// its items are the document reader's to judge, and the one rewrite here is
// §9's NFC of authored bodies.
func decodeDocumentArrays(raw map[string]json.RawMessage, arrays *documentArrays) *rejection {
	for _, member := range []struct {
		field  string
		target *[]any
	}{{"deck_ops", &arrays.DeckOps}, {"diagram_decls", &arrays.DiagramDecls}, {"authored_texts", &arrays.AuthoredTexts}} {
		value, ok := raw[member.field]
		if !ok {
			continue
		}
		if bytesEqualJSONNull(value) {
			return schemaRejection(member.field, "field_not_nullable")
		}
		decoded, err := canonicaljson.DecodeStrict(value)
		items, isArray := decoded.([]any)
		if err != nil || !isArray {
			return schemaRejection(member.field, "invalid_value")
		}
		*member.target = items
	}
	if r := documentBounds("", arrays.DeckOps, arrays.DiagramDecls, arrays.AuthoredTexts); r != nil {
		return r
	}
	normalizeAuthoredBodies(arrays.AuthoredTexts)
	return nil
}

func requiredObject(value json.RawMessage, field string) (json.RawMessage, *rejection) {
	if bytesEqualJSONNull(value) {
		return nil, schemaRejection(field, "field_not_nullable")
	}
	var parsed map[string]any
	if err := json.Unmarshal(value, &parsed); err != nil || parsed == nil {
		return nil, schemaRejection(field, "invalid_value")
	}
	canonical, err := reportingjson.Canonicalize(value)
	if err != nil {
		return nil, schemaRejection(field, "invalid_value")
	}
	return json.RawMessage(canonical), nil
}

func validValidateSourceSelection(request validateRequest) bool {
	switch request.SourceKind {
	case sourceKindDraft:
		return request.CompositionVersion == nil && request.InlineComposition == nil
	case sourceKindVersion:
		return request.CompositionVersion != nil && request.InlineComposition == nil
	case sourceKindInline:
		return request.CompositionVersion == nil && request.InlineComposition != nil
	default:
		return false
	}
}

func validPreviewSourceSelection(request PreviewRequest) bool {
	switch request.SourceKind {
	case sourceKindDraft:
		return request.CompositionVersion == nil
	case sourceKindVersion:
		return request.CompositionVersion != nil
	default:
		return false
	}
}

// validateGraphRefs admits preview graph references through Reporting's
// Table 15-A contract before Reporting is invoked: a malformed reference is a
// schema defect (Table 6-A2), and a duplicate or unordered graph_view_id is
// composition_validation_context_invalid (Table 6-F).
func validateGraphRefs(raw json.RawMessage) *rejection {
	_, err := projectionrefcontract.Decode(raw)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, projectionrefcontract.ErrInvalid):
		return schemaRejection("graph_projection_refs", "invalid_value")
	default:
		return reject(classInvalid, CodeValidationContextInvalid)
	}
}

func bytesEqualJSONNull(value json.RawMessage) bool {
	return strings.TrimSpace(string(value)) == "null"
}

func rawArrayEmpty(value json.RawMessage) bool {
	var parsed []any
	if err := json.Unmarshal(value, &parsed); err != nil {
		return false
	}
	return len(parsed) == 0
}

func cloneRaw(value json.RawMessage) json.RawMessage {
	return append(json.RawMessage(nil), value...)
}
