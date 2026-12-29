package networkflow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/crossownertransaction"
	"github.com/JochiRaider/cartulary/internal/modules/imports"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

func TestImportOwnerErrorTranslationUsesClosedRegisteredUnion(t *testing.T) {
	t.Parallel()

	field := fieldInputFirstIP
	column := int64(3)
	headerSHA, valueSHA := sha256Hex([]byte("Source IP")), sha256Hex([]byte("not-an-ip"))
	diagnostic := rejectedRowDiagnostic{
		DiagnosticID:    diagnosticID(strings.Repeat("a", 64), strings.Repeat("b", 64), 3, &column, &field, "network_flow_invalid_ip", "invalid_syntax"),
		SourceRowNumber: 3, SourceColumnOrdinal: &column, RawHeaderSHA256: &headerSHA, FieldKey: &field,
		ErrorCode: "network_flow_invalid_ip", ReasonCode: "invalid_syntax", RawValueSHA256: &valueSHA,
		MessageKey: "network_flow.diagnostic.network_flow_invalid_ip.invalid_syntax", Message: "network_flow.diagnostic.network_flow_invalid_ip.invalid_syntax", MessageArgs: json.RawMessage(`{}`),
	}
	cases := []struct {
		name       string
		err        error
		ownerCode  string
		coreReason string
	}{
		{
			name:       "no data rows",
			err:        importOwnerError("network_flow_no_data_rows", nil),
			ownerCode:  "network_flow_no_data_rows",
			coreReason: "owner_apply_validation_failed",
		},
		{
			name:       "all rows rejected",
			err:        allRowsRejectedOwnerError(1, []rejectedRowDiagnostic{diagnostic}, false),
			ownerCode:  "network_flow_all_rows_rejected",
			coreReason: "owner_apply_validation_failed",
		},
		{
			name: "mapping invalid",
			err: importOwnerError("network_flow_mapping_invalid", map[string]any{
				"reason_code": "variant_member_conflict",
				"field":       "source.ip",
			}),
			ownerCode:  "network_flow_mapping_invalid",
			coreReason: "owner_apply_validation_failed",
		},
		{
			name:       "source changed",
			err:        importOwnerError("network_flow_source_changed", nil),
			ownerCode:  "network_flow_source_changed",
			coreReason: "source_changed",
		},
		{
			name: "contract unavailable",
			err: importOwnerError("network_flow_target_unavailable", map[string]any{
				"reason_code": "owner_apply_contract_unavailable",
			}),
			ownerCode:  "network_flow_target_unavailable",
			coreReason: "owner_apply_contract_unavailable",
		},
		{
			name:       "internal failure",
			err:        importOwnerError("network_flow_internal_failure", nil),
			ownerCode:  "network_flow_internal_failure",
			coreReason: "owner_apply_validation_failed",
		},
	}
	facade := &importFacade{}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			translation, ok := facade.TranslateImportUnitError(testCase.err)
			if !ok ||
				translation.ErrorSchemaID != networkFlowImportOwnerErrorSchemaID ||
				translation.ErrorTranslationID != networkFlowImportErrorTranslationID ||
				translation.CoreReasonCode != testCase.coreReason ||
				translation.OwnerError.OwnerCode != testCase.ownerCode ||
				translation.OwnerError.Retryable {
				t.Fatalf("translation = %#v, ok=%t", translation, ok)
			}
			if err := facade.ValidateImportUnitError(translation.OwnerError); err != nil {
				t.Fatalf("validate translated owner error: %v", err)
			}
		})
	}

	for name, err := range map[string]error{
		"timeout":                   crossownertransaction.ErrTimeout,
		"deadlock":                  &crossownertransaction.ConflictError{ReasonCode: "deadlock_detected", Cause: errors.New("SQLSTATE 40P01")},
		"serialization failure":     &crossownertransaction.ConflictError{ReasonCode: "serialization_failure", Cause: errors.New("SQLSTATE 40001")},
		"owner error with timeout":  errors.Join(importOwnerError("network_flow_internal_failure", nil), crossownertransaction.ErrTimeout),
		"owner error with conflict": errors.Join(importOwnerError("network_flow_internal_failure", nil), &crossownertransaction.ConflictError{ReasonCode: "deadlock_detected"}),
	} {
		t.Run("cross_owner_outcome_not_claimed_"+name, func(t *testing.T) {
			t.Parallel()
			if translation, ok := facade.TranslateImportUnitError(err); ok {
				t.Fatalf("owner claimed a Core cross-owner outcome: %#v", translation)
			}
		})
	}
	for reason, length := range map[string]int{"empty_display_name": 0, "forbidden_control": 12, "display_name_too_long": 65, "duplicate_display_name": 5} {
		t.Run("display_name_"+reason, func(t *testing.T) {
			original := &invalidDisplayNameError{ReasonCode: reason, NormalizedLength: length}
			preview, ok := facade.TranslateImportUnitError(facadeError(original))
			if !ok {
				t.Fatal("preview lost typed name failure")
			}
			apply, ok := facade.TranslateImportUnitError(storeApplyError(original))
			if !ok || !reflect.DeepEqual(preview, apply) {
				t.Fatal("preview and apply name failures differ")
			}
			if apply.OwnerError.OwnerCode != "network_flow_invalid_display_name" || !reflect.DeepEqual(apply.OwnerError.SafeDetails, map[string]any{"reason_code": reason, "max_length": int64(64), "normalized_length": int64(length)}) {
				t.Fatal(apply)
			}
		})
	}
	for key, value := range map[string]any{"reason_code": "unknown", "max_length": int64(65), "normalized_length": int64(-1), "raw_name": "private name"} {
		t.Run("invalid_name_detail_"+key, func(t *testing.T) {
			details := map[string]any{"reason_code": "duplicate_display_name", "max_length": int64(64), "normalized_length": int64(5)}
			details[key] = value
			if _, ok := facade.TranslateImportUnitError(importOwnerError("network_flow_invalid_display_name", details)); ok {
				t.Fatal("unsafe name detail translated")
			}
		})
	}
	for _, key := range []string{"reason_code", "max_length", "normalized_length"} {
		t.Run("missing_name_detail_"+key, func(t *testing.T) {
			details := map[string]any{"reason_code": "duplicate_display_name", "max_length": int64(64), "normalized_length": int64(5)}
			delete(details, key)
			if _, ok := facade.TranslateImportUnitError(importOwnerError("network_flow_invalid_display_name", details)); ok {
				t.Fatal("incomplete name detail translated")
			}
		})
	}

	if _, ok := facade.TranslateImportUnitError(errors.New("raw secret")); ok {
		t.Fatal("unknown owner error unexpectedly translated")
	}
	for _, invalid := range []imports.ExtensionImportOwnerError{
		{
			SchemaID:    networkFlowImportOwnerErrorSchemaID,
			OwnerCode:   "unregistered_owner_token",
			SafeDetails: map[string]any{},
		},
		{
			SchemaID:    networkFlowImportOwnerErrorSchemaID,
			OwnerCode:   "network_flow_source_changed",
			SafeDetails: map[string]any{"raw_source": "secret"},
		},
	} {
		if err := facade.ValidateImportUnitError(invalid); err == nil {
			t.Fatalf("invalid owner error accepted: %#v", invalid)
		}
	}
	// Exercise every required member plus privacy, registry and ordering rules.
	valid := diagnosticResource(diagnostic)
	reject := func(t *testing.T, resources []map[string]any, count int64, truncated bool) {
		t.Helper()
		value := imports.ExtensionImportOwnerError{SchemaID: networkFlowImportOwnerErrorSchemaID, OwnerCode: "network_flow_all_rows_rejected", SafeDetails: map[string]any{"row_count_rejected": count, "diagnostics_truncated": truncated, "diagnostics_sample": resources}}
		if facade.ValidateImportUnitError(value) == nil {
			t.Fatal("invalid complete diagnostic resource was admitted")
		}
	}
	for key := range valid {
		t.Run("missing_"+key, func(t *testing.T) {
			resource := diagnosticResource(diagnostic)
			delete(resource, key)
			reject(t, []map[string]any{resource}, 1, false)
		})
	}
	for key, value := range map[string]any{"raw_ip": "private-host", "diagnostic_id": "bad", "source_row_number": 1, "source_column_ordinal": nil, "raw_header_sha256": "bad", "field_key": "unknown.field", "error_code": "network_flow_invalid_ipv4", "reason_code": "unknown", "safe_sample": "private-host", "raw_value_sha256": nil, "message": "private-host", "message_args": map[string]any{"secret": "private-host"}, "limit_name": "secret"} {
		t.Run("invalid_"+key, func(t *testing.T) {
			resource := diagnosticResource(diagnostic)
			resource[key] = value
			reject(t, []map[string]any{resource}, 1, false)
		})
	}
	t.Run("duplicate", func(t *testing.T) { reject(t, []map[string]any{valid, valid}, 1, false) })
	t.Run("empty", func(t *testing.T) { reject(t, []map[string]any{}, 1, false) })
	t.Run("zero_count", func(t *testing.T) { reject(t, []map[string]any{valid}, 0, false) })
	t.Run("incomplete_untruncated_sample", func(t *testing.T) { reject(t, []map[string]any{valid}, 2, false) })
	t.Run("order", func(t *testing.T) {
		later := diagnosticResource(diagnostic)
		later["source_row_number"] = int64(4)
		reject(t, []map[string]any{later, valid}, 2, false)
	})
	t.Run("sample_cap", func(t *testing.T) {
		distinct := make([]map[string]any, 51)
		for i := range distinct {
			sample := diagnostic
			sample.SourceRowNumber = int64(3 + i)
			sample.DiagnosticID = diagnosticID(strings.Repeat("a", 64), strings.Repeat("b", 64), sample.SourceRowNumber, &column, &field, "network_flow_invalid_ip", "invalid_syntax")
			distinct[i] = diagnosticResource(sample)
		}
		capped := imports.ExtensionImportOwnerError{SchemaID: networkFlowImportOwnerErrorSchemaID, OwnerCode: "network_flow_all_rows_rejected", SafeDetails: map[string]any{"row_count_rejected": int64(100), "diagnostics_truncated": true, "diagnostics_sample": distinct[:50]}}
		if err := facade.ValidateImportUnitError(capped); err != nil {
			t.Fatalf("first 50 distinct diagnostics rejected: %v", err)
		}
		reject(t, distinct, 100, true)
	})

}

func TestNetworkFlowImportFacadePublishesCompleteBinding(t *testing.T) {
	binding := (&importFacade{}).Binding()
	if binding.SchemaID != "cartulary.imports.analytical_facade_binding.v1" ||
		binding.TargetKind != targetKindNetworkFlowTable ||
		binding.ExtensionProfileID != ProfileID ||
		binding.OwnerContractRef != "network_flow_activity@11" ||
		binding.FacadeID != "network_flow_import_facade_v1" ||
		binding.ContractMajor != 11 ||
		binding.MappingSchemaID != "cartulary.network_flow.approved_mapping.v2" ||
		binding.PreviewRequestSchemaID != "cartulary.network_flow.import_preview_request.v2" ||
		binding.PreviewResultSchemaID != "cartulary.network_flow.import_preview_result.v2" ||
		binding.ApplyRequestSchemaID != "cartulary.network_flow.import_apply_request.v2" ||
		binding.ApplyResultSchemaID != "cartulary.network_flow.import_unit_result.v2" ||
		binding.ErrorSchemaID != "cartulary.network_flow.import_owner_error.v1" ||
		binding.ErrorTranslationID != "network_flow_activity.import_error_translation.v1" ||
		binding.CommitProtocolID != "cartulary.imports.unit_commit.v1" {
		t.Fatalf("Network Flow import binding = %#v", binding)
	}
}

func AssertJSONAdmissionAndErrorDetails(t *testing.T) {
	t.Helper()
	limits := defaultLimits()
	_, apiErr := decodeAcceptedRowQueryRequest(testMembers(`{"schema_id":"cartulary.network_flow.table_query_request.v3","visible_label":"Source IP"}`), schemaTableQueryRequest, schemaTableQueryContinuation, limits)
	requireAPIError(t, apiErr, "network_flow_invalid_request", "unknown_member")
	// Framing failures are platform body admission's, under the family
	// declaration of the operation policy (Core 01 REQ-01-715).
	for _, framing := range []struct{ body, reason string }{
		{`{"schema_id":"cartulary.network_flow.table_query_request.v3","schema_id":"cartulary.network_flow.table_query_request.v3"}`, "duplicate_member"},
		{`[]`, "body_not_object"},
		{`{`, "malformed_json"},
	} {
		resolved, err := operationRequest("nf.tables.query", strings.NewReader(framing.body))
		if err != nil {
			t.Fatal(err)
		}
		_, framingErr := decodeAcceptedRowQueryRequestHTTP(resolved, schemaTableQueryRequest, schemaTableQueryContinuation, limits)
		requireAPIError(t, framingErr, "network_flow_invalid_request", framing.reason)
	}
	_, apiErr = decodeAcceptedRowQueryRequest(testMembers(`{"schema_id":null}`), schemaTableQueryRequest, schemaTableQueryContinuation, limits)
	requireAPIError(t, apiErr, "network_flow_invalid_request", "")
	for _, variant := range []struct{ initial, continuation string }{
		{schemaTableQueryRequest, schemaTableQueryContinuation},
		{schemaRowsQueryRequest, schemaRowsQueryContinuation},
		{schemaRejectedRowsQueryRequest, schemaRejectedRowsQueryContinuation},
		{schemaGraphContributorQueryRequest, schemaGraphContributorQueryContinuation},
	} {
		for _, body := range []struct{ schema, members, reason string }{
			{variant.initial, `,"cursor_token":"sealed"`, "mixed_initial_and_continuation"},
			{variant.continuation, `,"cursor_token":"sealed","limit":2`, "mixed_initial_and_continuation"},
			{variant.continuation, `,"cursor_token":null`, "malformed"},
			{variant.continuation, "", "malformed"},
		} {
			input := `{"schema_id":"` + body.schema + `"` + body.members + `}`
			var failure *semanticFailure
			switch variant.initial {
			case schemaRejectedRowsQueryRequest:
				_, failure = decodeRejectedRowsQueryRequest(testMembers(input), limits)
			case schemaGraphContributorQueryRequest:
				_, failure = decodeGraphContributorQueryRequestValue(testMembers(input), limits)
			default:
				_, failure = decodeAcceptedRowQueryRequest(testMembers(input), variant.initial, variant.continuation, limits)
			}
			requireAPIError(t, failure, "network_flow_cursor_invalid", body.reason)
		}
	}

}

func AssertMappingApprovalBoundary(t *testing.T) {
	t.Helper()
	mapping := approvedMappingFixture(sourceProfileCiscoSNANetFlowCSV)
	if err := validateApprovedMapping(mapping); err != nil {
		t.Fatalf("baseline mapping should validate: %v", err)
	}
	mapping.SourceProfileID = "reserved_ipfix_v1"
	err := validateApprovedMapping(mapping)
	var mappingErr *mappingValidationError
	if !errors.As(err, &mappingErr) || mappingErr.Code != "network_flow_unsupported_source_profile" {
		t.Fatalf("reserved source profile got %T %[1]v", err)
	}
	mapping = approvedMappingFixture(sourceProfileCiscoSNANetFlowCSV)
	mapping.FieldMappings = append(mapping.FieldMappings, fieldMapping{
		MappingKind:         mappingKindSourceColumn,
		FieldKey:            fieldExporterID,
		SourceColumnOrdinal: len(mapping.SourceColumns),
		TransformID:         transformTrimASCIISpace,
		EmptyValuePolicy:    emptyPolicyNull,
	})
	err = validateApprovedMapping(mapping)
	if !errors.As(err, &mappingErr) || mappingErr.ReasonCode != "field_not_supported_by_profile" {
		t.Fatalf("unsupported Cisco SNA field got %T %[1]v", err)
	}
}

func AssertQueryAndTableScopeBoundary(t *testing.T) {
	t.Helper()
	limits := defaultLimits()
	_, apiErr := decodeAcceptedRowQueryRequest(testMembers(`{"schema_id":"cartulary.network_flow.rows_query_request.v3","table_scope":{"mode":"selected_tables","selected_table_ids":["nft_a","nft_a"]}}`), schemaRowsQueryRequest, schemaRowsQueryContinuation, limits)
	requireAPIError(t, apiErr, "network_flow_invalid_table_scope", "duplicate_table_id")
	_, apiErr = decodeAcceptedRowQueryRequest(testMembers(`{"schema_id":"cartulary.network_flow.table_query_request.v3","filters":[{"field_key":"Source IP","op":"eq","value":"192.0.2.10"}]}`), schemaTableQueryRequest, schemaTableQueryContinuation, limits)
	requireAPIError(t, apiErr, "network_flow_invalid_filter", "unknown_field")
	_, apiErr = decodeAcceptedRowQueryRequest(testMembers(`{"schema_id":"cartulary.network_flow.table_query_request.v3","filters":[{"field_key":"network_flow.endpoint_a_ip","op":"in","value":["198.51.100.200","198.51.100.200"]}]}`), schemaTableQueryRequest, schemaTableQueryContinuation, limits)
	requireAPIError(t, apiErr, "network_flow_invalid_filter", "duplicate_in_value")
	_, apiErr = decodeAcceptedRowQueryRequest(testMembers(`{"schema_id":"cartulary.network_flow.table_query_request.v3","sort":[{"field_key":"network_flow.endpoint_ip","direction":"asc"}]}`), schemaTableQueryRequest, schemaTableQueryContinuation, limits)
	requireAPIError(t, apiErr, "network_flow_invalid_sort", "unknown_field")
	for _, maximum := range []int64{50, 150, 1000} {
		limits.MaxQueryLimit = maximum
		request, apiErr := decodeAcceptedRowQueryRequest(testMembers(`{"schema_id":"cartulary.network_flow.table_query_request.v3"}`), schemaTableQueryRequest, schemaTableQueryContinuation, limits)
		if apiErr != nil || request.Limit != int(min(200, maximum)) {
			t.Fatalf("default query limit for maximum %d got request=%#v err=%v", maximum, request, apiErr)
		}
	}
	acceptedEcho := string(mustCanonicalJSON(acceptedRowsQueryEcho(nil, nil, effectiveSort(nil), []string{"nft_a"})))
	if !strings.Contains(acceptedEcho, `"filters":[]`) || !strings.Contains(acceptedEcho, `"sort":[]`) {
		t.Fatalf("accepted query echo must materialize omitted arrays: %s", acceptedEcho)
	}
	rejectedEcho := string(mustCanonicalJSON(rejectedRowsQueryEcho(rejectedRowsQueryRequest{})))
	if !strings.Contains(rejectedEcho, `"error_codes":[]`) || !strings.Contains(rejectedEcho, `"field_keys":[]`) {
		t.Fatalf("rejected query echo must materialize omitted arrays: %s", rejectedEcho)
	}
	AssertKeysetAndCursorRuntime(t)
}

func AssertKeysetAndCursorRuntime(t *testing.T) {
	t.Helper()
	start := time.Date(2026, 7, 13, 12, 0, 0, 0, time.UTC)
	rows := []flowRow{
		{NetworkFlowTableID: "nft_b", RowID: "nfr_2", SourceRowNumber: 2, FlowStartUTC: start, FlowEndUTC: start.Add(time.Minute), EndpointAIP: "2001:db8::1", EndpointBIP: "198.51.100.2", BytesCount: "184467440737095516160", PacketsCount: "10"},
		{NetworkFlowTableID: "nft_a", RowID: "nfr_3", SourceRowNumber: 1, FlowStartUTC: start, FlowEndUTC: start.Add(time.Minute), EndpointAIP: "192.0.2.10", EndpointBIP: "198.51.100.3", BytesCount: "9", PacketsCount: "2"},
		{NetworkFlowTableID: "nft_a", RowID: "nfr_1", SourceRowNumber: 1, FlowStartUTC: start, FlowEndUTC: start.Add(time.Minute), EndpointAIP: "192.0.2.2", EndpointBIP: "198.51.100.1", BytesCount: "100", PacketsCount: "3"},
	}
	effective := effectiveSort([]sortSpec{{FieldKey: fieldBytesCount, Direction: "desc"}, {FieldKey: "network_flow_table_id", Direction: "asc"}})
	wantTail := []string{fieldFlowStartUTC, fieldFlowEndUTC, "source_row_number", "network_flow_row_id"}
	if len(effective) != 2+len(wantTail) {
		t.Fatalf("effective sort length got %d: %#v", len(effective), effective)
	}
	for index, field := range wantTail {
		if effective[index+2].FieldKey != field {
			t.Fatalf("effective sort tail[%d] got %q want %q", index, effective[index+2].FieldKey, field)
		}
	}

	position := newRowCursorPosition(rows[0].facts(), effective)
	encoded, err := json.Marshal(position)
	if err != nil || bytes.Contains(encoded, []byte(`"offset"`)) {
		t.Fatalf("invalid cursor: %s %v", encoded, err)
	}
	args := []any{}
	fragment, err := appendRowKeysetSQL(position.EffectiveSort, position, []string{position.NetworkFlowTableID}, &args)
	clause := sqlshape.Text(fragment)
	if err != nil || !strings.Contains(strings.ReplaceAll(clause, " ", ""), "$1::") || strings.Contains(clause, position.NetworkFlowRowID) {
		t.Fatalf("keyset SQL must be whitelisted and parameterized: clause=%q args=%#v err=%v", clause, args, err)
	}

	AssertCursorCryptoRuntime(t, newRowCursorPosition(rows[0].facts(), nil))
}

func AssertCursorCryptoRuntime(t *testing.T, position rowCursorPosition) {
	t.Helper()
	now := time.Date(2026, 7, 13, 12, 0, 0, 0, time.UTC)
	manifest := `{
  "schema_id":"cartulary.network_flow_key_rings.v2",
  "cursor_key_ring":{"algorithm":"hkdf_sha256_aes_256_gcm_v2","keys":[{"cursor_key_id":"network_flow-cursor","state":"active","secret_ref":{"kind":"env","name":"network_flow-cursor"}}]},
  "safe_digest_key_ring":{"algorithm":"hmac_sha256_v1","keys":[{"safe_digest_key_id":"network_flow-safe","state":"active","secret_ref":{"kind":"env","name":"network_flow-safe"}}]}
}`
	rings, err := parseKeyRingsWithDefaultRegistry([]byte(manifest), map[string]string{
		"CARTULARY_SECRET_NETWORK_FLOW_CURSOR": "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE",
		"CARTULARY_SECRET_NETWORK_FLOW_SAFE":   "AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI",
	}, now)
	if err != nil {
		t.Fatalf("parse Network Flow key rings: %v", err)
	}
	clock := now
	codec, err := newCursorCodec(rings, func() time.Time { return clock })
	if err != nil {
		t.Fatalf("construct Network Flow cursor protector: %v", err)
	}
	binding := cursorBinding{Route: "nf.rows.query", ActorUserID: "actor", SessionID: "session", IncidentID: "incident", Scope: map[string]string{"table_ids": "nft_a"}, QueryHash: "query-hash", QueryEcho: json.RawMessage(`{"sort":[]}`), Limit: 1}
	t.Run("caller cannot select nonce bytes", func(t *testing.T) {
		first, err := codec.Encode(binding, "row_keyset_v1", position)
		if err != nil {
			t.Fatal(err)
		}
		second, err := codec.Encode(binding, "row_keyset_v1", position)
		if err != nil || first == second {
			t.Fatal("cursor sealing reused randomness")
		}
	})

	token, err := codec.Encode(binding, "row_keyset_v1", position)
	if err != nil || !strings.HasPrefix(token, "nfc4.network_flow-cursor.") {
		t.Fatalf("encode nfc4 cursor token=%q err=%v", token, err)
	}
	payload, reason := codec.Decode(token)
	if reason != "" || payload.PositionKind != "row_keyset_v1" || bytes.Contains(payload.Position, []byte(`"offset"`)) {
		t.Fatalf("decode keyset cursor payload=%#v reason=%q", payload, reason)
	}
	changed := binding
	changed.ActorUserID = "other-actor"
	if reason := payload.Validate(changed); reason != "actor_mismatch" {
		t.Fatalf("cursor actor mismatch reason got %q", reason)
	}
	if _, reason := codec.Decode("nfc1.legacy.payload"); reason != "malformed" {
		t.Fatalf("legacy cursor must be invalid, got %q", reason)
	}
	clock = now.Add(cursorTTL)
	if _, reason := codec.Decode(token); reason != "expired" {
		t.Fatalf("cursor at expiry equality got %q", reason)
	}
	digester, err := newSafeDigester(rings, func() time.Time { return now })
	if err != nil {
		t.Fatalf("construct Network Flow safe digester: %v", err)
	}
	digest, keyID, err := digester.Digest("source_filename", "flows.csv")
	if err != nil || keyID != "network_flow-safe" || !hex64(digest) {
		t.Fatalf("configured safe digest=%q key_id=%q err=%v", digest, keyID, err)
	}
}

func AssertDiagnosticKeysetRuntime(t *testing.T) {
	t.Helper()
	column := int64(3)
	field := fieldEndpointAIP
	diagnostics := []rejectedRowDiagnostic{
		{DiagnosticID: "nfd_3", SourceRowNumber: 2, SourceColumnOrdinal: nil, FieldKey: nil, ErrorCode: "z", ReasonCode: "z"},
		{DiagnosticID: "nfd_2", SourceRowNumber: 2, SourceColumnOrdinal: &column, FieldKey: &field, ErrorCode: "a", ReasonCode: "b"},
		{DiagnosticID: "nfd_1", SourceRowNumber: 2, SourceColumnOrdinal: &column, FieldKey: &field, ErrorCode: "a", ReasonCode: "a"},
	}
	sort.Slice(diagnostics, func(i, j int) bool { return compareDiagnostics(diagnostics[i], diagnostics[j]) < 0 })
	if diagnostics[0].DiagnosticID != "nfd_1" || diagnostics[1].DiagnosticID != "nfd_2" || diagnostics[2].DiagnosticID != "nfd_3" {
		t.Fatal("live diagnostic comparator order changed")
	}
	position := newDiagnosticCursorPosition(diagnostics[0])
	if position.DiagnosticID != "nfd_1" || position.SourceColumnOrdinal == nil {
		t.Fatal("diagnostic cursor lost tuple")
	}

}

func AssertDuplicateHeaderRuntime(t *testing.T) {
	t.Helper()
	parsed, err := parseCSVApply(strings.NewReader("Source IP,Source IP\n192.0.2.1,192.0.2.2\n"), "", defaultLimits())
	if err != nil {
		t.Fatalf("parse duplicate-header CSV: %v", err)
	}
	if len(parsed.SourceColumns) != 2 || parsed.SourceColumns[0].SourceColumnOrdinal != 1 || parsed.SourceColumns[1].SourceColumnOrdinal != 2 || parsed.SourceColumns[0].RawHeaderText != parsed.SourceColumns[1].RawHeaderText {
		t.Fatalf("duplicate headers did not retain ordinal identity: %#v", parsed.SourceColumns)
	}
}

func AssertImportRuntime(t *testing.T) {
	t.Helper()
	header := strings.Join(append(requiredFields(sourceProfileCiscoSNANetFlowCSV), "Notes"), ",")
	valid := "2026-07-13T12:00:00Z,2026-07-13T12:01:00Z,192.0.2.10,198.51.100.2,443,51515,TCP,18446744073709551615,12,=1+1"
	invalid := "2026-07-13T12:00:00Z,2026-07-13T12:01:00Z,192.168.001.010,198.51.100.2,443,51515,TCP,1,1,invalid"
	facade, request, _ := streamingApplySourceFixture(t, header+"\n"+valid+"\n"+invalid+"\n", defaultLimits())
	accepted := []normalizedRow{}
	summary, err := applyPass(context.Background(), facade, request, func(row normalizedRow) error { accepted = append(accepted, row); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if len(accepted) != 1 || summary.RowCountAccepted != 1 || summary.RowCountRejected != 1 || len(summary.Diagnostics) != 1 || summary.DiagnosticsTruncated {
		t.Fatalf("partial streaming import accounting: accepted=%d summary=%#v", len(accepted), summary)
	}
	if accepted[0].ExporterID != nil || accepted[0].InputInterface != nil || accepted[0].OutputInterface != nil {
		t.Fatalf("omitted nullable public fields must remain null: %#v", accepted[0])
	}
	if !bytes.Contains(accepted[0].UnmappedValues, []byte("=1+1")) {
		t.Fatalf("formula-like unmapped value must remain inert data: %s", accepted[0].UnmappedValues)
	}
	facade, request, _ = streamingApplySourceFixture(t, header+"\n"+invalid+"\n", defaultLimits())
	_, err = applyPass(context.Background(), facade, request, nil)
	var owner *networkFlowImportOwnerError
	if !errors.As(err, &owner) || owner.ownerCode != "network_flow_all_rows_rejected" || owner.safeDetails["row_count_rejected"] != int64(1) || len(owner.safeDetails["diagnostics_sample"].([]map[string]any)) != 1 {
		t.Fatalf("all-rejected source did not fail through production apply: %v", err)
	}

	var many strings.Builder
	many.WriteString(header + "\n")
	for range 51 {
		many.WriteString(valid + "\n")
	}
	preview, err := parseCSVPreview(strings.NewReader(many.String()), "", defaultLimits())
	if err != nil || len(preview.Records) != previewRecordLimit {
		t.Fatalf("preview record boundary got=%d err=%v", len(preview.Records), err)
	}
	apply, err := parseCSVApply(strings.NewReader(many.String()), "", defaultLimits())
	if err != nil || len(apply.Records) != 51 {
		t.Fatalf("apply record boundary got=%d err=%v", len(apply.Records), err)
	}
	limits := defaultLimits()
	limits.MaxRowsPerCSV = 1
	if _, err := parseCSVApply(strings.NewReader(header+"\n"+valid+"\n"+valid+"\n"), "", limits); err == nil {
		t.Fatal("apply parser accepted rows above the configured row limit")
	}
	if _, err := parseCSVApply(strings.NewReader(header+"\n"+valid+"\n"), strings.Repeat("0", 64), defaultLimits()); !errors.Is(err, errSourceChanged) {
		t.Fatalf("source hash mismatch got %T %[1]v", err)
	}
	if recovered, err := parseCSVApply(strings.NewReader(header+"\n"+valid+"\n"), "", defaultLimits()); err != nil || len(recovered.Records) != 1 {
		t.Fatalf("parser did not recover independently after a rejected operation: records=%d err=%v", len(recovered.Records), err)
	}
}

func AssertNameAndLifecycleRuntime(t *testing.T) {
	t.Helper()
	first, err := deriveTableDisplayName("C:\\tmp\\flows.csv", map[string]struct{}{})
	if err != nil || first != "flows" {
		t.Fatalf("derive initial display name=%q err=%v", first, err)
	}
	second, err := deriveTableDisplayName("flows.csv", map[string]struct{}{first: {}})
	if err != nil || second != "flows (2)" {
		t.Fatalf("derive collision display name=%q err=%v", second, err)
	}
	states := lifecycleStates()
	if len(states) != 2 || states[0] != tableStatusActive || states[1] != tableStatusSoftDeleted {
		t.Fatalf("closed lifecycle states drifted: %#v", states)
	}
	row := flowFacts{NetworkFlowTableID: "nft_stable", RowID: "nfr_stable", SourceRowNumber: 2, MappingFingerprint: "fingerprint-stable"}
	if got, want := rowRefResource(row), map[string]any{
		"network_flow_table_id": "nft_stable",
		"network_flow_row_id":   "nfr_stable",
		"source_row_number":     int64(2),
		"mapping_fingerprint":   "fingerprint-stable",
	}; !reflect.DeepEqual(got, want) {
		t.Fatalf("row reference = %#v, want only table/row/source-row/mapping identity %#v", got, want)
	}
}

func AssertGraphContractBoundary(t *testing.T) {
	t.Helper()
	limits := defaultLimits()
	_, apiErr := decodeGraphQueryRequestValue(testMembers(`{"schema_id":"cartulary.network_flow.graph_query_request.v3","table_scope":{"mode":"selected_tables","selected_table_ids":["nft_a","nft_a"]},"aggregation":{"mode":"default_flow_edge_v1"}}`), limits)
	requireAPIError(t, apiErr, "network_flow_invalid_table_scope", "duplicate_table_id")
	_, apiErr = decodeGraphQueryRequestValue(testMembers(`{"schema_id":"cartulary.network_flow.graph_query_request.v3","table_scope":{"mode":"all_active_tables"},"time_range":{"bucket":"hour"},"aggregation":{"mode":"default_flow_edge_v1"}}`), limits)
	requireAPIError(t, apiErr, "network_flow_invalid_request", "unknown_member")
	_, apiErr = decodeGraphQueryRequestValue(testMembers(`{"schema_id":"cartulary.network_flow.graph_query_request.v3","table_scope":{"mode":"all_active_tables"},"aggregation":{"mode":"time_bucket_v1"}}`), limits)
	requireAPIError(t, apiErr, "network_flow_invalid_graph_aggregation", "missing_width")
	_, apiErr = decodeGraphQueryRequestValue(testMembers(`{"schema_id":"cartulary.network_flow.graph_query_request.v3","table_scope":{"mode":"all_active_tables"},"aggregation":{"mode":"default_flow_edge_v1"},"limit_overrides":{"max_vertices":999999}}`), limits)
	requireAPIError(t, apiErr, "network_flow_invalid_limit_override", "above_maximum")
	first := mustGraphQueryDigestV2(IncidentID(), []string{"nft_b", "nft_a"}, nil, graphTimeRange{Omitted: true}, graphAggregation{Mode: "default_flow_edge_v1", IncludeExampleRowRefs: true})
	second := mustGraphQueryDigestV2(IncidentID(), []string{"nft_a", "nft_b"}, nil, graphTimeRange{Omitted: true}, graphAggregation{Mode: "default_flow_edge_v1", IncludeExampleRowRefs: true})
	if first != second || !hex64(first) {
		t.Fatalf("graph query digest must be stable across table order: first=%q second=%q", first, second)
	}
}

func AssertIndicatorLinkContractBoundary(t *testing.T) {
	t.Helper()
	limits := defaultLimits()
	base := `{"schema_id":"cartulary.network_flow.indicator_link_request.v2","client_txn_id":"txn","selector":{"kind":"row_field_value","network_flow_table_id":"nft_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","network_flow_row_id":"nfr_bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","field_key":"network_flow.endpoint_a_ip"},"target":{"mode":"create_indicator","indicator_type":"ipv4_addr"},"observation_mode":"binding_only","confirm_exact_value":"192.0.2.10"}`
	request, apiErr := decodeIndicatorLinkFixture(httptest.NewRequest("POST", "/indicator-links", strings.NewReader(base)), limits)
	if apiErr != nil || request.Selector.Kind != "row_field_value" || request.Target.Mode != "create_indicator" {
		t.Fatalf("baseline indicator link decode request=%#v err=%v", request, apiErr)
	}
	_, apiErr = decodeIndicatorLinkFixture(httptest.NewRequest("POST", "/indicator-links", strings.NewReader(strings.Replace(base, `"binding_only"`, `"create_observation"`, 1))), limits)
	requireAPIError(t, apiErr, "network_flow_invalid_request", "type_mismatch")
	_, apiErr = decodeIndicatorLinkFixture(httptest.NewRequest("POST", "/indicator-links", strings.NewReader(strings.Replace(base, `"network_flow.endpoint_a_ip"`, `"network_flow.bytes_count"`, 1))), limits)
	if apiErr != nil {
		t.Fatalf("field policy ran before freshness: %v", apiErr)
	}
	_, candidateFailure := candidateValueFromRow(flowRow{}, "network_flow.bytes_count")
	requireAPIError(t, candidateFailure, "network_flow_invalid_indicator_selector", "field_not_linkable")
	rowRefs := `{"schema_id":"cartulary.network_flow.indicator_link_request.v2","client_txn_id":"txn","selector":{"kind":"row_refs","field_key":"network_flow.endpoint_a_ip","row_refs":[{"network_flow_table_id":"nft_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","network_flow_row_id":"nfr_bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","source_row_number":2,"mapping_fingerprint":"` + strings.Repeat("a", 64) + `"},{"network_flow_table_id":"nft_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","network_flow_row_id":"nfr_bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","source_row_number":2,"mapping_fingerprint":"` + strings.Repeat("a", 64) + `"}]},"target":{"mode":"create_indicator","indicator_type":"ipv4_addr"},"observation_mode":"binding_only","confirm_exact_value":"192.0.2.10"}`
	_, apiErr = decodeIndicatorLinkFixture(httptest.NewRequest("POST", "/indicator-links", strings.NewReader(rowRefs)), limits)
	requireAPIError(t, apiErr, "network_flow_invalid_indicator_selector", "variant_member_conflict")
	if !canonicalIPLiteral("192.0.2.10") || canonicalIPLiteral("192.168.001.010") {
		t.Fatalf("confirm_exact_value canonical IP predicate drifted")
	}
}

func AssertAuthorizationBoundary(t *testing.T) {
	t.Helper()
	incidentID := uuid.New()
	userID := uuid.New()
	missing := &authorizationAccess{err: &admission.Denied{Code: admission.DenialNotVisible}}
	service := &routeService{incidentAccess: missing}
	if _, apiErr := service.requireIncidentRole(context.Background(), incidentID, userID, admission.RolesMember, ""); apiErr == nil || apiErr.Status != 404 || apiErr.Code != "incident_not_found" {
		t.Fatalf("missing membership result = %#v, want owner-derived incident_not_found", apiErr)
	}
	viewer := &authorizationAccess{grant: admission.Grant{Role: admission.RoleViewer}}
	service.incidentAccess = viewer
	if _, apiErr := service.requireIncidentRole(context.Background(), incidentID, userID, admission.RolesEditorAdmin, "editor|admin"); apiErr == nil || apiErr.Status != 403 || apiErr.Code != "authorization_denied" {
		t.Fatalf("viewer mutation result = %#v, want owner-derived authorization_denied", apiErr)
	}
	admin := &authorizationAccess{grant: admission.Grant{Role: admission.RoleAdmin}}
	service.incidentAccess = admin
	if record, apiErr := service.requireIncidentRole(context.Background(), incidentID, userID, admission.RolesEditorAdmin, "editor|admin"); apiErr != nil || record.Role != admission.RoleAdmin {
		t.Fatalf("admin mutation result = %#v/%#v", record, apiErr)
	}
	if RouteContributionID != "network_flow_activity.route_family" {
		t.Fatalf("Network Flow contribution ID = %q", RouteContributionID)
	}
}

func AssertNoThirdPartyEgress(t *testing.T) {
	t.Helper()
	dependencies := reflect.TypeOf(ModuleDependencies{})
	for index := 0; index < dependencies.NumField(); index++ {
		field := dependencies.Field(index)
		dependencyType := field.Type.String()
		for _, forbidden := range []string{"http.Client", "net.Conn", "grpc.ClientConn"} {
			if strings.Contains(dependencyType, forbidden) {
				t.Fatalf("Network Flow dependency %s exposes egress type %s", field.Name, dependencyType)
			}
		}
	}
}

func AssertRedactionAuditAndSafeDigestBoundary(t *testing.T) {
	t.Helper()
	textSample := sampleForValue("192.0.2.10")
	if textSample.SafeSample != nil || textSample.RawValueSHA256 == nil {
		t.Fatalf("IP-like raw value should be digest-only safe sample: %#v", textSample)
	}
	numericSample := sampleForValue("12345")
	if numericSample.SafeSample == nil || *numericSample.SafeSample != "12345" || numericSample.RawValueSHA256 == nil {
		t.Fatalf("bounded numeric sample should expose safe sample plus digest: %#v", numericSample)
	}
	digest, keyID, err := safeDigest("network_flow-key", []byte("0123456789abcdef0123456789abcdef"), "candidate", "192.0.2.10")
	if err != nil || keyID != "network_flow-key" || digest != "8aaa7e7bd4a7a95443783d979d0f0cd3382516ef6700c3e5f8d6fc19b905fc01" {
		t.Fatalf("safe digest got digest=%q key_id=%q", digest, keyID)
	}
	for _, bad := range []struct {
		id    string
		key   []byte
		class string
	}{
		{"", make([]byte, 32), "candidate"}, {"bad key", make([]byte, 32), "candidate"},
		{"valid", nil, "candidate"}, {"valid", make([]byte, 31), "candidate"},
		{"valid", make([]byte, 33), "candidate"}, {"valid", make([]byte, 32), ""},
		{"valid", make([]byte, 32), "invalid\x00class"},
	} {
		if digest, id, err := safeDigest(bad.id, bad.key, bad.class, "private"); err == nil || digest != "" || id != "" {
			t.Fatal("invalid key/class produced digest")
		}
	}
	rings := &KeyRings{safeActiveID: "retired", safeKeys: map[string]safeDigestKeyMaterial{"retired": {key: make([]byte, 32), state: "inactive"}}}
	digester := &keyRingSafeDigester{rings: rings, now: time.Now}
	if _, _, err := digester.Digest("candidate", "private"); err == nil {
		t.Fatal("inactive epoch used for new digest")
	}
	AssertCursorCryptoRuntime(t, rowCursorPosition{
		EffectiveSort:      effectiveSort(nil),
		Values:             []any{"2026-07-13T12:00:00Z", "2026-07-13T12:01:00Z", int64(2), "nfr_network_flow"},
		NetworkFlowTableID: "nft_network_flow",
		NetworkFlowRowID:   "nfr_network_flow",
	})
}

func AssertResourceLimitBoundary(t *testing.T) {
	t.Helper()
	limits := defaultLimits()
	resource := effectiveLimitsResource(limits)
	for _, key := range []string{
		"network_flow.max_active_tables_per_incident",
		"network_flow.max_retained_tables_per_incident",
		"network_flow.max_selected_tables_per_query",
		"network_flow.max_query_limit",
		"network_flow.max_graph_vertices",
		"network_flow.max_graph_edges",
		"network_flow.max_aggregate_counter_digits",
		"network_flow.max_contributing_rows_per_graph",
		"network_flow.max_time_buckets_per_graph",
		"network_flow.graph_materialization_timeout_seconds",
	} {
		if resource[key] == nil {
			t.Fatalf("effective limit resource missing %q in %#v", key, resource)
		}
	}
	_, apiErr := decodeLowerableGraphLimit([]byte("0"), "max_vertices", 1, int(limits.MaxGraphVertices))
	requireAPIError(t, apiErr, "network_flow_invalid_limit_override", "below_minimum")
	configured := limits
	configured.MaxGraphVertices = 7000
	configured.MaxGraphEdges = 0
	configured.MaxExampleRowRefsPerEdge = 20
	request, apiErr := decodeGraphQueryRequestValue(testMembers(`{"schema_id":"cartulary.network_flow.graph_query_request.v3","table_scope":{"mode":"all_active_tables"},"aggregation":{"mode":"default_flow_edge_v1"},"limit_overrides":{"max_vertices":6000,"max_edges":0,"max_example_row_refs_per_edge":0}}`), configured)
	if apiErr != nil || request.Limits.MaxVertices != 6000 || request.Limits.MaxEdges != 0 || request.Limits.MaxExampleRowRefsPerEdge != 0 {
		t.Fatalf("lower request overrides = %#v / %v", request.Limits, apiErr)
	}
	_, apiErr = decodeGraphQueryRequestValue(testMembers(`{"schema_id":"cartulary.network_flow.graph_query_request.v3","table_scope":{"mode":"all_active_tables"},"aggregation":{"mode":"default_flow_edge_v1"},"limit_overrides":{"max_vertices":7001}}`), configured)
	requireAPIError(t, apiErr, "network_flow_invalid_limit_override", "above_maximum")
}

func AssertUnmappedRawInert(t *testing.T) {
	t.Helper()
	if isFilterField("unmapped_raw") || isSortField("unmapped_raw") {
		t.Fatalf("unmapped_raw must not be filterable, sortable, or indicator-linkable")
	}
}

func AssertInterfaceTextBoundary(t *testing.T) {
	t.Helper()
	if got, err := parseBoundedText256("00123"); err != nil || got != "00123" {
		t.Fatalf("interface identifiers must remain text: got=%q err=%v", got, err)
	}
	if _, err := parseBoundedText256(strings.Repeat("x", 257)); err == nil {
		t.Fatalf("interface text beyond bounded length should fail")
	}
}

func AssertFilenameDisplayBoundary(t *testing.T) {
	t.Helper()
	for input, want := range map[string]string{
		`C:\tmp\flows.csv`: "flows.csv",
		"/tmp/.csv":        ".csv",
		"file.":            "file.",
	} {
		if got := sanitizeSourceFilenameDisplay(input); got != want {
			t.Fatalf("sanitize filename %q got %q want %q", input, got, want)
		}
	}
}

func AssertImportFacadeBoundary(t *testing.T) {
	t.Helper()
	AssertImportRuntime(t)
}

func requireAPIError(t *testing.T, failure any, code string, reason string) {
	var apiErr *httpapi.APIError
	switch value := failure.(type) {
	case *httpapi.APIError:
		apiErr = value
	case *semanticFailure:
		if value == nil || string(value.kind) != code || reason != "" && value.reason != reason {
			t.Fatalf("semantic failure = %#v want %s/%s", value, code, reason)
		}
		return
	case nil:
	default:
		t.Fatalf("unexpected error type %T", failure)
	}

	t.Helper()
	if apiErr == nil {
		t.Fatalf("expected API error %s/%s", code, reason)
	}
	if apiErr.Code != code {
		t.Fatalf("API error code got %q want %q", apiErr.Code, code)
	}
	if reason == "" {
		return
	}
	got, _ := apiErr.Details["reason_code"].(string)
	if got != reason {
		t.Fatalf("API error reason got %q want %q", got, reason)
	}
}

func approvedMappingFixture(sourceProfileID string) approvedMapping {
	sourceColumns := make([]sourceColumnDescriptor, 0, len(requiredFields(sourceProfileID)))
	fieldMappings := make([]fieldMapping, 0, len(requiredFields(sourceProfileID))+1)
	for index, fieldKey := range requiredFields(sourceProfileID) {
		ordinal := index + 1
		sourceColumns = append(sourceColumns, sourceColumnDescriptor{
			SourceColumnOrdinal:           ordinal,
			RawHeaderText:                 fieldKey,
			NormalizedHeaderForSuggestion: sourceAliasMatchKey(fieldKey),
			RawHeaderSHA256:               sha256Hex([]byte(fieldKey)),
			SampleValues:                  []safeSample{},
		})
		fieldMappings = append(fieldMappings, fieldMapping{
			MappingKind:         mappingKindSourceColumn,
			FieldKey:            fieldKey,
			SourceColumnOrdinal: ordinal,
			TransformID:         defaultTransformForField(sourceProfileID, fieldKey),
			EmptyValuePolicy:    defaultEmptyPolicyForField(sourceProfileID, fieldKey),
			Combinability:       "single_source_only",
		})
	}
	fieldMappings = append(fieldMappings, fieldMapping{
		MappingKind:   mappingKindSystemDerivation,
		FieldKey:      fieldObservationSourceRef,
		DerivationID:  "network_flow.observation_source_ref.v1",
		Combinability: "single_source_only",
	})
	profile, _ := mappingSourceProfile(sourceProfileID)
	return approvedMapping{EndpointDerivationID: profile.EndpointDerivationID,
		TargetKind:          targetKindNetworkFlowTable,
		TargetTableSchemaID: targetTableSchemaID,
		SourceProfileID:     sourceProfileID,
		ParserProfileID:     parserProfileRFC4180HeaderedCSV,
		UnknownColumnPolicy: unknownColumnPolicyPreserve,
		TimestampProfile:    materializeTimestampProfile(timestampProfile{}),
		SourceColumns:       sourceColumns,
		FieldMappings:       fieldMappings,
	}
}

type authorizationAccess struct {
	grant admission.Grant
	err   error
}

func (a *authorizationAccess) Check(context.Context, uuid.UUID, uuid.UUID, admission.Requirement) (admission.Grant, error) {
	if a.err != nil {
		return admission.Grant{}, a.err
	}
	if a.grant.Role == admission.RoleViewer {
		return admission.Grant{}, &admission.Denied{Code: admission.DenialInsufficientRole}
	}
	return a.grant, nil
}

func (a *authorizationAccess) CheckTx(ctx context.Context, _ pgx.Tx, incidentID, actorID uuid.UUID, requirement admission.Requirement) (admission.Grant, error) {
	return a.Check(ctx, incidentID, actorID, requirement)
}
