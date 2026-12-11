package application

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

func TestRestoreTargetMarkerIssuanceAndAdmission_Unit(t *testing.T) {
	t.Run("owner issuance renewal and generation identity", func(t *testing.T) {
		now := time.Date(2026, 10, 6, 0, 0, 0, 0, time.UTC)
		bindings := (Deployment{}).targetBindings()
		var stored recovery.TargetMarker
		inspections, writes := 0, 0
		pristine := func() error { inspections++; return nil }
		// publish behaves like the store: it replaces only the marker it was
		// told is current.
		publish := func(previous, next recovery.TargetMarker) error {
			if previous.GenerationID != stored.GenerationID || !bytes.Equal(previous.Body, stored.Body) {
				return recovery.ErrTargetMarkerConflict
			}
			writes++
			stored = next
			return nil
		}
		generation, err := prepareTargetMarker(stored, recovery.ErrTargetMarkerNotIssued, RestoreTargetPurpose, bindings, now, pristine, publish)
		if err != nil || generation == uuid.Nil || stored.GenerationID != generation || inspections != 1 || writes != 1 {
			t.Fatalf("initial issuance: %s %v %d %d", generation, err, inspections, writes)
		}
		original := stored
		replay, err := prepareTargetMarker(stored, nil, RestoreTargetPurpose, bindings, now.Add(time.Hour), pristine, publish)
		if err != nil || replay != generation || writes != 1 || inspections != 1 {
			t.Fatal("valid replay rewrote or inspected proof", err)
		}
		renewed, err := prepareTargetMarker(stored, nil, RestoreTargetPurpose, bindings, now.Add(25*time.Hour), pristine, publish)
		if err != nil || renewed != generation || stored.GenerationID != generation || writes != 2 || inspections != 2 || bytes.Equal(original.Body, stored.Body) {
			t.Fatal("renewal lost generation", err)
		}
		writesBefore := writes
		// Neither renewal of an expired marker nor first issuance stamps a
		// target that fails its pristine inspection.
		for _, current := range []struct {
			marker  recovery.TargetMarker
			readErr error
		}{{original, nil}, {recovery.TargetMarker{}, recovery.ErrTargetMarkerNotIssued}} {
			_, err := prepareTargetMarker(current.marker, current.readErr, RestoreTargetPurpose, bindings, now.Add(48*time.Hour), func() error { return errors.New("partial state") }, publish)
			if err == nil || writes != writesBefore {
				t.Fatal("partial target restamped")
			}
		}
		changed := bindings
		changed.DatabaseSHA256 = strings.Repeat("0", 64)
		if _, err := prepareTargetMarker(original, nil, RestoreTargetPurpose, changed, now.Add(48*time.Hour), pristine, publish); err == nil || writes != writesBefore {
			t.Fatal("changed binding renewed")
		}
		if _, err := prepareTargetMarker(recovery.TargetMarker{Body: original.Body}, nil, RestoreTargetPurpose, bindings, now, pristine, publish); err == nil || writes != writesBefore {
			t.Fatal("marker without generation admitted")
		}
		// A failed read is never taken for an unissued marker.
		readFailure := errors.New("marker read failed")
		if _, err := prepareTargetMarker(recovery.TargetMarker{}, readFailure, RestoreTargetPurpose, bindings, now, pristine, publish); !errors.Is(err, readFailure) || writes != writesBefore {
			t.Fatal("read failure issued a marker", err)
		}
		// A renewal that loses the publication race fails and keeps the
		// stored marker.
		if _, err := prepareTargetMarker(original, nil, RestoreTargetPurpose, bindings, now.Add(50*time.Hour), pristine, publish); !errors.Is(err, recovery.ErrTargetMarkerConflict) || writes != writesBefore {
			t.Fatal("stale renewal replaced the marker", err)
		}
	})
	now := time.Date(2026, 7, 29, 17, 30, 0, 0, time.UTC)
	generationID := uuid.MustParse("00000000-0000-0000-0000-000000005001")
	expected := recovery.TargetBindingDigests{
		DatabaseSHA256:             strings.Repeat("1", 64),
		ObjectStoreSHA256:          strings.Repeat("2", 64),
		ReferencePackStorageSHA256: strings.Repeat("3", 64), ExportOutputsSHA256: strings.Repeat("4", 64),
	}
	validMarker := RestoreTargetMarker{
		ApplicationCryptoFormat: recovery.ApplicationCryptoFormatID,
		SchemaID:                RestoreTargetMarkerSchemaID,
		Purpose:                 RestoreVerificationTargetPurpose,
		TargetGenerationID:      generationID.String(),
		BindingDigests:          expected,
		IssuedAt:                now.Add(-time.Minute).Format(time.RFC3339Nano),
		ExpiresAt:               now.Add(time.Hour).Format(time.RFC3339Nano),
	}
	validMaterial := markerMaterialForTest(t, validMarker, generationID)
	if _, err := admitRestoreTargetMarker(validMaterial, RestoreVerificationTargetPurpose, expected, now); err != nil {
		t.Fatalf("valid marker rejected: %v", err)
	}

	tests := []struct {
		name     string
		material recovery.TargetMarker
		purpose  string
		expected recovery.TargetBindingDigests
		want     string
	}{
		{"wrong purpose", validMaterial, RestoreTargetPurpose, expected, "wrong schema or purpose"},
		{"wrong database binding", validMaterial, RestoreVerificationTargetPurpose, recovery.TargetBindingDigests{DatabaseSHA256: strings.Repeat("3", 64), ObjectStoreSHA256: expected.ObjectStoreSHA256}, "wrong target binding"},
		{"wrong object binding", validMaterial, RestoreVerificationTargetPurpose, recovery.TargetBindingDigests{DatabaseSHA256: expected.DatabaseSHA256, ObjectStoreSHA256: strings.Repeat("3", 64)}, "wrong target binding"},
		{"wrong generation", recovery.TargetMarker{Body: validMaterial.Body, GenerationID: uuid.MustParse("00000000-0000-0000-0000-000000005002")}, RestoreVerificationTargetPurpose, expected, "wrong target generation"},
		{"missing generation", recovery.TargetMarker{Body: validMaterial.Body}, RestoreVerificationTargetPurpose, expected, "generation proof is invalid"},
		{"v1 schema", replaceMarkerMember(validMaterial, RestoreTargetMarkerSchemaID, "cartulary.restore_verification_target.v1"), RestoreVerificationTargetPurpose, expected, "wrong schema or purpose"},
		{"v2 schema", replaceMarkerMember(validMaterial, RestoreTargetMarkerSchemaID, "cartulary.restore_target_marker.v2"), RestoreVerificationTargetPurpose, expected, "wrong schema or purpose"},
		{"v4 schema", replaceMarkerMember(validMaterial, RestoreTargetMarkerSchemaID, "cartulary.restore_target_marker.v4"), RestoreVerificationTargetPurpose, expected, "wrong schema or purpose"},
		{"wrong application format", replaceMarkerMember(validMaterial, recovery.ApplicationCryptoFormatID, "cartulary.application_crypto_format.v0"), RestoreVerificationTargetPurpose, expected, "wrong schema or purpose"},
		{"wrong Reference Pack root", replaceMarkerMember(validMaterial, expected.ReferencePackStorageSHA256, strings.Repeat("4", 64)), RestoreVerificationTargetPurpose, expected, "wrong target binding"},
		{"duplicate member", recovery.TargetMarker{Body: bytes.Replace(validMaterial.Body, []byte(`"purpose":`), []byte(`"purpose":"restore_verification_target","purpose":`), 1), GenerationID: validMaterial.GenerationID}, RestoreVerificationTargetPurpose, expected, "not strict JSON"},
		{"unknown member", recovery.TargetMarker{Body: bytes.Replace(validMaterial.Body, []byte(`{`), []byte(`{"unknown":true,`), 1), GenerationID: validMaterial.GenerationID}, RestoreVerificationTargetPurpose, expected, "decode restore target marker"},
		{"trailing data", recovery.TargetMarker{Body: append(append([]byte(nil), validMaterial.Body...), []byte(` {}`)...), GenerationID: validMaterial.GenerationID}, RestoreVerificationTargetPurpose, expected, "not strict JSON"},
		{"expired", markerMaterialForTest(t, markerWithTimes(validMarker, now.Add(-2*time.Hour), now.Add(-time.Hour)), generationID), RestoreVerificationTargetPurpose, expected, "restore target marker has expired"},
		{"future issued", markerMaterialForTest(t, markerWithTimes(validMarker, now.Add(time.Minute), now.Add(time.Hour)), generationID), RestoreVerificationTargetPurpose, expected, "not currently valid"},
		{"lifetime over 24 hours", markerMaterialForTest(t, markerWithTimes(validMarker, now.Add(-time.Minute), now.Add(24*time.Hour)), generationID), RestoreVerificationTargetPurpose, expected, "lifetime is invalid"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := admitRestoreTargetMarker(test.material, test.purpose, test.expected, now); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("invalid restore target marker error = %v, want containing %q", err, test.want)
			}
		})
	}

	// A serving lease whose release fails reaches the observer and nothing
	// else; a clean release and an absent observer report nothing.
	observer := &releaseObserver{}
	releaseTargetAdmission(releaseOnlyAdmission{err: ErrTargetServingLeaseLost}, time.Second, observer)
	releaseTargetAdmission(releaseOnlyAdmission{}, time.Second, observer)
	releaseTargetAdmission(releaseOnlyAdmission{err: ErrTargetServingLeaseLost}, time.Second, nil)
	if observer.failures != 1 {
		t.Fatalf("target release failures observed = %d, want 1", observer.failures)
	}
}

type releaseObserver struct{ failures int }

func (observer *releaseObserver) TargetReleaseFailed() { observer.failures++ }

// releaseOnlyAdmission answers only Release.
type releaseOnlyAdmission struct {
	TargetServingAdmission
	err error
}

func (admission releaseOnlyAdmission) Release(context.Context) error { return admission.err }

func TestRestoreTargetMarkerAdmissionReturnsValidatedGeneration_Unit(t *testing.T) {
	now := time.Date(2026, 7, 29, 17, 30, 0, 0, time.UTC)
	generationID := uuid.MustParse("00000000-0000-0000-0000-000000005001")
	expected := recovery.TargetBindingDigests{DatabaseSHA256: strings.Repeat("1", 64), ObjectStoreSHA256: strings.Repeat("2", 64), ReferencePackStorageSHA256: strings.Repeat("3", 64), ExportOutputsSHA256: strings.Repeat("4", 64)}
	material := markerMaterialForTest(t, RestoreTargetMarker{
		ApplicationCryptoFormat: recovery.ApplicationCryptoFormatID,
		SchemaID:                RestoreTargetMarkerSchemaID, Purpose: RestoreTargetPurpose,
		TargetGenerationID: generationID.String(), BindingDigests: expected,
		IssuedAt:  now.Add(-time.Minute).Format(time.RFC3339Nano),
		ExpiresAt: now.Add(time.Hour).Format(time.RFC3339Nano),
	}, generationID)
	admitted, err := admitRestoreTargetMarker(material, RestoreTargetPurpose, expected, now)
	if err != nil {
		t.Fatalf("admit restore target marker: %v", err)
	}
	if admitted != generationID {
		t.Fatalf("admitted target generation got %s want %s", admitted, generationID)
	}
	for _, tc := range []struct {
		name       string
		start, end time.Time
		valid      bool
	}{
		{"issued during command", now.Add(-2 * time.Minute), now, true},
		{"completed after expiry", now.Add(-2 * time.Minute), now.Add(2 * time.Hour), true},
		{"issued after completion", now.Add(-3 * time.Minute), now.Add(-2 * time.Minute), false},
		{"expired before command", now.Add(2 * time.Hour), now.Add(3 * time.Hour), false},
		{"reversed interval", now, now.Add(-time.Second), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			generation, err := admitCompletedTargetMarker(material, RestoreTargetPurpose, expected, tc.start, tc.end)
			if (err == nil) != tc.valid || (tc.valid && generation != generationID) {
				t.Fatalf("completed admission: %s %v", generation, err)
			}
		})
	}

}

func TestRecoveryJournalRequiresCurrentStructuralGeneration_Unit(t *testing.T) {
	t.Run("portable age is independent of source retention", func(t *testing.T) {
		now := time.Now().UTC()
		id := uuid.New()
		backup := recovery.BackupSet{BackupSetID: id, ConsistencyPointAt: now.Add(-24 * time.Hour), RetainedUntil: now.Add(-time.Hour)}
		if err := admitPortableAge(backup, uuid.Nil, now); err != nil {
			t.Fatal("exact 24-hour boundary rejected", err)
		}
		if err := admitPortableAge(backup, uuid.Nil, now.Add(time.Nanosecond)); err == nil {
			t.Fatal("stale backup accepted without acknowledgement")
		}
		if err := admitPortableAge(backup, id, now.Add(100*24*time.Hour)); err != nil {
			t.Fatal("completed export expired with source retention", err)
		}
		if err := admitPortableAge(backup, uuid.New(), now); err == nil {
			t.Fatal("wrong acknowledgement accepted")
		}
		if err := admitPortableAge(backup, id, backup.ConsistencyPointAt.Add(-time.Nanosecond)); err == nil {
			t.Fatal("future consistency point accepted")
		}
	})

	operationID := uuid.MustParse("00000000-0000-0000-0000-000000004285")
	backupSetID := uuid.MustParse("00000000-0000-0000-0000-000000000428")
	targetGenerationID := uuid.MustParse("00000000-0000-0000-0000-000000005001")
	consistencyPoint := time.Date(2026, 7, 29, 17, 0, 0, 0, time.UTC)
	completion := &recovery.RestoreGenerationEvidence{TargetGenerationID: targetGenerationID, RecoveryStateCatalogSHA256: strings.Repeat("9", 64), CodecRegistrySHA256: strings.Repeat("8", 64)}
	current := recoveryJournalCompletionPayload{
		recoveryJournalCompletionFields: recoveryJournalCompletionFields{
			SchemaID: RecoveryJournalPayloadSchemaID, RecordKind: "completion", OperationID: operationID,
			Operation: OperationRestoreLatest, StartedAt: consistencyPoint, CompletedAt: consistencyPoint.Add(time.Minute),
			Result: ResultSucceeded, BackupSetID: &backupSetID, ConsistencyPointAt: &consistencyPoint, ArtifactCounts: []ArtifactCount{},
		}, RestoreGeneration: completion,
		TargetBindings: &recovery.TargetBindingDigests{DatabaseSHA256: strings.Repeat("1", 64), ObjectStoreSHA256: strings.Repeat("2", 64), ReferencePackStorageSHA256: strings.Repeat("3", 64), ExportOutputsSHA256: strings.Repeat("4", 64)},
	}
	encoded, err := canonicaljson.Marshal(current)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeRecoveryCompletion(encoded); err != nil {
		t.Fatal("valid current journal", err)
	}
	failed := current
	failed.Result = ResultFailed
	code, reason := "restore_failed", "invariant_check_failed"
	failed.ErrorCode, failed.ErrorReason = &code, &reason
	for _, admitted := range []bool{true, false} {
		terminal := failed
		if !admitted {
			terminal.RestoreGeneration, terminal.TargetBindings = nil, nil
		}
		body, marshalErr := canonicaljson.Marshal(terminal)
		if marshalErr != nil {
			t.Fatal(marshalErr)
		}
		decoded, decodeErr := DecodeRecoveryCompletion(body)
		if decodeErr != nil || (decoded.RestoreGeneration != nil) != admitted {
			t.Fatalf("failed terminal admission=%v decoded=%#v err=%v", admitted, decoded, decodeErr)
		}
	}
	// Earlier journal payload schemas are rejected. Current releases carry no
	// journal readers for them.
	for _, version := range []string{"v2", "v3", "v4", "v5", "v6"} {
		historical := bytes.Replace(encoded, []byte(RecoveryJournalPayloadSchemaID), []byte("cartulary.operator_recovery_journal_payload."+version), 1)
		if _, err := DecodeRecoveryCompletion(historical); err == nil {
			t.Fatalf("historical %s journal admitted", version)
		}
	}
	var root map[string]any
	if err := json.Unmarshal(encoded, &root); err != nil {
		t.Fatal(err)
	}
	var checkObjects func(map[string]any)
	checkObjects = func(object map[string]any) {
		for name, original := range object {
			delete(object, name)
			changed, _ := canonicaljson.Marshal(root)
			if _, err := DecodeRecoveryCompletion(changed); err == nil {
				t.Fatalf("omitted journal member admitted: %s", name)
			}
			object[name] = true
			changed, _ = canonicaljson.Marshal(root)
			if _, err := DecodeRecoveryCompletion(changed); err == nil {
				t.Fatalf("wrong journal member type admitted: %s", name)
			}
			object[name] = original
			if nested, ok := original.(map[string]any); ok {
				checkObjects(nested)
			}
		}
		object["unexpected"] = true
		changed, _ := canonicaljson.Marshal(root)
		if _, err := DecodeRecoveryCompletion(changed); err == nil {
			t.Fatal("unknown journal member admitted")
		}
		delete(object, "unexpected")
	}
	checkObjects(root)
	for _, bad := range [][]byte{
		bytes.Replace(encoded, []byte(`"record_kind":`), []byte(`"record_kind":"completion","record_kind":`), 1),
		bytes.Replace(encoded, []byte(`"attempt_id":null`), []byte(`"attempt_id":"\ud800"`), 1),
		bytes.Replace(encoded, []byte(`"artifact_counts":[]`), []byte(`"artifact_counts":null`), 1),
	} {
		if _, err := DecodeRecoveryCompletion(bad); err == nil {
			t.Fatal("lossy or null journal content admitted")
		}
	}

	generation := recovery.RecoveryGenerationIdentity{RecoveryStateCatalogSHA256: completion.RecoveryStateCatalogSHA256, CodecRegistrySHA256: completion.CodecRegistrySHA256}
	identity := recovery.RestoreTargetIdentity{
		TargetGenerationID: targetGenerationID, Purpose: RestoreTargetPurpose, Operation: string(OperationRestoreLatest), OperationID: operationID, BackupSetID: backupSetID,
		RecoveryStateCatalogSHA256: generation.RecoveryStateCatalogSHA256, CodecRegistrySHA256: generation.CodecRegistrySHA256, BindingDigests: *current.TargetBindings,
	}
	succeeded, err := DecodeRecoveryCompletion(encoded)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("completion proof requires the admitted identity and generation", func(t *testing.T) {
		proof, err := targetCompletionProof(succeeded, identity, generation)
		digest := sha256.Sum256(encoded)
		if err != nil || proof.Identity != identity || proof.EvidenceSHA256 != hex.EncodeToString(digest[:]) {
			t.Fatalf("matching completion proof = %#v, %v", proof, err)
		}
		other := uuid.MustParse("00000000-0000-0000-0000-000000005002")
		otherDigest := strings.Repeat("7", 64)
		attempt := "attempt-1"
		// Encoding already rejects a successful restore record without a backup,
		// target bindings or restore generation; those cases want any error.
		for _, test := range []struct {
			name            string
			change          func(*RecoveryCompletionRecord, *recovery.RestoreTargetIdentity, *recovery.RecoveryGenerationIdentity)
			encodingRejects bool
		}{
			{"failed result", func(record *RecoveryCompletionRecord, _ *recovery.RestoreTargetIdentity, _ *recovery.RecoveryGenerationIdentity) {
				code, reason := "restore_failed", "invariant_check_failed"
				record.Result, record.ErrorCode, record.ErrorReason = ResultFailed, &code, &reason
			}, false},
			{"other operation ID", func(_ *RecoveryCompletionRecord, identity *recovery.RestoreTargetIdentity, _ *recovery.RecoveryGenerationIdentity) {
				identity.OperationID = other
			}, false},
			{"other operation", func(_ *RecoveryCompletionRecord, identity *recovery.RestoreTargetIdentity, _ *recovery.RecoveryGenerationIdentity) {
				identity.Operation = string(OperationRestoreBundle)
			}, false},
			{"other attempt", func(_ *RecoveryCompletionRecord, identity *recovery.RestoreTargetIdentity, _ *recovery.RecoveryGenerationIdentity) {
				identity.AttemptID = &attempt
			}, false},
			{"no backup", func(record *RecoveryCompletionRecord, _ *recovery.RestoreTargetIdentity, _ *recovery.RecoveryGenerationIdentity) {
				record.BackupSetID = nil
			}, true},
			{"other backup", func(_ *RecoveryCompletionRecord, identity *recovery.RestoreTargetIdentity, _ *recovery.RecoveryGenerationIdentity) {
				identity.BackupSetID = other
			}, false},
			{"no target bindings", func(record *RecoveryCompletionRecord, _ *recovery.RestoreTargetIdentity, _ *recovery.RecoveryGenerationIdentity) {
				record.TargetBindings = nil
			}, true},
			{"other target bindings", func(_ *RecoveryCompletionRecord, identity *recovery.RestoreTargetIdentity, _ *recovery.RecoveryGenerationIdentity) {
				identity.BindingDigests.DatabaseSHA256 = otherDigest
			}, false},
			{"no restore generation", func(record *RecoveryCompletionRecord, _ *recovery.RestoreTargetIdentity, _ *recovery.RecoveryGenerationIdentity) {
				record.RestoreGeneration = nil
			}, true},
			{"other target generation", func(_ *RecoveryCompletionRecord, identity *recovery.RestoreTargetIdentity, _ *recovery.RecoveryGenerationIdentity) {
				identity.TargetGenerationID = other
			}, false},
			{"identity catalog differs from the generation", func(_ *RecoveryCompletionRecord, identity *recovery.RestoreTargetIdentity, _ *recovery.RecoveryGenerationIdentity) {
				identity.RecoveryStateCatalogSHA256 = otherDigest
			}, false},
			{"identity codecs differ from the generation", func(_ *RecoveryCompletionRecord, identity *recovery.RestoreTargetIdentity, _ *recovery.RecoveryGenerationIdentity) {
				identity.CodecRegistrySHA256 = otherDigest
			}, false},
			{"generation does not admit the completion", func(record *RecoveryCompletionRecord, _ *recovery.RestoreTargetIdentity, _ *recovery.RecoveryGenerationIdentity) {
				changed := *record.RestoreGeneration
				changed.RecoveryStateCatalogSHA256 = otherDigest
				record.RestoreGeneration = &changed
			}, false},
		} {
			record, changedIdentity, changedGeneration := succeeded, identity, generation
			test.change(&record, &changedIdentity, &changedGeneration)
			_, err := targetCompletionProof(record, changedIdentity, changedGeneration)
			if test.encodingRejects && err == nil || !test.encodingRejects && !errors.Is(err, recovery.ErrTargetIncomplete) {
				t.Errorf("%s: proof error %v; want %v", test.name, err, recovery.ErrTargetIncomplete)
			}
		}
	})
	t.Run("a journaled operation cannot start another restore", func(t *testing.T) {
		request := operationRequest{OperationID: operationID, Operation: OperationRestoreLatest}
		lookupErr := errors.New("injected completion lookup failure")
		for _, test := range []struct {
			name       string
			repository *completionLookupRepository
			want       error
		}{
			{"unused", &completionLookupRepository{}, nil},
			// An interrupted restore left only its admission; the target
			// marker decides whether it may run again.
			{"admitted only", &completionLookupRepository{admitted: true}, nil},
			{"completed", &completionLookupRepository{record: &succeeded}, recovery.ErrTargetIncomplete},
			{"lookup failure", &completionLookupRepository{err: lookupErr}, lookupErr},
		} {
			service := Service{NewEvidenceRepository: func(dbport.DB) (RecoveryEvidenceRepository, error) { return test.repository, nil }}
			err := service.requireUnusedRestoreOperation(context.Background(), journalRoute{}, request)
			if (test.want == nil) != (err == nil) || (test.want != nil && !errors.Is(err, test.want)) {
				t.Errorf("%s: error %v; want %v", test.name, err, test.want)
			}
			if test.repository.lookups != 1 || test.repository.operationID != operationID || test.repository.operation != OperationRestoreLatest {
				t.Errorf("%s: lookups %d of %s %s; want one of the request", test.name, test.repository.lookups, test.repository.operationID, test.repository.operation)
			}
		}
	})
	t.Run("admission is decided in the journal", func(t *testing.T) {
		attempt := "attempt-1"
		for _, test := range []struct {
			request operationRequest
			want    AdmissionRule
		}{
			{operationRequest{Operation: OperationBackupCreate}, AdmitUnused},
			{operationRequest{Operation: OperationBackupPrune}, AdmitUnused},
			{operationRequest{Operation: OperationBackupExportLatest}, AdmitUnused},
			{operationRequest{Operation: OperationRestoreVerifyDue}, AdmitUnused},
			{operationRequest{Operation: OperationRestoreVerifyDue, AttemptID: &attempt}, AdmitUncompleted},
			{operationRequest{Operation: OperationRestoreLatest}, AdmitUncompleted},
			{operationRequest{Operation: OperationRestoreVerifyLatest}, AdmitUncompleted},
		} {
			if got := admissionRule(test.request); got != test.want {
				t.Errorf("%s (attempt %v): rule %d; want %d", test.request.Operation, test.request.AttemptID != nil, got, test.want)
			}
		}
		completed := RecoveryOperationEvidence{Admitted: true, Completion: &succeeded}
		for _, test := range []struct {
			rule  AdmissionRule
			prior RecoveryOperationEvidence
			want  bool
		}{
			{AdmitUnused, RecoveryOperationEvidence{}, false},
			{AdmitUnused, RecoveryOperationEvidence{Admitted: true}, true},
			{AdmitUnused, completed, true},
			{AdmitUncompleted, RecoveryOperationEvidence{}, false},
			{AdmitUncompleted, RecoveryOperationEvidence{Admitted: true}, false},
			{AdmitUncompleted, completed, true},
			{AdmissionRule(0), RecoveryOperationEvidence{}, true},
		} {
			if got := test.rule.Refuses(test.prior); got != test.want {
				t.Errorf("rule %d on %+v: refuses %t; want %t", test.rule, test.prior, got, test.want)
			}
		}

		expired, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
		defer cancel()
		writeErr := errors.New("injected admission write failure")
		for _, test := range []struct {
			name      string
			ctx       context.Context
			operation Operation
			prior     RecoveryOperationEvidence
			err       error
			wantKind  FailureKind
			wantIs    []error
			wantNot   []error
		}{
			{"admitted", context.Background(), OperationBackupPrune, RecoveryOperationEvidence{}, nil, "", nil, nil},
			{"used identity", context.Background(), OperationBackupPrune, completed, ErrOperationIdentityUsed, FailurePruneJournalWrite, []error{ErrOperationIdentityUsed}, []error{recovery.ErrTargetIncomplete}},
			{"completed restore", context.Background(), OperationRestoreLatest, completed, ErrOperationIdentityUsed, FailureRestoreJournalWrite, []error{ErrOperationIdentityUsed, recovery.ErrTargetIncomplete}, nil},
			{"another operation's ID", context.Background(), OperationRestoreVerifyDue, RecoveryOperationEvidence{}, ErrOperationIdentityMismatch, FailureVerificationJournalWrite, []error{ErrOperationIdentityMismatch}, []error{recovery.ErrTargetIncomplete}},
			{"failed write", context.Background(), OperationBackupExportLatest, RecoveryOperationEvidence{}, writeErr, FailureExportJournalWrite, []error{writeErr}, nil},
			{"failed write after the deadline", expired, OperationBackupExportLatest, RecoveryOperationEvidence{}, writeErr, FailureTimeoutElapsed, []error{writeErr}, nil},
		} {
			repository := &admissionDecisionRepository{prior: test.prior, err: test.err}
			service := Service{NewEvidenceRepository: func(dbport.DB) (RecoveryEvidenceRepository, error) { return repository, nil }}
			request := operationRequest{OperationID: operationID, Operation: test.operation, StartedAt: succeeded.StartedAt}
			prior, err := service.admitOperation(test.ctx, journalRoute{}, request)
			kind, _ := FailureKindOf(err)
			if (test.err == nil) != (err == nil) || kind != test.wantKind || prior.Exists() != test.prior.Exists() {
				t.Errorf("%s: prior %+v, kind %q, error %v; want kind %q", test.name, prior, kind, err, test.wantKind)
			}
			for _, want := range test.wantIs {
				if !errors.Is(err, want) {
					t.Errorf("%s: error %v does not wrap %v", test.name, err, want)
				}
			}
			for _, unwanted := range test.wantNot {
				if errors.Is(err, unwanted) {
					t.Errorf("%s: error %v wraps %v", test.name, err, unwanted)
				}
			}
			if len(repository.rules) != 1 || repository.rules[0] != admissionRule(request) || repository.record.OperationID != operationID || repository.record.Operation != test.operation {
				t.Errorf("%s: admissions %v of %+v; want one under the operation's rule", test.name, repository.rules, repository.record)
			}
		}
	})
}

// admissionDecisionRepository answers AppendAdmission with a fixed decision
// and records the rule each admission asked for.
type admissionDecisionRepository struct {
	prior  RecoveryOperationEvidence
	err    error
	rules  []AdmissionRule
	record RecoveryAdmissionRecord
}

func (repository *admissionDecisionRepository) AppendAdmission(_ context.Context, record RecoveryAdmissionRecord, rule AdmissionRule) (RecoveryOperationEvidence, error) {
	repository.rules, repository.record = append(repository.rules, rule), record
	return repository.prior, repository.err
}

func (*admissionDecisionRepository) AppendCompletion(context.Context, RecoveryCompletionRecord) error {
	return errors.New("completion is outside this fixture")
}

func (*admissionDecisionRepository) FindEvidence(context.Context, uuid.UUID, Operation, *string) (RecoveryOperationEvidence, error) {
	return RecoveryOperationEvidence{}, errors.New("lookup is outside this fixture")
}

// completionLookupRepository answers FindEvidence and records the lookup.
type completionLookupRepository struct {
	admitted    bool
	record      *RecoveryCompletionRecord
	err         error
	lookups     int
	operationID uuid.UUID
	operation   Operation
}

func (*completionLookupRepository) AppendAdmission(context.Context, RecoveryAdmissionRecord, AdmissionRule) (RecoveryOperationEvidence, error) {
	return RecoveryOperationEvidence{}, errors.New("admission is outside this fixture")
}

func (*completionLookupRepository) AppendCompletion(context.Context, RecoveryCompletionRecord) error {
	return errors.New("completion is outside this fixture")
}

func (repository *completionLookupRepository) FindEvidence(_ context.Context, operationID uuid.UUID, operation Operation, _ *string) (RecoveryOperationEvidence, error) {
	repository.lookups++
	repository.operationID, repository.operation = operationID, operation
	return RecoveryOperationEvidence{Admitted: repository.admitted || repository.record != nil, Completion: repository.record}, repository.err
}

func TestRestoreTargetBindingDigestsExcludeCredentials_Unit(t *testing.T) {
	base := Deployment{
		DatabaseStorage: recovery.RootBinding{BindingKind: "managed_service", ServiceRef: "restore_target"},
		ObjectStorage:   recovery.RootBinding{BindingKind: "managed_service", ServiceRef: "restore_target"},
		PostgresSettings: postgres.Settings{
			DSN:          "postgres://operator:first-secret@db.example/restore",
			Purpose:      postgres.PurposeRecovery,
			ExpectedRole: "cartulary_recovery",
		},
		ObjectSettings: objectstore.Settings{
			Endpoint:  "objects.example",
			AccessKey: "first-access",
			SecretKey: "first-secret",
			Bucket:    "restore",
		},
	}
	rotatedCredentials := base
	rotatedCredentials.PostgresSettings.DSN = "postgres://operator:second-secret@db.example/restore"
	rotatedCredentials.ObjectSettings.AccessKey = "second-access"
	rotatedCredentials.ObjectSettings.SecretKey = "second-secret"
	if base.targetBindings() != rotatedCredentials.targetBindings() {
		t.Fatal("credential rotation changed non-secret restore target binding digests")
	}
	for _, change := range []func(*Deployment){
		func(d *Deployment) { d.PostgresSettings.DSN = "postgres://operator:secret@db.example/other" },
		func(d *Deployment) { d.ObjectSettings.Bucket = "other" },
	} {
		changed := base
		change(&changed)
		if base.targetBindings() == changed.targetBindings() {
			t.Fatal("physical namespace absent from target proof")
		}
	}
	differentTarget := base
	differentTarget.ObjectStorage.ServiceRef = "other_target"
	if base.targetBindings() == differentTarget.targetBindings() {
		t.Fatal("different restore target binding produced identical digest pair")
	}
	differentTarget = base
	differentTarget.ReferencePackStorage = recovery.RootBinding{BindingKind: "filesystem_root", Path: "/different/reference-packs"}
	if base.targetBindings() == differentTarget.targetBindings() {
		t.Fatal("Reference Pack root absent from restore target identity")
	}
	differentTarget = base
	differentTarget.ExportOutputs = recovery.RootBinding{BindingKind: "filesystem_root", Path: "/different/exports"}
	if base.targetBindings() == differentTarget.targetBindings() {
		t.Fatal("export root absent from target identity")
	}
	source := Deployment{PostgresSettings: postgres.Settings{DSN: "source"}, ObjectSettings: objectstore.Settings{BindingKind: "filesystem_root", RootPath: "/source/objects"},
		ReferencePackStorage: recovery.RootBinding{BindingKind: "filesystem_root", Path: "/source/packs"}, ExportOutputs: recovery.RootBinding{BindingKind: "filesystem_root", Path: "/source/exports"}, ObjectStorage: recovery.RootBinding{BindingKind: "filesystem_root", Path: "/source/objects"}, BackupStorage: recovery.RootBinding{BindingKind: "filesystem_root", Path: "/source/backups"}}
	target := Deployment{PostgresSettings: postgres.Settings{DSN: "target"}, ObjectSettings: objectstore.Settings{BindingKind: "filesystem_root", RootPath: "/target/objects"},
		ReferencePackStorage: recovery.RootBinding{BindingKind: "filesystem_root", Path: "/target/packs"}, ExportOutputs: recovery.RootBinding{BindingKind: "filesystem_root", Path: "/target/exports"}, ObjectStorage: recovery.RootBinding{BindingKind: "filesystem_root", Path: "/target/objects"}, BackupStorage: recovery.RootBinding{BindingKind: "filesystem_root", Path: "/target/backups"}}
	if err := requireDistinctRestoreTarget("/source.toml", "/target.toml", source, target); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/source/packs", "/source", "/source/packs/nested", "/source/objects", "/source/backups/nested", "/target/objects/nested", "/target/backups"} {
		changed := target
		changed.ReferencePackStorage.Path = path
		if requireDistinctRestoreTarget("/source.toml", "/target.toml", source, changed) == nil {
			t.Fatalf("overlapping pack root admitted: %s", path)
		}
	}
	for _, path := range []string{"/source/exports", "/source/packs", "/source", "/source/objects", "/source/backups/nested", "/target/packs/nested", "/target/objects", "/target/backups"} {
		changed := target
		changed.ExportOutputs.Path = path
		if requireDistinctRestoreTarget("/source.toml", "/target.toml", source, changed) == nil {
			t.Fatalf("overlapping export root admitted: %s", path)
		}
	}
	changed := target
	changed.ObjectStorage.Path = "/source/packs"
	if requireDistinctRestoreTarget("/source.toml", "/target.toml", source, changed) == nil {
		t.Fatal("target objects alias source packs")
	}
	changed = target
	changed.ReferencePackStorage.Path = "/source/packs-other"
	if err := requireDistinctRestoreTarget("/source.toml", "/target.toml", source, changed); err != nil {
		t.Fatal("non-overlapping sibling rejected", err)
	}
	// The root checks do not depend on which openers a deployment carries: a
	// target without admitted filesystem Reference Pack or export roots fails.
	for name, change := range map[string]func(*Deployment){
		"Reference Pack": func(deployment *Deployment) { deployment.ReferencePackStorage = recovery.RootBinding{} },
		"export":         func(deployment *Deployment) { deployment.ExportOutputs = recovery.RootBinding{} },
	} {
		changed = target
		change(&changed)
		if requireDistinctRestoreTarget("/source.toml", "/target.toml", source, changed) == nil {
			t.Fatalf("target without an admitted %s root admitted", name)
		}
	}

}

func markerMaterialForTest(t testing.TB, marker RestoreTargetMarker, generationID uuid.UUID) recovery.TargetMarker {
	t.Helper()
	body, err := json.Marshal(marker)
	if err != nil {
		t.Fatalf("encode marker fixture: %v", err)
	}
	return recovery.TargetMarker{
		Body:         body,
		GenerationID: generationID,
	}
}

func markerWithTimes(marker RestoreTargetMarker, issuedAt time.Time, expiresAt time.Time) RestoreTargetMarker {
	marker.IssuedAt = issuedAt.UTC().Format(time.RFC3339Nano)
	marker.ExpiresAt = expiresAt.UTC().Format(time.RFC3339Nano)
	return marker
}

func replaceMarkerMember(material recovery.TargetMarker, oldValue string, newValue string) recovery.TargetMarker {
	return recovery.TargetMarker{
		Body:         bytes.Replace(material.Body, []byte(oldValue), []byte(newValue), 1),
		GenerationID: material.GenerationID,
	}
}
