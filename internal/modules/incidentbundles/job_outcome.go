package incidentbundles

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/crossownertransaction"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

// The Incident Bundles job kinds, as job payloads record them.
const (
	exportJob = "export"
	importJob = "import"
)

const (
	exportRejectedCode = "incident_bundle_export_rejected"
	importRejectedCode = "incident_bundle_import_rejected"
)

// jobFailure is the terminal outcome of a failed Incident Bundles job.
type jobFailure struct {
	completion jobs.FailureCompletion
	// timedOut sends the failure through the shared timeout finalizer.
	timedOut bool
}

// classifyFailure is the module's only mapping from an execution error to a
// job's terminal failure. A participant or transaction deadline ends the job
// with service_unavailable and a proven-absent deadlock or serialization
// failure with transaction_conflict, both retryable (Extensions EXT-REQ-219,
// Table 9-C). A refused bundle capability ends it with
// extension_capability_not_supported. A verdict on the incident's exportable
// content or on the submitted bundle ends it with the kind's rejection code
// and a reason that code registers (Core 01 §17.5). Every other error is a
// failure of the server's own work and ends the job with internal_error and
// no details (Core 01 REQ-01-229). transactions supplies the cross-owner
// transaction timeout a transaction deadline reports.
func classifyFailure(kind string, operationID uuid.UUID, err error, transactions transactionTimeout) jobFailure {
	if deadline, ok := deadlineFailureOf(err, transactions); ok {
		return jobFailure{completion: deadlineFailureCompletion(operationID, deadline), timedOut: true}
	}
	var conflict *crossownertransaction.ConflictError
	if errors.As(err, &conflict) {
		switch conflict.ReasonCode {
		case "deadlock_detected", "serialization_failure":
			completion := failedCompletion("transaction_conflict", map[string]any{"reason_code": conflict.ReasonCode})
			completion.ErrorSummary.Retryable = true
			return jobFailure{completion: completion}
		}
	}
	if errors.Is(err, errExtensionCapabilityNotSupported) {
		return jobFailure{completion: failedCompletion("extension_capability_not_supported", map[string]any{"profile_id": ProfileID})}
	}
	switch kind {
	case exportJob:
		if details := exportRejection(err); details != nil {
			return jobFailure{completion: failedCompletion(exportRejectedCode, details)}
		}
	case importJob:
		if details := importRejection(err); details != nil {
			return jobFailure{completion: failedCompletion(importRejectedCode, details)}
		}
	}
	return jobFailure{completion: internalFailureCompletion()}
}

// exportRejection returns the details of a verdict on the incident's
// exportable content, or nil when err is no such verdict (Core 01
// REQ-01-486). A blocking or unexportable profile names its profile; a source
// family's invariant, a participant's rejected state, or a limit the
// orchestrator or a participant reached on one profile's state, is
// source_family_invalid with the closed details import reports; a referenced
// blob with no stored object and a bundle over a configured archive limit
// report their own reasons. Every other error is the server's own fault: a
// reserved, unsafe or duplicate member path the exporter wrote, a seal mismatch
// while writing the archive, stored bytes unlike their recorded digest, or
// state under a profile that declares none.
func exportRejection(err error) map[string]any {
	var profile *portabilityFailure
	if errors.As(err, &profile) {
		switch profile.Kind {
		case errPortabilityBlocked:
			return map[string]any{"reason_code": "extension_state_not_portable", "profile_id": profile.ProfileID}
		case errPortabilityUnavailable:
			return map[string]any{"reason_code": "extension_state_unavailable_for_portability", "profile_id": profile.ProfileID}
		case ErrPortabilityLimit:
			return extensionPayloadDetails("extension_payload.resource_bounded")
		}
	}
	var rejected *verificationError
	if errors.As(err, &rejected) {
		switch rejected.ReasonCode {
		case "missing_required_blob", "archive_member_count_exceeded", "archive_extracted_bytes_exceeded":
			return map[string]any{"reason_code": rejected.ReasonCode}
		case "source_family_invalid":
			return sourceFamilyDetails(rejected)
		}
		return nil
	}
	if errors.Is(err, ErrPortabilityPayload) {
		return extensionPayloadDetails("extension_payload.schema_digest_valid")
	}
	return nil
}

// importRejection returns the details of a verdict on the submitted bundle,
// or of an admitted upload that is no longer stored, or nil when err is
// neither.
func importRejection(err error) map[string]any {
	if errors.Is(err, errStagedUploadUnavailable) {
		return map[string]any{"reason_code": "staged_upload_unavailable"}
	}
	var rejected *verificationError
	if errors.As(err, &rejected) {
		if rejected.ReasonCode == "source_family_invalid" {
			return sourceFamilyDetails(rejected)
		}
		return map[string]any{"reason_code": rejected.ReasonCode}
	}
	if errors.Is(err, ErrArchiveBytesExceeded) {
		return map[string]any{"reason_code": "archive_bytes_exceeded"}
	}
	if invariant := extensionPayloadInvariant(err); invariant != "" {
		return extensionPayloadDetails(invariant)
	}
	return nil
}

// sourceFamilyDetails is source_family_invalid with the REQ-01-642 details:
// the family and invariant when the verdict names both.
func sourceFamilyDetails(rejected *verificationError) map[string]any {
	details := map[string]any{"reason_code": "source_family_invalid"}
	if rejected.SourceFamilyID != "" && rejected.InvariantID != "" {
		details["source_family_id"] = rejected.SourceFamilyID
		details["invariant_id"] = rejected.InvariantID
	}
	return details
}

func extensionPayloadDetails(invariant string) map[string]any {
	return map[string]any{
		"reason_code":      "source_family_invalid",
		"source_family_id": "extension_payload",
		"invariant_id":     invariant,
	}
}

// extensionPayloadInvariant names the extension_payload invariant a
// portability verdict failed, or "" when err is no such verdict. Only the
// orchestrator decides that a bundle's profile has no claimed participant.
func extensionPayloadInvariant(err error) string {
	var profile *portabilityFailure
	if errors.As(err, &profile) && profile.Kind == errPortabilityUnavailable {
		return "extension_payload.participant_admitted"
	}
	switch {
	case errors.Is(err, ErrPortabilityLimit):
		return "extension_payload.resource_bounded"
	case errors.Is(err, ErrPortabilityPayload):
		return "extension_payload.schema_digest_valid"
	case errors.Is(err, errPortabilityResult):
		return "extension_payload.contract_compatible"
	}
	return ""
}

// deadlineFailure is a deadline expiry whose commit is proven absent. Its Job
// terminal error is service_unavailable with the registered reason and the
// Extensions Table 26-B details operation_id and timeout_seconds.
type deadlineFailure struct {
	reasonCode     string
	timeoutSeconds int64
}

// deadlineFailureOf classifies only the two portability deadlines: the
// participant boundary (Table 9-E) and the cross-owner transaction
// (EXT-REQ-219). Fatal and cancellation outcomes are classified before this is
// consulted.
func deadlineFailureOf(cause error, transactions transactionTimeout) (deadlineFailure, bool) {
	var participant *portabilityTimeoutError
	if errors.As(cause, &participant) {
		return deadlineFailure{reasonCode: "extension_participant_timeout", timeoutSeconds: participant.TimeoutSeconds}, true
	}
	if errors.Is(cause, crossownertransaction.ErrTimeout) {
		return deadlineFailure{reasonCode: "extension_transaction_timeout", timeoutSeconds: int64(transactions.Timeout() / time.Second)}, true
	}
	return deadlineFailure{}, false
}

func deadlineFailureCompletion(operationID uuid.UUID, failure deadlineFailure) jobs.FailureCompletion {
	return jobs.FailureCompletion{
		Progress: jobs.Progress{Completed: 1, Total: intPtr(1)},
		ErrorSummary: jobs.ErrorSummary{
			Code:      "service_unavailable",
			Message:   "service_unavailable",
			Retryable: true,
			Details: map[string]any{
				"reason_code":     failure.reasonCode,
				"operation_id":    operationID.String(),
				"timeout_seconds": failure.timeoutSeconds,
			},
		},
	}
}

func failedCompletion(code string, details map[string]any) jobs.FailureCompletion {
	return jobs.FailureCompletion{
		Progress: jobs.Progress{Completed: 1, Total: intPtr(1)},
		ErrorSummary: jobs.ErrorSummary{
			Code:      code,
			Message:   code,
			Retryable: false,
			Details:   details,
		},
	}
}

func internalFailureCompletion() jobs.FailureCompletion {
	return failedCompletion("internal_error", map[string]any{})
}
