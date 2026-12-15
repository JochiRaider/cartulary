package incidentbundles

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/crossownertransaction"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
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
				"incident_bundle_export_rejected", map[string]any{"reason_code": "source_family_invalid", "source_family_id": "evidence", "invariant_id": "evidence.byte_size_digest_agree"}, false, false},
			{"export participant verdict", exportJob, participantError("p", fmt.Errorf("bad state: %w", ErrPortabilityPayload)), "incident_bundle_export_rejected",
				map[string]any{"reason_code": "source_family_invalid", "source_family_id": "extension_payload", "invariant_id": "extension_payload.schema_digest_valid"}, false, false},
			{"export participant limit", exportJob, participantError("p", fmt.Errorf("too many rows: %w", ErrPortabilityLimit)), "incident_bundle_export_rejected",
				map[string]any{"reason_code": "source_family_invalid", "source_family_id": "extension_payload", "invariant_id": "extension_payload.resource_bounded"}, false, false},
			{"export orchestrator limit on one profile", exportJob, newPortabilityFailure(ErrPortabilityLimit, "a-profile"), "incident_bundle_export_rejected",
				map[string]any{"reason_code": "source_family_invalid", "source_family_id": "extension_payload", "invariant_id": "extension_payload.resource_bounded"}, false, false},
			{"export limit that names no profile", exportJob, ErrPortabilityLimit, "internal_error", map[string]any{}, false, false},
			{"export actor roster past the control limit", exportJob, actorRosterBoundFailure(), "incident_bundle_export_rejected",
				map[string]any{"reason_code": "source_family_invalid", "source_family_id": "actors", "invariant_id": "actors.resource_bounded"}, false, false},
			{"export participant fault", exportJob, participantError("p", participantFault), "internal_error", map[string]any{}, false, false},
			{"export unclaimed participant state", exportJob, newPortabilityFailure(errPortabilityUnavailable, "a-profile"), "incident_bundle_export_rejected",
				map[string]any{"reason_code": "extension_state_unavailable_for_portability", "profile_id": "a-profile"}, false, false},
			{"export read factory unavailability", exportJob, participantError("p", errPortabilityUnavailable), "internal_error", map[string]any{}, false, false},
			{"export unavailable without a profile", exportJob, errPortabilityUnavailable, "internal_error", map[string]any{}, false, false},
			{"export state under a stateless profile", exportJob, newPortabilityFailure(errPortabilityResult, "a-profile"), "internal_error", map[string]any{}, false, false},
			{"export reserved or duplicate member path", exportJob, &verificationError{ReasonCode: "malformed_manifest"}, "internal_error", map[string]any{}, false, false},
			{"export unsafe member path", exportJob, &verificationError{ReasonCode: "invalid_member_path"}, "internal_error", map[string]any{}, false, false},
			{"export archive seal mismatch", exportJob, &verificationError{ReasonCode: "checksum_mismatch"}, "internal_error", map[string]any{}, false, false},
			{"export stored blob unlike its digest", exportJob, &verificationError{ReasonCode: "blob_hash_mismatch"}, "internal_error", map[string]any{}, false, false},
			{"export over the member limit", exportJob, &verificationError{ReasonCode: "archive_member_count_exceeded"}, "incident_bundle_export_rejected",
				map[string]any{"reason_code": "archive_member_count_exceeded"}, false, false},
			{"export over the extracted byte limit", exportJob, &verificationError{ReasonCode: "archive_extracted_bytes_exceeded"}, "incident_bundle_export_rejected",
				map[string]any{"reason_code": "archive_extracted_bytes_exceeded"}, false, false},
			{"export structured file unreadable", exportJob, &verificationError{ReasonCode: "missing_required_file"}, "internal_error", map[string]any{}, false, false},
			{"export incident absent", exportJob, errNotFound, "internal_error", map[string]any{}, false, false},
			{"import verdict", importJob, &verificationError{ReasonCode: "checksum_mismatch"}, "incident_bundle_import_rejected",
				map[string]any{"reason_code": "checksum_mismatch"}, false, false},
			{"import family invariant", importJob, &verificationError{ReasonCode: "source_family_invalid", SourceFamilyID: "revisions", InvariantID: "revisions.sequence_repair_after_validation"},
				"incident_bundle_import_rejected", map[string]any{"reason_code": "source_family_invalid", "source_family_id": "revisions", "invariant_id": "revisions.sequence_repair_after_validation"}, false, false},
			{"import archive bytes", importJob, fmt.Errorf("open staged: %w", ErrArchiveBytesExceeded), "incident_bundle_import_rejected",
				map[string]any{"reason_code": "archive_bytes_exceeded"}, false, false},
			{"import participant verdict", importJob, participantError("p", fmt.Errorf("bad state: %w", ErrPortabilityPayload)), "incident_bundle_import_rejected",
				map[string]any{"reason_code": "source_family_invalid", "source_family_id": "extension_payload", "invariant_id": "extension_payload.schema_digest_valid"}, false, false},
			{"import incident key held by another incident", importJob, verificationErrorFromPort(fmt.Errorf("apply incident: %w", &incidentportability.VerificationFailure{ReasonCode: "duplicate_incident_key"})), "incident_bundle_import_rejected",
				map[string]any{"reason_code": "duplicate_incident_key"}, false, false},
			{"import read factory unavailability", importJob, participantError("p", errPortabilityUnavailable), "internal_error", map[string]any{}, false, false},
			{"import participant limit", importJob, participantError("p", ErrPortabilityLimit), "incident_bundle_import_rejected",
				map[string]any{"reason_code": "source_family_invalid", "source_family_id": "extension_payload", "invariant_id": "extension_payload.resource_bounded"}, false, false},
			{"import participant fault", importJob, participantError("p", participantFault), "internal_error", map[string]any{}, false, false},
			{"import staged read fault", importJob, &stagedReadError{err: errors.New("EIO")}, "internal_error", map[string]any{}, false, false},
			{"import staged digest mismatch", importJob, errStagedDigestMismatch, "internal_error", map[string]any{}, false, false},
			{"import upload no longer stored", importJob, errStagedUploadUnavailable, "incident_bundle_import_rejected",
				map[string]any{"reason_code": "staged_upload_unavailable"}, false, false},
			{"export never reports a lost upload", exportJob, errStagedUploadUnavailable, "internal_error", map[string]any{}, false, false},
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
	t.Run("each producer's error reaches its class", testFailureProducers)
}

// testFailureProducers drives the reads and writes F-031 named with real
// member stores, so each error reaches classifyFailure as its producer
// returns it: a fault in the bundle is the submitter's verdict, a fault in the
// server or its storage is internal_error.
func testFailureProducers(t *testing.T) {
	ctx := context.Background()
	jobID := uuid.MustParse("77777777-7777-4777-8777-777777777777")
	classify := func(t *testing.T, kind string, err error, code string, details map[string]any) {
		t.Helper()
		summary := classifyFailure(kind, jobID, err, timedCoordinatorFake{timeout: 30 * time.Second}).completion.ErrorSummary
		if summary.Code != code || !reflect.DeepEqual(summary.Details, details) {
			t.Fatalf("classifyFailure(%v) = %s %#v, want %s %#v", err, summary.Code, summary.Details, code, details)
		}
	}
	t.Run("a malformed roster row fails the actors invariant", func(t *testing.T) {
		members := fixtureMembers(t, map[string][]byte{"data/actors.ndjson": []byte("{\"actor_id\":\n")})
		_, err := validateImportedActors(ctx, members, actorRosterControlLimit)
		classify(t, importJob, err, "incident_bundle_import_rejected",
			map[string]any{"reason_code": "source_family_invalid", "source_family_id": "actors", "invariant_id": "actors.reference_complete"})
	})
	t.Run("a roster past its limit fails actors.resource_bounded", func(t *testing.T) {
		bounded := map[string]any{"reason_code": "source_family_invalid", "source_family_id": "actors", "invariant_id": "actors.resource_bounded"}
		first := `{"actor_id":"44444444-4444-4444-8444-444444444444","display_name":"A"}` + "\n"
		// Canonical JSON escapes < and > to six bytes each, so this row's
		// canonical form is ten bytes longer than the member holding it.
		second := `{"actor_id":"55555555-5555-4555-8555-555555555555","display_name":"<B>"}` + "\n"
		roster := func(rows string) incidentportability.MemberReader {
			return fixtureMembers(t, map[string][]byte{"data/actors.ndjson": []byte(rows)})
		}
		// A listed member past the limit is refused before it is opened.
		listed := alteredMembers{MemberReader: roster(first), path: "data/actors.ndjson", size: int64(len(first)) + 1, openErr: errors.New("the roster was opened")}
		_, err := validateImportedActors(ctx, listed, actorRosterLimit(len(first)))
		classify(t, importJob, err, "incident_bundle_import_rejected", bounded)
		if _, err := validateImportedActors(ctx, roster(first), actorRosterLimit(len(first))); err != nil {
			t.Fatalf("a roster exactly at its limit: %v", err)
		}
		// The rows' canonical bytes count, across every row, although the
		// member itself fits.
		canonical := len(first) + len(second) + 10
		if _, err := validateImportedActors(ctx, roster(first+second), actorRosterLimit(canonical)); err != nil {
			t.Fatalf("canonical rows exactly at the limit: %v", err)
		}
		_, err = validateImportedActors(ctx, roster(first+second), actorRosterLimit(canonical-1))
		classify(t, importJob, err, "incident_bundle_import_rejected", bounded)
		// Export collects at most limit/36 actors: each row holds a 36-byte
		// identifier.
		references := newActorReferenceSet(actorRosterLimit(2*36 + 35))
		for _, id := range []string{"44444444-4444-4444-8444-444444444444", "55555555-5555-4555-8555-555555555555", "44444444-4444-4444-8444-444444444444"} {
			if err := references.RecordActorReference(uuid.MustParse(id)); err != nil {
				t.Fatalf("an actor within the collection limit, or recorded again: %v", err)
			}
		}
		classify(t, exportJob, references.RecordActorReference(uuid.MustParse("66666666-6666-4666-8666-666666666666")), "incident_bundle_export_rejected", bounded)
		if int64(actorRosterControlLimit) != incidentportability.MaxControlMemberBytes {
			t.Fatalf("production roster limit = %d", actorRosterControlLimit)
		}
	})
	t.Run("an oversized reference member is a verdict on the bundle", func(t *testing.T) {
		refs := []byte(`{"schema_id":"reference_pack_refs.v3","sets":[],"versions":[]}` + "\n")
		for _, path := range []string{"data/reference_pack_refs.json", reference_data.IncidentPackContentPath} {
			members := alteredMembers{MemberReader: fixtureMembers(t, map[string][]byte{
				"data/reference_pack_refs.json":        refs,
				reference_data.IncidentPackContentPath: []byte("{}\n"),
			}), path: path, size: incidentportability.MaxControlMemberBytes + 1}
			_, _, _, err := admitReferenceMembers(ctx, members)
			classify(t, importJob, err, "incident_bundle_import_rejected", map[string]any{"reason_code": "malformed_manifest"})
		}
	})
	t.Run("a faulting staged read under the catalog decode stays a fault", func(t *testing.T) {
		fault := errors.New("staged store EIO")
		members := alteredMembers{MemberReader: fixtureMembers(t, map[string][]byte{
			extensionCatalogPath("a-profile"): []byte("{}\n"),
		}), path: extensionCatalogPath("a-profile"), openErr: fault}
		_, err := decodeExtensionCatalogs(ctx, members, 10)
		if !errors.Is(err, fault) || errors.Is(err, ErrPortabilityPayload) {
			t.Fatalf("catalog decode over a faulting read = %v, want the read fault", err)
		}
		classify(t, importJob, err, "internal_error", map[string]any{})
	})
	t.Run("the server's own member faults on export are internal_error", func(t *testing.T) {
		members := fixtureMembers(t, map[string][]byte{"data/a.ndjson": nil})
		_, unsafe := members.WriteMember(ctx, "../escape", bytes.NewReader(nil))
		_, duplicate := members.WriteMember(ctx, "data/a.ndjson", bytes.NewReader(nil))
		reservedFiles := minimalRequiredBundleFiles()
		reservedFiles["manifest.json"] = nil
		_, reserved := buildBundleArchive(ctx, manifestInput{}, fixtureMembers(t, reservedFiles))
		for name, err := range map[string]error{"unsafe path": unsafe, "duplicate path": duplicate, "reserved path": reserved} {
			var verification *verificationError
			if !errors.As(err, &verification) {
				t.Fatalf("%s = %v, want the member store's verification error", name, err)
			}
			classify(t, exportJob, err, "internal_error", map[string]any{})
		}
	})
}

// alteredMembers reports one member larger than its bytes, or fails to open
// it, over an otherwise real member store.
type alteredMembers struct {
	incidentportability.MemberReader
	path    string
	size    int64
	openErr error
}

func (m alteredMembers) Members() []incidentportability.Member {
	members := slices.Clone(m.MemberReader.Members())
	for index := range members {
		if members[index].Path == m.path && m.size != 0 {
			members[index].ByteSize = m.size
		}
	}
	return members
}

func (m alteredMembers) Member(path string) (incidentportability.Member, bool) {
	member, ok := m.MemberReader.Member(path)
	if ok && path == m.path && m.size != 0 {
		member.ByteSize = m.size
	}
	return member, ok
}

func (m alteredMembers) OpenMember(ctx context.Context, path string) (io.ReadCloser, incidentportability.Member, error) {
	if path == m.path && m.openErr != nil {
		return nil, incidentportability.Member{}, m.openErr
	}
	return m.MemberReader.OpenMember(ctx, path)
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
