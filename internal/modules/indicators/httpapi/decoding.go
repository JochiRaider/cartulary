package httpapi

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/indicators"
	"github.com/JochiRaider/cartulary/internal/modules/indicators/internal/vocabulary"
	platformhttpapi "github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

type observationCreateRequest struct {
	ClientTxnID               string     `json:"client_txn_id"`
	BaseRowVersion            int64      `json:"base_row_version"`
	SourceFieldKey            string     `json:"source_field_key"`
	SpanStartByte             int        `json:"span_start_byte"`
	SpanEndByte               int        `json:"span_end_byte"`
	ParsedIndicatorType       *string    `json:"parsed_indicator_type,omitempty"`
	ResolvedIndicatorRecordID *uuid.UUID `json:"resolved_indicator_record_id,omitempty"`
}

type observationResolveRequest struct {
	ClientTxnID               string    `json:"client_txn_id"`
	BaseRowVersion            int64     `json:"base_row_version"`
	ResolvedIndicatorRecordID uuid.UUID `json:"resolved_indicator_record_id"`
}

type observationActionRequest struct {
	ClientTxnID    string `json:"client_txn_id"`
	BaseRowVersion int64  `json:"base_row_version"`
}

type lifecycleAppendRequest struct {
	ClientTxnID    string      `json:"client_txn_id"`
	BaseRowVersion int64       `json:"base_row_version"`
	LifecycleState string      `json:"lifecycle_state"`
	ValidFrom      time.Time   `json:"valid_from"`
	ValidTo        *time.Time  `json:"valid_to"`
	Confidence     *int        `json:"confidence"`
	Rationale      *string     `json:"rationale"`
	SupportRefs    []uuid.UUID `json:"support_refs"`
	Assessor       *string     `json:"assessor"`
}

func decodeObservationCreate(members map[string]json.RawMessage) (observationCreateRequest, *platformhttpapi.APIError) {
	raw, apiErr := decodeClosedObject(members, []string{
		"client_txn_id", "base_row_version", "source_field_key", "span_start_byte", "span_end_byte",
		"parsed_indicator_type", "resolved_indicator_record_id",
	}, []string{"client_txn_id", "base_row_version", "source_field_key", "span_start_byte", "span_end_byte"})
	if apiErr != nil {
		return observationCreateRequest{}, apiErr
	}
	var request observationCreateRequest
	if !decodeRequired(raw, "client_txn_id", &request.ClientTxnID) || !validClientTxnID(request.ClientTxnID) {
		return observationCreateRequest{}, platformhttpapi.InvalidMutationPayload("client_txn_id", mutationreason.InvalidValue)
	}
	if !decodeRequired(raw, "base_row_version", &request.BaseRowVersion) || request.BaseRowVersion < 1 {
		return observationCreateRequest{}, platformhttpapi.InvalidMutationPayload("base_row_version", mutationreason.InvalidValue)
	}
	if !decodeRequired(raw, "source_field_key", &request.SourceFieldKey) || request.SourceFieldKey == "" || strings.TrimSpace(request.SourceFieldKey) != request.SourceFieldKey || strings.ContainsRune(request.SourceFieldKey, 0) {
		return observationCreateRequest{}, platformhttpapi.InvalidMutationPayload("source_field_key", mutationreason.InvalidValue)
	}
	if !decodeRequired(raw, "span_start_byte", &request.SpanStartByte) || request.SpanStartByte < 0 {
		return observationCreateRequest{}, platformhttpapi.InvalidMutationPayload("span_start_byte", mutationreason.InvalidValue)
	}
	if !decodeRequired(raw, "span_end_byte", &request.SpanEndByte) || request.SpanEndByte <= request.SpanStartByte {
		return observationCreateRequest{}, platformhttpapi.InvalidMutationPayload("span_end_byte", mutationreason.InvalidValue)
	}
	if value, ok := raw["parsed_indicator_type"]; ok {
		if isJSONNull(value) || json.Unmarshal(value, &request.ParsedIndicatorType) != nil || request.ParsedIndicatorType == nil || !vocabulary.IsIndicatorType(*request.ParsedIndicatorType) {
			return observationCreateRequest{}, platformhttpapi.InvalidMutationPayload("parsed_indicator_type", mutationreason.InvalidValue)
		}
	}
	if value, ok := raw["resolved_indicator_record_id"]; ok {
		parsed, valid := decodeCanonicalUUID(value)
		if !valid {
			return observationCreateRequest{}, platformhttpapi.InvalidMutationPayload("resolved_indicator_record_id", mutationreason.InvalidValue)
		}
		request.ResolvedIndicatorRecordID = &parsed
	}
	return request, nil
}

func decodeObservationResolve(members map[string]json.RawMessage) (observationResolveRequest, *platformhttpapi.APIError) {
	raw, apiErr := decodeClosedObject(members,
		[]string{"client_txn_id", "base_row_version", "resolved_indicator_record_id"},
		[]string{"client_txn_id", "base_row_version", "resolved_indicator_record_id"},
	)
	if apiErr != nil {
		return observationResolveRequest{}, apiErr
	}
	var request observationResolveRequest
	if !decodeRequired(raw, "client_txn_id", &request.ClientTxnID) || !validClientTxnID(request.ClientTxnID) {
		return observationResolveRequest{}, platformhttpapi.InvalidMutationPayload("client_txn_id", mutationreason.InvalidValue)
	}
	if !decodeRequired(raw, "base_row_version", &request.BaseRowVersion) || request.BaseRowVersion < 1 {
		return observationResolveRequest{}, platformhttpapi.InvalidMutationPayload("base_row_version", mutationreason.InvalidValue)
	}
	parsed, valid := decodeCanonicalUUID(raw["resolved_indicator_record_id"])
	if !valid {
		return observationResolveRequest{}, platformhttpapi.InvalidMutationPayload("resolved_indicator_record_id", mutationreason.InvalidValue)
	}
	request.ResolvedIndicatorRecordID = parsed
	return request, nil
}

func decodeObservationAction(members map[string]json.RawMessage) (observationActionRequest, *platformhttpapi.APIError) {
	raw, apiErr := decodeClosedObject(members, []string{"client_txn_id", "base_row_version"}, []string{"client_txn_id", "base_row_version"})
	if apiErr != nil {
		return observationActionRequest{}, apiErr
	}
	var request observationActionRequest
	if !decodeRequired(raw, "client_txn_id", &request.ClientTxnID) || !validClientTxnID(request.ClientTxnID) {
		return observationActionRequest{}, platformhttpapi.InvalidMutationPayload("client_txn_id", mutationreason.InvalidValue)
	}
	if !decodeRequired(raw, "base_row_version", &request.BaseRowVersion) || request.BaseRowVersion < 1 {
		return observationActionRequest{}, platformhttpapi.InvalidMutationPayload("base_row_version", mutationreason.InvalidValue)
	}
	return request, nil
}

func decodeLifecycleAppend(members map[string]json.RawMessage) (lifecycleAppendRequest, *platformhttpapi.APIError) {
	fields := []string{"client_txn_id", "base_row_version", "lifecycle_state", "valid_from", "valid_to", "confidence", "rationale", "support_refs", "assessor"}
	raw, apiErr := decodeClosedObject(members, fields, fields)
	if apiErr != nil {
		return lifecycleAppendRequest{}, apiErr
	}
	var request lifecycleAppendRequest
	if !decodeRequired(raw, "client_txn_id", &request.ClientTxnID) || !validClientTxnID(request.ClientTxnID) {
		return lifecycleAppendRequest{}, platformhttpapi.InvalidMutationPayload("client_txn_id", mutationreason.InvalidValue)
	}
	if !decodeRequired(raw, "base_row_version", &request.BaseRowVersion) || request.BaseRowVersion < 1 {
		return lifecycleAppendRequest{}, platformhttpapi.InvalidMutationPayload("base_row_version", mutationreason.InvalidValue)
	}
	if !decodeRequired(raw, "lifecycle_state", &request.LifecycleState) || !vocabulary.IsLifecycleState(request.LifecycleState) {
		return lifecycleAppendRequest{}, platformhttpapi.InvalidMutationPayload("lifecycle_state", mutationreason.InvalidValue)
	}
	validFrom, valid := decodeCanonicalTimestamp(raw["valid_from"])
	if !valid {
		return lifecycleAppendRequest{}, platformhttpapi.InvalidMutationPayload("valid_from", mutationreason.InvalidValue)
	}
	request.ValidFrom = validFrom
	if !isJSONNull(raw["valid_to"]) {
		validTo, valid := decodeCanonicalTimestamp(raw["valid_to"])
		if !valid || validTo.Before(validFrom) {
			return lifecycleAppendRequest{}, platformhttpapi.InvalidMutationPayload("valid_to", mutationreason.InvalidValue)
		}
		request.ValidTo = &validTo
	}
	if !isJSONNull(raw["confidence"]) {
		var confidence int
		if json.Unmarshal(raw["confidence"], &confidence) != nil || confidence < 0 || confidence > 100 {
			return lifecycleAppendRequest{}, platformhttpapi.InvalidMutationPayload("confidence", mutationreason.InvalidValue)
		}
		request.Confidence = &confidence
	}
	for field, target := range map[string]**string{"rationale": &request.Rationale, "assessor": &request.Assessor} {
		if isJSONNull(raw[field]) {
			continue
		}
		var value string
		if json.Unmarshal(raw[field], &value) != nil || strings.ContainsRune(value, 0) {
			return lifecycleAppendRequest{}, platformhttpapi.InvalidMutationPayload(field, mutationreason.InvalidValue)
		}
		*target = &value
	}
	var supportText []string
	if json.Unmarshal(raw["support_refs"], &supportText) != nil || supportText == nil || len(supportText) > 64 {
		return lifecycleAppendRequest{}, platformhttpapi.InvalidMutationPayload("support_refs", mutationreason.InvalidValue)
	}
	seen := map[uuid.UUID]struct{}{}
	for _, text := range supportText {
		parsed, valid := parseCanonicalUUID(text)
		if !valid {
			return lifecycleAppendRequest{}, platformhttpapi.InvalidMutationPayload("support_refs", mutationreason.InvalidValue)
		}
		if _, duplicate := seen[parsed]; duplicate {
			return lifecycleAppendRequest{}, platformhttpapi.InvalidMutationPayload("support_refs", mutationreason.DuplicateValue)
		}
		seen[parsed] = struct{}{}
		request.SupportRefs = append(request.SupportRefs, parsed)
	}
	return request, nil
}

// decodeClosedObject checks the members of a body that platform admission has
// admitted as one JSON object (Core 01 REQ-01-715) against a closed shape.
func decodeClosedObject(raw map[string]json.RawMessage, allowed []string, required []string) (map[string]json.RawMessage, *platformhttpapi.APIError) {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, field := range allowed {
		allowedSet[field] = struct{}{}
	}
	for field := range raw {
		if _, ok := allowedSet[field]; !ok {
			return nil, platformhttpapi.InvalidMutationPayload(field, mutationreason.UnknownField)
		}
	}
	for _, field := range required {
		if _, ok := raw[field]; !ok {
			return nil, platformhttpapi.InvalidMutationPayload(field, mutationreason.MissingRequiredField)
		}
	}
	return raw, nil
}

func decodeRequired(raw map[string]json.RawMessage, field string, target any) bool {
	value, ok := raw[field]
	return ok && !isJSONNull(value) && json.Unmarshal(value, target) == nil
}

func decodeCanonicalUUID(raw json.RawMessage) (uuid.UUID, bool) {
	var text string
	if json.Unmarshal(raw, &text) != nil {
		return uuid.Nil, false
	}
	return parseCanonicalUUID(text)
}

func parseCanonicalUUID(text string) (uuid.UUID, bool) {
	parsed, err := uuid.Parse(text)
	return parsed, err == nil && parsed != uuid.Nil && parsed.String() == text
}

func decodeCanonicalTimestamp(raw json.RawMessage) (time.Time, bool) {
	var text string
	if json.Unmarshal(raw, &text) != nil || text == "" {
		return time.Time{}, false
	}
	parsed, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return time.Time{}, false
	}
	canonical := parsed.UTC().Format(time.RFC3339Nano)
	return parsed.UTC(), text == canonical
}

func validClientTxnID(value string) bool {
	return value != "" && strings.TrimSpace(value) != "" && !strings.ContainsRune(value, 0)
}

func isJSONNull(value json.RawMessage) bool {
	return string(value) == "null"
}

func createParams(incidentID uuid.UUID, sourceID uuid.UUID, request observationCreateRequest, requestID string) indicators.IndicatorObservationCreateParams {
	return indicators.IndicatorObservationCreateParams{
		IncidentID: incidentID, SourceRecordID: sourceID, BaseRowVersion: request.BaseRowVersion,
		SourceFieldKey: request.SourceFieldKey, SpanStartByte: request.SpanStartByte, SpanEndByte: request.SpanEndByte,
		ParsedIndicatorType: request.ParsedIndicatorType, ResolvedIndicatorRecordID: request.ResolvedIndicatorRecordID,
		ClientTxnID: request.ClientTxnID, RequestID: requestID,
	}
}
