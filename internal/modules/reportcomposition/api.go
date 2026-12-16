package reportcomposition

import (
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
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

var sha256HexPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

// requestBody is a route body admitted once by admitBody: each top-level
// member decoded by the platform's strict decoder. Every reader takes these
// values; raw keeps the member bytes for the one Reporting contract reader
// that takes bytes, output options.
type requestBody struct {
	values map[string]any
	raw    map[string]json.RawMessage
}

// admitBody admits the members platform admission split (Core 01
// REQ-01-715) with one walk over each member's decoded value. U+0000 in a
// member name or string at any depth refuses the body before any other
// member validation (REQ-RC-019d), naming the first top-level member in name
// order that holds it; a top-level name that holds it is not attributable.
// Only then is a member Reporting canonical JSON refuses, a number outside
// its integer grammar, refused, naming the first in name order.
func admitBody(raw map[string]json.RawMessage) (requestBody, *rejection) {
	body := requestBody{values: make(map[string]any, len(raw)), raw: raw}
	var inadmissible *rejection
	for _, name := range slices.Sorted(maps.Keys(raw)) {
		if strings.IndexByte(name, 0) >= 0 {
			return requestBody{}, schemaRejection("", "invalid_value")
		}
		value, err := canonicaljson.DecodeStrict(raw[name])
		holdsNUL, canonical := scanMember(value)
		if holdsNUL {
			return requestBody{}, schemaRejection(name, "invalid_value")
		}
		// Platform admission of these routes (strict Unicode, no duplicate
		// member at any depth) refuses every body the strict decoder would;
		// a member it refuses is inadmissible all the same.
		if (err != nil || !canonical) && inadmissible == nil {
			inadmissible = schemaRejection(name, "invalid_value")
		}
		body.values[name] = value
	}
	if inadmissible != nil {
		return requestBody{}, inadmissible
	}
	return body, nil
}

// scanMember walks a decoded member value once. holdsNUL reports U+0000 in
// a string or member name, which ends the walk; canonical reports whether
// every number the walk met is a Reporting canonical integer.
func scanMember(value any) (holdsNUL bool, canonical bool) {
	canonical = true
	var walk func(any) bool
	walk = func(value any) bool {
		switch value := value.(type) {
		case string:
			return strings.IndexByte(value, 0) >= 0
		case json.Number:
			canonical = canonical && reportingjson.ValidNumber(value)
		case []any:
			for _, item := range value {
				if walk(item) {
					return true
				}
			}
		case map[string]any:
			for name, item := range value {
				if strings.IndexByte(name, 0) >= 0 || walk(item) {
					return true
				}
			}
		}
		return false
	}
	return walk(value), canonical
}

// rejectUnknown names the first member not in allowed, in byte order, so a
// request with several reports the same one every time.
func (body requestBody) rejectUnknown(allowed ...string) *rejection {
	for _, name := range slices.Sorted(maps.Keys(body.values)) {
		if !slices.Contains(allowed, name) {
			return schemaRejection(name, "unknown_field")
		}
	}
	return nil
}

// required is a member that must be present and not null.
func (body requestBody) required(field string) (any, *rejection) {
	value, ok := body.values[field]
	if !ok {
		return nil, schemaRejection(field, "missing_required_field")
	}
	if value == nil {
		return nil, schemaRejection(field, "field_not_nullable")
	}
	return value, nil
}

func (body requestBody) requiredString(field string, grammar scalar) (string, *rejection) {
	value, rejected := body.required(field)
	if rejected != nil {
		return "", rejected
	}
	return grammar.decode(value, field)
}

func (body requestBody) requiredPositiveInteger(field string) (int64, *rejection) {
	value, rejected := body.required(field)
	if rejected != nil {
		return 0, rejected
	}
	return positiveIntegerValue(value, field)
}

// documentArrays decodes the document arrays a create or update body
// supplies, leaving absent ones as they are. Each must be a non-null array;
// its items are the document reader's to judge, and the one rewrite here is
// §9's NFC of authored bodies.
func (body requestBody) documentArrays(arrays *documentArrays) *rejection {
	for _, member := range []struct {
		field  string
		target *[]any
	}{{"deck_ops", &arrays.DeckOps}, {"diagram_decls", &arrays.DiagramDecls}, {"authored_texts", &arrays.AuthoredTexts}} {
		value, ok := body.values[member.field]
		if !ok {
			continue
		}
		items, rejected := arrayValue(value, member.field)
		if rejected != nil {
			return rejected
		}
		*member.target = items
	}
	if r := documentBounds("", arrays.DeckOps, arrays.DiagramDecls, arrays.AuthoredTexts); r != nil {
		return r
	}
	normalizeAuthoredBodies(arrays.AuthoredTexts)
	return nil
}

func decodeCreateDraftRequest(body requestBody) (createDraftRequest, error) {
	if rejected := body.rejectUnknown("client_txn_id", "template_id", "template_version", "authored_against_snapshot_id", "deck_ops", "diagram_decls", "authored_texts"); rejected != nil {
		return createDraftRequest{}, rejected
	}
	request := createDraftRequest{Arrays: documentArrays{DeckOps: []any{}, DiagramDecls: []any{}, AuthoredTexts: []any{}}}
	var rejected *rejection
	if request.ClientTxnID, rejected = body.requiredString("client_txn_id", clientTxnIDScalar); rejected != nil {
		return createDraftRequest{}, rejected
	}
	if request.TemplateID, rejected = body.requiredString("template_id", identifierScalar); rejected != nil {
		return createDraftRequest{}, rejected
	}
	if request.TemplateVersion, rejected = body.requiredString("template_version", identifierScalar); rejected != nil {
		return createDraftRequest{}, rejected
	}
	if value, ok := body.values["authored_against_snapshot_id"]; ok {
		if request.AuthoredAgainstSnapshotID, rejected = nullableIdentifierValue(value, "authored_against_snapshot_id"); rejected != nil {
			return createDraftRequest{}, rejected
		}
	}
	if rejected := body.documentArrays(&request.Arrays); rejected != nil {
		return createDraftRequest{}, rejected
	}
	normalized, err := reportingjson.Encode(map[string]any{
		"client_txn_id":                request.ClientTxnID,
		"template_id":                  request.TemplateID,
		"template_version":             request.TemplateVersion,
		"authored_against_snapshot_id": optionalString(request.AuthoredAgainstSnapshotID),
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

func decodeUpdateDraftRequest(body requestBody) (updateDraftRequest, error) {
	if rejected := body.rejectUnknown("client_txn_id", "base_draft_version", "authored_against_snapshot_id", "deck_ops", "diagram_decls", "authored_texts"); rejected != nil {
		return updateDraftRequest{}, rejected
	}
	var request updateDraftRequest
	var rejected *rejection
	if request.ClientTxnID, rejected = body.requiredString("client_txn_id", clientTxnIDScalar); rejected != nil {
		return updateDraftRequest{}, rejected
	}
	if request.BaseDraftVersion, rejected = body.requiredPositiveInteger("base_draft_version"); rejected != nil {
		return updateDraftRequest{}, rejected
	}
	if value, ok := body.values["authored_against_snapshot_id"]; ok {
		request.AuthoredAgainstPresent = true
		if request.AuthoredAgainstSnapshotID, rejected = nullableIdentifierValue(value, "authored_against_snapshot_id"); rejected != nil {
			return updateDraftRequest{}, rejected
		}
	}
	if rejected := body.documentArrays(&request.Arrays); rejected != nil {
		return updateDraftRequest{}, rejected
	}
	// An array the update leaves unchanged is null in the normalized form.
	normalized, err := reportingjson.Encode(map[string]any{
		"client_txn_id":                request.ClientTxnID,
		"base_draft_version":           integerValue(request.BaseDraftVersion),
		"authored_against_snapshot_id": optionalString(request.AuthoredAgainstSnapshotID),
		"authored_against_present":     request.AuthoredAgainstPresent,
		"deck_ops":                     optionalArray(request.Arrays.DeckOps),
		"diagram_decls":                optionalArray(request.Arrays.DiagramDecls),
		"authored_texts":               optionalArray(request.Arrays.AuthoredTexts),
	})
	if err != nil {
		return updateDraftRequest{}, err
	}
	request.Normalized = normalized
	return request, nil
}

func decodeDraftVersionRequest(body requestBody) (draftVersionRequest, error) {
	if rejected := body.rejectUnknown("client_txn_id", "base_draft_version"); rejected != nil {
		return draftVersionRequest{}, rejected
	}
	var request draftVersionRequest
	var rejected *rejection
	if request.ClientTxnID, rejected = body.requiredString("client_txn_id", clientTxnIDScalar); rejected != nil {
		return draftVersionRequest{}, rejected
	}
	if request.BaseDraftVersion, rejected = body.requiredPositiveInteger("base_draft_version"); rejected != nil {
		return draftVersionRequest{}, rejected
	}
	normalized, err := reportingjson.Encode(map[string]any{
		"client_txn_id":      request.ClientTxnID,
		"base_draft_version": integerValue(request.BaseDraftVersion),
	})
	if err != nil {
		return draftVersionRequest{}, err
	}
	request.Normalized = normalized
	return request, nil
}

func decodeValidateRequest(body requestBody) (validateRequest, error) {
	if rejected := body.rejectUnknown("source_kind", "composition_version", "inline_composition"); rejected != nil {
		return validateRequest{}, rejected
	}
	request := validateRequest{SourceKind: sourceKindDraft}
	var rejected *rejection
	if value, ok := body.values["source_kind"]; ok {
		if request.SourceKind, rejected = sourceKind(value); rejected != nil {
			return validateRequest{}, rejected
		}
	}
	if value, ok := body.values["composition_version"]; ok {
		version, rejected := compositionVersionValue(value, "composition_version")
		if rejected != nil {
			return validateRequest{}, rejected
		}
		request.CompositionVersion = &version
	}
	if value, ok := body.values["inline_composition"]; ok {
		if value == nil {
			return validateRequest{}, schemaRejection("inline_composition", "field_not_nullable")
		}
		document, isObject := value.(map[string]any)
		if !isObject {
			return validateRequest{}, schemaRejection("inline_composition", "invalid_value")
		}
		if rejected := documentBounds("inline_composition.", document["deck_ops"], document["diagram_decls"], document["authored_texts"]); rejected != nil {
			return validateRequest{}, rejected
		}
		request.InlineComposition = document
	}
	if !validValidateSourceSelection(request) {
		return validateRequest{}, reject(classInvalid, CodeSourceInvalid)
	}
	return request, nil
}

func decodePreviewRequest(body requestBody) (PreviewRequest, error) {
	if rejected := body.rejectUnknown(
		"client_txn_id", "source_kind", "composition_version", "snapshot_id", "derivation_version",
		"template_id", "template_version", "redaction_profile_id", "redaction_profile_version",
		"redaction_profile_sha256", "render_environment_profile_id", "output_kind", "output_options",
		"recipient_partition_refs", "graph_projection_refs",
	); rejected != nil {
		return PreviewRequest{}, rejected
	}
	request := PreviewRequest{SourceKind: sourceKindDraft}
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
	var rejected *rejection
	for _, member := range members {
		if *member.target, rejected = body.requiredString(member.name, member.grammar); rejected != nil {
			return PreviewRequest{}, rejected
		}
	}
	if !outputcontract.ValidOutputKind(request.OutputKind) {
		return PreviewRequest{}, schemaRejection("output_kind", "unsupported_output_kind")
	}
	if value, ok := body.values["source_kind"]; ok {
		if request.SourceKind, rejected = sourceKind(value); rejected != nil {
			return PreviewRequest{}, rejected
		}
	}
	if value, ok := body.values["composition_version"]; ok {
		version, rejected := compositionVersionValue(value, "composition_version")
		if rejected != nil {
			return PreviewRequest{}, rejected
		}
		request.CompositionVersion = &version
	}
	if !validPreviewSourceSelection(request) {
		return PreviewRequest{}, reject(classInvalid, CodeSourceInvalid)
	}
	options, optionsErr := outputcontract.Materialize(body.raw["output_options"], request.OutputKind, outputcontract.ReleaseScopeInternalDraft)
	if optionsErr != nil {
		return PreviewRequest{}, schemaRejection("output_options", optionsErr.ReasonCode)
	}
	request.OutputOptions = options
	// An internal-draft preview names no recipient partition.
	if value, ok := body.values["recipient_partition_refs"]; ok {
		refs, rejected := arrayValue(value, "recipient_partition_refs")
		if rejected != nil {
			return PreviewRequest{}, rejected
		}
		if len(refs) != 0 {
			return PreviewRequest{}, schemaRejection("recipient_partition_refs", "invalid_value")
		}
	}
	graphRefs := []any{}
	if value, ok := body.values["graph_projection_refs"]; ok {
		if graphRefs, rejected = arrayValue(value, "graph_projection_refs"); rejected != nil {
			return PreviewRequest{}, rejected
		}
	}
	// Admitted values encode, so a failure is a server fault.
	encodedRefs, err := reportingjson.Encode(graphRefs)
	if err != nil {
		return PreviewRequest{}, err
	}
	if rejected := validateGraphRefs(encodedRefs); rejected != nil {
		return PreviewRequest{}, rejected
	}
	request.RecipientPartitionRefs = json.RawMessage(`[]`)
	request.GraphProjectionRefs = encodedRefs
	// Reporting's output contract encodes the options it materializes; they
	// enter the normalized form as values.
	optionsValue, err := canonicaljson.DecodeStrict(options)
	if err != nil {
		return PreviewRequest{}, err
	}
	normalized, err := reportingjson.Encode(map[string]any{
		"client_txn_id":                 request.ClientTxnID,
		"source_kind":                   request.SourceKind,
		"composition_version":           optionalString(optionalCompositionVersion(request.CompositionVersion)),
		"snapshot_id":                   request.SnapshotID,
		"derivation_version":            request.DerivationVersion,
		"template_id":                   request.TemplateID,
		"template_version":              request.TemplateVersion,
		"redaction_profile_id":          request.RedactionProfileID,
		"redaction_profile_version":     request.RedactionProfileVersion,
		"redaction_profile_sha256":      request.RedactionProfileSHA256,
		"render_environment_profile_id": request.RenderEnvironmentProfile,
		"output_kind":                   request.OutputKind,
		"output_options":                optionsValue,
		"recipient_partition_refs":      []any{},
		"graph_projection_refs":         graphRefs,
	})
	if err != nil {
		return PreviewRequest{}, err
	}
	request.Normalized = normalized
	return request, nil
}

// optionalString is a nullable string member as a decoded value.
func optionalString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

// optionalArray is an array an update may leave unchanged: null when absent.
func optionalArray(items []any) any {
	if items == nil {
		return nil
	}
	return items
}

// integerValue is an admitted integer as a decoded number.
func integerValue(value int64) json.Number {
	return json.Number(strconv.FormatInt(value, 10))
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
	// clientTxnIDScalar is Table 4-C client_txn_id, the Core 01 idempotency
	// key: Auth's one grammar, kept exactly as sent.
	clientTxnIDScalar
	identifierScalar
	sha256HexScalar
)

func (grammar scalar) decode(value any, field string) (string, *rejection) {
	if value == nil {
		return "", schemaRejection(field, "field_not_nullable")
	}
	parsed, isString := value.(string)
	if !isString {
		return "", schemaRejection(field, "invalid_value")
	}
	valid := strings.TrimSpace(parsed) != ""
	switch grammar {
	case clientTxnIDScalar:
		valid = authn.ValidClientTxnID(parsed)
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

func nullableIdentifierValue(value any, field string) (*string, *rejection) {
	if value == nil {
		return nil, nil
	}
	parsed, rejected := identifierScalar.decode(value, field)
	if rejected != nil {
		return nil, rejected
	}
	return &parsed, nil
}

// positiveIntegerValue is Table 4-C positive_integer: an admitted integer in
// [1, maxPositiveInteger]. Admission has already refused a fraction, an
// exponent and any spelling Reporting canonical JSON does not hold.
func positiveIntegerValue(value any, field string) (int64, *rejection) {
	if value == nil {
		return 0, schemaRejection(field, "field_not_nullable")
	}
	invalid := schemaRejection(field, "invalid_positive_integer")
	number, isNumber := value.(json.Number)
	if !isNumber {
		return 0, invalid
	}
	parsed, err := strconv.ParseInt(number.String(), 10, 64)
	if err != nil || parsed < 1 || parsed > maxPositiveInteger {
		return 0, invalid
	}
	return parsed, nil
}

// compositionVersionValue is Table 4-C composition_version, vN.
func compositionVersionValue(value any, field string) (int64, *rejection) {
	parsed, rejected := nonblankScalar.decode(value, field)
	if rejected != nil {
		return 0, rejected
	}
	version, ok := selectedCompositionVersion(parsed)
	if !ok {
		return 0, schemaRejection(field, "invalid_value")
	}
	return version, nil
}

// arrayValue is a member that must be a JSON array.
func arrayValue(value any, field string) ([]any, *rejection) {
	if value == nil {
		return nil, schemaRejection(field, "field_not_nullable")
	}
	items, isArray := value.([]any)
	if !isArray {
		return nil, schemaRejection(field, "invalid_value")
	}
	return items, nil
}

// sourceKind is a Table 12-B1 source kind. An unknown kind is a closed-token
// violation (Table 6-A2's first row); a known kind with the wrong members, or
// inline on preview, is the caller's composition_source_invalid.
func sourceKind(value any) (string, *rejection) {
	kind, rejected := nonblankScalar.decode(value, "source_kind")
	if rejected != nil {
		return "", rejected
	}
	switch kind {
	case sourceKindDraft, sourceKindVersion, sourceKindInline:
		return kind, nil
	}
	return "", schemaRejection("source_kind", "invalid_value")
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
