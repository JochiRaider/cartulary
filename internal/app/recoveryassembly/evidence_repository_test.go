package recoveryassembly

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/application"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

const recoveryEvidenceTestKey = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="

func TestRecoveryEvidenceCompletionIsTypedEncryptedAndAtomic_Integration(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "recovery-evidence-typed")
	ctx := context.Background()
	key, err := recovery.ParseRecoveryEncryptionKey(recoveryEvidenceTestKey)
	if err != nil {
		t.Fatalf("parse recovery key: %v", err)
	}
	repository, err := NewRecoveryEvidenceRepository(db, func() (recovery.RecoveryEncryptionKey, error) {
		return key, nil
	})
	if err != nil {
		t.Fatalf("construct recovery evidence repository: %v", err)
	}

	operationID := uuid.MustParse("00000000-0000-0000-0000-000000004284")
	backupSetID := uuid.MustParse("00000000-0000-0000-0000-000000000428")
	startedAt := time.Date(2026, 7, 29, 2, 55, 0, 0, time.UTC)
	completedAt := startedAt.Add(5 * time.Minute)
	// A backup_create admission must name its candidate.
	if _, err := repository.AppendAdmission(ctx, application.RecoveryAdmissionRecord{
		OperationID: operationID,
		Operation:   application.OperationBackupCreate,
		StartedAt:   startedAt,
	}, application.AdmitUnused); err == nil {
		t.Fatal("backup_create admission without a candidate was accepted")
	}
	if prior, err := repository.AppendAdmission(ctx, application.RecoveryAdmissionRecord{
		OperationID:   operationID,
		Operation:     application.OperationBackupCreate,
		StartedAt:     startedAt,
		BackupSetID:   &backupSetID,
		ArtifactKinds: []string{"postgres_snapshot", "object_snapshot", "postgres_snapshot"},
	}, application.AdmitUnused); err != nil || prior.Exists() {
		t.Fatalf("append recovery admission: prior %#v, %v", prior, err)
	}
	// The admission and its candidate commit together: the register holds
	// the candidate, and an admission whose candidate is already registered
	// leaves no journal row behind.
	var registered string
	if err := db.QueryRow(ctx, `SELECT operation_id::text FROM recovery_backup_candidates WHERE backup_set_id = $1`, backupSetID).Scan(&registered); err != nil || registered != operationID.String() {
		t.Fatalf("candidate register after admission: %q %v", registered, err)
	}
	reused := uuid.MustParse("00000000-0000-0000-0000-000000004285")
	if _, err := repository.AppendAdmission(ctx, application.RecoveryAdmissionRecord{
		OperationID: reused,
		Operation:   application.OperationBackupCreate,
		StartedAt:   startedAt,
		BackupSetID: &backupSetID,
	}, application.AdmitUnused); err == nil {
		t.Fatal("a registered candidate was allocated twice")
	}
	var orphaned int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM operator_recovery_journal WHERE operation_id = $1`, reused).Scan(&orphaned); err != nil || orphaned != 0 {
		t.Fatalf("failed candidate registration left %d journal rows: %v", orphaned, err)
	}
	// Only backup_create registers a candidate.
	verifiedSetID := uuid.MustParse("00000000-0000-0000-0000-000000000429")
	attempt := "attempt-1"
	dueID := uuid.MustParse("00000000-0000-0000-0000-000000004286")
	if _, err := repository.AppendAdmission(ctx, application.RecoveryAdmissionRecord{
		OperationID: dueID,
		Operation:   application.OperationRestoreVerifyDue,
		AttemptID:   &attempt,
		StartedAt:   startedAt,
		BackupSetID: &verifiedSetID,
	}, application.AdmitUncompleted); err != nil {
		t.Fatalf("append verification attempt admission: %v", err)
	}
	var registeredCount int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM recovery_backup_candidates`).Scan(&registeredCount); err != nil || registeredCount != 1 {
		t.Fatalf("candidate register holds %d rows: %v", registeredCount, err)
	}
	// The lookup sees a start-only record of the exact identity and attempt.
	// An operation ID never answers for another operation.
	otherAttempt := "other-attempt"
	for _, lookup := range []struct {
		name      string
		operation application.Operation
		attempt   *string
		want      bool
	}{
		{"exact identity", application.OperationBackupCreate, nil, true},
		{"another attempt", application.OperationBackupCreate, &otherAttempt, false},
	} {
		evidence, err := repository.FindEvidence(ctx, operationID, lookup.operation, lookup.attempt)
		if err != nil || evidence.Admitted != lookup.want || evidence.Completion != nil {
			t.Fatalf("start-only lookup, %s: %#v %v", lookup.name, evidence, err)
		}
	}
	if evidence, err := repository.FindEvidence(ctx, operationID, application.OperationBackupExportLatest, nil); !errors.Is(err, application.ErrOperationIdentityMismatch) || evidence.Exists() {
		t.Fatalf("lookup under another operation: %#v %v", evidence, err)
	}
	if err := repository.AppendCompletion(ctx, application.RecoveryCompletionRecord{
		OperationID:        operationID,
		Operation:          application.OperationBackupCreate,
		StartedAt:          startedAt,
		CompletedAt:        completedAt,
		Result:             application.ResultSucceeded,
		BackupSetID:        &backupSetID,
		ConsistencyPointAt: &startedAt,
		ArtifactCounts: []application.ArtifactCount{
			{Kind: "postgres_snapshot", Count: 1},
			{Kind: "backup_attestation", Count: 1},
		},
	}); err != nil {
		t.Fatalf("append recovery completion: %v", err)
	}

	var admissionEnvelope recovery.OperatorRecoveryJournalEnvelope
	if err := db.QueryRow(ctx, `
SELECT envelope_schema_id, encryption_mode, key_fingerprint_sha256,
       payload_sha256, operator_recovery_journal_id::text, sealed_payload
FROM operator_recovery_journal
WHERE operation_id = $1 AND result = 'started'
`, operationID).Scan(
		&admissionEnvelope.SchemaID,
		&admissionEnvelope.EncryptionMode,
		&admissionEnvelope.KeyFingerprintSHA256,
		&admissionEnvelope.PayloadSHA256,
		&admissionEnvelope.RecordID,
		&admissionEnvelope.SealedPayload,
	); err != nil {
		t.Fatalf("query admission recovery journal envelope: %v", err)
	}
	admissionBody, err := recovery.DecryptOperatorRecoveryJournalPayload(
		key,
		recoveryEvidenceAAD(operationID, application.OperationBackupCreate, "admission"),
		admissionEnvelope,
	)
	if err != nil {
		t.Fatalf("decrypt admission recovery journal payload: %v", err)
	}
	var admission map[string]any
	if err := json.Unmarshal(admissionBody, &admission); err != nil {
		t.Fatalf("decode admission recovery journal payload: %v", err)
	}
	wantAdmissionKeys := []string{
		"artifact_kinds", "attempt_id", "backup_set_id", "consistency_point_at",
		"operation", "operation_id", "record_kind", "schema_id", "started_at",
	}
	if got := sortedJSONKeys(admission); strings.Join(got, ",") != strings.Join(wantAdmissionKeys, ",") {
		t.Fatalf("admission journal keys got %v want %v", got, wantAdmissionKeys)
	}
	admittedKinds := admission["artifact_kinds"].([]any)
	if len(admittedKinds) != 2 || admittedKinds[0] != "object_snapshot" || admittedKinds[1] != "postgres_snapshot" {
		t.Fatalf("admission artifact kinds were not sorted and unique: %#v", admittedKinds)
	}
	// The reader admits the stored payload and only that exact encoding (Core
	// 01 REQ-01-648): the same JSON value in other bytes is refused, as for
	// the completion payload.
	if _, err := decodeRecoveryAdmission(admissionBody); err != nil {
		t.Fatalf("stored admission payload refused: %v", err)
	}
	for name, altered := range map[string][]byte{
		"trailing LF":       append(bytes.Clone(admissionBody), '\n'),
		"space after colon": bytes.Replace(admissionBody, []byte(`":`), []byte(`": `), 1),
		"escaped member":    bytes.Replace(admissionBody, []byte(`"schema_id"`), []byte(`"schema\u005fid"`), 1),
	} {
		if bytes.Equal(altered, admissionBody) {
			t.Fatalf("%s: alteration left the payload unchanged", name)
		}
		if _, err := decodeRecoveryAdmission(altered); err == nil {
			t.Fatalf("%s: non-canonical admission payload admitted", name)
		}
	}

	var envelope recovery.OperatorRecoveryJournalEnvelope
	if err := db.QueryRow(ctx, `
SELECT envelope_schema_id, encryption_mode, key_fingerprint_sha256,
       payload_sha256, operator_recovery_journal_id::text, sealed_payload
FROM operator_recovery_journal
WHERE operation_id = $1 AND result = 'succeeded'
`, operationID).Scan(
		&envelope.SchemaID,
		&envelope.EncryptionMode,
		&envelope.KeyFingerprintSHA256,
		&envelope.PayloadSHA256,
		&envelope.RecordID,
		&envelope.SealedPayload,
	); err != nil {
		t.Fatalf("query terminal recovery journal envelope: %v", err)
	}
	body, err := recovery.DecryptOperatorRecoveryJournalPayload(
		key,
		recoveryEvidenceAAD(operationID, application.OperationBackupCreate, "completion"),
		envelope,
	)
	if err != nil {
		t.Fatalf("decrypt terminal recovery journal payload: %v", err)
	}
	var payload map[string]any
	decoder := json.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(&payload); err != nil {
		t.Fatalf("decode terminal recovery journal payload: %v", err)
	}
	wantKeys := []string{
		"artifact_counts", "attempt_id", "backup_set_id", "completed_at",
		"consistency_point_at", "error_code", "error_reason", "operation",
		"operation_id", "record_kind", "restore_generation", "result", "schema_id", "started_at", "target_binding_digests",
	}
	if got := sortedJSONKeys(payload); strings.Join(got, ",") != strings.Join(wantKeys, ",") {
		t.Fatalf("terminal journal keys got %v want %v", got, wantKeys)
	}
	if payload["restore_generation"] != nil || payload["target_binding_digests"] != nil {
		t.Fatalf("non-restore completion unexpectedly carries restore evidence: %#v", payload)
	}
	counts := payload["artifact_counts"].([]any)
	if first := counts[0].(map[string]any)["kind"]; first != "backup_attestation" {
		t.Fatalf("artifact counts were not sorted: %#v", counts)
	}

	var afterJSON string
	if err := db.QueryRow(ctx, `
SELECT after_json::text
FROM deployment_admin_audit_events
WHERE request_id = $1
`, operationID.String()).Scan(&afterJSON); err != nil {
		t.Fatalf("query recovery audit summary: %v", err)
	}
	var summary map[string]any
	if err := json.Unmarshal([]byte(afterJSON), &summary); err != nil {
		t.Fatalf("decode recovery audit summary: %v", err)
	}
	wantAuditKeys := []string{
		"artifact_counts", "attempt_id", "backup_set_id", "completed_at",
		"consistency_point_at", "error_code", "error_reason", "operation",
		"operation_id", "result", "schema_id", "started_at",
	}
	if got := sortedJSONKeys(summary); strings.Join(got, ",") != strings.Join(wantAuditKeys, ",") {
		t.Fatalf("audit summary keys got %v want %v", got, wantAuditKeys)
	}
	evidence, err := repository.FindEvidence(ctx, operationID, application.OperationBackupCreate, nil)
	if err != nil || !evidence.Admitted || evidence.Completion == nil || evidence.Completion.Result != application.ResultSucceeded ||
		evidence.Completion.BackupSetID == nil || *evidence.Completion.BackupSetID != backupSetID {
		t.Fatalf("completed lookup: %#v %v", evidence, err)
	}

	t.Run("the journal decides admission and holds one terminal record", func(t *testing.T) {
		history := func(id uuid.UUID) string {
			t.Helper()
			var results string
			if err := db.QueryRow(ctx, `SELECT COALESCE(string_agg(operation || ':' || result, ',' ORDER BY created_at, result DESC), '') FROM operator_recovery_journal WHERE operation_id = $1`, id).Scan(&results); err != nil {
				t.Fatalf("read journal history: %v", err)
			}
			return results
		}
		admit := func(id uuid.UUID, operation application.Operation, attemptID *string, at time.Time, rule application.AdmissionRule) (application.RecoveryOperationEvidence, error) {
			t.Helper()
			record := application.RecoveryAdmissionRecord{OperationID: id, Operation: operation, AttemptID: attemptID, StartedAt: at}
			if operation == application.OperationBackupCreate {
				candidate := uuid.New()
				record.BackupSetID = &candidate
			}
			return repository.AppendAdmission(ctx, record, rule)
		}
		failed := func(id uuid.UUID, operation application.Operation, attemptID *string, at time.Time) application.RecoveryCompletionRecord {
			code, reason := "recovery_failed", "invariant_check_failed"
			return application.RecoveryCompletionRecord{OperationID: id, Operation: operation, AttemptID: attemptID, StartedAt: at, CompletedAt: at.Add(time.Minute), Result: application.ResultFailed, ArtifactCounts: []application.ArtifactCount{}, ErrorCode: &code, ErrorReason: &reason}
		}
		at := startedAt.Add(time.Hour)

		// A completed backup_create identity is refused with its terminal
		// record, which the caller replays from, and no candidate is added.
		prior, err := admit(operationID, application.OperationBackupCreate, nil, at, application.AdmitUnused)
		if !errors.Is(err, application.ErrOperationIdentityUsed) || prior.Completion == nil || prior.Completion.Result != application.ResultSucceeded {
			t.Fatalf("admission of a completed backup_create: %#v %v", prior, err)
		}
		var candidates int
		if err := db.QueryRow(ctx, `SELECT count(*) FROM recovery_backup_candidates`).Scan(&candidates); err != nil || candidates != 1 {
			t.Fatalf("refused admission left %d candidates: %v", candidates, err)
		}

		// An unused identity is admitted once. A start-only record refuses the
		// next admission. An unknown rule admits nothing.
		pruneID := uuid.MustParse("00000000-0000-0000-0000-000000004290")
		if prior, err := admit(pruneID, application.OperationBackupPrune, nil, at, application.AdmitUnused); err != nil || prior.Exists() {
			t.Fatalf("first admission: %#v %v", prior, err)
		}
		if prior, err := admit(pruneID, application.OperationBackupPrune, nil, at.Add(time.Second), application.AdmitUnused); !errors.Is(err, application.ErrOperationIdentityUsed) || !prior.Admitted || prior.Completion != nil {
			t.Fatalf("second admission of an unused-only identity: %#v %v", prior, err)
		}
		if _, err := admit(uuid.MustParse("00000000-0000-0000-0000-000000004291"), application.OperationBackupPrune, nil, at, application.AdmissionRule(0)); err == nil {
			t.Fatal("an unknown rule admitted an identity")
		}
		if got := history(uuid.MustParse("00000000-0000-0000-0000-000000004291")); got != "" {
			t.Fatalf("refused admission wrote %q", got)
		}

		// The ID answers for no other operation: no lookup, admission or
		// terminal record under another operation, and nothing is written.
		if _, err := admit(pruneID, application.OperationBackupExportLatest, nil, at, application.AdmitUnused); !errors.Is(err, application.ErrOperationIdentityMismatch) {
			t.Fatalf("admission under another operation: %v", err)
		}
		if err := repository.AppendCompletion(ctx, failed(pruneID, application.OperationBackupExportLatest, nil, at)); !errors.Is(err, application.ErrOperationIdentityMismatch) {
			t.Fatalf("terminal record under another operation: %v", err)
		}
		if got := history(pruneID); got != "backup_prune:started" {
			t.Fatalf("history after refusals %q", got)
		}

		// An interrupted restore may be admitted again. Its terminal record
		// ends that, and the identity holds exactly one.
		restoreID := uuid.MustParse("00000000-0000-0000-0000-000000004292")
		for pass, wantAdmitted := range []bool{false, true} {
			prior, err := admit(restoreID, application.OperationRestoreLatest, nil, at.Add(time.Duration(pass)*time.Second), application.AdmitUncompleted)
			if err != nil || prior.Admitted != wantAdmitted || prior.Completion != nil {
				t.Fatalf("restore admission %d: %#v %v", pass+1, prior, err)
			}
		}
		if err := repository.AppendCompletion(ctx, failed(restoreID, application.OperationRestoreLatest, nil, at.Add(time.Minute))); err != nil {
			t.Fatalf("append the restore's terminal record: %v", err)
		}
		if err := repository.AppendCompletion(ctx, failed(restoreID, application.OperationRestoreLatest, nil, at.Add(2*time.Minute))); !errors.Is(err, application.ErrOperationIdentityUsed) {
			t.Fatalf("second terminal record: %v", err)
		}
		if prior, err := admit(restoreID, application.OperationRestoreLatest, nil, at.Add(time.Hour), application.AdmitUncompleted); !errors.Is(err, application.ErrOperationIdentityUsed) || prior.Completion == nil {
			t.Fatalf("admission of a completed restore: %#v %v", prior, err)
		}
		if got := history(restoreID); got != "restore_latest:started,restore_latest:started,restore_latest:failed" {
			t.Fatalf("restore history %q", got)
		}
		var summaries int
		if err := db.QueryRow(ctx, `SELECT count(*) FROM deployment_admin_audit_events WHERE request_id = $1`, restoreID.String()).Scan(&summaries); err != nil || summaries != 1 {
			t.Fatalf("restore holds %d audit summaries: %v", summaries, err)
		}

		// Under one due operation ID each attempt is its own identity, and so
		// is the run that found nothing due. Each holds one terminal record.
		if prior, err := admit(dueID, application.OperationRestoreVerifyDue, nil, at, application.AdmitUnused); err != nil || prior.Exists() {
			t.Fatalf("no-due admission beside an attempt: %#v %v", prior, err)
		}
		if _, err := admit(dueID, application.OperationRestoreVerifyDue, nil, at.Add(time.Second), application.AdmitUnused); !errors.Is(err, application.ErrOperationIdentityUsed) {
			t.Fatalf("second no-due admission: %v", err)
		}
		noOp := application.RecoveryCompletionRecord{OperationID: dueID, Operation: application.OperationRestoreVerifyDue, StartedAt: at, CompletedAt: at.Add(time.Minute), Result: application.ResultNoOp, ArtifactCounts: []application.ArtifactCount{}}
		if err := repository.AppendCompletion(ctx, noOp); err != nil {
			t.Fatalf("append the no-due terminal record: %v", err)
		}
		if err := repository.AppendCompletion(ctx, noOp); !errors.Is(err, application.ErrOperationIdentityUsed) {
			t.Fatalf("second no-due terminal record: %v", err)
		}
		if err := repository.AppendCompletion(ctx, failed(dueID, application.OperationRestoreVerifyDue, &attempt, startedAt)); err != nil {
			t.Fatalf("append the attempt's terminal record: %v", err)
		}
		if err := repository.AppendCompletion(ctx, failed(dueID, application.OperationRestoreVerifyDue, &attempt, startedAt)); !errors.Is(err, application.ErrOperationIdentityUsed) {
			t.Fatalf("second terminal record of the attempt: %v", err)
		}
	})

}

func TestRecoveryTerminalEvidenceRollsBackJournalWhenAuditFails_Integration(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "recovery-evidence-atomic")
	ctx := context.Background()
	key, err := recovery.ParseRecoveryEncryptionKey(recoveryEvidenceTestKey)
	if err != nil {
		t.Fatalf("parse recovery key: %v", err)
	}
	repository, err := NewRecoveryEvidenceRepository(db, func() (recovery.RecoveryEncryptionKey, error) {
		return key, nil
	})
	if err != nil {
		t.Fatalf("construct recovery evidence repository: %v", err)
	}
	if _, err := db.Exec(ctx, `
CREATE OR REPLACE FUNCTION fail_recovery_audit_insert()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'injected recovery audit failure';
END;
$$;
CREATE TRIGGER fail_recovery_audit_insert
BEFORE INSERT ON deployment_admin_audit_events
FOR EACH ROW EXECUTE FUNCTION fail_recovery_audit_insert();
`); err != nil {
		t.Fatalf("install recovery audit failure injection: %v", err)
	}

	operationID := uuid.MustParse("00000000-0000-0000-0000-000000004285")
	startedAt := time.Date(2026, 7, 29, 3, 0, 0, 0, time.UTC)
	errorCode := "restore_failed"
	errorReason := "invariant_check_failed"
	err = repository.AppendCompletion(ctx, application.RecoveryCompletionRecord{
		OperationID: operationID,
		Operation:   application.OperationRestoreLatest,
		StartedAt:   startedAt,
		CompletedAt: startedAt.Add(time.Minute),
		Result:      application.ResultStatus("failed"),
		ErrorCode:   &errorCode,
		ErrorReason: &errorReason,
	})
	if err == nil || !strings.Contains(err.Error(), "injected recovery audit failure") {
		t.Fatalf("terminal evidence failure got %v", err)
	}

	var journalCount int
	if err := db.QueryRow(ctx, `
SELECT count(*) FROM operator_recovery_journal WHERE operation_id = $1
`, operationID).Scan(&journalCount); err != nil {
		t.Fatalf("count rolled-back journal rows: %v", err)
	}
	if journalCount != 0 {
		t.Fatalf("terminal journal committed without audit: count=%d", journalCount)
	}
	var auditCount int
	if err := db.QueryRow(ctx, `
SELECT count(*) FROM deployment_admin_audit_events WHERE request_id = $1
`, operationID.String()).Scan(&auditCount); err != nil {
		t.Fatalf("count rolled-back audit rows: %v", err)
	}
	if auditCount != 0 {
		t.Fatalf("terminal audit committed despite failure: count=%d", auditCount)
	}

	// A portable restore's terminal record commits with the operator journal's
	// terminal record and the audit summary, or none of them commits.
	journal, err := NewPortableRestoreJournal(db, func() (recovery.RecoveryEncryptionKey, error) {
		return key, nil
	})
	if err != nil {
		t.Fatalf("construct portable restore journal: %v", err)
	}
	portableID := uuid.MustParse("00000000-0000-0000-0000-000000004286")
	seal := func(kind application.PortableRecordKind) recovery.OperatorRecoveryJournalEnvelope {
		t.Helper()
		sealed, err := recovery.EncryptOperatorRecoveryJournalPayload(key, uuid.NewString(),
			"cartulary.portable_restore_intent.v1:"+portableID.String()+":"+string(kind), []byte(`{"record":"`+string(kind)+`"}`))
		if err != nil {
			t.Fatalf("seal portable %s record: %v", kind, err)
		}
		return sealed
	}
	portableRecord := application.RecoveryCompletionRecord{
		OperationID: portableID,
		Operation:   application.OperationRestoreBundle,
		StartedAt:   startedAt,
		CompletedAt: startedAt.Add(time.Minute),
		Result:      application.ResultFailed,
		ErrorCode:   &errorCode,
		ErrorReason: &errorReason,
	}
	countPortable := func() (portable, journalRows, audit int) {
		t.Helper()
		if err := db.QueryRow(ctx, `SELECT
    (SELECT count(*) FROM recovery_portable_journal WHERE operation_id = $1 AND record_kind = 'completion'),
    (SELECT count(*) FROM operator_recovery_journal WHERE operation_id = $1),
    (SELECT count(*) FROM deployment_admin_audit_events WHERE request_id = $2)`, portableID, portableID.String()).Scan(&portable, &journalRows, &audit); err != nil {
			t.Fatalf("count portable terminal evidence: %v", err)
		}
		return portable, journalRows, audit
	}
	if _, err := journal.ReadRecord(ctx, portableID, application.PortableRecordCompletion); !errors.Is(err, application.ErrPortableRecordNotFound) {
		t.Fatalf("missing portable completion lookup: %v", err)
	}
	intent := seal(application.PortableRecordIntent)
	if err := journal.AppendIntent(ctx, portableID, intent); err != nil {
		t.Fatalf("append portable intent: %v", err)
	}
	if err := journal.AppendIntent(ctx, portableID, seal(application.PortableRecordIntent)); err == nil {
		t.Fatal("portable intent appended twice")
	}
	if stored, err := journal.ReadRecord(ctx, portableID, application.PortableRecordIntent); err != nil || !reflect.DeepEqual(stored, intent) {
		t.Fatalf("portable intent read back %+v, %v", stored, err)
	}
	completion := seal(application.PortableRecordCompletion)
	err = journal.AppendCompletion(ctx, completion, portableRecord)
	if err == nil || !strings.Contains(err.Error(), "injected recovery audit failure") {
		t.Fatalf("portable terminal evidence failure got %v", err)
	}
	if portable, journalRows, audit := countPortable(); portable+journalRows+audit != 0 {
		t.Fatalf("portable terminal evidence committed without audit: portable=%d journal=%d audit=%d", portable, journalRows, audit)
	}
	if _, err := db.Exec(ctx, `DROP TRIGGER fail_recovery_audit_insert ON deployment_admin_audit_events`); err != nil {
		t.Fatalf("remove recovery audit failure injection: %v", err)
	}
	if err := journal.AppendCompletion(ctx, completion, portableRecord); err != nil {
		t.Fatalf("append portable terminal evidence: %v", err)
	}
	if portable, journalRows, audit := countPortable(); portable != 1 || journalRows != 1 || audit != 1 {
		t.Fatalf("portable terminal evidence: portable=%d journal=%d audit=%d", portable, journalRows, audit)
	}
	if err := journal.AppendCompletion(ctx, seal(application.PortableRecordCompletion), portableRecord); err == nil {
		t.Fatal("portable terminal record appended twice")
	}
	if portable, journalRows, audit := countPortable(); portable != 1 || journalRows != 1 || audit != 1 {
		t.Fatalf("rejected duplicate changed portable terminal evidence: portable=%d journal=%d audit=%d", portable, journalRows, audit)
	}
	if stored, err := journal.ReadRecord(ctx, portableID, application.PortableRecordCompletion); err != nil || !reflect.DeepEqual(stored, completion) {
		t.Fatalf("portable completion read back %+v, %v", stored, err)
	}
	other := portableRecord
	other.Operation = application.OperationRestoreLatest
	if err := journal.AppendCompletion(ctx, completion, other); err == nil {
		t.Fatal("portable journal recorded a terminal record for another operation")
	}
}

func TestRecoveryCompletionRecordsCloseEveryOperationAndFailureTiming_Unit(t *testing.T) {
	startedAt := time.Date(2026, 7, 29, 4, 0, 0, 0, time.UTC)
	completedAt := startedAt.Add(time.Minute)
	backupSetID := uuid.MustParse("00000000-0000-0000-0000-000000000429")
	consistencyPointAt := startedAt.Add(-time.Hour)
	generation := recovery.RestoreGenerationEvidence{
		TargetGenerationID:         uuid.MustParse("00000000-0000-0000-0000-000000005001"),
		RecoveryStateCatalogSHA256: strings.Repeat("5", 64),
		CodecRegistrySHA256:        strings.Repeat("6", 64),
	}
	bindings := recovery.TargetBindingDigests{
		DatabaseSHA256:             strings.Repeat("1", 64),
		ObjectStoreSHA256:          strings.Repeat("2", 64),
		ReferencePackStorageSHA256: strings.Repeat("3", 64),
		ExportOutputsSHA256:        strings.Repeat("4", 64),
	}
	errorCode := "verification_failed"
	errorReason := "invariant_check_failed"
	tests := []struct {
		name      string
		operation application.Operation
		result    application.ResultStatus
		late      bool
		attempt   bool
		admitted  bool
	}{
		{"backup success", application.OperationBackupCreate, application.ResultSucceeded, true, false, false},
		{"backup early failure", application.OperationBackupCreate, application.ResultFailed, false, false, false},
		{"backup late failure", application.OperationBackupCreate, application.ResultFailed, true, false, false},
		{"prune no op", application.OperationBackupPrune, application.ResultNoOp, true, false, false},
		{"prune success", application.OperationBackupPrune, application.ResultSucceeded, true, false, false},
		{"prune early failure", application.OperationBackupPrune, application.ResultFailed, false, false, false},
		{"prune late failure", application.OperationBackupPrune, application.ResultFailed, true, false, false},
		{"export success", application.OperationBackupExportLatest, application.ResultSucceeded, true, false, false},
		{"export early failure", application.OperationBackupExportLatest, application.ResultFailed, false, false, false},
		{"export late failure", application.OperationBackupExportLatest, application.ResultFailed, true, false, false},
		{"bundle restore success", application.OperationRestoreBundle, application.ResultSucceeded, true, false, true},
		{"bundle restore early failure", application.OperationRestoreBundle, application.ResultFailed, false, false, false},
		{"bundle restore late failure", application.OperationRestoreBundle, application.ResultFailed, true, false, false},
		{"restore success", application.OperationRestoreLatest, application.ResultSucceeded, true, false, true},
		{"restore early failure", application.OperationRestoreLatest, application.ResultFailed, false, false, false},
		{"restore late failure", application.OperationRestoreLatest, application.ResultFailed, true, false, false},
		{"verify latest success", application.OperationRestoreVerifyLatest, application.ResultSucceeded, true, false, true},
		{"verify latest early failure", application.OperationRestoreVerifyLatest, application.ResultFailed, false, false, false},
		{"verify latest late failure", application.OperationRestoreVerifyLatest, application.ResultFailed, true, false, false},
		{"verify due success", application.OperationRestoreVerifyDue, application.ResultSucceeded, true, false, false},
		{"verify due no op", application.OperationRestoreVerifyDue, application.ResultNoOp, false, false, false},
		{"verify due early failure", application.OperationRestoreVerifyDue, application.ResultFailed, false, false, false},
		{"verify due late failure", application.OperationRestoreVerifyDue, application.ResultFailed, true, false, false},
		{"verify due attempt success", application.OperationRestoreVerifyDue, application.ResultSucceeded, true, true, true},
		{"verify due attempt early failure", application.OperationRestoreVerifyDue, application.ResultFailed, false, true, false},
		{"verify due admitted attempt failure", application.OperationRestoreVerifyDue, application.ResultFailed, true, true, true},
	}

	for index, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			record := application.RecoveryCompletionRecord{
				OperationID: uuid.MustParse("00000000-0000-0000-0000-" + leftPadDecimal(index+5000, 12)),
				Operation:   test.operation,
				StartedAt:   startedAt,
				CompletedAt: completedAt,
				Result:      test.result,
			}
			if test.result == application.ResultFailed {
				record.ErrorCode = &errorCode
				record.ErrorReason = &errorReason
			}
			if test.late {
				record.BackupSetID = &backupSetID
				record.ConsistencyPointAt = &consistencyPointAt
				record.ArtifactCounts = []application.ArtifactCount{{Kind: "restore_verification", Count: 1}}
			}
			if test.attempt {
				attemptID := "00000000-0000-0000-0000-000000005002"
				record.AttemptID = &attemptID
			}
			if test.admitted {
				record.RestoreGeneration = &generation
				record.TargetBindings = &bindings
			}
			if test.admitted && test.result == application.ResultSucceeded {
				for _, omitted := range []string{"generation", "bindings", "both"} {
					incomplete := record
					if omitted != "bindings" {
						incomplete.RestoreGeneration = nil
					}
					if omitted != "generation" {
						incomplete.TargetBindings = nil
					}
					if _, err := application.NormalizeCompletionRecord(incomplete); err == nil {
						t.Fatalf("successful target completion accepted missing %s", omitted)
					}
				}
			}
			normalized, err := application.NormalizeCompletionRecord(record)
			if err != nil {
				t.Fatalf("normalize completion record: %v", err)
			}
			body, err := application.EncodeRecoveryCompletion(normalized)
			if err != nil {
				t.Fatalf("encode completion payload: %v", err)
			}
			for _, forbidden := range []string{"dsn", "endpoint", "bucket", "object_key", "recovery_key", "secret", "incident_content"} {
				if bytes.Contains(body, []byte(forbidden)) {
					t.Fatalf("typed completion payload exposed forbidden field %q: %s", forbidden, body)
				}
			}
			var decoded map[string]any
			if err := json.Unmarshal(body, &decoded); err != nil {
				t.Fatalf("decode completion payload: %v", err)
			}
			if _, exists := decoded["graph_projection_completion"]; exists {
				t.Fatal("retired Graph completion field entered the current journal")
			}
			current, err := application.DecodeRecoveryCompletion(body)
			if err != nil {
				t.Fatalf("current typed journal rejected completion: %v", err)
			}
			if (current.RestoreGeneration != nil) != test.admitted || (current.TargetBindings != nil) != test.admitted {
				t.Fatalf("completion lost current identity or proof presence: %#v", current)
			}
			if test.admitted && (*current.RestoreGeneration != generation || *current.TargetBindings != bindings) {
				t.Fatal("completion changed the admitted generation or target bindings")
			}
		})
	}

	if _, err := application.NormalizeCompletionRecord(application.RecoveryCompletionRecord{
		OperationID: uuid.MustParse("00000000-0000-0000-0000-000000009998"),
		Operation:   application.OperationBackupInspectLatest,
		StartedAt:   startedAt,
		CompletedAt: completedAt,
		Result:      application.ResultSucceeded,
	}); err == nil {
		t.Fatal("read-only inspection accepted a mutating completion record")
	}
	_, err := application.NormalizeCompletionRecord(application.RecoveryCompletionRecord{
		OperationID: uuid.MustParse("00000000-0000-0000-0000-000000009999"),
		Operation:   application.OperationBackupCreate,
		StartedAt:   startedAt,
		CompletedAt: completedAt,
		Result:      application.ResultNoOp,
	})
	if err == nil {
		t.Fatal("backup no-op completion must be rejected")
	}
}

func sortedJSONKeys(value map[string]any) []string {
	keys := make([]string, 0, len(value))
	for key := range value {
		keys = append(keys, key)
	}
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	return keys
}

func leftPadDecimal(value int, width int) string {
	rendered := fmt.Sprintf("%d", value)
	return strings.Repeat("0", width-len(rendered)) + rendered
}
