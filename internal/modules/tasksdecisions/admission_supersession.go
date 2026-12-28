package tasksdecisions

import (
	"encoding/json"
	"strings"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/textpolicy"
)

func AdmitSupersedeJSON(raw map[string]json.RawMessage) (SupersedeRequest, *AdmissionFailure) {
	allowed := map[string]struct{}{
		"base_row_version": {}, "client_txn_id": {}, "reason": {}, "replacement_record_id": {},
	}
	for key := range raw {
		if _, admitted := allowed[key]; !admitted {
			return SupersedeRequest{}, invalidAdmission(key, mutationreason.UnknownField)
		}
	}
	var request SupersedeRequest
	if value, present := raw["base_row_version"]; !present {
		return SupersedeRequest{}, invalidAdmission("base_row_version", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.BaseRowVersion) != nil || request.BaseRowVersion < 1 {
		return SupersedeRequest{}, invalidAdmission("base_row_version", mutationreason.InvalidBaseRowVersion)
	}
	if value, present := raw["client_txn_id"]; !present {
		return SupersedeRequest{}, invalidAdmission("client_txn_id", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ClientTxnID) != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return SupersedeRequest{}, invalidAdmission("client_txn_id", mutationreason.MissingRequiredField)
	}
	if value, present := raw["reason"]; !present {
		return SupersedeRequest{}, invalidAdmission("reason", mutationreason.MissingRequiredField)
	} else {
		var rawReason string
		if json.Unmarshal(value, &rawReason) != nil {
			return SupersedeRequest{}, invalidAdmission("reason", mutationreason.InvalidValue)
		}
		reason, ok := textpolicy.Normalize(rawReason, "reason_note_v1")
		if !ok || reason == "" {
			return SupersedeRequest{}, invalidAdmission("reason", mutationreason.InvalidValue)
		}
		request.Reason = reason
	}
	if value, present := raw["replacement_record_id"]; present {
		if string(value) == "null" {
			return SupersedeRequest{}, invalidAdmission("replacement_record_id", mutationreason.FieldNotNullable)
		}
		var text string
		if json.Unmarshal(value, &text) != nil {
			return SupersedeRequest{}, invalidAdmission("replacement_record_id", mutationreason.InvalidValue)
		}
		parsed, parseErr := uuid.Parse(text)
		if parseErr != nil {
			return SupersedeRequest{}, invalidAdmission("replacement_record_id", mutationreason.InvalidValue)
		}
		request.ReplacementRecordID = &parsed
	}
	return request, nil
}
