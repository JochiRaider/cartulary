package incidentbundles

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/crossownertransaction"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/platform/contracttest"
)

// testFailureClassification proves classifyFailure is a closed table: each
// class of execution error ends the job with exactly one code, reason,
// retryability and detail set, every reason is registered for its code, and
// every error outside the verdict vocabulary is internal_error.
func testFailureClassification(t *testing.T) {
	t.Run("execution errors map to one registered outcome each", func(t *testing.T) {
		jobID := uuid.MustParse("66666666-6666-4666-8666-666666666666")
		participantFault := errors.New("participant database unavailable")
		for _, tc := range []struct {
			name      string
			kind      string
			err       error
			code      string
			details   map[string]any
			retryable bool
			timedOut  bool
		}{
			{"participant deadline", importJob, &portabilityTimeoutError{ProfileID: "p", Operation: "import", TimeoutSeconds: 300}, "service_unavailable",
				map[string]any{"reason_code": "extension_participant_timeout", "operation_id": jobID.String(), "timeout_seconds": int64(300)}, true, true},
			{"transaction deadline", exportJob, fmt.Errorf("commit absent: %w", crossownertransaction.ErrTimeout), "service_unavailable",
				map[string]any{"reason_code": "extension_transaction_timeout", "operation_id": jobID.String(), "timeout_seconds": int64(30)}, true, true},
			{"deadlock", importJob, fmt.Errorf("execute: %w", &crossownertransaction.ConflictError{ReasonCode: "deadlock_detected"}), "transaction_conflict",
				map[string]any{"reason_code": "deadlock_detected"}, true, false},
			{"serialization failure", exportJob, &crossownertransaction.ConflictError{ReasonCode: "serialization_failure"}, "transaction_conflict",
				map[string]any{"reason_code": "serialization_failure"}, true, false},
			{"unregistered conflict", importJob, &crossownertransaction.ConflictError{ReasonCode: "lock_not_available"}, "internal_error", map[string]any{}, false, false},
			{"capability", importJob, errExtensionCapabilityNotSupported, "extension_capability_not_supported", map[string]any{"profile_id": ProfileID}, false, false},
			{"blocked export", exportJob, newPortabilityFailure(errPortabilityBlocked, "a-profile"), "incident_bundle_export_rejected",
				map[string]any{"reason_code": "extension_state_not_portable", "profile_id": "a-profile"}, false, false},
			{"export missing blob", exportJob, &verificationError{ReasonCode: "missing_required_blob"}, "incident_bundle_export_rejected",
				map[string]any{"reason_code": "missing_required_blob"}, false, false},
			{"export family invariant", exportJob, &verificationError{ReasonCode: "source_family_invalid", SourceFamilyID: "evidence", InvariantID: "evidence.byte_size_digest_agree"},
				"incident_bundle_export_rejected", map[string]any{"reason_code": "missing_required_file"}, false, false},
			{"export participant verdict", exportJob, participantError("p", fmt.Errorf("bad state: %w", ErrPortabilityPayload)), "incident_bundle_export_rejected",
				map[string]any{"reason_code": "missing_required_file"}, false, false},
			{"export participant fault", exportJob, participantError("p", participantFault), "internal_error", map[string]any{}, false, false},
			{"export incident absent", exportJob, errNotFound, "internal_error", map[string]any{}, false, false},
			{"import verdict", importJob, &verificationError{ReasonCode: "checksum_mismatch"}, "incident_bundle_import_rejected",
				map[string]any{"reason_code": "checksum_mismatch"}, false, false},
			{"import family invariant", importJob, &verificationError{ReasonCode: "source_family_invalid", SourceFamilyID: "revisions", InvariantID: "revisions.sequence_repair_after_validation"},
				"incident_bundle_import_rejected", map[string]any{"reason_code": "source_family_invalid", "source_family_id": "revisions", "invariant_id": "revisions.sequence_repair_after_validation"}, false, false},
			{"import archive bytes", importJob, fmt.Errorf("open staged: %w", ErrArchiveBytesExceeded), "incident_bundle_import_rejected",
				map[string]any{"reason_code": "archive_bytes_exceeded"}, false, false},
			{"import participant verdict", importJob, participantError("p", fmt.Errorf("bad state: %w", ErrPortabilityPayload)), "incident_bundle_import_rejected",
				map[string]any{"reason_code": "source_family_invalid", "source_family_id": "extension_payload", "invariant_id": "extension_payload.schema_digest_valid"}, false, false},
			{"import participant limit", importJob, participantError("p", ErrPortabilityLimit), "incident_bundle_import_rejected",
				map[string]any{"reason_code": "source_family_invalid", "source_family_id": "extension_payload", "invariant_id": "extension_payload.resource_bounded"}, false, false},
			{"import participant fault", importJob, participantError("p", participantFault), "internal_error", map[string]any{}, false, false},
			{"import staged read fault", importJob, &stagedReadError{err: errors.New("EIO")}, "internal_error", map[string]any{}, false, false},
			{"import sequence fault", importJob, fmt.Errorf("revisions: imported revision sequence begin: %w", errors.New("conn reset")), "internal_error", map[string]any{}, false, false},
			{"import sequence invariant", importJob, revisionsSequenceError(fmt.Errorf("%w: finish", revisions.ErrImportedRevisionSequenceInvariant)), "incident_bundle_import_rejected",
				map[string]any{"reason_code": "source_family_invalid", "source_family_id": "revisions", "invariant_id": "revisions.sequence_repair_after_validation"}, false, false},
			{"verdict outside a job kind", "", &verificationError{ReasonCode: "checksum_mismatch"}, "internal_error", map[string]any{}, false, false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				got := classifyFailure(tc.kind, jobID, tc.err, timedCoordinatorFake{timeout: 30 * time.Second})
				summary := got.completion.ErrorSummary
				if summary.Code != tc.code || summary.Message != tc.code || summary.Retryable != tc.retryable || got.timedOut != tc.timedOut || !reflect.DeepEqual(summary.Details, tc.details) {
					t.Fatalf("classifyFailure = %#v timedOut=%v", summary, got.timedOut)
				}
				if reason, ok := summary.Details["reason_code"].(string); ok && !registeredReason(t, summary.Code, reason) {
					t.Fatalf("%s reason %q is not registered for its code", summary.Code, reason)
				}
			})
		}
	})
}

// registeredReason reports whether reason is in code's reason registry. A
// code without a registry registers no reason.
func registeredReason(t *testing.T, code, reason string) bool {
	t.Helper()
	var registry struct {
		ReasonRegistries []struct {
			ErrorCode   string `json:"error_code"`
			ReasonCodes []struct {
				Code string `json:"code"`
			} `json:"reason_codes"`
		} `json:"reason_registries"`
	}
	if err := json.Unmarshal([]byte(contracttest.ErrorRegistryArtifactJSON(t)), &registry); err != nil {
		t.Fatalf("decode errors registry: %v", err)
	}
	for _, entry := range registry.ReasonRegistries {
		if entry.ErrorCode != code {
			continue
		}
		return slices.ContainsFunc(entry.ReasonCodes, func(registered struct {
			Code string `json:"code"`
		}) bool {
			return registered.Code == reason
		})
	}
	return false
}
