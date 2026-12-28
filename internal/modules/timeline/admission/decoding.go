package admission

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/mutationpolicy"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

func DecodeTimelineCreateRequest(raw map[string]json.RawMessage) (timeline.CreateRequest, *httpapi.APIError) {
	schema, found := viewschema.Lookup(timeline.TimelineViewSchemaID)
	if !found {
		return timeline.CreateRequest{}, httpapi.InvalidMutationPayload("view_schema_id", mutationreason.UnknownViewSchema)
	}

	allowed := map[string]struct{}{"client_txn_id": {}}
	for fieldKey, field := range schema.Fields() {
		if field.Writable || field.CreateWritable {
			allowed[fieldKey] = struct{}{}
		}
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return timeline.CreateRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}

	var request timeline.CreateRequest
	if value, ok := raw["client_txn_id"]; !ok {
		return timeline.CreateRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return timeline.CreateRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}

	var ok bool
	if request.DateEnteredText, ok = normalizeNullableTimelineVisibleTextField(raw, "timeline.date_entered_text"); !ok {
		return timeline.CreateRequest{}, httpapi.InvalidMutationPayload("timeline.date_entered_text", mutationreason.InvalidValue)
	}
	if request.AnalystText, ok = normalizeNullableTimelineVisibleTextField(raw, "timeline.analyst_text"); !ok {
		return timeline.CreateRequest{}, httpapi.InvalidMutationPayload("timeline.analyst_text", mutationreason.InvalidValue)
	}
	if request.MitreStageText, ok = normalizeNullableTimelineVisibleTextField(raw, "timeline.mitre_stage_text"); !ok {
		return timeline.CreateRequest{}, httpapi.InvalidMutationPayload("timeline.mitre_stage_text", mutationreason.InvalidValue)
	}
	if request.DeviceObjectText, ok = normalizeNullableTimelineVisibleTextField(raw, "timeline.device_object_text"); !ok {
		return timeline.CreateRequest{}, httpapi.InvalidMutationPayload("timeline.device_object_text", mutationreason.InvalidValue)
	}
	if request.IPAddressText, ok = normalizeNullableTimelineVisibleTextField(raw, "timeline.ip_address_text"); !ok {
		return timeline.CreateRequest{}, httpapi.InvalidMutationPayload("timeline.ip_address_text", mutationreason.InvalidValue)
	}
	if request.ActivityUTCText, ok = normalizeNullableTimelineVisibleTextField(raw, "timeline.activity_utc_text"); !ok {
		return timeline.CreateRequest{}, httpapi.InvalidMutationPayload("timeline.activity_utc_text", mutationreason.InvalidValue)
	}
	if request.ActivityLocalText, ok = normalizeNullableTimelineVisibleTextField(raw, "timeline.activity_local_text"); !ok {
		return timeline.CreateRequest{}, httpapi.InvalidMutationPayload("timeline.activity_local_text", mutationreason.InvalidValue)
	}
	if request.RawActivityText, ok = normalizeNullableTimelineVisibleTextField(raw, "timeline.raw_activity_text"); !ok {
		return timeline.CreateRequest{}, httpapi.InvalidMutationPayload("timeline.raw_activity_text", mutationreason.InvalidValue)
	}
	if request.ActivitySynopsisText, ok = normalizeNullableTimelineVisibleTextField(raw, "timeline.activity_synopsis_text"); !ok {
		return timeline.CreateRequest{}, httpapi.InvalidMutationPayload("timeline.activity_synopsis_text", mutationreason.InvalidValue)
	}
	if request.DataSourceText, ok = normalizeNullableTimelineVisibleTextField(raw, "timeline.data_source_text"); !ok {
		return timeline.CreateRequest{}, httpapi.InvalidMutationPayload("timeline.data_source_text", mutationreason.InvalidValue)
	}
	var apiErr *httpapi.APIError
	if request.HostRefs, apiErr = decodeCreateCollectionActionField(raw, "timeline.host_refs"); apiErr != nil {
		return timeline.CreateRequest{}, apiErr
	}
	if request.IdentityRefs, apiErr = decodeCreateCollectionActionField(raw, "timeline.identity_refs"); apiErr != nil {
		return timeline.CreateRequest{}, apiErr
	}
	if request.Tags, apiErr = decodeCreateCollectionActionField(raw, "timeline.tags"); apiErr != nil {
		return timeline.CreateRequest{}, apiErr
	}
	if request.AttachedEvidence, apiErr = decodeCreateCollectionActionField(raw, "timeline.attached_evidence_ids"); apiErr != nil {
		return timeline.CreateRequest{}, apiErr
	}
	if !schema.PermitsZeroFieldCreate && !timeline.CreateRequestHasUserValue(request) {
		return timeline.CreateRequest{}, httpapi.InvalidMutationPayload("payload", mutationreason.MinimumCreateSignalMissing)
	}

	return request, nil
}

func DecodeTimelinePatchRequest(raw map[string]json.RawMessage) (timeline.PatchRequest, *httpapi.APIError) {
	allowed := map[string]struct{}{
		"view_schema_id":   {},
		"base_row_version": {},
		"client_txn_id":    {},
		"changes":          {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return timeline.PatchRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}

	var request timeline.PatchRequest
	if value, ok := raw["view_schema_id"]; !ok {
		return timeline.PatchRequest{}, httpapi.InvalidMutationPayload("view_schema_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ViewSchemaID); err != nil || request.ViewSchemaID != timeline.TimelineViewSchemaID {
		return timeline.PatchRequest{}, httpapi.InvalidMutationPayload("view_schema_id", mutationreason.InvalidViewSchemaId)
	}
	if value, ok := raw["base_row_version"]; !ok {
		return timeline.PatchRequest{}, httpapi.InvalidMutationPayload("base_row_version", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.BaseRowVersion); err != nil || request.BaseRowVersion < 1 {
		return timeline.PatchRequest{}, httpapi.InvalidMutationPayload("base_row_version", mutationreason.InvalidBaseRowVersion)
	}
	if value, ok := raw["client_txn_id"]; !ok {
		return timeline.PatchRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return timeline.PatchRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}

	value, ok := raw["changes"]
	if !ok {
		return timeline.PatchRequest{}, httpapi.InvalidMutationPayload("changes", mutationreason.MissingRequiredField)
	}
	var rawChanges []json.RawMessage
	if err := json.Unmarshal(value, &rawChanges); err != nil {
		return timeline.PatchRequest{}, httpapi.InvalidMutationPayload("changes", mutationreason.InvalidValue)
	}
	if len(rawChanges) == 0 {
		return timeline.PatchRequest{}, httpapi.InvalidMutationPayload("changes", mutationreason.EmptyChanges)
	}
	if len(rawChanges) > mutationpolicy.MaxPatchChanges {
		return timeline.PatchRequest{}, httpapi.InvalidMutationPayloadWith("changes", mutationreason.ChangeCountExceeded, map[string]any{
			"requested_count": len(rawChanges),
			"max_count":       mutationpolicy.MaxPatchChanges,
		})
	}

	seen := make(map[string]struct{}, len(rawChanges))
	request.CanonicalChange = make([]timeline.PatchChange, 0, len(rawChanges))
	for index, rawChange := range rawChanges {
		change, apiErr := decodePatchChange(rawChange)
		if apiErr != nil {
			return timeline.PatchRequest{}, apiErr
		}
		if _, ok := seen[change.FieldKey]; ok {
			return timeline.PatchRequest{}, httpapi.InvalidMutationPayload("changes", mutationreason.DuplicateFieldKey)
		}
		seen[change.FieldKey] = struct{}{}
		request.CanonicalChange = append(request.CanonicalChange, change)
		_ = index
	}
	slices.SortFunc(request.CanonicalChange, func(left timeline.PatchChange, right timeline.PatchChange) int {
		return strings.Compare(left.FieldKey, right.FieldKey)
	})
	return request, nil
}

func DecodeTimelineConflictResolveRequest(raw map[string]json.RawMessage, token string, claims conflicttokens.ConflictTokenClaims) (timeline.ConflictResolveRequest, *httpapi.APIError) {
	allowed := map[string]struct{}{
		"conflict_token":  {},
		"resolution_kind": {},
		"client_txn_id":   {},
		"resolved_value":  {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return timeline.ConflictResolveRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}

	request := timeline.ConflictResolveRequest{ConflictToken: token}
	if value, ok := raw["conflict_token"]; !ok {
		return timeline.ConflictResolveRequest{}, httpapi.InvalidMutationPayload("conflict_token", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ConflictToken); err != nil || request.ConflictToken != token {
		return timeline.ConflictResolveRequest{}, httpapi.InvalidMutationPayload("conflict_token", mutationreason.InvalidValue)
	}
	if value, ok := raw["resolution_kind"]; !ok {
		return timeline.ConflictResolveRequest{}, httpapi.InvalidMutationPayload("resolution_kind", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ResolutionKind); err != nil {
		return timeline.ConflictResolveRequest{}, httpapi.InvalidMutationPayload("resolution_kind", mutationreason.InvalidValue)
	}
	switch request.ResolutionKind {
	case "keep_saved", "use_unsaved", "merged_value":
	default:
		return timeline.ConflictResolveRequest{}, httpapi.InvalidMutationPayload("resolution_kind", mutationreason.InvalidValue)
	}
	if value, ok := raw["client_txn_id"]; !ok {
		return timeline.ConflictResolveRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return timeline.ConflictResolveRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}

	resolvedValue, hasResolvedValue := raw["resolved_value"]
	if request.ResolutionKind == "keep_saved" {
		if hasResolvedValue {
			return timeline.ConflictResolveRequest{}, httpapi.InvalidMutationPayload("resolved_value", mutationreason.ForbiddenField)
		}
		return request, nil
	}
	if !hasResolvedValue {
		return timeline.ConflictResolveRequest{}, httpapi.InvalidMutationPayload("resolved_value", mutationreason.MissingRequiredField)
	}

	field, ok := viewschema.LookupField(timeline.TimelineViewSchemaID, claims.FieldKey)
	if !ok || !field.Writable {
		return timeline.ConflictResolveRequest{}, httpapi.InvalidMutationPayload("field_key", mutationreason.UnsupportedFieldKey)
	}
	change := timeline.PatchChange{FieldKey: claims.FieldKey}
	if field.ConflictResolutionClass == "collection_review" {
		payload, apiErr := decodeCollectionActionPayload(claims.FieldKey, resolvedValue, claims.FieldKey, "resolved_value.actions")
		if apiErr != nil {
			return timeline.ConflictResolveRequest{}, apiErr
		}
		change.ActionPayload = payload
		change.CanonicalAny = payload.CanonicalValue()
	} else {
		if !mutationpolicy.IsDirectWritableField(claims.FieldKey) {
			return timeline.ConflictResolveRequest{}, httpapi.InvalidMutationPayload("field_key", mutationreason.UnsupportedFieldKey)
		}
		textValue, ok := normalizeFieldTextValue(claims.FieldKey, resolvedValue)
		if !ok {
			return timeline.ConflictResolveRequest{}, httpapi.InvalidMutationPayload(claims.FieldKey, mutationreason.InvalidValue)
		}
		change.TextValue = textValue
		change.CanonicalAny = change.CanonicalValue()
	}
	request.ResolvedChange = &change
	request.CanonicalAny = change.CanonicalAny
	return request, nil
}

func DecodeTimelineActionRequest(raw map[string]json.RawMessage) (timeline.ActionRequest, *httpapi.APIError) {
	allowed := map[string]struct{}{
		"base_row_version": {},
		"client_txn_id":    {},
		"reason":           {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return timeline.ActionRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}

	var request timeline.ActionRequest
	if value, ok := raw["base_row_version"]; !ok {
		return timeline.ActionRequest{}, httpapi.InvalidMutationPayload("base_row_version", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.BaseRowVersion); err != nil || request.BaseRowVersion < 1 {
		return timeline.ActionRequest{}, httpapi.InvalidMutationPayload("base_row_version", mutationreason.InvalidBaseRowVersion)
	}
	if value, ok := raw["client_txn_id"]; !ok {
		return timeline.ActionRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return timeline.ActionRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}

	var ok bool
	if request.Reason, ok = normalizeOptionalReasonField(raw, "reason"); !ok {
		return timeline.ActionRequest{}, httpapi.InvalidMutationPayload("reason", mutationreason.InvalidValue)
	}
	return request, nil
}

func DecodeTimelineSupersedeRequest(raw map[string]json.RawMessage) (timeline.SupersedeRequest, *httpapi.APIError) {
	allowed := map[string]struct{}{
		"base_row_version":      {},
		"client_txn_id":         {},
		"reason":                {},
		"replacement_record_id": {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return timeline.SupersedeRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}

	var request timeline.SupersedeRequest
	if value, ok := raw["base_row_version"]; !ok {
		return timeline.SupersedeRequest{}, httpapi.InvalidMutationPayload("base_row_version", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.BaseRowVersion); err != nil || request.BaseRowVersion < 1 {
		return timeline.SupersedeRequest{}, httpapi.InvalidMutationPayload("base_row_version", mutationreason.InvalidBaseRowVersion)
	}
	if value, ok := raw["client_txn_id"]; !ok {
		return timeline.SupersedeRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return timeline.SupersedeRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}

	value, ok := raw["reason"]
	if !ok {
		return timeline.SupersedeRequest{}, httpapi.InvalidMutationPayload("reason", mutationreason.MissingRequiredField)
	}
	reason, ok := normalizeReasonValue(value)
	if !ok || reason == "" {
		return timeline.SupersedeRequest{}, httpapi.InvalidMutationPayload("reason", mutationreason.InvalidValue)
	}
	request.Reason = reason

	if replacementValue, ok := raw["replacement_record_id"]; ok {
		if string(replacementValue) == "null" {
			return timeline.SupersedeRequest{}, httpapi.InvalidMutationPayload("replacement_record_id", mutationreason.FieldNotNullable)
		} else {
			var rawID string
			if err := json.Unmarshal(replacementValue, &rawID); err != nil {
				return timeline.SupersedeRequest{}, httpapi.InvalidMutationPayload("replacement_record_id", mutationreason.InvalidValue)
			}
			replacementID, err := uuid.Parse(rawID)
			if err != nil {
				return timeline.SupersedeRequest{}, httpapi.InvalidMutationPayload("replacement_record_id", mutationreason.InvalidValue)
			}
			request.ReplacementRecordID = &replacementID
		}
	}

	return request, nil
}

func DecodeTimelineTimeConversionProfilePutRequest(raw map[string]json.RawMessage) (timeline.TimeConversionProfilePutRequest, *httpapi.APIError) {
	allowed := map[string]struct{}{
		"base_profile_version": {},
		"enabled":              {},
		"local_offset_minutes": {},
		"local_label":          {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return timeline.TimeConversionProfilePutRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}
	var request timeline.TimeConversionProfilePutRequest
	if value, ok := raw["base_profile_version"]; !ok {
		return timeline.TimeConversionProfilePutRequest{}, httpapi.InvalidMutationPayload("base_profile_version", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.BaseProfileVersion); err != nil || request.BaseProfileVersion < 1 {
		return timeline.TimeConversionProfilePutRequest{}, httpapi.InvalidMutationPayload("base_profile_version", mutationreason.InvalidValue)
	}
	enabledValue, ok := raw["enabled"]
	if !ok {
		return timeline.TimeConversionProfilePutRequest{}, httpapi.InvalidMutationPayload("enabled", mutationreason.MissingRequiredField)
	}
	var enabled *bool
	if err := json.Unmarshal(enabledValue, &enabled); err != nil || enabled == nil {
		return timeline.TimeConversionProfilePutRequest{}, httpapi.InvalidMutationPayload("enabled", mutationreason.InvalidValue)
	}
	request.Enabled = *enabled
	offsetValue, ok := raw["local_offset_minutes"]
	if !ok {
		return timeline.TimeConversionProfilePutRequest{}, httpapi.InvalidMutationPayload("local_offset_minutes", mutationreason.MissingRequiredField)
	}
	if string(offsetValue) != "null" {
		var offset int
		if err := json.Unmarshal(offsetValue, &offset); err != nil || offset < -840 || offset > 840 {
			return timeline.TimeConversionProfilePutRequest{}, httpapi.InvalidMutationPayload("local_offset_minutes", mutationreason.InvalidValue)
		}
		request.LocalOffsetMinutes = &offset
	}
	if request.Enabled && request.LocalOffsetMinutes == nil {
		return timeline.TimeConversionProfilePutRequest{}, httpapi.InvalidMutationPayload("local_offset_minutes", mutationreason.MissingRequiredField)
	}
	labelValue, ok := raw["local_label"]
	if !ok {
		return timeline.TimeConversionProfilePutRequest{}, httpapi.InvalidMutationPayload("local_label", mutationreason.MissingRequiredField)
	}
	if string(labelValue) != "null" {
		var rawLabel string
		if err := json.Unmarshal(labelValue, &rawLabel); err != nil {
			return timeline.TimeConversionProfilePutRequest{}, httpapi.InvalidMutationPayload("local_label", mutationreason.InvalidValue)
		}
		label, valid := mutationpolicy.NormalizeProfileLabel(rawLabel)
		if !valid {
			return timeline.TimeConversionProfilePutRequest{}, httpapi.InvalidMutationPayload("local_label", mutationreason.InvalidValue)
		}
		if label != "" {
			request.LocalLabel = &label
		}
	}
	return request, nil
}

func decodePatchChange(raw json.RawMessage) (timeline.PatchChange, *httpapi.APIError) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		return timeline.PatchChange{}, httpapi.InvalidMutationPayload("changes", mutationreason.InvalidChange)
	}

	allowed := map[string]struct{}{
		"field_key":      {},
		"value":          {},
		"action_payload": {},
	}
	for key := range object {
		if _, ok := allowed[key]; !ok {
			return timeline.PatchChange{}, httpapi.InvalidMutationPayload("changes", mutationreason.UnknownField)
		}
	}

	fieldValue, ok := object["field_key"]
	if !ok {
		return timeline.PatchChange{}, httpapi.InvalidMutationPayload("changes", mutationreason.MissingFieldKey)
	}
	var fieldKey string
	if err := json.Unmarshal(fieldValue, &fieldKey); err != nil {
		return timeline.PatchChange{}, httpapi.InvalidMutationPayload("field_key", mutationreason.InvalidValue)
	}
	field, ok := viewschema.LookupField(timeline.TimelineViewSchemaID, fieldKey)
	if !ok || !field.Writable {
		return timeline.PatchChange{}, httpapi.InvalidMutationPayload("field_key", mutationreason.UnsupportedFieldKey)
	}

	change := timeline.PatchChange{FieldKey: fieldKey}
	value, hasValue := object["value"]
	actionPayload, hasActionPayload := object["action_payload"]
	if hasValue == hasActionPayload {
		return timeline.PatchChange{}, httpapi.InvalidMutationPayload("changes", mutationreason.InvalidChange)
	}

	if field.ConflictResolutionClass == "collection_review" {
		if !hasActionPayload {
			return timeline.PatchChange{}, httpapi.InvalidMutationPayload("action_payload", mutationreason.MissingRequiredField)
		}
		payload, apiErr := decodeCollectionActionPayload(fieldKey, actionPayload, fieldKey, "changes.action_payload.actions")
		if apiErr != nil {
			return timeline.PatchChange{}, apiErr
		}
		change.ActionPayload = payload
		return change, nil
	}

	if !hasValue {
		return timeline.PatchChange{}, httpapi.InvalidMutationPayload("value", mutationreason.MissingRequiredField)
	}
	if !mutationpolicy.IsDirectWritableField(fieldKey) {
		return timeline.PatchChange{}, httpapi.InvalidMutationPayload("field_key", mutationreason.UnsupportedFieldKey)
	}
	textValue, ok := normalizeFieldTextValue(fieldKey, value)
	if !ok {
		return timeline.PatchChange{}, httpapi.InvalidMutationPayload(fieldKey, mutationreason.InvalidValue)
	}
	change.TextValue = textValue
	return change, nil
}

func normalizeFieldTextValue(fieldKey string, value json.RawMessage) (*string, bool) {
	if !mutationpolicy.IsDirectWritableField(fieldKey) {
		return nil, false
	}
	return normalizeNullableTimelineVisibleTextValue(value)
}

func decodeCreateCollectionActionField(raw map[string]json.RawMessage, fieldKey string) (*timeline.CollectionActionPayload, *httpapi.APIError) {
	value, ok := raw[fieldKey]
	if !ok {
		return nil, nil
	}
	payload, apiErr := decodeCollectionActionPayload(fieldKey, value, fieldKey, fieldKey+".actions")
	if apiErr != nil {
		return nil, apiErr
	}
	for _, action := range payload.Actions {
		switch action.Op {
		case "add_record_ref", "add_tag", "add_token", "add_resolved_ref":
		default:
			return nil, httpapi.InvalidMutationPayload(fieldKey, mutationreason.InvalidValue)
		}
	}
	return payload, nil
}

func decodeCollectionActionPayload(fieldKey string, raw json.RawMessage, invalidField string, actionsField string) (*timeline.CollectionActionPayload, *httpapi.APIError) {
	policy, ok := timeline.LookupCollectionPolicy(fieldKey)
	if !ok {
		return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
	}

	var payloadObject map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payloadObject); err != nil {
		return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
	}
	if !objectHasOnlyFields(payloadObject, "kind", "actions") {
		return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
	}

	var kind string
	if err := json.Unmarshal(payloadObject["kind"], &kind); err != nil {
		return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
	}
	var rawActions []json.RawMessage
	if err := json.Unmarshal(payloadObject["actions"], &rawActions); err != nil {
		return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
	}
	if kind != "collection_actions_v1" {
		return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
	}
	if len(rawActions) == 0 {
		return nil, httpapi.InvalidMutationPayloadWith(actionsField, mutationreason.EmptyCollectionActions, map[string]any{
			"field_key": fieldKey,
		})
	}
	if len(rawActions) > mutationpolicy.MaxCollectionActions {
		return nil, httpapi.InvalidMutationPayloadWith(actionsField, mutationreason.CollectionActionCountExceeded, map[string]any{
			"field_key":       fieldKey,
			"requested_count": len(rawActions),
			"max_count":       mutationpolicy.MaxCollectionActions,
		})
	}

	actions := make([]timeline.CollectionAction, 0, len(rawActions))
	for _, rawActionData := range rawActions {
		var rawAction map[string]json.RawMessage
		if err := json.Unmarshal(rawActionData, &rawAction); err != nil {
			return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
		}
		opValue, ok := rawAction["op"]
		if !ok {
			return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
		}

		var op string
		if err := json.Unmarshal(opValue, &op); err != nil {
			return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
		}
		if !policy.AllowsOp(op) {
			return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
		}
		switch op {
		case "add_token":
			if policy.Family != timeline.CollectionFamilyMentionOrigin {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			if !actionHasOnlyFields(rawAction, []string{"op", "raw_text"}, nil) {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			rawTextValue, ok := rawAction["raw_text"]
			if !ok {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			var rawText string
			if err := json.Unmarshal(rawTextValue, &rawText); err != nil {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			_, normalized, ok := policy.NormalizeText(rawText)
			if !ok {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			actions = append(actions, timeline.CollectionAction{
				Op:             op,
				RawText:        rawText,
				NormalizedText: normalized,
			})
		case "add_tag":
			if policy.Family != timeline.CollectionFamilyRecordTag {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			if !actionHasOnlyFields(rawAction, []string{"op", "tag_name"}, nil) {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			tagNameValue, ok := rawAction["tag_name"]
			if !ok {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			var tagName string
			if err := json.Unmarshal(tagNameValue, &tagName); err != nil {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			label, normalized, ok := policy.NormalizeText(tagName)
			if !ok {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			actions = append(actions, timeline.CollectionAction{
				Op:             op,
				RawText:        label,
				NormalizedText: normalized,
			})
		case "add_resolved_ref":
			if policy.Family != timeline.CollectionFamilyMentionOrigin {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			if !actionHasOnlyFields(rawAction, []string{"op", "raw_text", "resolved_record_id"}, nil) {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			rawTextValue, ok := rawAction["raw_text"]
			if !ok {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			resolvedRecordValue, ok := rawAction["resolved_record_id"]
			if !ok {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			var rawText string
			if err := json.Unmarshal(rawTextValue, &rawText); err != nil {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			_, normalized, ok := policy.NormalizeText(rawText)
			if !ok {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			var resolvedRecordID string
			if err := json.Unmarshal(resolvedRecordValue, &resolvedRecordID); err != nil {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			parsed, err := uuid.Parse(resolvedRecordID)
			if err != nil {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			actions = append(actions, timeline.CollectionAction{
				Op:             op,
				RawText:        rawText,
				NormalizedText: normalized,
				ResolvedRecord: &parsed,
			})
		case "add_record_ref":
			if !policy.IsAttachedEvidence() {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			if !actionHasOnlyFields(rawAction, []string{"op", "linked_record_id"}, nil) {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			linkedRecordValue, ok := rawAction["linked_record_id"]
			if !ok {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			var linkedRecordID string
			if err := json.Unmarshal(linkedRecordValue, &linkedRecordID); err != nil {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			parsed, err := uuid.Parse(linkedRecordID)
			if err != nil {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			actions = append(actions, timeline.CollectionAction{Op: op, LinkedRecordID: &parsed})
		case "resolve_item":
			if policy.Family != timeline.CollectionFamilyMentionOrigin {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			if !actionHasOnlyFields(rawAction, []string{"op", "item_ref", "resolved_record_id"}, nil) {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			itemRefValue, ok := rawAction["item_ref"]
			if !ok {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			var itemRef string
			if err := json.Unmarshal(itemRefValue, &itemRef); err != nil || strings.TrimSpace(itemRef) == "" {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			action := timeline.CollectionAction{Op: op, ItemRef: itemRef}
			resolvedRecordValue := rawAction["resolved_record_id"]
			var resolvedRecordID string
			if err := json.Unmarshal(resolvedRecordValue, &resolvedRecordID); err != nil {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			parsed, err := uuid.Parse(resolvedRecordID)
			if err != nil {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			action.ResolvedRecord = &parsed
			actions = append(actions, action)
		case "dismiss_item", "revert_to_unresolved":
			if policy.Family != timeline.CollectionFamilyMentionOrigin {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			if !actionHasOnlyFields(rawAction, []string{"op", "item_ref"}, nil) {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			itemRefValue, ok := rawAction["item_ref"]
			if !ok {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			var itemRef string
			if err := json.Unmarshal(itemRefValue, &itemRef); err != nil || strings.TrimSpace(itemRef) == "" {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			actions = append(actions, timeline.CollectionAction{Op: op, ItemRef: itemRef})
		case "remove_record_ref":
			if !policy.IsAttachedEvidence() {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			if !actionHasOnlyFields(rawAction, []string{"op", "item_ref"}, nil) {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			itemRefValue, ok := rawAction["item_ref"]
			if !ok {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			var itemRef string
			if err := json.Unmarshal(itemRefValue, &itemRef); err != nil || strings.TrimSpace(itemRef) == "" {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			actions = append(actions, timeline.CollectionAction{Op: op, ItemRef: itemRef})
		case "remove_tag":
			if policy.Family != timeline.CollectionFamilyRecordTag {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			if !actionHasOnlyFields(rawAction, []string{"op", "item_ref"}, nil) {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			itemRefValue, ok := rawAction["item_ref"]
			if !ok {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			var itemRef string
			if err := json.Unmarshal(itemRefValue, &itemRef); err != nil || strings.TrimSpace(itemRef) == "" {
				return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
			}
			actions = append(actions, timeline.CollectionAction{Op: op, ItemRef: itemRef})
		default:
			return nil, httpapi.InvalidMutationPayload(invalidField, mutationreason.InvalidValue)
		}
	}
	return &timeline.CollectionActionPayload{Actions: actions}, nil
}

func objectHasOnlyFields(object map[string]json.RawMessage, fields ...string) bool {
	required := make([]string, 0, len(fields))
	required = append(required, fields...)
	return actionHasOnlyFields(object, required, nil)
}

func actionHasOnlyFields(action map[string]json.RawMessage, required []string, optional []string) bool {
	allowed := make(map[string]struct{}, len(required)+len(optional))
	for _, key := range required {
		allowed[key] = struct{}{}
		if _, ok := action[key]; !ok {
			return false
		}
	}
	for _, key := range optional {
		allowed[key] = struct{}{}
	}
	for key := range action {
		if _, ok := allowed[key]; !ok {
			return false
		}
	}
	return true
}

func normalizeNullableTimelineVisibleTextField(raw map[string]json.RawMessage, field string) (*string, bool) {
	value, ok := raw[field]
	if !ok {
		return nil, true
	}
	return normalizeNullableTimelineVisibleTextValue(value)
}

func normalizeNullableTimelineVisibleTextValue(value json.RawMessage) (*string, bool) {
	if string(value) == "null" {
		return nil, true
	}
	var rawValue string
	if err := json.Unmarshal(value, &rawValue); err != nil {
		return nil, false
	}
	if !mutationpolicy.IsValidVisibleText(rawValue) {
		return nil, false
	}
	return &rawValue, true
}

// normalizeOptionalReasonField admits an optional reason_note_v1 member.
// Omission, JSON null and normalized-empty text are absent (REQ-01-488).
func normalizeOptionalReasonField(raw map[string]json.RawMessage, field string) (*string, bool) {
	value, ok := raw[field]
	if !ok || string(value) == "null" {
		return nil, true
	}
	reason, ok := normalizeReasonValue(value)
	if !ok {
		return nil, false
	}
	if reason == "" {
		return nil, true
	}
	return &reason, true
}

// normalizeReasonValue applies reason_note_v1 to a JSON string. The result
// may be empty; a required binding rejects that itself.
func normalizeReasonValue(value json.RawMessage) (string, bool) {
	var rawValue string
	if err := json.Unmarshal(value, &rawValue); err != nil {
		return "", false
	}
	return fieldnorm.NormalizeReasonNote(rawValue)
}
