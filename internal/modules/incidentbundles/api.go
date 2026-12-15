package incidentbundles

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"sort"
	"strings"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

const (
	ProfileID                  = "incident_portability"
	BundlesRouteContributionID = "incident_portability.bundles_route"
	bundleWorkerKind           = "incident_portability.bundle_worker_v2"
	exportJobKind              = "incident_portability.export_v2"
	importJobKind              = "incident_portability.import_v2"

	historyModeFull = "full"
	blobModeFull    = "full"

	referencePackModeRefsOnly = "refs_only"
	referencePackModeEmbedded = "embedded"

	resultIncidentBundleExported = "incident_bundle_exported"
	resultIncidentBundleImported = "incident_bundle_imported"

	mediaTypeZip         = "application/zip"
	mediaTypeTar         = "application/x-tar"
	mediaTypeGzip        = "application/gzip"
	mediaTypeXGzip       = "application/x-gzip"
	mediaTypeOctetStream = "application/octet-stream"
)

// importMetadataByteLimit bounds the import upload's metadata part, a JSON
// object that carries only client_txn_id. It is the Command class of Core 01
// Table 3.3.6-C, the bound the family's export body declares.
const importMetadataByteLimit = 65536

func acceptedIncidentBundleFileContentTypes() []string {
	return []string{
		mediaTypeZip,
		mediaTypeTar,
		mediaTypeGzip,
		mediaTypeXGzip,
		mediaTypeOctetStream,
	}
}

// exportSelection is what an export request selects. Admission normalizes it
// and stores its encoding on the job; the run reads it back. Its fields are in
// key order, so the encoding is the canonical request the idempotency hash
// covers.
type exportSelection struct {
	BlobMode             string    `json:"blob_mode"`
	HistoryMode          string    `json:"history_mode"`
	IncidentID           uuid.UUID `json:"incident_id"`
	OptionalSections     []string  `json:"optional_sections"`
	ReferencePackMode    string    `json:"reference_pack_mode"`
	RequiredCapabilities []string  `json:"required_capabilities"`
}

type exportRequest struct {
	exportSelection
	ClientTxnID                   string
	CapabilityActivationRequested bool
	// Normalized is the selection's encoding.
	Normalized []byte
}

type importMetadataRequest struct {
	ClientTxnID string
	Normalized  []byte
}

// decodeExportRequest admits the members of an export body that platform
// admission has admitted as one JSON object (REQ-01-715).
func decodeExportRequest(raw map[string]json.RawMessage) (exportRequest, *httpapi.APIError) {
	allowed := map[string]struct{}{
		"incident_id":           {},
		"client_txn_id":         {},
		"reference_pack_mode":   {},
		"optional_sections":     {},
		"required_capabilities": {},
		"history_mode":          {},
		"blob_mode":             {},
	}
	// The first unknown member in key order is reported, whatever the map
	// iteration.
	for _, key := range slices.Sorted(maps.Keys(raw)) {
		if _, ok := allowed[key]; !ok {
			return exportRequest{}, invalidIncidentBundleRequest(key, "unknown_field")
		}
	}
	if _, ok := raw["history_mode"]; ok {
		return exportRequest{}, invalidIncidentBundleRequest("history_mode", "history_mode_not_supported")
	}
	if _, ok := raw["blob_mode"]; ok {
		return exportRequest{}, invalidIncidentBundleRequest("blob_mode", "blob_mode_not_supported")
	}
	incidentIDText, apiErr := requiredStringField(raw, "incident_id")
	if apiErr != nil {
		return exportRequest{}, apiErr
	}
	incidentID, err := uuid.Parse(incidentIDText)
	if err != nil {
		return exportRequest{}, invalidIncidentBundleRequest("incident_id", "invalid_value")
	}
	clientTxnID, apiErr := requiredStringField(raw, "client_txn_id")
	if apiErr != nil {
		return exportRequest{}, apiErr
	}
	referencePackMode := referencePackModeRefsOnly
	if value, ok := raw["reference_pack_mode"]; ok {
		if bytesEqualJSONNull(value) {
			return exportRequest{}, invalidIncidentBundleRequest("reference_pack_mode", "field_not_nullable")
		}
		if err := json.Unmarshal(value, &referencePackMode); err != nil {
			return exportRequest{}, invalidIncidentBundleRequest("reference_pack_mode", "invalid_reference_pack_mode")
		}
		if referencePackMode != referencePackModeRefsOnly && referencePackMode != referencePackModeEmbedded {
			return exportRequest{}, invalidIncidentBundleRequest("reference_pack_mode", "invalid_reference_pack_mode")
		}
	}
	optionalSections, apiErr := canonicalOptionalSections(raw)
	if apiErr != nil {
		return exportRequest{}, apiErr
	}
	capabilityActivationRequested, apiErr := decodeRequiredCapabilities(raw)
	if apiErr != nil {
		return exportRequest{}, apiErr
	}
	selection := exportSelection{
		BlobMode:             blobModeFull,
		HistoryMode:          historyModeFull,
		IncidentID:           incidentID,
		OptionalSections:     optionalSections,
		ReferencePackMode:    referencePackMode,
		RequiredCapabilities: []string{},
	}
	normalized, err := json.Marshal(selection)
	if err != nil {
		return exportRequest{}, internalAPIError()
	}
	return exportRequest{
		exportSelection:               selection,
		ClientTxnID:                   clientTxnID,
		CapabilityActivationRequested: capabilityActivationRequested,
		Normalized:                    normalized,
	}, nil
}

func decodeImportMetadata(envelope httpapi.UploadEnvelope) (importMetadataRequest, *httpapi.APIError) {
	allowed := map[string]struct{}{
		"client_txn_id": {},
	}
	for _, key := range slices.Sorted(maps.Keys(envelope.Metadata)) {
		if _, ok := allowed[key]; !ok {
			return importMetadataRequest{}, invalidIncidentBundleRequest(key, "unknown_field")
		}
	}
	clientTxnID, apiErr := requiredStringField(envelope.Metadata, "client_txn_id")
	if apiErr != nil {
		return importMetadataRequest{}, apiErr
	}
	normalized, err := json.Marshal(map[string]any{
		"file_sha256": envelope.FileSHA256Hex,
	})
	if err != nil {
		return importMetadataRequest{}, internalAPIError()
	}
	return importMetadataRequest{ClientTxnID: clientTxnID, Normalized: normalized}, nil
}

func requiredStringField(raw map[string]json.RawMessage, field string) (string, *httpapi.APIError) {
	value, ok := raw[field]
	if !ok {
		return "", invalidIncidentBundleRequest(field, "missing_required_field")
	}
	if bytesEqualJSONNull(value) {
		return "", invalidIncidentBundleRequest(field, "field_not_nullable")
	}
	var parsed string
	if err := json.Unmarshal(value, &parsed); err != nil || strings.TrimSpace(parsed) == "" {
		return "", invalidIncidentBundleRequest(field, "invalid_value")
	}
	return parsed, nil
}

func canonicalOptionalSections(raw map[string]json.RawMessage) ([]string, *httpapi.APIError) {
	const field = "optional_sections"
	value, ok := raw[field]
	if !ok {
		return []string{}, nil
	}
	if bytesEqualJSONNull(value) {
		return nil, invalidIncidentBundleRequest(field, "field_not_nullable")
	}
	var items []string
	if err := json.Unmarshal(value, &items); err != nil {
		return nil, invalidIncidentBundleRequest(field, "invalid_optional_sections")
	}
	seen := map[string]struct{}{}
	for _, item := range items {
		if item != "reference_packs" && item != "snapshots" {
			return nil, invalidIncidentBundleRequest(field, "invalid_optional_sections")
		}
		seen[item] = struct{}{}
	}
	canonical := make([]string, 0, len(seen))
	for item := range seen {
		canonical = append(canonical, item)
	}
	sort.Strings(canonical)
	return canonical, nil
}

func decodeRequiredCapabilities(raw map[string]json.RawMessage) (bool, *httpapi.APIError) {
	const field = "required_capabilities"
	value, ok := raw[field]
	if !ok {
		return false, nil
	}
	if bytesEqualJSONNull(value) {
		return false, invalidIncidentBundleRequest(field, "field_not_nullable")
	}
	// Each member must be a JSON string: decoding into []string would read
	// null as "" (Core 01 REQ-01-484).
	var items []json.RawMessage
	if err := json.Unmarshal(value, &items); err != nil {
		return false, invalidIncidentBundleRequest(field, "invalid_required_capabilities")
	}
	for _, item := range items {
		var capability string
		if len(item) == 0 || item[0] != '"' || json.Unmarshal(item, &capability) != nil {
			return false, invalidIncidentBundleRequest(field, "invalid_required_capabilities")
		}
	}
	return len(items) > 0, nil
}

func invalidIncidentBundleRequest(field string, reasonCode string) *httpapi.APIError {
	details := map[string]any{"reason_code": reasonCode}
	if field != "" {
		details["field"] = field
	}
	return &httpapi.APIError{Status: http.StatusBadRequest, Code: "invalid_incident_bundle_request", Details: details}
}

func extensionCapabilityNotSupported() *httpapi.APIError {
	return &httpapi.APIError{
		Status:  http.StatusConflict,
		Code:    "extension_capability_not_supported",
		Details: map[string]any{"profile_id": ProfileID},
	}
}

func incidentBundleNotFound() *httpapi.APIError {
	return &httpapi.APIError{Status: http.StatusNotFound, Code: "incident_bundle_not_found", Details: map[string]any{}}
}

func clientTxnConflict(clientTxnID string) *httpapi.APIError {
	return &httpapi.APIError{Status: http.StatusConflict, Code: "client_txn_conflict", Details: map[string]any{"client_txn_id": clientTxnID}}
}

func internalAPIError() *httpapi.APIError {
	return &httpapi.APIError{Status: http.StatusInternalServerError, Code: "internal_error", Message: "internal_error", Details: map[string]any{}}
}

func uploadEnvelopeAPIError(err *httpapi.UploadEnvelopeError) *httpapi.APIError {
	if err == nil {
		return nil
	}
	return &httpapi.APIError{Status: http.StatusBadRequest, Code: "invalid_incident_bundle_request", Details: err.Details()}
}

func writeAPIError(w http.ResponseWriter, r *http.Request, apiErr *httpapi.APIError) {
	if apiErr == nil {
		apiErr = internalAPIError()
	} else if apiErr.Code == "internal_error" {
		apiErr = internalAPIError()
	}
	message := apiErr.Message
	if message == "" {
		message = apiErr.Code
	}
	_ = httpapi.WriteErrorWithConflict(w, r, apiErr.Status, apiErr.Code, message, apiErr.Details, apiErr.Conflict)
}

func bytesEqualJSONNull(value json.RawMessage) bool {
	return strings.TrimSpace(string(value)) == "null"
}
