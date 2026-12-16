package reportcomposition

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	reportingjson "github.com/JochiRaider/cartulary/internal/modules/reporting/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/outputcontract"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/projectionrefcontract"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

var sha256HexPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

func decodeCreateDraftRequest(raw map[string]json.RawMessage) (createDraftRequest, *httpapi.APIError) {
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
	request := createDraftRequest{
		DeckOps:       cloneRaw(emptyJSONArray),
		DiagramDecls:  cloneRaw(emptyJSONArray),
		AuthoredTexts: cloneRaw(emptyJSONArray),
	}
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
	if value, ok := raw["deck_ops"]; ok {
		request.DeckOps, apiErr = requiredArray(value, "deck_ops")
		if apiErr != nil {
			return createDraftRequest{}, apiErr
		}
	}
	if value, ok := raw["diagram_decls"]; ok {
		request.DiagramDecls, apiErr = requiredArray(value, "diagram_decls")
		if apiErr != nil {
			return createDraftRequest{}, apiErr
		}
	}
	if value, ok := raw["authored_texts"]; ok {
		request.AuthoredTexts, apiErr = requiredArray(value, "authored_texts")
		if apiErr != nil {
			return createDraftRequest{}, apiErr
		}
	}
	if summary := validateDraft(request.DeckOps, request.DiagramDecls, request.AuthoredTexts); !summary.Valid {
		return createDraftRequest{}, validationSummaryError(http.StatusBadRequest, "invalid_request", summary)
	}
	request.Normalized, apiErr = normalizedRequest(map[string]any{
		"client_txn_id":                request.ClientTxnID,
		"template_id":                  request.TemplateID,
		"template_version":             request.TemplateVersion,
		"authored_against_snapshot_id": request.AuthoredAgainstSnapshotID,
		"deck_ops":                     request.DeckOps,
		"diagram_decls":                request.DiagramDecls,
		"authored_texts":               request.AuthoredTexts,
	})
	if apiErr != nil {
		return createDraftRequest{}, apiErr
	}
	return request, nil
}

func decodeUpdateDraftRequest(raw map[string]json.RawMessage) (updateDraftRequest, *httpapi.APIError) {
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
	if value, ok := raw["deck_ops"]; ok {
		parsed, apiErr := requiredArray(value, "deck_ops")
		if apiErr != nil {
			return updateDraftRequest{}, apiErr
		}
		request.DeckOps = &parsed
	}
	if value, ok := raw["diagram_decls"]; ok {
		parsed, apiErr := requiredArray(value, "diagram_decls")
		if apiErr != nil {
			return updateDraftRequest{}, apiErr
		}
		request.DiagramDecls = &parsed
	}
	if value, ok := raw["authored_texts"]; ok {
		parsed, apiErr := requiredArray(value, "authored_texts")
		if apiErr != nil {
			return updateDraftRequest{}, apiErr
		}
		request.AuthoredTexts = &parsed
	}
	request.Normalized, apiErr = normalizedRequest(map[string]any{
		"client_txn_id":                request.ClientTxnID,
		"base_draft_version":           request.BaseDraftVersion,
		"authored_against_snapshot_id": request.AuthoredAgainstSnapshotID,
		"authored_against_present":     request.AuthoredAgainstPresent,
		"deck_ops":                     request.DeckOps,
		"diagram_decls":                request.DiagramDecls,
		"authored_texts":               request.AuthoredTexts,
	})
	if apiErr != nil {
		return updateDraftRequest{}, apiErr
	}
	return request, nil
}

func decodeDraftVersionRequest(raw map[string]json.RawMessage) (draftVersionRequest, *httpapi.APIError) {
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
	if request.Normalized, apiErr = normalizedRequest(map[string]any{
		"client_txn_id":      request.ClientTxnID,
		"base_draft_version": request.BaseDraftVersion,
	}); apiErr != nil {
		return draftVersionRequest{}, apiErr
	}
	return request, nil
}

func decodeValidateRequest(raw map[string]json.RawMessage) (validateRequest, *httpapi.APIError) {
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
		if request.SourceKind, apiErr = nonblankScalar.decode(value, "source_kind"); apiErr != nil {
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
			return validateRequest{}, schemaFieldError("inline_composition", "field_not_nullable")
		}
		parsed, apiErr := requiredObject(value, "inline_composition")
		if apiErr != nil {
			return validateRequest{}, apiErr
		}
		request.InlineComposition = &parsed
	}
	if !validValidateSourceSelection(request) {
		return validateRequest{}, validationCodeError(http.StatusBadRequest, "invalid_request", CodeSourceInvalid)
	}
	return request, nil
}

func decodePreviewRequest(raw map[string]json.RawMessage) (PreviewRequest, *httpapi.APIError) {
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
	if !slices.Contains([]string{outputcontract.OutputKindSlidev, outputcontract.OutputKindMermaid}, request.OutputKind) {
		return PreviewRequest{}, schemaFieldError("output_kind", "unsupported_output_kind")
	}
	if value, ok := raw["source_kind"]; ok {
		if request.SourceKind, apiErr = nonblankScalar.decode(value, "source_kind"); apiErr != nil {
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
		return PreviewRequest{}, validationCodeError(http.StatusBadRequest, "invalid_request", CodeSourceInvalid)
	}
	options, optionsErr := outputcontract.Materialize(raw["output_options"], request.OutputKind, outputcontract.ReleaseScopeInternalDraft)
	if optionsErr != nil {
		return PreviewRequest{}, schemaFieldError("output_options", optionsErr.ReasonCode)
	}
	request.OutputOptions = options
	if value, ok := raw["recipient_partition_refs"]; ok {
		request.RecipientPartitionRefs, apiErr = requiredArray(value, "recipient_partition_refs")
		if apiErr != nil {
			return PreviewRequest{}, apiErr
		}
	}
	if !rawArrayEmpty(request.RecipientPartitionRefs) {
		return PreviewRequest{}, validationCodeError(http.StatusBadRequest, "invalid_request", CodeSchemaInvalid)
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
	request.Normalized, apiErr = normalizedRequest(map[string]any{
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
	if apiErr != nil {
		return PreviewRequest{}, apiErr
	}
	return request, nil
}

// admitCanonicalMembers admits each member value of a body that platform
// admission admitted (Core 01 REQ-01-715) as Reporting canonical JSON, before
// encoding/json can normalize a forbidden numeric spelling. Members are checked
// in name order, so the first failure is deterministic.
func admitCanonicalMembers(raw map[string]json.RawMessage) *httpapi.APIError {
	for _, field := range slices.Sorted(maps.Keys(raw)) {
		if _, err := reportingjson.Canonicalize(raw[field]); err != nil {
			return schemaFieldError(field, "invalid_value")
		}
	}
	return nil
}

// rejectUnknown names the first unknown member in byte order, so a request
// with several reports the same one every time.
func rejectUnknown(raw map[string]json.RawMessage, allowed map[string]struct{}) *httpapi.APIError {
	for _, key := range slices.Sorted(maps.Keys(raw)) {
		if _, ok := allowed[key]; !ok {
			return schemaFieldError(key, "unknown_field")
		}
	}
	return nil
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

func (grammar scalar) decode(value json.RawMessage, field string) (string, *httpapi.APIError) {
	if bytesEqualJSONNull(value) {
		return "", schemaFieldError(field, "field_not_nullable")
	}
	var parsed string
	if err := json.Unmarshal(value, &parsed); err != nil {
		return "", schemaFieldError(field, "invalid_value")
	}
	valid := strings.TrimSpace(parsed) != ""
	switch grammar {
	case identifierScalar:
		valid = validCompositionIdentifier(parsed)
	case sha256HexScalar:
		valid = sha256HexPattern.MatchString(parsed)
	}
	if !valid {
		return "", schemaFieldError(field, "invalid_value")
	}
	return parsed, nil
}

// requiredMember is a member that must be present and not null.
func requiredMember(raw map[string]json.RawMessage, field string) (json.RawMessage, *httpapi.APIError) {
	value, ok := raw[field]
	if !ok {
		return nil, schemaFieldError(field, "missing_required_field")
	}
	if bytesEqualJSONNull(value) {
		return nil, schemaFieldError(field, "field_not_nullable")
	}
	return value, nil
}

func requiredString(raw map[string]json.RawMessage, field string, grammar scalar) (string, *httpapi.APIError) {
	value, apiErr := requiredMember(raw, field)
	if apiErr != nil {
		return "", apiErr
	}
	return grammar.decode(value, field)
}

func requiredPositiveInteger(raw map[string]json.RawMessage, field string) (int64, *httpapi.APIError) {
	value, apiErr := requiredMember(raw, field)
	if apiErr != nil {
		return 0, apiErr
	}
	return positiveIntegerValue(value, field)
}

func nullableIdentifierValue(value json.RawMessage, field string) (*string, *httpapi.APIError) {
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
func positiveIntegerValue(value json.RawMessage, field string) (int64, *httpapi.APIError) {
	invalid := schemaFieldError(field, "invalid_positive_integer")
	if bytesEqualJSONNull(value) {
		return 0, schemaFieldError(field, "field_not_nullable")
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
func compositionVersionValue(value json.RawMessage, field string) (int64, *httpapi.APIError) {
	parsed, apiErr := nonblankScalar.decode(value, field)
	if apiErr != nil {
		return 0, apiErr
	}
	version, ok := selectedCompositionVersion(parsed)
	if !ok {
		return 0, schemaFieldError(field, "invalid_value")
	}
	return version, nil
}

// normalizedRequest is the canonical idempotency form of a decoded request.
// Its members were admitted as canonical JSON, so a failure here is a
// server fault, not a client error.
func normalizedRequest(members map[string]any) ([]byte, *httpapi.APIError) {
	normalized, err := canonicalJSON(members)
	if err != nil {
		return nil, httpapi.InternalAPIError(err)
	}
	return normalized, nil
}

func requiredArray(value json.RawMessage, field string) (json.RawMessage, *httpapi.APIError) {
	if bytesEqualJSONNull(value) {
		return nil, schemaFieldError(field, "field_not_nullable")
	}
	var parsed []any
	if err := json.Unmarshal(value, &parsed); err != nil {
		return nil, schemaFieldError(field, "invalid_value")
	}
	canonical, err := reportingjson.Canonicalize(value)
	if err != nil {
		return nil, schemaFieldError(field, "invalid_value")
	}
	if field == "deck_ops" || field == "diagram_decls" || field == "authored_texts" {
		canonical, err = materializeCompositionArray(canonical, field)
		if err != nil {
			return nil, schemaFieldError(field, "invalid_value")
		}
	}
	return json.RawMessage(canonical), nil
}

func requiredObject(value json.RawMessage, field string) (json.RawMessage, *httpapi.APIError) {
	if bytesEqualJSONNull(value) {
		return nil, schemaFieldError(field, "field_not_nullable")
	}
	var parsed map[string]any
	if err := json.Unmarshal(value, &parsed); err != nil || parsed == nil {
		return nil, schemaFieldError(field, "invalid_value")
	}
	canonical, err := reportingjson.Canonicalize(value)
	if err != nil {
		return nil, schemaFieldError(field, "invalid_value")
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
func validateGraphRefs(raw json.RawMessage) *httpapi.APIError {
	_, err := projectionrefcontract.Decode(raw)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, projectionrefcontract.ErrInvalid):
		return schemaFieldError("graph_projection_refs", "invalid_value")
	default:
		return validationCodeError(http.StatusBadRequest, "invalid_request", CodeValidationContextInvalid)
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

func schemaFieldError(field string, reasonCode string) *httpapi.APIError {
	details := map[string]any{
		"validation_code": CodeSchemaInvalid.String(),
		"reason_code":     reasonCode,
	}
	if field != "" {
		details["field"] = field
	}
	return &httpapi.APIError{Status: http.StatusBadRequest, Code: "invalid_request", Details: details}
}

func validationCodeError(status int, apiCode string, code ValidationCode) *httpapi.APIError {
	return &httpapi.APIError{Status: status, Code: apiCode, Details: map[string]any{"validation_code": code.String()}}
}

func validationSummaryError(status int, code string, summary validationSummary) *httpapi.APIError {
	return &httpapi.APIError{Status: status, Code: code, Details: map[string]any{"validation_summary": summary}}
}
