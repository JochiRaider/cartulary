package reference_data

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// decodeImportMetadata validates the import metadata part and returns its
// client transaction ID. activation_policy admits only staged_only, which is
// also its default; the policy never reaches admission, whose request identity
// covers the exact uploaded bytes (see request_identity.go).
func decodeImportMetadata(envelope httpapi.UploadEnvelope) (string, *httpapi.APIError) {
	if len(envelope.MetadataRaw) != 0 {
		if _, err := canonicaljson.DecodeStrict(envelope.MetadataRaw); err != nil {
			return "", invalidReferencePackRequest("metadata", "malformed_metadata_json")
		}
	}
	allowed := map[string]struct{}{
		"client_txn_id":     {},
		"activation_policy": {},
	}
	for key := range envelope.Metadata {
		if _, ok := allowed[key]; !ok {
			return "", invalidReferencePackRequest(key, "unknown_field")
		}
	}
	clientTxnID, apiErr := requiredStringField(envelope.Metadata, "client_txn_id")
	if apiErr != nil {
		return "", apiErr
	}
	if value, ok := envelope.Metadata["activation_policy"]; ok {
		if bytesEqualJSONNull(value) {
			return "", invalidReferencePackRequest("activation_policy", "field_not_nullable")
		}
		var parsed string
		if err := json.Unmarshal(value, &parsed); err != nil {
			return "", invalidReferencePackRequest("activation_policy", "invalid_activation_policy")
		}
		if parsed != "staged_only" {
			return "", invalidReferencePackRequest("activation_policy", "auto_activation_not_supported")
		}
	}
	return clientTxnID, nil
}

func decodeActionRequest(reader io.Reader, requireReason bool) (ActionRequest, *httpapi.APIError) {
	raw, apiErr := decodeJSONObject(reader)
	if apiErr != nil {
		return ActionRequest{}, apiErr
	}
	allowed := map[string]struct{}{
		"client_txn_id": {},
		"reason":        {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return ActionRequest{}, invalidReferencePackRequest(key, "unknown_field")
		}
	}
	clientTxnID, apiErr := requiredStringField(raw, "client_txn_id")
	if apiErr != nil {
		return ActionRequest{}, apiErr
	}
	var reason *string
	if value, ok := raw["reason"]; requireReason && (!ok || bytesEqualJSONNull(value)) {
		code := "missing_required_field"
		if ok {
			code = "field_not_nullable"
		}
		return ActionRequest{}, invalidReferencePackRequest("reason", code)
	}
	if value, ok := raw["reason"]; ok && !bytesEqualJSONNull(value) {
		var parsed string
		if err := json.Unmarshal(value, &parsed); err != nil {
			return ActionRequest{}, invalidReferencePackRequest("reason", "invalid_reason")
		}
		normalized, ok := fieldnorm.NormalizeMultiline(parsed)
		switch {
		case !ok:
			return ActionRequest{}, invalidReferencePackRequest("reason", "invalid_reason")
		case utf8.RuneCountInString(normalized) > fieldnorm.ReasonNoteMaxScalars:
			return ActionRequest{}, invalidReferencePackRequest("reason", "reason_too_long")
		case normalized != "":
			reason = &normalized
		}
	}
	if requireReason && reason == nil {
		return ActionRequest{}, invalidReferencePackRequest("reason", "invalid_reason")
	}
	return ActionRequest{ClientTxnID: clientTxnID, Reason: reason}, nil
}

// refreshRequest is the decoded refresh body. PackKeys is the selector as sent;
// admission owns its normalization and its empty and key-syntax rejections.
type refreshRequest struct {
	ClientTxnID      string
	PackKeysProvided bool
	PackKeys         []string
}

// decodeRefreshRequest checks the closed body shape and the selector's wire
// type: when present, pack_keys is a non-null array of strings.
func decodeRefreshRequest(reader io.Reader) (refreshRequest, *httpapi.APIError) {
	raw, apiErr := decodeJSONObject(reader)
	if apiErr != nil {
		return refreshRequest{}, apiErr
	}
	allowed := map[string]struct{}{
		"client_txn_id": {},
		"pack_keys":     {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return refreshRequest{}, invalidReferencePackRequest(key, "unknown_field")
		}
	}
	clientTxnID, apiErr := requiredStringField(raw, "client_txn_id")
	if apiErr != nil {
		return refreshRequest{}, apiErr
	}
	request := refreshRequest{ClientTxnID: clientTxnID}
	if value, ok := raw["pack_keys"]; ok {
		request.PackKeysProvided = true
		if bytesEqualJSONNull(value) {
			return refreshRequest{}, invalidReferencePackRequest("pack_keys", "field_not_nullable")
		}
		// Decode members as JSON values: a typed []string would read a null
		// member as an empty string instead of rejecting its wire type.
		var members []any
		if err := json.Unmarshal(value, &members); err != nil {
			return refreshRequest{}, invalidReferencePackRequest("pack_keys", "invalid_pack_keys")
		}
		request.PackKeys = make([]string, 0, len(members))
		for _, member := range members {
			packKey, ok := member.(string)
			if !ok {
				return refreshRequest{}, invalidReferencePackRequest("pack_keys", "invalid_pack_keys")
			}
			request.PackKeys = append(request.PackKeys, packKey)
		}
	}
	return request, nil
}

func decodeJSONObject(reader io.Reader) (map[string]json.RawMessage, *httpapi.APIError) {
	data, err := io.ReadAll(io.LimitReader(reader, int64(maxAdministrativeRequestBytes)+1))
	if err != nil {
		return nil, invalidReferencePackRequest("request", "request_not_object")
	}
	if len(data) > maxAdministrativeRequestBytes {
		return nil, invalidReferencePackRequest("request", "request_too_large")
	}
	if _, err := canonicaljson.DecodeStrict(data); err != nil {
		return nil, invalidReferencePackRequest("request", "request_not_object")
	}
	// DecodeStrict proved one well-formed JSON value. Only an object
	// unmarshals into a non-nil member map: null leaves it nil, and arrays
	// and scalars fail.
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil || raw == nil {
		return nil, invalidReferencePackRequest("request", "request_not_object")
	}
	return raw, nil
}

func requiredStringField(raw map[string]json.RawMessage, field string) (string, *httpapi.APIError) {
	value, ok := raw[field]
	if !ok {
		return "", invalidReferencePackRequest(field, "missing_required_field")
	}
	if bytesEqualJSONNull(value) {
		return "", invalidReferencePackRequest(field, "field_not_nullable")
	}
	var parsed string
	if err := json.Unmarshal(value, &parsed); err != nil || strings.TrimSpace(parsed) == "" {
		return "", invalidReferencePackRequest(field, "missing_required_field")
	}
	return parsed, nil
}

func invalidReferencePackRequest(field string, reasonCode string) *httpapi.APIError {
	// Never reflect hostile object member names into diagnostics.
	switch field {
	case "client_txn_id", "reason", "pack_keys", "activation_policy", "metadata", "request", "query":
	default:
		field = "request"
	}
	return &httpapi.APIError{
		Status: http.StatusBadRequest,
		Code:   "invalid_reference_pack_request",
		Details: map[string]any{
			"field":       field,
			"reason_code": reasonCode,
		},
	}
}

func uploadEnvelopeAPIError(apiErr *httpapi.UploadEnvelopeError) *httpapi.APIError {
	if apiErr == nil {
		return nil
	}
	return &httpapi.APIError{
		Status:  http.StatusBadRequest,
		Code:    "invalid_reference_pack_request",
		Message: fmt.Sprintf("invalid reference pack request: %s", apiErr.ReasonCode),
		Details: apiErr.Details(),
	}
}

func referencePackNotFound() *httpapi.APIError {
	return &httpapi.APIError{Status: http.StatusNotFound, Code: "reference_pack_not_found", Details: map[string]any{}}
}

func referencePackActivationRejected(reasonCode string) *httpapi.APIError {
	return &httpapi.APIError{Status: http.StatusConflict, Code: "reference_pack_activation_rejected", Details: map[string]any{"reason_code": reasonCode}}
}

func clientTxnConflict(clientTxnID string) *httpapi.APIError {
	return &httpapi.APIError{Status: http.StatusConflict, Code: "client_txn_conflict", Details: map[string]any{"client_txn_id": clientTxnID}}
}

func invalidPaginationRequest(reasonCode string) *httpapi.APIError {
	return &httpapi.APIError{
		Status:  http.StatusBadRequest,
		Code:    "invalid_pagination_request",
		Message: "invalid pagination request",
		Details: map[string]any{
			"reason_code": reasonCode,
		},
	}
}

func invalidListQuery(reasonCode string) *httpapi.APIError {
	return &httpapi.APIError{
		Status:  http.StatusBadRequest,
		Code:    "invalid_list_query",
		Message: "invalid list query",
		Details: map[string]any{
			"reason_code": reasonCode,
		},
	}
}

func writeAPIError(w http.ResponseWriter, r *http.Request, apiErr *httpapi.APIError) {
	message := apiErr.Message
	if message == "" {
		message = apiErr.Code
	}
	_ = httpapi.WriteErrorWithConflict(w, r, apiErr.Status, apiErr.Code, message, apiErr.Details, apiErr.Conflict)
}

// internalAPIError is the response to every failure that the family does not
// classify. It takes no cause on purpose: the platform's error path has no
// channel for one and writes the same body for every internal_error, so a
// cause passed here would be dropped silently.
func internalAPIError() *httpapi.APIError {
	return httpapi.InternalAPIError(nil)
}

func coordinatorAPIError(err error) *httpapi.APIError {
	if rejection, ok := ImportContentRejection(err); ok && rejection.Summary != nil {
		return &httpapi.APIError{Status: http.StatusConflict, Code: "reference_pack_verification_failed", Details: map[string]any{"reason_code": rejection.Code, "check_id": rejection.CheckID, "validation_summary": rejection.Summary}}
	}
	var rejected *OperationRejection
	if errors.As(err, &rejected) {
		return &httpapi.APIError{Status: http.StatusConflict, Code: "reference_pack_operation_rejected", Details: map[string]any{"reason_code": rejected.Reason}}
	}
	var request *requestRejection
	if errors.As(err, &request) {
		return invalidReferencePackRequest(request.Field, request.Reason)
	}
	var activation *activationRejection
	if errors.As(err, &activation) {
		return referencePackActivationRejected(activation.Reason)
	}
	return internalAPIError()
}

func bytesEqualJSONNull(value json.RawMessage) bool {
	return strings.TrimSpace(string(value)) == "null"
}
