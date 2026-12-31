package operatortest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport/streamtest"
	"github.com/JochiRaider/cartulary/internal/testutil/recoverytest"
	"github.com/JochiRaider/cartulary/internal/testutil/referencetest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/JochiRaider/cartulary/internal/app/configassembly"
	"github.com/JochiRaider/cartulary/internal/app/extensionassembly"
	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/app/referenceassembly"
	collabprotocol "github.com/JochiRaider/cartulary/internal/modules/collaboration/protocol"
	"github.com/JochiRaider/cartulary/internal/modules/evidence/blobref"
	"github.com/JochiRaider/cartulary/internal/modules/evidence/testsupport/blobfixture"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/application"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/platform/processlease"
	collabtestprotocol "github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport/protocoltest"
	"github.com/JochiRaider/cartulary/internal/testutil/configtest"
	"github.com/JochiRaider/cartulary/internal/testutil/fixtures"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/JochiRaider/cartulary/internal/testutil/s3test"
	"github.com/JochiRaider/cartulary/internal/testutil/testfailure"
)

const (
	operatorObjectStoreInitResultSchemaID      = "cartulary.operator.object_store_init_result.v1"
	operatorCollaborationRequeueResultSchemaID = "cartulary.operator.collaboration_requeue_result.v2"
	operatorRecoveryResultSchemaID             = "cartulary.operator_recovery_result.v2"
	operatorRecoveryProgressSchemaID           = "cartulary.operator_recovery_progress.v2"
)

type operatorObjectStoreInitResult struct {
	SchemaID      string `json:"schema_id"`
	Result        string `json:"result"`
	Created       bool   `json:"created"`
	AlreadyExists bool   `json:"already_exists"`
}

type operatorCollaborationRequeueResult struct {
	SchemaID            string                             `json:"schema_id"`
	OperationID         string                             `json:"operation_id"`
	Operation           string                             `json:"operation"`
	Result              string                             `json:"result"`
	StartedAt           string                             `json:"started_at"`
	CompletedAt         string                             `json:"completed_at"`
	IncidentID          *string                            `json:"incident_id"`
	RequeuedIntentCount *int                               `json:"requeued_intent_count"`
	Error               *operatorCollaborationRequeueError `json:"error"`
}

type operatorCollaborationRequeueError struct {
	Code       string `json:"code"`
	ReasonCode string `json:"reason_code"`
	Message    string `json:"message"`
}

type operatorRecoveryResult struct {
	SchemaID           string                        `json:"schema_id"`
	OperationID        string                        `json:"operation_id"`
	Operation          string                        `json:"operation"`
	Result             string                        `json:"result"`
	StartedAt          time.Time                     `json:"started_at"`
	CompletedAt        time.Time                     `json:"completed_at"`
	BackupSetID        *string                       `json:"backup_set_id"`
	ConsistencyPointAt *time.Time                    `json:"consistency_point_at"`
	ArtifactRefs       []operatorRecoveryArtifactRef `json:"artifact_refs"`
	Error              *operatorRecoveryError        `json:"error"`
}

type operatorRecoveryArtifactRef struct {
	Kind        string  `json:"kind"`
	SchemaID    string  `json:"schema_id"`
	RefID       string  `json:"ref_id"`
	BackupSetID *string `json:"backup_set_id"`
}

type operatorRecoveryError struct {
	Code       string `json:"code"`
	ReasonCode string `json:"reason_code"`
	Message    string `json:"message"`
}

func TestMVPObjectStoreInitOperatorTransport(t *testing.T) {
	s3Harness := s3test.Start(t)
	bucket := fmt.Sprintf("mvp-object-store-init-transport-%d", time.Now().UnixNano())
	t.Cleanup(func() {
		if err := s3Harness.CleanupBucket(context.Background(), bucket); err != nil {
			testfailure.CleanupFailure(t, "s3test", "object_store", "delete", err)
		}
	})

	testDB := pgtest.Start(t).PrepareIsolatedDatabaseT(t, "object_store_admission")
	configFixture := operatorManagedS3Config(t, testDB.DSN, "object_primary", postgres.PurposeRecovery)
	env := mergeOperatorEnv(operatorRecoveryEnv(), s3Harness.EnvForServiceRef("object_primary", bucket))
	operatorBin := injectedOperatorBinary(t)
	stdout, stderr, exitCode := runOperatorBinary(t, operatorBin, env, "object-store", "init", "-config", configFixture.path)
	if exitCode != 0 {
		t.Fatalf("object-store init failed: exit=%d stdout=%s stderr=%s", exitCode, stdout, stderr)
	}
	payload := decodeOperatorWireJSON[operatorObjectStoreInitResult](t, stdout)
	if payload.SchemaID != operatorObjectStoreInitResultSchemaID || payload.Result != "created" || !payload.Created || payload.AlreadyExists {
		t.Fatalf("unexpected object-store init payload: %#v", payload)
	}
	if strings.Count(stdout, "\n") != 1 || stderr != "" {
		t.Fatalf("object-store init transport must emit one JSON object plus LF and empty stderr: stdout=%q stderr=%q", stdout, stderr)
	}
	if strings.Contains(stdout, bucket) || strings.Contains(stdout, s3Harness.Endpoint) || strings.Contains(stderr, bucket) || strings.Contains(stderr, s3Harness.Endpoint) {
		t.Fatalf("object-store init exposed storage details: stdout=%s stderr=%s", stdout, stderr)
	}
}

func TestMVPObjectStoreInitOperatorCreatesConfiguredBucket(t *testing.T) {
	ctx := context.Background()
	s3Harness := s3test.Start(t)
	bucket := fmt.Sprintf("mvp-object-store-init-%d", time.Now().UnixNano())
	defer func() {
		if err := s3Harness.CleanupBucket(context.Background(), bucket); err != nil {
			t.Logf("cleanup bucket: %v", err)
		}
	}()

	testDB := pgtest.Start(t).PrepareIsolatedDatabaseT(t, "object_store_admission")
	configFixture := operatorManagedS3Config(t, testDB.DSN, "object_primary", postgres.PurposeRecovery)
	cfg := loadOperatorConfig(t, configFixture.path)
	env := mergeOperatorEnv(operatorRecoveryEnv(), s3Harness.EnvForServiceRef("object_primary", bucket))
	if _, err := storesupport.OpenObjectStore(ctx, cfg, env); err == nil {
		t.Fatal("expected object-store setup to fail while configured bucket is missing")
	} else {
		adapterErr, ok := objectstore.AsAdapterError(err)
		if !ok || adapterErr.Reason != objectstore.ReasonBucketMissing {
			t.Fatalf("unexpected pre-init object-store error: %#v %v", adapterErr, err)
		}
	}

	operatorBin := injectedOperatorBinary(t)
	stdout, stderr, exitCode := runOperatorBinary(t, operatorBin, env, "object-store", "init", "-config", configFixture.path)
	if exitCode != 0 {
		t.Fatalf("object-store init failed: exit=%d stdout=%s stderr=%s", exitCode, stdout, stderr)
	}

	store, err := storesupport.OpenObjectStore(ctx, cfg, env)
	if err != nil {
		t.Fatalf("object-store setup failed after init: %v", err)
	}
	_ = store.Close()
}

func TestOperatorCollaborationRequeueV2_Process(t *testing.T) {
	ctx := context.Background()
	postgresHarness := pgtest.Start(t)
	testDB := postgresHarness.PrepareIsolatedDatabaseT(t, "operator-collaboration-requeue-v2")
	configFixture := operatorExplicitConfig(t, testDB.DSN, postgres.PurposeRuntime)
	actorID := seedOperatorUser(t, testDB.DSN, "operator-collaboration-requeue@example.test", true, true)
	incidentID := uuid.New()
	seededAt := time.Now().UTC().Add(-time.Minute)
	db, err := sql.Open("pgx", testDB.DSN)
	if err != nil {
		t.Fatalf("open collaboration operator database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.ExecContext(ctx, `
INSERT INTO incidents (
    id, incident_key, incident_key_canonical, title, status,
    created_by_user_id, updated_by_user_id, created_at, updated_at
) VALUES ($1, $2, $2, 'Operator collaboration requeue', 'active', $3, $3, $4, $4)
`, incidentID, "operator-collaboration-"+incidentID.String(), actorID, seededAt); err != nil {
		t.Fatalf("insert collaboration operator incident: %v", err)
	}
	intentPayload := collabtestprotocol.RawPayload(t,
		collabtestprotocol.NewIncidentJobProgressPayload(
			"operator-collaboration-requeue",
			incidentID,
			collabprotocol.JobStatusQueued,
			collabprotocol.JobProgress{Completed: 0},
			seededAt,
		),
	)
	streamtest.InsertQuarantinedIntent(t, db, streamtest.ExhaustedIntent{
		IntentKey: "job_progress:operator-collaboration-requeue", IncidentID: incidentID, EventFamily: "job_progress",
		Payload: intentPayload, SourceIdentity: "job:operator-collaboration-requeue", Attempts: 12, At: seededAt,
	})

	operatorBin := injectedOperatorBinary(t)
	stdout, stderr, exitCode := runOperatorBinary(
		t,
		operatorBin,
		operatorRecoveryEnv(),
		"collaboration",
		"requeue",
		"--incident-id",
		incidentID.String(),
		"--config",
		configFixture.path,
		"--timeout-seconds",
		"30",
	)
	if exitCode != 0 || stderr != "" || strings.Count(stdout, "\n") != 1 {
		t.Fatalf("collaboration requeue process failed: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	payload := decodeOperatorWireJSON[operatorCollaborationRequeueResult](t, stdout)
	if payload.SchemaID != operatorCollaborationRequeueResultSchemaID || payload.Result != "succeeded" || payload.IncidentID == nil || *payload.IncidentID != incidentID.String() || payload.RequeuedIntentCount == nil || *payload.RequeuedIntentCount != 1 || payload.Error != nil {
		t.Fatalf("unexpected collaboration requeue process payload: %#v", payload)
	}
	var (
		quarantinedAt    *time.Time
		attemptCount     int
		lastErrorCode    *string
		dispatchState    string
		payloadPreserved bool
		journalCount     int
		journalOperation string
	)
	if err := db.QueryRowContext(ctx, `
SELECT cursor.quarantined_at,
       intent.attempt_count,
	   intent.last_error_code,
	   intent.dispatch_state,
	   intent.canonical_payload = $2::jsonb,
       (
           SELECT count(*)
             FROM deployment_admin_audit_events AS audit
            WHERE audit.incident_id = cursor.incident_id
              AND audit.event_source = 'operator'
              AND audit.event_kind = 'collaboration_incident_requeued'
	   ),
	   (
	       SELECT client_txn_id
	         FROM deployment_admin_audit_events AS audit
	        WHERE audit.incident_id = cursor.incident_id
	          AND audit.event_source = 'operator'
	          AND audit.event_kind = 'collaboration_incident_requeued'
	   )
  FROM collaboration_incident_stream_cursors AS cursor
  JOIN collaboration_event_intents AS intent
    ON intent.incident_id = cursor.incident_id
 WHERE cursor.incident_id = $1
`, incidentID, intentPayload).Scan(&quarantinedAt, &attemptCount, &lastErrorCode, &dispatchState, &payloadPreserved, &journalCount, &journalOperation); err != nil {
		t.Fatalf("load collaboration requeue process state: %v", err)
	}
	if quarantinedAt != nil || attemptCount != 0 || lastErrorCode != nil || dispatchState != "pending" ||
		!payloadPreserved || journalCount != 1 || journalOperation != payload.OperationID {
		t.Fatalf("unexpected collaboration requeue process state: quarantine=%v attempt=%d last_error=%v dispatch=%q journal=%d operation=%q", quarantinedAt, attemptCount, lastErrorCode, dispatchState, journalCount, journalOperation)
	}
}

func TestCanonicalOperatorBackupInspectLatest_Process(t *testing.T) {
	ctx := context.Background()
	postgresHarness := pgtest.Start(t)
	sourceDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-e-10-01-canonical-inspect")
	sourceConfig := operatorExplicitConfig(t, sourceDB.DSN, postgres.PurposeRecovery)
	sourcePool := mustOpenOperatorPool(t, sourceDB.DSN)
	backupStorage := newOperatorEncryptedBackupStorage(t, sourceConfig.backupRoot)
	backupSetID := uuid.MustParse("00000000-0000-0000-0000-000000102501")
	seedOperatorRecoveryBackupSet(t, ctx, sourcePool, sourceConfig, backupStorage, backupSetID, time.Now().UTC().Add(-time.Minute), "backup_restore-canonical-inspect")

	operatorBin := injectedOperatorBinary(t)
	stdout, stderr, exitCode := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"backup", "inspect", "latest",
		"--source-config-file", sourceConfig.path,
		"--progress", "jsonl",
	)
	if exitCode != 0 {
		t.Fatalf("canonical backup inspect failed: exit=%d stdout=%s stderr=%s", exitCode, stdout, stderr)
	}
	payload := decodeOperatorRecoveryResult(t, stdout)
	requireOperatorRecoverySuccess(t, payload, "backup_inspect_latest", backupSetID.String())
	requireOperatorRecoveryArtifactKind(t, payload, "backup_attestation", "cartulary.backup_attestation.v1", 1)
	requireOperatorRecoveryProgress(t, stderr, payload.OperationID, []string{"preflight", "catalog_select", "artifact_validate", "finalize"})
	requireOperatorRecoverySafeOutput(t, stdout, stderr, sourceDB.DSN, sourceConfig.path, sourceConfig.objectRoot, sourceConfig.backupRoot, operatorRecoveryMasterKey)

	noProgressStdout, noProgressStderr, noProgressExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"backup", "inspect", "latest",
		"--source-config-file", sourceConfig.path,
	)
	if noProgressExit != 0 {
		t.Fatalf("canonical backup inspect without progress failed: exit=%d stdout=%s stderr=%s", noProgressExit, noProgressStdout, noProgressStderr)
	}
	if noProgressStderr != "" {
		t.Fatalf("backup inspect without progress emitted stderr: %s", noProgressStderr)
	}
	noProgressPayload := decodeOperatorRecoveryResult(t, noProgressStdout)
	requireOperatorRecoverySuccess(t, noProgressPayload, "backup_inspect_latest", backupSetID.String())

	// Progress goes to standard error. A reader that goes away must not end
	// the operation: the result is still written and the exit code still
	// reports it.
	closedStdout, closedState, closedExit := runOperatorBinaryWithClosedProgressReader(t, operatorBin, operatorRecoveryEnv(),
		"backup", "inspect", "latest",
		"--source-config-file", sourceConfig.path,
		"--progress", "jsonl",
	)
	if closedExit != 0 {
		t.Fatalf("backup inspect with a closed progress reader failed: exit=%d state=%q stdout=%s", closedExit, closedState, closedStdout)
	}
	closedPayload := decodeOperatorRecoveryResult(t, closedStdout)
	requireOperatorRecoverySuccess(t, closedPayload, "backup_inspect_latest", backupSetID.String())

	invalidStdout, invalidStderr, invalidExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"backup", "inspect", "latest",
		"--source-config-file", sourceConfig.path,
		"--deployment-admin-email", "backup_restore-admin@example.test",
	)
	requireOperatorRecoveryFailure(t, invalidStdout, invalidStderr, invalidExit, "backup_inspect_latest", 2, "invalid_operator_request", "invalid_flag_value")
}

func TestCanonicalOperatorBackupCreate_Process(t *testing.T) {
	ctx := context.Background()
	postgresHarness := pgtest.Start(t)
	sourceDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-e-10-01-canonical-create")
	s3Harness := s3test.Start(t)
	bucket := fmt.Sprintf("backup-restore-canonical-create-%d", time.Now().UnixNano())
	if err := s3Harness.CreateBucket(ctx, bucket); err != nil {
		t.Fatalf("create backup create bucket: %v", err)
	}
	t.Cleanup(func() {
		if err := s3Harness.CleanupBucket(context.Background(), bucket); err != nil {
			t.Logf("cleanup bucket: %v", err)
		}
	})

	sourceConfig := operatorManagedS3Config(t, sourceDB.DSN, "backup-create", postgres.PurposeRecovery)
	actorID := seedOperatorUser(t, sourceDB.DSN, "backup_restore-e-10-01-canonical-create@example.test", true, true)
	blob := seedOperatorObjectBlob(t, sourceDB.DSN, actorID, []byte("backup_restore canonical backup create object proof"))
	if _, err := s3Harness.RoundTrip(ctx, bucket, blob.storageKey, blob.body); err != nil {
		t.Fatalf("write source object for canonical backup create: %v", err)
	}

	env := mergeOperatorEnv(operatorRecoveryEnv(), s3Harness.EnvForServiceRef("backup-create", bucket))
	operatorBin := injectedOperatorBinary(t)
	stdout, stderr, exitCode := runOperatorBinary(t, operatorBin, env,
		"backup", "create",
		"--source-config-file", sourceConfig.path,
		"--progress", "jsonl",
	)
	if exitCode != 0 {
		t.Fatalf("canonical backup create failed: exit=%d stdout=%s stderr=%s", exitCode, stdout, stderr)
	}
	payload := decodeOperatorRecoveryResult(t, stdout)
	requireOperatorRecoverySuccess(t, payload, "backup_create", "")
	if payload.BackupSetID == nil {
		t.Fatalf("backup create result missing backup_set_id: %#v", payload)
	}
	requireOperatorRecoveryArtifactKind(t, payload, "backup_attestation", "cartulary.backup_attestation.v1", 1)
	requireOperatorRecoveryProgress(t, stderr, payload.OperationID, []string{"preflight", "postgres_backup", "object_backup", "attestation_write", "journal_write", "finalize"})
	requireOperatorRecoverySafeOutput(t, stdout, stderr, bucket, s3Harness.Endpoint, blob.storageKey, blob.storageRef, sourceDB.DSN, sourceConfig.path, operatorRecoveryMasterKey)
	requireOperatorRecoveryJournalAndAudit(t, sourceDB.DSN, payload, "backup_create", "succeeded", bucket, s3Harness.Endpoint, blob.storageKey, blob.storageRef, sourceDB.DSN, sourceConfig.path, operatorRecoveryMasterKey)
	// The admission record names the candidate before any artifact is written
	// under it (Core 01 REQ-01-596 step 2).
	if admitted := operatorAdmissionBackupSetID(t, sourceDB.DSN, payload.OperationID, "backup_create"); admitted != *payload.BackupSetID {
		t.Fatalf("backup create admission recorded candidate %q want %s", admitted, *payload.BackupSetID)
	}

	rawArtifact := filepath.Join(
		sourceConfig.backupRoot,
		"backup_sets",
		*payload.BackupSetID,
		"objects",
		"evidence.blobs",
		blob.objectBlobID.String()+".envelope.json",
	)
	rawBody, err := os.ReadFile(rawArtifact)
	if err != nil {
		t.Fatalf("read raw encrypted backup artifact: %v", err)
	}
	for _, forbidden := range []string{string(blob.body), blob.storageKey, blob.storageRef, bucket, s3Harness.Endpoint} {
		if strings.Contains(string(rawBody), forbidden) {
			t.Fatalf("raw encrypted backup artifact contains forbidden plaintext %q: %s", forbidden, rawBody)
		}
	}

	outputDirectory := filepath.Join(t.TempDir(), "portable-backup")
	exportedStdout, exportedStderr, exportedExit := runOperatorBinary(t, operatorBin, env,
		"backup", "export", "latest", "--source-config-file", sourceConfig.path, "--output-directory", outputDirectory, "--progress", "jsonl")
	if exportedExit != 0 {
		t.Fatalf("export failed: %d %s %s", exportedExit, exportedStdout, exportedStderr)
	}
	exported := decodeOperatorRecoveryResult(t, exportedStdout)
	requireOperatorRecoverySuccess(t, exported, "backup_export_latest", *payload.BackupSetID)
	requireOperatorRecoveryArtifactKind(t, exported, "recovery_transfer", recovery.TransferManifestSchemaID, 1)
	requireOperatorRecoveryProgress(t, exportedStderr, exported.OperationID, []string{"preflight", "catalog_select", "artifact_validate", "transfer_copy", "journal_write", "finalize"})
	requireOperatorRecoveryJournalAndAudit(t, sourceDB.DSN, exported, "backup_export_latest", "succeeded", sourceDB.DSN, sourceConfig.path, outputDirectory, operatorRecoveryMasterKey)
	requireOperatorRecoverySafeOutput(t, exportedStdout, exportedStderr, sourceDB.DSN, sourceConfig.path, outputDirectory, operatorRecoveryMasterKey)
	occupiedStdout, occupiedStderr, occupiedExit := runOperatorBinary(t, operatorBin, env, "backup", "export", "latest", "--source-config-file", sourceConfig.path, "--output-directory", outputDirectory)
	requireOperatorRecoveryFailure(t, occupiedStdout, occupiedStderr, occupiedExit, "backup_export_latest", 4, "backup_export_failed", "transfer_publication_failed")
	if _, err := os.Stat(filepath.Join(outputDirectory, recovery.TransferManifestName)); err != nil {
		t.Fatal("occupied attempt damaged published export", err)
	}
	// A later export removes the stages of this deployment's earlier exports
	// beside its destination, and only those (G-41).
	exportParent := filepath.Dir(outputDirectory)
	occupiedPayload := decodeOperatorRecoveryResult(t, occupiedStdout)
	foreignStage := filepath.Join(exportParent, "transfer-stage-"+uuid.NewString())
	for _, stage := range []string{
		filepath.Join(exportParent, "transfer-stage-"+exported.OperationID),
		filepath.Join(exportParent, "transfer-stage-"+occupiedPayload.OperationID),
		foreignStage,
	} {
		if err := os.MkdirAll(filepath.Join(stage, "backup_sets"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(stage, "backup_sets", "part"), []byte("encrypted"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	secondStdout, secondStderr, secondExit := runOperatorBinary(t, operatorBin, env, "backup", "export", "latest", "--source-config-file", sourceConfig.path, "--output-directory", filepath.Join(exportParent, "second-export"))
	if secondExit != 0 {
		t.Fatalf("second export failed: %d %s %s", secondExit, secondStdout, secondStderr)
	}
	remaining, err := os.ReadDir(exportParent)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, entry := range remaining {
		names = append(names, entry.Name())
	}
	// os.ReadDir sorts by name.
	if want := []string{"portable-backup", "second-export", filepath.Base(foreignStage)}; !slices.Equal(names, want) {
		t.Fatalf("export parent after a later export got %v want %v", names, want)
	}

	// Prune keeps the newest intact set and removes only an unpublished
	// candidate that this database's register holds (Core 01 REQ-01-573 step
	// 3). A prefix the register does not hold, which a restored deployment
	// sharing this backup root would see for every source backup, is kept.
	if admitted := operatorAdmissionBackupSetID(t, sourceDB.DSN, payload.OperationID, "backup_create"); admitted == "" {
		t.Fatal("backup create admission recorded no candidate")
	}
	var registered int
	if err := mustOpenOperatorPool(t, sourceDB.DSN).QueryRow(ctx, `SELECT count(*) FROM recovery_backup_candidates WHERE backup_set_id = $1::uuid AND operation_id = $2::uuid`, *payload.BackupSetID, payload.OperationID).Scan(&registered); err != nil || registered != 1 {
		t.Fatalf("backup create did not register its candidate: %d %v", registered, err)
	}
	crashed := uuid.New()
	if _, err := mustOpenOperatorPool(t, sourceDB.DSN).Exec(ctx, `INSERT INTO recovery_backup_candidates (backup_set_id, operation_id, allocated_at) VALUES ($1, $2, now())`, crashed, uuid.New()); err != nil {
		t.Fatal(err)
	}
	foreign := uuid.New()
	// Under the published set, every restore-verification entry is a leftover
	// except the artifact a recorded run names: its run ID and its result
	// (Core 01 REQ-01-573 step 3 and REQ-01-578). The recorded run here
	// failed, so its pass artifact and an artifact under today's earlier key
	// go, as do an unrecorded run and a child that is no run ID. A set the
	// register does not hold keeps even an unrecorded run prefix.
	unrecordedRun, recordedRun, foreignRun := uuid.New(), uuid.New(), uuid.New()
	if _, err := mustOpenOperatorPool(t, sourceDB.DSN).Exec(ctx, `INSERT INTO restore_verification_runs
    (restore_verification_run_id, backup_set_id, started_at, completed_at, verification_state, verification_basis_sha256, failure_reason, failure_message)
VALUES ($1, $2::uuid, now() - interval '1 minute', now(), 'failed', repeat('a', 64), 'restore_verification_failed', 'restore verification failed')`, recordedRun, *payload.BackupSetID); err != nil {
		t.Fatal(err)
	}
	// verificationPart is a run's artifact under result, which is empty for
	// an artifact stored directly under the run prefix.
	verificationPart := func(backupSetID string, run string, result string) string {
		return filepath.Join("backup_sets", backupSetID, "restore_verifications", run, result, "restore_verification.json")
	}
	for _, part := range []string{
		filepath.Join("backup_sets", crashed.String(), "postgres", "part.ndjson"),
		filepath.Join("backup_sets", foreign.String(), "integrity_manifest.json"),
		filepath.Join("backup_sets", "not-a-backup-set", "part"),
		verificationPart(*payload.BackupSetID, unrecordedRun.String(), "fail"),
		verificationPart(*payload.BackupSetID, recordedRun.String(), "fail"),
		verificationPart(*payload.BackupSetID, recordedRun.String(), "pass"),
		verificationPart(*payload.BackupSetID, recordedRun.String(), ""),
		verificationPart(*payload.BackupSetID, "not-a-run", ""),
		verificationPart(foreign.String(), foreignRun.String(), "pass"),
	} {
		if err := os.MkdirAll(filepath.Join(sourceConfig.backupRoot, filepath.Dir(part)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(sourceConfig.backupRoot, part), []byte("encrypted"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// A prune that cannot take the operation lock removes nothing.
	pruneLock, err := mustOpenOperatorPool(t, sourceDB.DSN).Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pruneLock.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(401010)); err != nil {
		_ = pruneLock.Rollback(ctx)
		t.Fatal(err)
	}
	blockedStdout, blockedStderr, blockedExit := runOperatorBinary(t, operatorBin, env, "backup", "prune", "--source-config-file", sourceConfig.path)
	if err := pruneLock.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	requireOperatorRecoveryFailure(t, blockedStdout, blockedStderr, blockedExit, "backup_prune", 3, "recovery_operation_in_progress", "operation_lock_unavailable")
	if _, err := os.Stat(filepath.Join(sourceConfig.backupRoot, "backup_sets", crashed.String(), "postgres", "part.ndjson")); err != nil {
		t.Fatal("a prune without the operation lock removed a candidate", err)
	}
	if _, err := os.Stat(filepath.Join(sourceConfig.backupRoot, verificationPart(*payload.BackupSetID, unrecordedRun.String(), "fail"))); err != nil {
		t.Fatal("a prune without the operation lock removed a verification leftover", err)
	}
	prunedStdout, prunedStderr, prunedExit := runOperatorBinary(t, operatorBin, env, "backup", "prune", "--source-config-file", sourceConfig.path, "--progress", "jsonl")
	if prunedExit != 0 {
		t.Fatalf("backup prune failed: %d %s %s", prunedExit, prunedStdout, prunedStderr)
	}
	pruned := decodeOperatorRecoveryResult(t, prunedStdout)
	requireOperatorRecoverySuccess(t, pruned, "backup_prune", *payload.BackupSetID)
	requireOperatorRecoveryJournalAndAudit(t, sourceDB.DSN, pruned, "backup_prune", "succeeded", sourceDB.DSN, sourceConfig.path, operatorRecoveryMasterKey)
	requireOperatorRecoverySafeOutput(t, prunedStdout, prunedStderr, sourceDB.DSN, sourceConfig.path, sourceConfig.backupRoot, operatorRecoveryMasterKey)
	if _, err := os.Stat(filepath.Join(sourceConfig.backupRoot, "backup_sets", crashed.String())); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("prune kept an unpublished candidate of this database", err)
	}
	for name, gone := range map[string]string{
		"an unrecorded verification run":               filepath.Join("backup_sets", *payload.BackupSetID, "restore_verifications", unrecordedRun.String()),
		"a result the recorded run does not name":      filepath.Dir(verificationPart(*payload.BackupSetID, recordedRun.String(), "pass")),
		"an artifact stored under today's earlier key": verificationPart(*payload.BackupSetID, recordedRun.String(), ""),
		"a verification child that is not a run ID":    filepath.Join("backup_sets", *payload.BackupSetID, "restore_verifications", "not-a-run"),
	} {
		if _, err := os.Lstat(filepath.Join(sourceConfig.backupRoot, gone)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("prune kept %s of a set this database published: %v", name, err)
		}
	}
	for name, kept := range map[string]string{
		"the recorded run's evidence":                    verificationPart(*payload.BackupSetID, recordedRun.String(), "fail"),
		"a verification run of a set the register lacks": verificationPart(foreign.String(), foreignRun.String(), "pass"),
	} {
		if _, err := os.Stat(filepath.Join(sourceConfig.backupRoot, kept)); err != nil {
			t.Errorf("prune removed %s: %v", name, err)
		}
	}
	for _, kept := range []string{*payload.BackupSetID, foreign.String(), "not-a-backup-set"} {
		if _, err := os.Stat(filepath.Join(sourceConfig.backupRoot, "backup_sets", kept)); err != nil {
			t.Fatal("prune removed a prefix it does not own", kept, err)
		}
	}
	// One sweep removes five leftovers: the unpublished candidate's tree, the
	// unrecorded run's prefix, the recorded run's two artifacts that are not
	// its evidence, and the child that is no run ID.
	requireOperatorRecoveryProgress(t, prunedStderr, pruned.OperationID, []string{"preflight", "catalog_select", "artifact_validate", "artifact_sweep", "artifact_sweep", "artifact_sweep", "artifact_sweep", "artifact_sweep", "artifact_sweep", "backup_disposal", "journal_write", "finalize"})
	// With nothing left to remove, prune is a no-op naming the same set.
	againStdout, againStderr, againExit := runOperatorBinary(t, operatorBin, env, "backup", "prune", "--source-config-file", sourceConfig.path, "--progress", "jsonl")
	if againExit != 0 {
		t.Fatalf("second backup prune failed: %d %s %s", againExit, againStdout, againStderr)
	}
	again := decodeOperatorRecoveryResult(t, againStdout)
	if again.Operation != "backup_prune" || again.Result != "no_op" || again.Error != nil || again.BackupSetID == nil || *again.BackupSetID != *payload.BackupSetID || again.ConsistencyPointAt == nil {
		t.Fatalf("second backup prune did not identify the newest intact set: %#v", again)
	}
	requireOperatorRecoveryProgress(t, againStderr, again.OperationID, []string{"preflight", "catalog_select", "artifact_validate", "artifact_sweep", "backup_disposal", "journal_write", "finalize"})
	requireOperatorRecoveryJournalAndAudit(t, sourceDB.DSN, again, "backup_prune", "no_op", sourceDB.DSN, sourceConfig.path, operatorRecoveryMasterKey)
	requireOperationIdentityReuse(t, operatorBin, env, sourceDB.DSN, sourceConfig.path, payload, exported)

	backupStorage := newOperatorEncryptedBackupStorage(t, sourceConfig.backupRoot)
	stateCatalog, err := recoveryassembly.CurrentRecoveryStateCatalog()
	if err != nil {
		t.Fatalf("build recovery state catalog: %v", err)
	}
	selected, err := recovery.NewBackupCatalog(
		recovery.NewStore(mustOpenOperatorPool(t, sourceDB.DSN)),
		backupStorage,
		operatorExtensionBackupCatalog(t),
		stateCatalog,
		recoverytest.MigrationPosition(t),
	).RestoreCandidateBackup(ctx, time.Now().UTC().Add(time.Minute))
	if err != nil {
		t.Fatalf("created backup did not remain selectable and durable: %v", err)
	}
	reloaded := selected.BackupSet()
	if reloaded.BackupSetID.String() != *payload.BackupSetID || reloaded.VerificationState != recovery.VerificationUnverified {
		t.Fatalf("reloaded backup changed identity or verification state: %#v payload=%#v", reloaded, payload)
	}
	// backup_sets keys are bare logical refs, and each restore anchor names its
	// artifact's key in backup storage.
	if reloaded.IntegrityManifestKey != "backup_sets/"+*payload.BackupSetID+"/integrity_manifest.json" ||
		reloaded.PostgresRestoreAnchor != "backup-storage://"+reloaded.PostgresArtifactKey ||
		reloaded.ObjectStoreRestoreAnchor != "backup-storage://"+reloaded.ObjectStoreArtifactKey {
		t.Fatalf("new backup did not publish logical-ref keys and storage anchors: %#v", reloaded)
	}

	// Prune steps 4 and 5 (Core 01 REQ-01-573). Two more backups are created
	// and backdated past retained_until, below the newest intact set. One is
	// disposed of: its row, then its artifacts. For the other, a crash after
	// step 4 is simulated by deleting only its row; its candidate stays
	// registered, so step 3 of the same prune removes its artifacts. The
	// newest set is kept.
	prunePool := mustOpenOperatorPool(t, sourceDB.DSN)
	disposedID := createExpiredOperatorBackup(t, operatorBin, env, sourceConfig.path, prunePool, 40*24*time.Hour)
	crashedAfterRowDeleteID := createExpiredOperatorBackup(t, operatorBin, env, sourceConfig.path, prunePool, 39*24*time.Hour)
	if _, err := prunePool.Exec(ctx, `DELETE FROM backup_sets WHERE backup_set_id = $1`, crashedAfterRowDeleteID); err != nil {
		t.Fatal(err)
	}
	disposalStdout, disposalStderr, disposalExit := runOperatorBinary(t, operatorBin, env, "backup", "prune", "--source-config-file", sourceConfig.path, "--progress", "jsonl")
	if disposalExit != 0 {
		t.Fatalf("disposing backup prune failed: %d %s %s", disposalExit, disposalStdout, disposalStderr)
	}
	disposal := decodeOperatorRecoveryResult(t, disposalStdout)
	requireOperatorRecoverySuccess(t, disposal, "backup_prune", *payload.BackupSetID)
	requireOperatorRecoveryProgress(t, disposalStderr, disposal.OperationID, []string{"preflight", "catalog_select", "artifact_validate", "artifact_sweep", "artifact_sweep", "backup_disposal", "backup_disposal", "journal_write", "finalize"})
	requireOperatorRecoveryJournalAndAudit(t, sourceDB.DSN, disposal, "backup_prune", "succeeded", sourceDB.DSN, sourceConfig.path, operatorRecoveryMasterKey)
	for _, gone := range []uuid.UUID{disposedID, crashedAfterRowDeleteID} {
		if _, err := os.Stat(filepath.Join(sourceConfig.backupRoot, "backup_sets", gone.String())); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("prune kept the artifacts of an expired older set", gone, err)
		}
	}
	var disposedRows int
	if err := prunePool.QueryRow(ctx, `SELECT count(*) FROM backup_sets WHERE backup_set_id = $1`, disposedID).Scan(&disposedRows); err != nil || disposedRows != 0 {
		t.Fatalf("prune kept the row of an expired older set: %d %v", disposedRows, err)
	}
	if _, err := os.Stat(filepath.Join(sourceConfig.backupRoot, "backup_sets", *payload.BackupSetID, "integrity_manifest.json.envelope.json")); err != nil {
		t.Fatal("prune removed the newest intact set", err)
	}

	// A leftover that cannot be removed stops neither the rest of the sweep
	// nor steps 4 and 5; the operation completes them and then fails (Core 01
	// REQ-01-573). Run prefixes are planned in ID order, so the removable
	// leftover comes after the one whose directory refuses deletion.
	sweptExpiredID := createExpiredOperatorBackup(t, operatorBin, env, sourceConfig.path, prunePool, 42*24*time.Hour)
	stuckRun, removableRun := "00000000-0000-4000-8000-000000000001", "ffffffff-ffff-4fff-bfff-ffffffffffff"
	for _, run := range []string{stuckRun, removableRun} {
		part := filepath.Join(sourceConfig.backupRoot, verificationPart(*payload.BackupSetID, run, "pass"))
		if err := os.MkdirAll(filepath.Dir(part), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(part, []byte("encrypted"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	stuckPart := filepath.Join(sourceConfig.backupRoot, verificationPart(*payload.BackupSetID, stuckRun, "pass"))
	if err := os.Chmod(filepath.Dir(stuckPart), 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Dir(stuckPart), 0o700) })
	stdout, stderr, exitCode = runOperatorBinary(t, operatorBin, env, "backup", "prune", "--source-config-file", sourceConfig.path)
	if err := os.Chmod(filepath.Dir(stuckPart), 0o700); err != nil {
		t.Fatal(err)
	}
	requireOperatorRecoveryFailure(t, stdout, stderr, exitCode, "backup_prune", 4, "backup_prune_failed", "artifact_sweep_failed")
	sweepFailed := decodeOperatorRecoveryResult(t, stdout)
	if sweepFailed.BackupSetID == nil || *sweepFailed.BackupSetID != *payload.BackupSetID {
		t.Errorf("failed prune did not name the newest intact set: %#v", sweepFailed)
	}
	requireOperatorRecoveryJournalAndAudit(t, sourceDB.DSN, sweepFailed, "backup_prune", "failed", sourceDB.DSN, sourceConfig.path, operatorRecoveryMasterKey)
	if err := prunePool.QueryRow(ctx, `SELECT count(*) FROM backup_sets WHERE backup_set_id = $1`, sweptExpiredID).Scan(&disposedRows); err != nil || disposedRows != 0 {
		t.Errorf("a prune whose sweep failed kept the row of an expired set: %d %v", disposedRows, err)
	}
	for name, gone := range map[string]string{
		"the expired set's artifacts":                  filepath.Join("backup_sets", sweptExpiredID.String()),
		"a leftover planned after the unremovable one": filepath.Join("backup_sets", *payload.BackupSetID, "restore_verifications", removableRun),
	} {
		if _, err := os.Lstat(filepath.Join(sourceConfig.backupRoot, gone)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("a prune whose sweep failed kept %s: %v", name, err)
		}
	}
	if _, err := os.Stat(stuckPart); err != nil {
		t.Errorf("the leftover that could not be removed is gone: %v", err)
	}

	missingKeyEnv := mergeOperatorEnv(env)
	delete(missingKeyEnv, recovery.RecoveryMasterKeyEnv)
	missingStdout, missingStderr, missingExit := runOperatorBinary(t, operatorBin, missingKeyEnv,
		"backup", "create",
		"--source-config-file", sourceConfig.path,
	)
	requireOperatorRecoveryFailure(t, missingStdout, missingStderr, missingExit, "backup_create", 3, "recovery_key_unavailable", "secret_reference_missing")
	missingPayload := decodeOperatorRecoveryResult(t, missingStdout)
	if missingPayload.BackupSetID != nil || missingPayload.ConsistencyPointAt != nil {
		t.Fatalf("backup create missing-key failure allocated a candidate: %#v", missingPayload)
	}

	// Each command loses its operation lock after taking it and fails closed
	// before it publishes: no new backup set, no published transfer.
	published := countOperatorBackupSets(t, sourceDB.DSN)
	stdout, stderr, exitCode = runWithLostOperationLock(t, operatorBin, env, sourceDB.DSN, "users", "backup", "create", "--source-config-file", sourceConfig.path)
	requireOperatorRecoveryFailure(t, stdout, stderr, exitCode, "backup_create", 3, "recovery_operation_in_progress", "operation_lock_unavailable")
	requireOperatorJournalHistory(t, sourceDB.DSN, decodeOperatorRecoveryResult(t, stdout).OperationID, "backup_create", []string{"started", "failed"})
	if after := countOperatorBackupSets(t, sourceDB.DSN); after != published {
		t.Fatalf("backup create published %d backup sets after losing its lock", after-published)
	}
	lostDirectory := filepath.Join(t.TempDir(), "lost-lock-export")
	stdout, stderr, exitCode = runWithLostOperationLock(t, operatorBin, env, sourceDB.DSN, "backup_sets", "backup", "export", "latest", "--source-config-file", sourceConfig.path, "--output-directory", lostDirectory)
	requireOperatorRecoveryFailure(t, stdout, stderr, exitCode, "backup_export_latest", 3, "recovery_operation_in_progress", "operation_lock_unavailable")
	requireOperatorJournalHistory(t, sourceDB.DSN, decodeOperatorRecoveryResult(t, stdout).OperationID, "backup_export_latest", []string{"started", "failed"})
	if _, err := os.Stat(filepath.Join(lostDirectory, recovery.TransferManifestName)); !os.IsNotExist(err) {
		t.Fatal("export published a transfer after losing its lock", err)
	}
	// The publication itself is in flight when the lock's session ends. It
	// runs on that session, so it ends with it and nothing is published.
	stdout, stderr, exitCode = runWithLockLostInPublication(t, operatorBin, env, sourceDB.DSN, "backup_sets", "backup", "create", "--source-config-file", sourceConfig.path)
	requireOperatorRecoveryFailure(t, stdout, stderr, exitCode, "backup_create", 3, "recovery_operation_in_progress", "operation_lock_unavailable")
	requireOperatorJournalHistory(t, sourceDB.DSN, decodeOperatorRecoveryResult(t, stdout).OperationID, "backup_create", []string{"started", "failed"})
	if after := countOperatorBackupSets(t, sourceDB.DSN); after != published {
		t.Fatalf("backup create published %d backup sets on a session that had ended", after-published)
	}

	// With no intact set, prune disposes of nothing and fails with its own
	// reason, although an expired older set exists. Every set is damaged.
	damagedID := createExpiredOperatorBackup(t, operatorBin, env, sourceConfig.path, prunePool, 41*24*time.Hour)
	setRows, err := prunePool.Query(ctx, `SELECT backup_set_id::text FROM backup_sets`)
	if err != nil {
		t.Fatal(err)
	}
	setIDs := []string{}
	for setRows.Next() {
		var id string
		if err := setRows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		setIDs = append(setIDs, id)
	}
	if err := setRows.Err(); err != nil || len(setIDs) < 2 {
		t.Fatalf("published sets before the damaged prune: %v %v", setIDs, err)
	}
	for _, id := range setIDs {
		if err := os.Remove(filepath.Join(sourceConfig.backupRoot, "backup_sets", id, "integrity_manifest.json.envelope.json")); err != nil {
			t.Fatal(err)
		}
	}
	stdout, stderr, exitCode = runOperatorBinary(t, operatorBin, env, "backup", "prune", "--source-config-file", sourceConfig.path)
	requireOperatorRecoveryFailure(t, stdout, stderr, exitCode, "backup_prune", 3, "backup_set_not_found", "no_successful_retained_backup")
	if after := countOperatorBackupSets(t, sourceDB.DSN); after != len(setIDs) {
		t.Fatalf("prune without an intact set disposed of %d sets", len(setIDs)-after)
	}
	if _, err := os.Stat(filepath.Join(sourceConfig.backupRoot, "backup_sets", damagedID.String())); err != nil {
		t.Fatal("prune without an intact set removed artifacts", err)
	}
}

// createExpiredOperatorBackup creates one backup through the operator and
// backdates its row by age, so it sorts below every current set and its
// retained_until has passed. Its artifacts and register row are unchanged.
func createExpiredOperatorBackup(t *testing.T, operatorBin string, env map[string]string, sourceConfigPath string, pool *pgxpool.Pool, age time.Duration) uuid.UUID {
	t.Helper()
	stdout, stderr, exitCode := runOperatorBinary(t, operatorBin, env, "backup", "create", "--source-config-file", sourceConfigPath)
	if exitCode != 0 {
		t.Fatalf("create backup to expire: %d %s %s", exitCode, stdout, stderr)
	}
	created := decodeOperatorRecoveryResult(t, stdout)
	if created.BackupSetID == nil {
		t.Fatalf("backup create named no set: %#v", created)
	}
	id := uuid.MustParse(*created.BackupSetID)
	tag, err := pool.Exec(context.Background(), `UPDATE backup_sets
   SET created_at = now() - $2::interval,
       consistency_point_at = now() - $2::interval - interval '1 minute',
       retained_until = now() - $2::interval + interval '30 days',
       postgres_restore_anchor_retained_until = now() - $2::interval + interval '30 days',
       object_store_restore_anchor_retained_until = now() - $2::interval + interval '30 days'
 WHERE backup_set_id = $1 AND retained_until > now()`, id, fmt.Sprintf("%d seconds", int64(age/time.Second)))
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("backdate backup %s: %v", id, err)
	}
	return id
}

// operatorAdmissionBackupSetID returns the plaintext backup_set_id of one
// operation's admission record, or "" when it records none.
func operatorAdmissionBackupSetID(t *testing.T, dsn string, operationID string, operation string) string {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var backupSetID string
	if err := db.QueryRowContext(context.Background(), `SELECT COALESCE(backup_set_id::text, '') FROM operator_recovery_journal WHERE operation_id = $1::uuid AND operation = $2 AND result = 'started'`, operationID, operation).Scan(&backupSetID); err != nil {
		t.Fatal(err)
	}
	return backupSetID
}

func countOperatorBackupSets(t *testing.T, dsn string) int {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRowContext(context.Background(), `SELECT count(*) FROM backup_sets`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

// runWithLostOperationLock runs one operator command while the test holds an
// exclusive lock on blockTable, which the command reads after it takes the
// Recovery operation lock and before it publishes. Once the command holds the
// operation lock and waits on the table, the test terminates the session that
// holds the operation lock and then releases the table. The command continues
// without its lock.
func runWithLostOperationLock(t *testing.T, operatorBin string, env map[string]string, dsn string, blockTable string, args ...string) (string, string, int) {
	t.Helper()
	return runWithOperationLockLostAt(t, operatorBin, env, dsn, "ACCESS EXCLUSIVE", blockTable, args...)
}

// runWithLockLostInPublication is runWithLostOperationLock with a SHARE lock,
// which lets every read of publishTable through and stops the first write to
// it. The command's publication is then in flight when the test terminates
// the session that holds the operation lock.
func runWithLockLostInPublication(t *testing.T, operatorBin string, env map[string]string, dsn string, publishTable string, args ...string) (string, string, int) {
	t.Helper()
	return runWithOperationLockLostAt(t, operatorBin, env, dsn, "SHARE", publishTable, args...)
}

func runWithOperationLockLostAt(t *testing.T, operatorBin string, env map[string]string, dsn string, lockMode string, blockTable string, args ...string) (string, string, int) {
	t.Helper()
	return runBlockedUnderOperationLock(t, operatorBin, env, dsn, dsn, lockMode, blockTable, func(db *sql.DB, holder int) {
		var terminated bool
		if err := db.QueryRowContext(context.Background(), `SELECT pg_terminate_backend($1)`, holder).Scan(&terminated); err != nil || !terminated {
			t.Fatal("terminate the operation lock session", terminated, err)
		}
	}, args...)
}

// runBlockedUnderOperationLock runs one operator command while the test holds
// a table lock in the database blockDSN names. Once the command holds the
// Recovery operation lock in the database lockDSN names and waits on that
// table, the test calls blocked with a connection to the lock's database and
// the lock holder's backend, and then releases the table. A command that
// reaches the table before it takes the operation lock never satisfies the
// wait, and the run fails at its process bound.
func runBlockedUnderOperationLock(t *testing.T, operatorBin string, env map[string]string, lockDSN string, blockDSN string, lockMode string, blockTable string, blocked func(lockDB *sql.DB, holder int), args ...string) (string, string, int) {
	t.Helper()
	ctx := context.Background()
	lockDB, err := sql.Open("pgx", lockDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer lockDB.Close()
	blockDB, err := sql.Open("pgx", blockDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer blockDB.Close()
	blocker, err := blockDB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = blocker.Rollback() }()
	if _, err := blocker.ExecContext(ctx, `LOCK TABLE `+blockTable+` IN `+lockMode+` MODE`); err != nil {
		t.Fatal(err)
	}
	runCtx, cancel := context.WithTimeout(ctx, operatorProcessBound(t))
	defer cancel()
	cmd := exec.CommandContext(runCtx, operatorBin, args...)
	cmd.Dir = checkout.Root(t)
	cmd.Env = append(os.Environ(), envPairs(env)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	// The operation lock is pg_try_advisory_lock(401010): class 0, object
	// 401010.
	var holder int
	for waiting := false; holder == 0 || !waiting; {
		select {
		case err := <-done:
			t.Fatalf("command ended before it waited on %s under its lock: %v stdout=%s stderr=%s", blockTable, err, stdout.String(), stderr.String())
		case <-time.After(10 * time.Millisecond):
		}
		err := lockDB.QueryRowContext(ctx, `
SELECT holder.pid FROM pg_locks holder
WHERE holder.locktype = 'advisory' AND holder.granted AND holder.classid = 0 AND holder.objid = 401010 AND holder.objsubid = 1
  AND holder.database = (SELECT oid FROM pg_database WHERE datname = current_database())`).Scan(&holder)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			t.Fatal(err)
		}
		if err := blockDB.QueryRowContext(ctx, `
SELECT EXISTS (
  SELECT 1 FROM pg_locks waiter
  WHERE waiter.relation = $1::regclass AND NOT waiter.granted
    AND waiter.database = (SELECT oid FROM pg_database WHERE datname = current_database()))`, blockTable).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
	}
	blocked(lockDB, holder)
	if err := blocker.Commit(); err != nil {
		t.Fatal(err)
	}
	err = <-done
	if err == nil {
		return stdout.String(), stderr.String(), 0
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("run operator binary: %v\nstdout=%s\nstderr=%s", err, stdout.String(), stderr.String())
	}
	return stdout.String(), stderr.String(), exitErr.ExitCode()
}

func TestCanonicalOperatorRestoreLatest_Process(t *testing.T) {
	ctx := context.Background()
	postgresHarness := pgtest.Start(t)
	sourceDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-e-10-01-canonical-restore-source")
	targetDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-e-10-01-canonical-restore-target")
	sourceConfig := operatorExplicitConfig(t, sourceDB.DSN, postgres.PurposeRecovery)
	targetConfig := operatorExplicitConfig(t, targetDB.DSN, postgres.PurposeRecovery)

	adminEmail := "backup_restore-e-10-01-canonical-restore@example.test"
	seedOperatorUser(t, sourceDB.DSN, adminEmail, true, true)
	sourceDeployment := loadOperatorConfig(t, sourceConfig.path)
	sourcePacks, err := referenceassembly.NewRootStorage(sourceDeployment.Roots.TemporaryWork.Path, sourceDeployment.Roots.ReferencePackStorage.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer sourcePacks.Close()
	if err := referencetest.NewRuntime(t, reference_data.RuntimeOptions{Postgres: mustOpenOperatorPool(t, sourceDB.DSN), Storage: sourcePacks}).Start(ctx, false, time.Now().UTC()); err != nil {
		t.Fatal("seed retained Base registries", err)
	}
	operatorBin := injectedOperatorBinary(t)
	createStdout, createStderr, createExit := runOperatorBinary(t, operatorBin,
		operatorRecoveryEnv(),
		"backup", "create",
		"--source-config-file", sourceConfig.path,
	)
	if createExit != 0 {
		t.Fatalf(
			"create restore fixture: exit=%d stdout=%s stderr=%s",
			createExit,
			createStdout,
			createStderr,
		)
	}
	createPayload := decodeOperatorRecoveryResult(t, createStdout)
	if createPayload.BackupSetID == nil {
		t.Fatalf("restore fixture has no backup_set_id: %#v", createPayload)
	}
	backupSetID := uuid.MustParse(*createPayload.BackupSetID)
	sameStdout, sameStderr, sameExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore", "latest",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", sourceConfig.path,
		"--confirm-backup-set-id", backupSetID.String(),
	)
	requireOperatorRecoveryFailure(t, sameStdout, sameStderr, sameExit, "restore_latest", 3, "unsafe_restore_target", "same_database_binding")

	mismatchStdout, mismatchStderr, mismatchExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore", "latest",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", targetConfig.path,
		"--confirm-backup-set-id", uuid.MustParse("00000000-0000-0000-0000-000000102699").String(),
	)
	requireOperatorRecoveryFailure(t, mismatchStdout, mismatchStderr, mismatchExit, "restore_latest", 2, "invalid_operator_request", "confirmation_mismatch")
	requireOperatorRestoreTargetUnmutated(t, targetDB.DSN)

	// The command selects under the operation lock. While another operation
	// holds it, the same invocation is refused before it selects, so it
	// reports the lock and not the mismatch.
	releaseOperationLock := holdOperatorOperationLock(t, mustOpenOperatorPool(t, sourceDB.DSN))
	lockedStdout, lockedStderr, lockedExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore", "latest",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", targetConfig.path,
		"--confirm-backup-set-id", uuid.MustParse("00000000-0000-0000-0000-000000102699").String(),
	)
	releaseOperationLock()
	requireOperatorRecoveryFailure(t, lockedStdout, lockedStderr, lockedExit, "restore_latest", 3, "recovery_operation_in_progress", "operation_lock_unavailable")
	requireOperatorRestoreTargetUnmutated(t, targetDB.DSN)

	targetServingPool := mustOpenOperatorPool(t, targetDB.DSN)
	targetServingLease, err := processlease.Acquire(
		ctx,
		processlease.PostgresBackend{
			Pool:        targetServingPool,
			AdvisoryKey: processlease.ServingAdvisoryKey,
			Purpose:     "server serving",
			Mode:        processlease.LockShared,
		},
		100*time.Millisecond,
		40*time.Millisecond,
	)
	if err != nil {
		t.Fatalf("acquire active-server fixture: %v", err)
	}
	t.Cleanup(func() {
		if targetServingLease.State() == processlease.StateHeld {
			_ = targetServingLease.Release(context.Background())
		}
	})
	activeStdout, activeStderr, activeExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore", "latest",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", targetConfig.path,
		"--confirm-backup-set-id", backupSetID.String(),
	)
	requireOperatorRecoveryFailure(t, activeStdout, activeStderr, activeExit, "restore_latest", 3, "unsafe_restore_target", "target_serving_traffic")
	requireOperatorRestoreTargetUnmutated(t, targetDB.DSN)
	if err := targetServingLease.Release(context.Background()); err != nil {
		t.Fatalf("release active-server fixture: %v", err)
	}

	// A target that is not at the migration position the selected backup
	// records is refused before it is touched (Core 04 REQ-04-113 item 3).
	elsewhereDB, elsewhereConfig := operatorDatabaseAtAnotherMigrationPosition(t, postgresHarness, "backup_restore-e-62-restore-elsewhere")
	requireOperatorTargetRefusedUntouched(t, elsewhereDB.DSN, "restore_latest", func() (string, string, int) {
		return runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
			"restore", "latest",
			"--source-config-file", sourceConfig.path,
			"--target-config-file", elsewhereConfig.path,
			"--confirm-backup-set-id", backupSetID.String(),
		)
	})
	// A source that is not at this release's migration position gets no
	// backup: the capture ends before it writes an artifact (Core 01
	// REQ-01-648).
	elsewhereStdout, elsewhereStderr, elsewhereExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"backup", "create",
		"--source-config-file", elsewhereConfig.path,
	)
	requireOperatorRecoveryFailure(t, elsewhereStdout, elsewhereStderr, elsewhereExit, "backup_create", 4, "backup_create_failed", "backup_publication_failed")
	if published := countOperatorBackupSets(t, elsewhereDB.DSN); published != 0 {
		t.Fatalf("%d backup sets are published from a source at another migration position", published)
	}
	if manifests, err := filepath.Glob(filepath.Join(elsewhereConfig.backupRoot, "backup_sets", "*", "integrity_manifest.json")); err != nil || len(manifests) != 0 {
		t.Fatalf("capture of a source at another migration position wrote %v (%v)", manifests, err)
	}

	// A backup published between this command's selection and its restore
	// would make its "latest" stale. The command takes the operation lock
	// before it selects and keeps it, so while it is stopped at its first
	// read of the target a backup create is refused and publishes nothing.
	// The restore then completes with the backup it selected.
	stdout, stderr, exitCode := runBlockedUnderOperationLock(t, operatorBin, operatorRecoveryEnv(), sourceDB.DSN, targetDB.DSN, "ACCESS EXCLUSIVE", "recovery_target_state", func(*sql.DB, int) {
		raceStdout, raceStderr, raceExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(), "backup", "create", "--source-config-file", sourceConfig.path)
		requireOperatorRecoveryFailure(t, raceStdout, raceStderr, raceExit, "backup_create", 3, "recovery_operation_in_progress", "operation_lock_unavailable")
		if published := countOperatorBackupSets(t, sourceDB.DSN); published != 1 {
			t.Fatalf("%d backup sets are published while restore latest holds its selection; want the 1 it selected", published)
		}
	},
		"restore", "latest",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", targetConfig.path,
		"--confirm-backup-set-id", backupSetID.String(),
		"--progress", "jsonl",
	)
	if exitCode != 0 {
		t.Fatalf("canonical restore latest failed: exit=%d stdout=%s stderr=%s", exitCode, stdout, stderr)
	}
	payload := decodeOperatorRecoveryResult(t, stdout)
	requireOperatorRecoverySuccess(t, payload, "restore_latest", backupSetID.String())
	requireOperatorRecoveryArtifactKind(t, payload, "restore_operation", "cartulary.restore_operation.v1", 1)
	requireOperatorRecoveryProgress(t, stderr, payload.OperationID, []string{"preflight", "postgres_restore", "object_restore", "projection_rebuild", "invariant_check", "journal_write", "finalize"})
	requireOperatorRecoverySafeOutput(t, stdout, stderr, sourceDB.DSN, targetDB.DSN, sourceConfig.path, targetConfig.path, sourceConfig.objectRoot, targetConfig.objectRoot, operatorRecoveryMasterKey)
	requireOperatorRecoveryJournalAndAudit(t, sourceDB.DSN, payload, "restore_latest", "succeeded", sourceDB.DSN, targetDB.DSN, sourceConfig.path, targetConfig.path, sourceConfig.objectRoot, targetConfig.objectRoot, operatorRecoveryMasterKey)

	// The target is no longer fresh, so this exact-identity retry can succeed
	// only by replaying durable terminal evidence before preflight and without a
	// second Graph or workbook rebuild.
	replayStdout, replayStderr, replayExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore", "latest",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", targetConfig.path,
		"--confirm-backup-set-id", backupSetID.String(),
		"--operation-id", payload.OperationID,
		"--progress", "jsonl",
	)
	if replayExit != 0 {
		t.Fatalf("terminal restore replay failed: exit=%d stdout=%s stderr=%s", replayExit, replayStdout, replayStderr)
	}
	replayPayload := decodeOperatorRecoveryResult(t, replayStdout)
	requireOperatorRecoverySuccess(t, replayPayload, "restore_latest", backupSetID.String())
	requireOperatorReplayedResult(t, payload, replayPayload)
	requireOperatorRecoveryProgress(t, replayStderr, payload.OperationID, []string{"preflight", "journal_write", "finalize"})
	requireOperatorRecoverySafeOutput(t, replayStdout, replayStderr, sourceDB.DSN, targetDB.DSN, sourceConfig.path, targetConfig.path, sourceConfig.objectRoot, targetConfig.objectRoot, operatorRecoveryMasterKey)

	targetSQL, err := sql.Open("pgx", targetDB.DSN)
	if err != nil {
		t.Fatalf("open target sql: %v", err)
	}
	defer targetSQL.Close()
	var restoredAdminCount int
	if err := targetSQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE email = $1 AND is_deployment_admin = true`, adminEmail).Scan(&restoredAdminCount); err != nil {
		t.Fatalf("query restored deployment admin: %v", err)
	}
	if restoredAdminCount != 1 {
		t.Fatalf("operator restore did not copy authoritative source rows, restored admin count=%d", restoredAdminCount)
	}
	// The operator journal and the candidate register are deployment-local:
	// restore never writes either, and this restore journals in the source
	// (Core 01 REQ-01-596). So the restored deployment holds no record of the
	// source's operations, and its prune can never claim the source's
	// backups, even in a shared backup root (Core 01 REQ-01-573 step 3).
	var inheritedJournal, inheritedCandidates int
	if err := targetSQL.QueryRowContext(ctx, `SELECT
    (SELECT count(*) FROM operator_recovery_journal),
    (SELECT count(*) FROM recovery_backup_candidates)`).Scan(&inheritedJournal, &inheritedCandidates); err != nil {
		t.Fatal(err)
	}
	if inheritedJournal != 0 || inheritedCandidates != 0 {
		t.Fatalf("restored target journal rows=%d candidate register rows=%d, want 0 and 0", inheritedJournal, inheritedCandidates)
	}
	targetDeployment := loadOperatorConfig(t, targetConfig.path)
	restoredPacks, err := referenceassembly.NewRootStorage(targetDeployment.Roots.TemporaryWork.Path, targetDeployment.Roots.ReferencePackStorage.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer restoredPacks.Close()
	if err := referencetest.NewRuntime(t, reference_data.RuntimeOptions{Postgres: mustOpenOperatorPool(t, targetDB.DSN), Storage: restoredPacks}).ValidateRetainedState(ctx); err != nil {
		t.Fatal("restored Reference Pack state not ready", err)
	}
	var restoredMembers int
	if err := targetSQL.QueryRowContext(ctx, `SELECT count(*) FROM reference_pack_objects`).Scan(&restoredMembers); err != nil || restoredMembers < 9 {
		t.Fatal("Reference Pack backup omitted Base members", restoredMembers, err)
	}

	t.Run("managed backup storage", func(t *testing.T) {
		requireManagedBackupOperatorFlow(t, operatorBin, postgresHarness, sourceDB.DSN, sourceConfig)
	})
}

// requireManagedBackupOperatorFlow runs capture, inspection, verification,
// export, restore, the prune sweep and disposal against a managed backup
// bucket (Core 04 REQ-04-108). It first proves that missing variables and a
// binding that shares the object store's service, bucket or access key fail
// before storage access.
func requireManagedBackupOperatorFlow(t *testing.T, operatorBin string, postgresHarness *pgtest.Harness, sourceDSN string, base operatorExplicitConfigFixture) {
	ctx := context.Background()
	s3Harness := s3test.Start(t)
	bucket := fmt.Sprintf("operator-backup-vault-%d", time.Now().UnixNano())
	objectBucket := bucket + "-objects"
	for _, name := range []string{bucket, objectBucket} {
		if err := s3Harness.CreateBucket(ctx, name); err != nil {
			t.Fatalf("create bucket: %v", err)
		}
		t.Cleanup(func() {
			if err := s3Harness.CleanupBucket(context.Background(), name); err != nil {
				t.Logf("cleanup bucket: %v", err)
			}
		})
	}
	sourceConfig := operatorManagedBackupConfig(t, base, "backup-vault", "")
	env := mergeOperatorEnv(operatorRecoveryEnv(), s3Harness.EnvForServiceRef("backup-vault", bucket))
	pool := mustOpenOperatorPool(t, sourceDSN)
	setsBefore := countOperatorBackupSets(t, sourceDSN)

	sharedService := operatorManagedBackupConfig(t, base, "backup-vault", "backup_vault")
	sharedObjects := operatorManagedBackupConfig(t, base, "backup-vault", "object-primary")
	for _, rejected := range []struct {
		name   string
		config string
		env    map[string]string
	}{
		{"missing variables", sourceConfig.path, operatorRecoveryEnv()},
		{"same service_ref", sharedService.path, env},
		{"same endpoint and bucket", sharedObjects.path, mergeOperatorEnv(env, s3Harness.EnvForServiceRef("object-primary", bucket))},
		{"same access key ID", sharedObjects.path, mergeOperatorEnv(env, s3Harness.EnvForServiceRef("object-primary", objectBucket))},
	} {
		stdout, stderr, exitCode := runOperatorBinary(t, operatorBin, rejected.env, "backup", "create", "--source-config-file", rejected.config)
		requireOperatorRecoveryFailure(t, stdout, stderr, exitCode, "backup_create", 2, "invalid_operator_request", "local_config_invalid")
		if got := countOperatorBackupSets(t, sourceDSN); got != setsBefore {
			t.Fatalf("%s: rejected binding published a backup set", rejected.name)
		}
		if keys := managedBackupKeys(t, env, ""); len(keys) != 0 {
			t.Fatalf("%s: rejected binding wrote %d objects", rejected.name, len(keys))
		}
	}

	stdout, stderr, exitCode := runOperatorBinary(t, operatorBin, env, "backup", "create", "--source-config-file", sourceConfig.path)
	if exitCode != 0 {
		t.Fatalf("managed backup create: %d %s %s", exitCode, stdout, stderr)
	}
	created := decodeOperatorRecoveryResult(t, stdout)
	if created.BackupSetID == nil {
		t.Fatalf("managed backup create named no set: %#v", created)
	}
	backupSetID := *created.BackupSetID
	requireOperatorRecoverySuccess(t, created, "backup_create", backupSetID)
	setPrefix := recovery.BackupSetKeyPrefix + "/" + backupSetID + "/"
	captured := managedBackupKeys(t, env, "")
	if len(captured) == 0 || !slices.ContainsFunc(captured, func(key string) bool { return strings.HasSuffix(key, ".envelope.json") }) {
		t.Fatalf("managed capture stored %v", captured)
	}
	for _, key := range captured {
		if !strings.HasPrefix(key, setPrefix) {
			t.Fatalf("managed capture stored %q outside its backup set", key)
		}
	}
	if _, err := os.Stat(filepath.Join(base.backupRoot, recovery.BackupSetKeyPrefix, backupSetID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("managed capture wrote to the filesystem root: %v", err)
	}

	stdout, stderr, exitCode = runOperatorBinary(t, operatorBin, env, "backup", "inspect", "latest", "--source-config-file", sourceConfig.path)
	if exitCode != 0 {
		t.Fatalf("managed backup inspect: %d %s %s", exitCode, stdout, stderr)
	}
	requireOperatorRecoverySuccess(t, decodeOperatorRecoveryResult(t, stdout), "backup_inspect_latest", backupSetID)

	verifyDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-managed-backup-verify-target")
	verifyConfig := operatorExplicitConfig(t, verifyDB.DSN, postgres.PurposeRecovery)
	stdout, stderr, exitCode = runOperatorBinary(t, operatorBin, env, "restore-verify", "latest", "--source-config-file", sourceConfig.path, "--target-config-file", verifyConfig.path)
	if exitCode != 0 {
		t.Fatalf("managed restore-verify latest: %d %s %s", exitCode, stdout, stderr)
	}
	requireOperatorRecoverySuccess(t, decodeOperatorRecoveryResult(t, stdout), "restore_verify_latest", backupSetID)
	if !slices.ContainsFunc(managedBackupKeys(t, env, setPrefix), func(key string) bool { return strings.Contains(key, "/restore_verifications/") }) {
		t.Fatal("managed verification stored no extract in the backup set")
	}

	outputDirectory := filepath.Join(t.TempDir(), "managed-portable-backup")
	stdout, stderr, exitCode = runOperatorBinary(t, operatorBin, env, "backup", "export", "latest", "--source-config-file", sourceConfig.path, "--output-directory", outputDirectory)
	if exitCode != 0 {
		t.Fatalf("managed backup export: %d %s %s", exitCode, stdout, stderr)
	}
	requireOperatorRecoverySuccess(t, decodeOperatorRecoveryResult(t, stdout), "backup_export_latest", backupSetID)
	if _, err := os.Stat(filepath.Join(outputDirectory, recovery.TransferManifestName)); err != nil {
		t.Fatalf("managed export published no transfer manifest: %v", err)
	}

	restoreDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-managed-backup-restore-target")
	restoreConfig := operatorExplicitConfig(t, restoreDB.DSN, postgres.PurposeRecovery)
	stdout, stderr, exitCode = runOperatorBinary(t, operatorBin, env, "restore", "latest", "--source-config-file", sourceConfig.path, "--target-config-file", restoreConfig.path, "--confirm-backup-set-id", backupSetID)
	if exitCode != 0 {
		t.Fatalf("managed restore latest: %d %s %s", exitCode, stdout, stderr)
	}
	requireOperatorRecoverySuccess(t, decodeOperatorRecoveryResult(t, stdout), "restore_latest", backupSetID)

	// The sweep removes a crashed candidate's objects but keeps an
	// unregistered set; disposal removes an expired set's objects.
	crashed, foreign := uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO recovery_backup_candidates (backup_set_id, operation_id, allocated_at) VALUES ($1, $2, now())`, crashed, uuid.New()); err != nil {
		t.Fatal(err)
	}
	for _, id := range []uuid.UUID{crashed, foreign} {
		if _, err := s3Harness.RoundTrip(ctx, bucket, recovery.BackupSetKeyPrefix+"/"+id.String()+"/postgres/users.ndjson.envelope.json", []byte("leftover")); err != nil {
			t.Fatal(err)
		}
	}
	// Under the published set, the sweep removes an unrecorded verification
	// run's object and, of the run recorded above, every object but its
	// evidence: one object is a whole entry, the other lies under a result
	// the run does not name.
	verificationsPrefix := setPrefix + "restore_verifications/"
	recordedVerificationKeys := managedBackupKeys(t, env, verificationsPrefix)
	if len(recordedVerificationKeys) != 1 {
		t.Fatalf("managed verification objects before the sweep: %v", recordedVerificationKeys)
	}
	recordedRun, _, _ := strings.Cut(strings.TrimPrefix(recordedVerificationKeys[0], verificationsPrefix), "/")
	for _, leftover := range []string{
		verificationsPrefix + uuid.NewString() + "/pass/restore_verification.json",
		verificationsPrefix + recordedRun + "/restore_verification.json",
		verificationsPrefix + recordedRun + "/fail/restore_verification.json",
	} {
		if _, err := s3Harness.RoundTrip(ctx, bucket, leftover, []byte("leftover")); err != nil {
			t.Fatal(err)
		}
	}
	expired := createExpiredOperatorBackup(t, operatorBin, env, sourceConfig.path, pool, 40*24*time.Hour)
	stdout, stderr, exitCode = runOperatorBinary(t, operatorBin, env, "backup", "prune", "--source-config-file", sourceConfig.path)
	if exitCode != 0 {
		t.Fatalf("managed backup prune: %d %s %s", exitCode, stdout, stderr)
	}
	if got := managedBackupKeys(t, env, verificationsPrefix); !slices.Equal(got, recordedVerificationKeys) {
		t.Fatalf("managed verification objects after the sweep got %v want %v", got, recordedVerificationKeys)
	}
	pruned := decodeOperatorRecoveryResult(t, stdout)
	if pruned.Result != "succeeded" {
		t.Fatalf("managed prune result = %s", pruned.Result)
	}
	for id, wantKept := range map[string]bool{crashed.String(): false, expired.String(): false, foreign.String(): true, backupSetID: true} {
		if kept := len(managedBackupKeys(t, env, recovery.BackupSetKeyPrefix+"/"+id+"/")) > 0; kept != wantKept {
			t.Fatalf("backup set %s objects kept=%t want %t", id, kept, wantKept)
		}
	}
}

// operatorManagedBackupConfig rebinds base's backup storage to the managed
// service backupRef in the on_prem profile. A non-empty objectRef also
// rebinds object storage to that managed service.
func operatorManagedBackupConfig(t testing.TB, base operatorExplicitConfigFixture, backupRef string, objectRef string) operatorExplicitConfigFixture {
	t.Helper()
	block := func(root string, path string, ref string) (string, string) {
		return "[roots." + root + "]\nbinding_kind = \"filesystem_root\"\npath = \"" + path + "\"",
			"[roots." + root + "]\nbinding_kind = \"managed_service\"\nservice_ref = \"" + ref + "\""
	}
	replacements := map[string]string{`deployment_profile = "disconnected"`: `deployment_profile = "on_prem"`}
	from, to := block("backup_storage", base.backupRoot, backupRef)
	replacements[from] = to
	if objectRef != "" {
		from, to = block("object_storage", base.objectRoot, objectRef)
		replacements[from] = to
	}
	variant := operatorConfigVariant(t, base, replacements)
	body, err := os.ReadFile(variant.path)
	if err != nil {
		t.Fatal(err)
	}
	for _, replacement := range replacements {
		if !strings.Contains(string(body), replacement) {
			t.Fatalf("managed backup config lacks %q", replacement)
		}
	}
	variant.temporaryWork = base.temporaryWork
	return variant
}

// managedBackupKeys lists the backup bucket that env binds to backup-vault.
func managedBackupKeys(t testing.TB, env map[string]string, prefix string) []string {
	t.Helper()
	settings, err := objectstore.ResolveSettings(objectstore.Binding{BindingKind: "managed_service", ServiceRef: "backup-vault"}, env)
	if err != nil {
		t.Fatal(err)
	}
	store, err := objectstore.Setup(context.Background(), settings, objectstore.Instrumentation{})
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	objects, err := store.ListObjects(context.Background(), prefix)
	if err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(objects))
	for _, object := range objects {
		if !strings.HasPrefix(object.Key, ".cartulary/") {
			keys = append(keys, object.Key)
		}
	}
	return keys
}

func TestCanonicalOperatorRestoreVerifyLatest_Process(t *testing.T) {
	ctx := context.Background()
	postgresHarness := pgtest.Start(t)
	sourceDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-e-10-01-canonical-verify-latest-source")
	targetDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-e-10-01-canonical-verify-latest-target")
	sourceConfig := operatorExplicitConfig(t, sourceDB.DSN, postgres.PurposeRecovery)
	targetConfig := operatorExplicitConfig(t, targetDB.DSN, postgres.PurposeRecovery)
	actorID := seedOperatorUser(t, sourceDB.DSN, "backup_restore-e-10-01-canonical-verify-latest@example.test", true, true)
	seedOperatorIncident(t, sourceDB.DSN, actorID, "RESTORE-VERIFY-LATEST")
	sourcePool := mustOpenOperatorPool(t, sourceDB.DSN)
	backupStorage := newOperatorEncryptedBackupStorage(t, sourceConfig.backupRoot)
	backupSetID := uuid.MustParse("00000000-0000-0000-0000-000000102701")
	operatorBin := injectedOperatorBinary(t)

	// The command selects under the operation lock. No backup is published
	// yet, and another operation holds the lock: the invocation is refused
	// before it selects, so it reports the lock and not the missing backup.
	releaseOperationLock := holdOperatorOperationLock(t, sourcePool)
	lockedStdout, lockedStderr, lockedExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore-verify", "latest",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", targetConfig.path,
	)
	releaseOperationLock()
	requireOperatorRecoveryFailure(t, lockedStdout, lockedStderr, lockedExit, "restore_verify_latest", 3, "recovery_operation_in_progress", "operation_lock_unavailable")
	requireOperatorRestoreTargetUnmutated(t, targetDB.DSN)

	seedOperatorRecoveryBackupSet(t, ctx, sourcePool, sourceConfig, backupStorage, backupSetID, time.Now().UTC().Add(-time.Minute), "backup_restore-canonical-verify-latest")
	writeInvalidRestoreVerificationTargetMarker(t, loadOperatorConfig(t, targetConfig.path), targetDB.DSN)
	invalidMarkerStdout, invalidMarkerStderr, invalidMarkerExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore-verify", "latest",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", targetConfig.path,
	)
	requireOperatorRecoveryFailure(t, invalidMarkerStdout, invalidMarkerStderr, invalidMarkerExit, "restore_verify_latest", 3, "unsafe_restore_target", "target_marker_invalid")
	requireOperatorRestoreTargetUnmutated(t, targetDB.DSN)

	// A verification target that is not at the migration position the
	// selected backup records gets no marker and no restore (Core 04
	// REQ-04-113 item 3).
	elsewhereDB, elsewhereConfig := operatorDatabaseAtAnotherMigrationPosition(t, postgresHarness, "backup_restore-e-62-verify-elsewhere")
	requireOperatorTargetRefusedUntouched(t, elsewhereDB.DSN, "restore_verify_latest", func() (string, string, int) {
		return runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
			"restore-verify", "latest",
			"--source-config-file", sourceConfig.path,
			"--target-config-file", elsewhereConfig.path,
		)
	})

	// Clear only the deliberately invalid fixture; the actual owner now issues
	// the successful target's marker after inspecting pristine state.
	setRestoreTargetMarker(t, targetDB.DSN, uuid.Nil, nil)
	stdout, stderr, exitCode := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore-verify", "latest",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", targetConfig.path,
		"--progress", "jsonl",
	)
	if exitCode != 0 {
		t.Fatalf("canonical restore-verify latest failed: exit=%d stdout=%s stderr=%s", exitCode, stdout, stderr)
	}
	payload := decodeOperatorRecoveryResult(t, stdout)
	requireOperatorRecoverySuccess(t, payload, "restore_verify_latest", backupSetID.String())
	requireOperatorRecoveryArtifactKind(t, payload, "restore_verification", recovery.RestoreVerificationArtifactSchemaID, 1)
	requireOperatorRecoveryProgress(t, stderr, payload.OperationID, []string{"preflight", "postgres_restore", "object_restore", "projection_rebuild", "invariant_check", "workbook_probe", "attestation_update", "journal_write", "finalize"})
	requireOperatorRecoverySafeOutput(t, stdout, stderr, sourceDB.DSN, targetDB.DSN, sourceConfig.path, targetConfig.path, sourceConfig.objectRoot, targetConfig.objectRoot, operatorRecoveryMasterKey)
	requireOperatorRecoveryJournalAndAudit(t, sourceDB.DSN, payload, "restore_verify_latest", "succeeded", sourceDB.DSN, targetDB.DSN, sourceConfig.path, targetConfig.path, sourceConfig.objectRoot, targetConfig.objectRoot, operatorRecoveryMasterKey)
	requireOperatorBackupVerificationState(t, sourceDB.DSN, backupSetID, recovery.VerificationVerified)
	// An exact retry answers from the terminal record.
	replayStdout, replayStderr, replayExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore-verify", "latest",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", targetConfig.path,
		"--operation-id", payload.OperationID,
	)
	if replayExit != 0 {
		t.Fatalf("restore-verify latest replay failed: exit=%d stdout=%s stderr=%s", replayExit, replayStdout, replayStderr)
	}
	requireOperatorReplayedResult(t, payload, decodeOperatorRecoveryResult(t, replayStdout))
	// The artifact's key names its run, which is the operation, and its
	// result (Core 01 REQ-01-578).
	matches, err := filepath.Glob(filepath.Join(
		sourceConfig.backupRoot,
		"backup_sets",
		backupSetID.String(),
		"restore_verifications",
		"*",
		"*",
		"restore_verification.json",
	))
	if err != nil || len(matches) != 1 || filepath.Base(filepath.Dir(matches[0])) != "pass" || filepath.Base(filepath.Dir(filepath.Dir(matches[0]))) != payload.OperationID {
		t.Fatalf("restore verification artifact paths got %v err=%v; want one under %s/pass", matches, err, payload.OperationID)
	}
	logicalKey, err := filepath.Rel(sourceConfig.backupRoot, matches[0])
	if err != nil {
		t.Fatalf("resolve restore verification artifact key: %v", err)
	}
	artifactBody, err := backupStorage.ReadArtifact(ctx, filepath.ToSlash(logicalKey), 1<<20)
	if err != nil {
		t.Fatalf("read restore verification artifact: %v", err)
	}
	artifact, err := recovery.DecodeRestoreVerificationArtifact(artifactBody)
	if err != nil {
		t.Fatalf("decode restore verification artifact: %v", err)
	}
	if artifact.SelectedIncidentID == nil ||
		artifact.WorkbookProbe.Status != "executed" ||
		artifact.WorkbookProbe.RegistrationID != "timeline.base_restore_probe.v1" ||
		artifact.WorkbookProbe.ViewSchemaID != "cartulary.view.timeline.v2" {
		t.Fatalf("restore verification artifact did not bind executed owner probe: %#v", artifact)
	}

	// A verification that restores and stores its artifact but cannot record
	// its run fails at the attestation update. No run row exists, the result
	// names no artifact and the backup's recorded state stays as it was. What
	// it stored is the leftover of an unrecorded run.
	runsRoot := filepath.Join(sourceConfig.backupRoot, "backup_sets", backupSetID.String(), "restore_verifications")
	recordTargetDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-e-10-01-canonical-verify-latest-record-fault")
	recordTargetConfig := operatorExplicitConfig(t, recordTargetDB.DSN, postgres.PurposeRecovery)
	recordRunID := uuid.New()
	if _, err := sourcePool.Exec(ctx, `CREATE FUNCTION reject_verification_run() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected run record failure'; END $$;
CREATE TRIGGER reject_verification_run BEFORE INSERT ON restore_verification_runs FOR EACH ROW EXECUTE FUNCTION reject_verification_run()`); err != nil {
		t.Fatal(err)
	}
	recordStdout, recordStderr, recordExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore-verify", "latest",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", recordTargetConfig.path,
		"--operation-id", recordRunID.String(),
	)
	if _, err := sourcePool.Exec(ctx, `DROP TRIGGER reject_verification_run ON restore_verification_runs; DROP FUNCTION reject_verification_run()`); err != nil {
		t.Fatal(err)
	}
	requireOperatorRecoveryFailure(t, recordStdout, recordStderr, recordExit, "restore_verify_latest", 4, "verification_failed", "attestation_update_failed")
	requireOperatorRecoveryArtifactKind(t, decodeOperatorRecoveryResult(t, recordStdout), "restore_verification", recovery.RestoreVerificationArtifactSchemaID, 0)
	requireOperatorJournalHistory(t, sourceDB.DSN, recordRunID.String(), "restore_verify_latest", []string{"started", "failed"})
	requireOperatorBackupVerificationState(t, sourceDB.DSN, backupSetID, recovery.VerificationVerified)
	if _, err := os.Stat(filepath.Join(runsRoot, recordRunID.String(), "pass", "restore_verification.json")); err != nil {
		t.Fatalf("an unrecorded run kept no stored artifact under its result: %v", err)
	}
	var unrecordedRuns int
	if err := sourcePool.QueryRow(ctx, `SELECT count(*) FROM restore_verification_runs WHERE restore_verification_run_id = $1`, recordRunID).Scan(&unrecordedRuns); err != nil || unrecordedRuns != 0 {
		t.Fatalf("a run whose record failed has %d rows: %v", unrecordedRuns, err)
	}

	// A verification that cannot store its artifact fails at the attestation
	// update and records a failed run. Nothing is left under the run's key and
	// the result names no artifact.
	storeTargetDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-e-10-01-canonical-verify-latest-store-fault")
	storeTargetConfig := operatorExplicitConfig(t, storeTargetDB.DSN, postgres.PurposeRecovery)
	storeRunID := uuid.New()
	if err := os.Chmod(runsRoot, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(runsRoot, 0o700) })
	storeStdout, storeStderr, storeExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore-verify", "latest",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", storeTargetConfig.path,
		"--operation-id", storeRunID.String(),
	)
	if err := os.Chmod(runsRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	requireOperatorRecoveryFailure(t, storeStdout, storeStderr, storeExit, "restore_verify_latest", 4, "verification_failed", "attestation_update_failed")
	requireOperatorRecoveryArtifactKind(t, decodeOperatorRecoveryResult(t, storeStdout), "restore_verification", recovery.RestoreVerificationArtifactSchemaID, 0)
	requireOperatorJournalHistory(t, sourceDB.DSN, storeRunID.String(), "restore_verify_latest", []string{"started", "failed"})
	if _, err := os.Stat(filepath.Join(runsRoot, storeRunID.String())); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a run whose artifact could not be stored left an entry under its key: %v", err)
	}
	var storeFaultState string
	if err := sourcePool.QueryRow(ctx, `SELECT verification_state FROM restore_verification_runs WHERE restore_verification_run_id = $1`, storeRunID).Scan(&storeFaultState); err != nil || storeFaultState != string(recovery.VerificationFailed) {
		t.Fatalf("a run whose artifact could not be stored is recorded as %q: %v", storeFaultState, err)
	}

	// A verification whose result is in flight when the lock's session ends
	// records no run: the run row is written on that session. It runs last
	// here because it leaves its artifact behind for prune to sweep.
	var recordedRuns int
	if err := sourcePool.QueryRow(ctx, `SELECT count(*) FROM restore_verification_runs`).Scan(&recordedRuns); err != nil {
		t.Fatal(err)
	}
	lostTargetDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-e-10-01-canonical-verify-latest-lost-lock")
	lostTargetConfig := operatorExplicitConfig(t, lostTargetDB.DSN, postgres.PurposeRecovery)
	lostStdout, lostStderr, lostExit := runWithLockLostInPublication(t, operatorBin, operatorRecoveryEnv(), sourceDB.DSN, "restore_verification_runs",
		"restore-verify", "latest",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", lostTargetConfig.path,
	)
	requireOperatorRecoveryFailure(t, lostStdout, lostStderr, lostExit, "restore_verify_latest", 3, "recovery_operation_in_progress", "operation_lock_unavailable")
	requireOperatorJournalHistory(t, sourceDB.DSN, decodeOperatorRecoveryResult(t, lostStdout).OperationID, "restore_verify_latest", []string{"started", "failed"})
	var runsAfter int
	if err := sourcePool.QueryRow(ctx, `SELECT count(*) FROM restore_verification_runs`).Scan(&runsAfter); err != nil || runsAfter != recordedRuns {
		t.Fatalf("a verification that lost its lock recorded %d runs: %v", runsAfter-recordedRuns, err)
	}
}

func TestCanonicalOperatorRestoreVerifyDue_Process(t *testing.T) {
	ctx := context.Background()
	postgresHarness := pgtest.Start(t)
	sourceDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-e-10-01-canonical-verify-due-source")
	targetDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-e-10-01-canonical-verify-due-target")
	sourceConfig := operatorExplicitConfig(t, sourceDB.DSN, postgres.PurposeRecovery)
	targetConfig := operatorExplicitConfig(t, targetDB.DSN, postgres.PurposeRecovery)
	seedOperatorUser(t, sourceDB.DSN, "backup_restore-e-10-01-canonical-verify-due@example.test", true, true)
	sourcePool := mustOpenOperatorPool(t, sourceDB.DSN)
	backupStorage := newOperatorEncryptedBackupStorage(t, sourceConfig.backupRoot)
	now := time.Now().UTC()
	olderBackupSetID := uuid.MustParse("00000000-0000-0000-0000-000000102801")
	newerBackupSetID := uuid.MustParse("00000000-0000-0000-0000-000000102802")
	seedOperatorRecoveryBackupSet(t, ctx, sourcePool, sourceConfig, backupStorage, newerBackupSetID, now.Add(-time.Minute), "backup_restore-canonical-verify-due-newer")
	seedOperatorRecoveryBackupSet(t, ctx, sourcePool, sourceConfig, backupStorage, olderBackupSetID, now.Add(-2*time.Minute), "backup_restore-canonical-verify-due-older")

	operatorBin := injectedOperatorBinary(t)
	sameObjectStoreConfig := operatorConfigVariant(t, targetConfig, map[string]string{
		targetConfig.objectRoot: sourceConfig.objectRoot,
	})
	sameObjectStdout, sameObjectStderr, sameObjectExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore-verify", "due",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", sameObjectStoreConfig.path,
	)
	requireOperatorRecoveryFailure(t, sameObjectStdout, sameObjectStderr, sameObjectExit, "restore_verify_due", 3, "unsafe_restore_target", "same_object_store_binding")
	requireOperatorRestoreTargetUnmutated(t, targetDB.DSN)

	stdout, stderr, exitCode := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore-verify", "due",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", targetConfig.path,
		"--progress", "jsonl",
	)
	if exitCode != 0 {
		t.Fatalf("canonical restore-verify due failed: exit=%d stdout=%s stderr=%s", exitCode, stdout, stderr)
	}
	payload := decodeOperatorRecoveryResult(t, stdout)
	requireOperatorRecoverySuccess(t, payload, "restore_verify_due", olderBackupSetID.String())
	requireOperatorRecoveryArtifactKind(t, payload, "restore_verification", recovery.RestoreVerificationArtifactSchemaID, 2)
	requireOperatorRecoveryProgress(t, stderr, payload.OperationID, []string{
		"preflight",
		"postgres_restore", "object_restore", "projection_rebuild", "invariant_check", "workbook_probe", "attestation_update", "journal_write",
		"postgres_restore", "object_restore", "projection_rebuild", "invariant_check", "workbook_probe", "attestation_update", "journal_write",
		"finalize",
	})
	requireOperatorRecoverySafeOutput(t, stdout, stderr, sourceDB.DSN, targetDB.DSN, sourceConfig.path, targetConfig.path, sourceConfig.objectRoot, targetConfig.objectRoot, operatorRecoveryMasterKey)
	requireOperatorRecoveryJournalAndAudit(t, sourceDB.DSN, payload, "restore_verify_due", "succeeded", sourceDB.DSN, targetDB.DSN, sourceConfig.path, targetConfig.path, sourceConfig.objectRoot, targetConfig.objectRoot, operatorRecoveryMasterKey)
	requireOperatorDueAttemptEvidence(
		t,
		sourceDB.DSN,
		payload.OperationID,
		[]uuid.UUID{olderBackupSetID, newerBackupSetID},
		[]string{"succeeded", "succeeded"},
	)
	requireOperatorBackupVerificationState(t, sourceDB.DSN, olderBackupSetID, recovery.VerificationVerified)
	requireOperatorBackupVerificationState(t, sourceDB.DSN, newerBackupSetID, recovery.VerificationVerified)

	for _, ref := range payload.ArtifactRefs {
		if ref.BackupSetID == nil || (*ref.BackupSetID != olderBackupSetID.String() && *ref.BackupSetID != newerBackupSetID.String()) {
			t.Fatalf("restore-verify due artifact ref did not identify its backup set: %#v", ref)
		}
	}

	lockTx, err := sourcePool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin no-due exclusion proof transaction: %v", err)
	}
	if _, err := lockTx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(401010)); err != nil {
		_ = lockTx.Rollback(ctx)
		t.Fatalf("hold recovery-operation exclusion during no-due invocation: %v", err)
	}
	noOpStdout, noOpStderr, noOpExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore-verify", "due",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", targetConfig.path,
	)
	if err := lockTx.Rollback(ctx); err != nil {
		t.Fatalf("release no-due exclusion proof transaction: %v", err)
	}
	if noOpExit != 0 {
		t.Fatalf("second restore-verify due failed: exit=%d stdout=%s stderr=%s", noOpExit, noOpStdout, noOpStderr)
	}
	if noOpStderr != "" {
		t.Fatalf("restore-verify due no-op without progress emitted stderr: %s", noOpStderr)
	}
	noOpPayload := decodeOperatorRecoveryResult(t, noOpStdout)
	if noOpPayload.Operation != "restore_verify_due" || noOpPayload.Result != "no_op" || noOpPayload.BackupSetID != nil || noOpPayload.ConsistencyPointAt != nil || len(noOpPayload.ArtifactRefs) != 0 || noOpPayload.Error != nil {
		t.Fatalf("unexpected restore-verify due no-op result: %#v", noOpPayload)
	}
	requireOperatorRecoveryJournalAndAudit(t, sourceDB.DSN, noOpPayload, "restore_verify_due", "no_op", sourceDB.DSN, targetDB.DSN, sourceConfig.path, targetConfig.path, sourceConfig.objectRoot, targetConfig.objectRoot, operatorRecoveryMasterKey)

	// A no-due run takes no operation lock, so the journal alone decides its
	// admission. Nothing is due from here on.
	noDueArgs := func(operationID uuid.UUID) []string {
		return []string{"restore-verify", "due", "--source-config-file", sourceConfig.path, "--target-config-file", targetConfig.path, "--operation-id", operationID.String()}
	}
	t.Run("two no-due runs under one operation ID", func(t *testing.T) {
		operationID := uuid.New()
		first, second := runTwoSerializedByJournalIdentity(t, operatorBin, operatorRecoveryEnv(), sourceDB.DSN, noDueArgs(operationID))
		admitted, refused := first, second
		if admitted.exitCode != 0 {
			admitted, refused = second, first
		}
		if admitted.exitCode != 0 {
			t.Fatalf("neither run was admitted: %#v %#v", first, second)
		}
		if result := decodeOperatorRecoveryResult(t, admitted.stdout); result.Operation != "restore_verify_due" || result.Result != "no_op" || result.OperationID != operationID.String() || result.Error != nil {
			t.Fatalf("admitted no-due run: %#v", result)
		}
		requireOperatorRecoveryFailure(t, refused.stdout, refused.stderr, refused.exitCode, "restore_verify_due", 4, "verification_failed", "journal_write_failed")
		requireOperatorJournalHistory(t, sourceDB.DSN, operationID.String(), "restore_verify_due", []string{"started", "no_op"})

		// A later run under the same ID is refused and writes nothing.
		stdout, stderr, exitCode := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(), noDueArgs(operationID)...)
		requireOperatorRecoveryFailure(t, stdout, stderr, exitCode, "restore_verify_due", 4, "verification_failed", "journal_write_failed")
		requireOperatorJournalHistory(t, sourceDB.DSN, operationID.String(), "restore_verify_due", []string{"started", "no_op"})
	})
	t.Run("a no-due run under another operation's ID", func(t *testing.T) {
		key, err := recovery.ParseRecoveryEncryptionKey(operatorRecoveryMasterKey)
		if err != nil {
			t.Fatal(err)
		}
		repository, err := recoveryassembly.NewRecoveryEvidenceRepository(sourcePool, func() (recovery.RecoveryEncryptionKey, error) { return key, nil })
		if err != nil {
			t.Fatal(err)
		}
		operationID := uuid.New()
		if _, err := repository.AppendAdmission(ctx, application.RecoveryAdmissionRecord{OperationID: operationID, Operation: application.OperationBackupPrune, StartedAt: time.Now().UTC()}, application.AdmitUnused); err != nil {
			t.Fatal(err)
		}
		stdout, stderr, exitCode := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(), noDueArgs(operationID)...)
		requireOperatorRecoveryFailure(t, stdout, stderr, exitCode, "restore_verify_due", 4, "verification_failed", "journal_write_failed")
		requireOperatorJournalHistory(t, sourceDB.DSN, operationID.String(), "backup_prune", []string{"started"})
		var records int
		if err := sourcePool.QueryRow(ctx, `SELECT count(*) FROM operator_recovery_journal WHERE operation_id = $1`, operationID).Scan(&records); err != nil || records != 1 {
			t.Fatalf("refused run left %d journal records under the ID: %v", records, err)
		}
	})
}

// operatorRun is the outcome of one operator process.
type operatorRun struct {
	stdout, stderr string
	exitCode       int
}

// runTwoSerializedByJournalIdentity starts the same operator command twice
// while the test blocks inserts into the operator recovery journal. It
// releases them once one process holds the journal's identity lock and waits
// to insert, and the other waits for that lock: the second decides only after
// the first has committed. The identity lock is the two-key advisory lock of
// class 0x52434a4c.
func runTwoSerializedByJournalIdentity(t *testing.T, operatorBin string, env map[string]string, dsn string, args []string) (operatorRun, operatorRun) {
	t.Helper()
	ctx := context.Background()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	blocker, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = blocker.Rollback() }()
	// EXCLUSIVE mode blocks inserts and lets reads through.
	if _, err := blocker.ExecContext(ctx, `LOCK TABLE operator_recovery_journal IN EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}
	runCtx, cancel := context.WithTimeout(ctx, operatorProcessBound(t))
	defer cancel()
	type process struct {
		stdout, stderr bytes.Buffer
		done           chan error
	}
	processes := [2]*process{}
	for index := range processes {
		started := &process{done: make(chan error, 1)}
		cmd := exec.CommandContext(runCtx, operatorBin, args...)
		cmd.Dir = checkout.Root(t)
		cmd.Env = append(os.Environ(), envPairs(env)...)
		cmd.Stdout, cmd.Stderr = &started.stdout, &started.stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		go func() { started.done <- cmd.Wait() }()
		processes[index] = started
	}
	for serialized := false; !serialized; {
		for _, running := range processes {
			select {
			case err := <-running.done:
				t.Fatalf("a run ended before both waited on the journal identity: %v stdout=%s stderr=%s", err, running.stdout.String(), running.stderr.String())
			default:
			}
		}
		select {
		case <-runCtx.Done():
			t.Fatal("the two runs never waited on the journal identity")
		case <-time.After(10 * time.Millisecond):
		}
		if err := db.QueryRowContext(ctx, `
SELECT EXISTS (
    SELECT 1 FROM pg_locks holder
    JOIN pg_locks waiter ON waiter.locktype = 'advisory' AND NOT waiter.granted AND waiter.database = holder.database
        AND waiter.classid = holder.classid AND waiter.objid = holder.objid AND waiter.objsubid = holder.objsubid
    WHERE holder.locktype = 'advisory' AND holder.granted AND holder.classid::bigint = $1 AND holder.objsubid = 2
      AND holder.database = (SELECT oid FROM pg_database WHERE datname = current_database())
      AND EXISTS (SELECT 1 FROM pg_locks blocked WHERE blocked.pid = holder.pid AND blocked.relation = 'operator_recovery_journal'::regclass AND NOT blocked.granted))`, int64(0x52434a4c)).Scan(&serialized); err != nil {
			t.Fatal(err)
		}
	}
	if err := blocker.Commit(); err != nil {
		t.Fatal(err)
	}
	runs := [2]operatorRun{}
	for index, finished := range processes {
		err := <-finished.done
		runs[index] = operatorRun{stdout: finished.stdout.String(), stderr: finished.stderr.String()}
		var exitErr *exec.ExitError
		switch {
		case err == nil:
		case errors.As(err, &exitErr):
			runs[index].exitCode = exitErr.ExitCode()
		default:
			t.Fatalf("run operator binary: %v\nstdout=%s\nstderr=%s", err, runs[index].stdout, runs[index].stderr)
		}
	}
	return runs[0], runs[1]
}

func TestOperatorRestoreVerifyDueContinuesAfterDeterminateFailure_Process(t *testing.T) {
	ctx := context.Background()
	postgresHarness := pgtest.Start(t)
	sourceDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-e-11-01-determinate-source")
	targetDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-e-11-01-determinate-target")
	sourceConfig := operatorExplicitConfig(t, sourceDB.DSN, postgres.PurposeRecovery)
	targetConfig := operatorExplicitConfig(t, targetDB.DSN, postgres.PurposeRecovery)
	actorID := seedOperatorUser(t, sourceDB.DSN, "backup_restore-e-11-01@example.test", true, true)
	sourcePool := mustOpenOperatorPool(t, sourceDB.DSN)
	backupStorage := newOperatorEncryptedBackupStorage(t, sourceConfig.backupRoot)
	now := time.Now().UTC()
	failedBackupSetID := uuid.MustParse("00000000-0000-0000-0000-000000112801")
	successfulBackupSetID := uuid.MustParse("00000000-0000-0000-0000-000000112802")

	zeroIncidentID := uuid.Nil
	if _, err := sourcePool.Exec(ctx, `
INSERT INTO incidents (
    id, incident_key, incident_key_canonical, title, status,
    created_by_user_id, updated_by_user_id
)
VALUES ($1, 'recovery-zero-incident', 'recovery-zero-incident', 'Recovery zero incident', 'active', $2, $2)
`, zeroIncidentID, actorID); err != nil {
		t.Fatalf("seed determinate workbook-probe failure: %v", err)
	}
	seedOperatorRecoveryBackupSet(
		t,
		ctx,
		sourcePool,
		sourceConfig,
		backupStorage,
		failedBackupSetID,
		now.Add(-2*time.Minute),
		"backup_restore-determinate-failure",
	)
	if _, err := sourcePool.Exec(ctx, "DELETE FROM incidents WHERE id = $1", zeroIncidentID); err != nil {
		t.Fatalf("remove determinate-failure source fixture: %v", err)
	}
	seedOperatorRecoveryBackupSet(
		t,
		ctx,
		sourcePool,
		sourceConfig,
		backupStorage,
		successfulBackupSetID,
		now.Add(-time.Minute),
		"backup_restore-after-determinate-failure",
	)

	stdout, stderr, exitCode := runOperatorBinary(t, injectedOperatorBinary(t),
		operatorRecoveryEnv(),
		"restore-verify",
		"due",
		"--source-config-file",
		sourceConfig.path,
		"--target-config-file",
		targetConfig.path,
	)
	if stderr != "" {
		t.Fatalf("determinate due failure emitted stderr without progress: %s", stderr)
	}
	if exitCode != 4 {
		t.Fatalf("determinate due failure exit got %d want 4 stdout=%s", exitCode, stdout)
	}
	payload := decodeOperatorRecoveryResult(t, stdout)
	if payload.Operation != "restore_verify_due" ||
		payload.Result != "failed" ||
		payload.Error == nil ||
		payload.Error.Code != "verification_failed" ||
		payload.BackupSetID == nil ||
		*payload.BackupSetID != failedBackupSetID.String() {
		t.Fatalf("unexpected determinate due failure payload: %#v", payload)
	}
	requireOperatorRecoveryArtifactKind(t, payload, "restore_verification", recovery.RestoreVerificationArtifactSchemaID, 2)
	requireOperatorBackupVerificationState(t, sourceDB.DSN, failedBackupSetID, recovery.VerificationFailed)
	requireOperatorBackupVerificationState(t, sourceDB.DSN, successfulBackupSetID, recovery.VerificationVerified)
	requireOperatorRestoreTargetUnmutated(t, targetDB.DSN)
	requireOperatorDueAttemptEvidence(
		t,
		sourceDB.DSN,
		payload.OperationID,
		[]uuid.UUID{failedBackupSetID, successfulBackupSetID},
		[]string{"failed", "succeeded"},
	)
}

// An unreadable backup between two healthy ones is selected as due, fails
// before target admission as a determinate failure, and is recorded as a
// failed verification. The healthy backups on both sides are still verified,
// and the batch reports that one failure.
func TestOperatorRestoreVerifyDueContinuesPastUnreadableBackup_Process(t *testing.T) {
	ctx := context.Background()
	postgresHarness := pgtest.Start(t)
	sourceDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-g-22-unreadable-source")
	targetDB := postgresHarness.PrepareIsolatedDatabaseT(t, "backup_restore-g-22-unreadable-target")
	sourceConfig := operatorExplicitConfig(t, sourceDB.DSN, postgres.PurposeRecovery)
	targetConfig := operatorExplicitConfig(t, targetDB.DSN, postgres.PurposeRecovery)
	seedOperatorUser(t, sourceDB.DSN, "backup_restore-g-22-unreadable@example.test", true, true)
	sourcePool := mustOpenOperatorPool(t, sourceDB.DSN)
	backupStorage := newOperatorEncryptedBackupStorage(t, sourceConfig.backupRoot)
	now := time.Now().UTC()
	firstHealthyID := uuid.MustParse("00000000-0000-0000-0000-000000122801")
	unreadableID := uuid.MustParse("00000000-0000-0000-0000-000000122802")
	lastHealthyID := uuid.MustParse("00000000-0000-0000-0000-000000122803")
	seedOperatorRecoveryBackupSet(t, ctx, sourcePool, sourceConfig, backupStorage, firstHealthyID, now.Add(-3*time.Minute), "backup_restore-before-unreadable")
	seedOperatorRecoveryBackupSet(t, ctx, sourcePool, sourceConfig, backupStorage, unreadableID, now.Add(-2*time.Minute), "backup_restore-unreadable")
	seedOperatorRecoveryBackupSet(t, ctx, sourcePool, sourceConfig, backupStorage, lastHealthyID, now.Add(-time.Minute), "backup_restore-after-unreadable")
	// The integrity manifest carries the backup's generation, so without it
	// the backup can be neither proven durable nor identified.
	if err := os.Remove(filepath.Join(sourceConfig.backupRoot, "backup_sets", unreadableID.String(), "integrity_manifest.json.envelope.json")); err != nil {
		t.Fatalf("remove unreadable backup integrity manifest: %v", err)
	}

	stdout, stderr, exitCode := runOperatorBinary(t, injectedOperatorBinary(t),
		operatorRecoveryEnv(),
		"restore-verify",
		"due",
		"--source-config-file",
		sourceConfig.path,
		"--target-config-file",
		targetConfig.path,
	)
	requireOperatorRecoveryFailure(t, stdout, stderr, exitCode, "restore_verify_due", 3, "backup_integrity_failed", "artifact_missing")
	payload := decodeOperatorRecoveryResult(t, stdout)
	if payload.BackupSetID == nil || *payload.BackupSetID != firstHealthyID.String() {
		t.Fatalf("due batch result backup_set_id got %v want first selected backup %s", payload.BackupSetID, firstHealthyID)
	}
	requireOperatorRecoveryArtifactKind(t, payload, "restore_verification", recovery.RestoreVerificationArtifactSchemaID, 2)
	requireOperatorBackupVerificationState(t, sourceDB.DSN, firstHealthyID, recovery.VerificationVerified)
	requireOperatorBackupVerificationState(t, sourceDB.DSN, unreadableID, recovery.VerificationFailed)
	requireOperatorBackupVerificationState(t, sourceDB.DSN, lastHealthyID, recovery.VerificationVerified)
	requireOperatorRestoreTargetUnmutated(t, targetDB.DSN)
	requireOperatorDueAttemptEvidence(
		t,
		sourceDB.DSN,
		payload.OperationID,
		[]uuid.UUID{firstHealthyID, unreadableID, lastHealthyID},
		[]string{"succeeded", "failed", "succeeded"},
	)
}

type operatorRecoveryProgressRecord struct {
	SchemaID    string    `json:"schema_id"`
	OperationID string    `json:"operation_id"`
	Phase       string    `json:"phase"`
	Completed   int       `json:"completed"`
	Total       *int      `json:"total"`
	EmittedAt   time.Time `json:"emitted_at"`
}

func seedOperatorRecoveryBackupSet(t testing.TB, ctx context.Context, pool *pgxpool.Pool, cfg operatorExplicitConfigFixture, backupStorage recovery.BackupStorage, backupSetID uuid.UUID, consistencyPointAt time.Time, label string) recovery.BackupSet {
	t.Helper()
	_ = label

	sourceObjectStore, err := objectstore.NewFilesystemStore(cfg.objectRoot)
	if err != nil {
		t.Fatalf("open source object store: %v", err)
	}
	defer func() {
		_ = sourceObjectStore.Close()
	}()
	stateCatalog, err := recoveryassembly.CurrentRecoveryStateCatalog()
	if err != nil {
		t.Fatalf("construct current Recovery state catalog: %v", err)
	}
	deployment := configtest.LoadPath(t, cfg.path, nil).Deployment()
	livePacks, err := referenceassembly.NewRootStorage(deployment.Roots.TemporaryWork.Path, deployment.Roots.ReferencePackStorage.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer livePacks.Close()
	if err := referencetest.NewRuntime(t, reference_data.RuntimeOptions{Postgres: pool, Storage: livePacks}).Start(ctx, false, consistencyPointAt.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	packs, err := referenceassembly.NewRecoveryStorage(deployment.Roots.TemporaryWork.Path, deployment.Roots.ReferencePackStorage.Path, referencetest.DefaultLimits(), referencetest.Lifetime(t))
	if err != nil {
		t.Fatal(err)
	}
	defer packs.Close()
	inventories, err := recoveryassembly.CurrentObjectInventoryCatalog(
		recoveryassembly.NewObjectSource(sourceObjectStore),
		packs, nil,
	)
	if err != nil {
		t.Fatalf("construct current Recovery object inventory: %v", err)
	}
	streaming, err := recovery.RequireStreamingBackupStorage(backupStorage)
	if err != nil {
		t.Fatalf("construct streaming Recovery backup storage: %v", err)
	}
	capture, err := recovery.NewCaptureService(
		recoveryassembly.NewSnapshotRepository(pool),
		streaming,
		stateCatalog,
		inventories, operatorExtensionBackupCatalog(t), recoverytest.ProofScratch(t), recoverytest.MigrationPosition(t))
	if err != nil {
		t.Fatalf("construct current Recovery capture service: %v", err)
	}
	createdAt := consistencyPointAt.Add(-time.Minute)
	captured, err := capture.Capture(ctx, recovery.CaptureParams{
		BackupSetID:        backupSetID,
		ConsistencyPointAt: consistencyPointAt,
		CreatedAt:          createdAt,
		RetainedUntil:      createdAt.Add(31 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("capture recovery backup set %s: %v", backupSetID, err)
	}
	// Backup create registers each candidate at admission; a set is published
	// only under a registered backup_set_id.
	if err := recovery.RecordBackupCandidate(ctx, pool, backupSetID, uuid.New(), createdAt); err != nil {
		t.Fatalf("register recovery backup set %s: %v", backupSetID, err)
	}
	backupSet, err := recovery.NewStore(pool).PublishCapturedBackup(ctx, captured)
	if err != nil {
		t.Fatalf("publish recovery backup set %s: %v", backupSetID, err)
	}
	return backupSet
}

func operatorExtensionBackupCatalog(t testing.TB) *recovery.ExtensionBackupCatalog {
	t.Helper()
	catalog, err := extensionassembly.GeneratedRecoveryCatalog()
	if err != nil {
		t.Fatalf("construct extension recovery catalog: %v", err)
	}
	return catalog
}

func decodeOperatorWireJSON[T any](t testing.TB, encoded string) T {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(encoded))
	decoder.DisallowUnknownFields()
	var payload T
	if err := decoder.Decode(&payload); err != nil {
		t.Fatalf("decode operator wire JSON: %v\nencoded=%s", err, encoded)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		t.Fatalf("operator wire JSON contained trailing content: %v\nencoded=%s", err, encoded)
	}
	return payload
}

func decodeOperatorRecoveryResult(t testing.TB, stdout string) operatorRecoveryResult {
	t.Helper()
	if !strings.HasSuffix(stdout, "\n") || strings.Count(stdout, "\n") != 1 {
		t.Fatalf("operator recovery stdout must be exactly one JSON line, got %q", stdout)
	}
	payload := decodeOperatorWireJSON[operatorRecoveryResult](t, stdout)
	if payload.SchemaID != operatorRecoveryResultSchemaID {
		t.Fatalf("operator recovery schema_id got %q want %q: %#v", payload.SchemaID, operatorRecoveryResultSchemaID, payload)
	}
	if _, err := uuid.Parse(payload.OperationID); err != nil {
		t.Fatalf("operator recovery operation_id is not UUID: %#v", payload)
	}
	if payload.StartedAt.IsZero() || payload.CompletedAt.IsZero() || payload.CompletedAt.Before(payload.StartedAt) {
		t.Fatalf("operator recovery result has invalid timestamps: %#v", payload)
	}
	return payload
}

func requireOperatorRecoverySuccess(t testing.TB, payload operatorRecoveryResult, operation string, backupSetID string) {
	t.Helper()
	if payload.Operation != operation || payload.Result != "succeeded" || payload.Error != nil {
		t.Fatalf("unexpected operator recovery success payload: %#v", payload)
	}
	if backupSetID != "" {
		if payload.BackupSetID == nil || *payload.BackupSetID != backupSetID {
			t.Fatalf("operator recovery backup_set_id got %#v want %s", payload.BackupSetID, backupSetID)
		}
	}
	if payload.ConsistencyPointAt == nil {
		t.Fatalf("successful operator recovery result missing consistency_point_at: %#v", payload)
	}
}

func requireOperatorRecoveryFailure(t testing.TB, stdout string, stderr string, exitCode int, operation string, wantExit int, code string, reasonCode string) {
	t.Helper()
	if exitCode != wantExit {
		t.Fatalf("operator recovery failure exit got %d want %d stdout=%s stderr=%s", exitCode, wantExit, stdout, stderr)
	}
	if stderr != "" {
		t.Fatalf("operator recovery failure wrote stderr; stdout=%s stderr=%s", stdout, stderr)
	}
	payload := decodeOperatorRecoveryResult(t, stdout)
	if payload.Operation != operation || payload.Result != "failed" || payload.Error == nil {
		t.Fatalf("unexpected operator recovery failure payload: %#v", payload)
	}
	if payload.Error.Code != code || payload.Error.ReasonCode != reasonCode {
		t.Fatalf("operator recovery error got %#v want code=%s reason=%s", payload.Error, code, reasonCode)
	}
}

func requireOperatorRecoveryArtifactKind(t testing.TB, payload operatorRecoveryResult, kind string, schemaID string, wantCount int) {
	t.Helper()
	count := 0
	for _, ref := range payload.ArtifactRefs {
		if ref.Kind == kind && ref.SchemaID == schemaID {
			count++
			if strings.Contains(ref.RefID, "/") || strings.Contains(ref.RefID, "\\") || strings.TrimSpace(ref.RefID) == "" {
				t.Fatalf("operator recovery artifact ref is not a safe logical ref: %#v", ref)
			}
		}
	}
	if count != wantCount {
		t.Fatalf("operator recovery artifact kind count got %d want %d for kind=%s schema=%s refs=%#v", count, wantCount, kind, schemaID, payload.ArtifactRefs)
	}
}

func requireOperatorRecoveryProgress(t testing.TB, stderr string, operationID string, wantPhases []string) {
	t.Helper()
	trimmed := strings.TrimSuffix(stderr, "\n")
	if trimmed == "" {
		t.Fatal("operator recovery progress stderr was empty")
	}
	lines := strings.Split(trimmed, "\n")
	if len(lines) != len(wantPhases) {
		t.Fatalf("operator recovery progress line count got %d want %d stderr=%s", len(lines), len(wantPhases), stderr)
	}
	for index, line := range lines {
		var record operatorRecoveryProgressRecord
		decoder := json.NewDecoder(strings.NewReader(line))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&record); err != nil {
			t.Fatalf("decode operator recovery progress line %d: %v\nline=%s", index, err, line)
		}
		if record.SchemaID != operatorRecoveryProgressSchemaID || record.OperationID != operationID || record.Phase != wantPhases[index] {
			t.Fatalf("unexpected operator recovery progress line %d: %#v want phase=%s operation_id=%s", index, record, wantPhases[index], operationID)
		}
		if record.Completed < 0 || (record.Total != nil && (record.Completed > *record.Total || *record.Total < 0)) || record.EmittedAt.IsZero() {
			t.Fatalf("invalid operator recovery progress counters/timestamp: %#v", record)
		}
	}
}

func requireOperatorRecoverySafeOutput(t testing.TB, stdout string, stderr string, forbidden ...string) {
	t.Helper()
	combined := stdout + "\n" + stderr
	for _, value := range forbidden {
		if strings.TrimSpace(value) == "" {
			continue
		}
		if strings.Contains(combined, value) {
			t.Fatalf("operator recovery output exposed forbidden value %q\nstdout=%s\nstderr=%s", value, stdout, stderr)
		}
	}
}

func requireOperatorRecoveryJournalAndAudit(t testing.TB, dsn string, payload operatorRecoveryResult, operation string, terminalResult string, forbidden ...string) {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open sql DB for operator recovery journal check: %v", err)
	}
	defer db.Close()

	rows, err := db.QueryContext(context.Background(), `
SELECT
    result,
    COALESCE(backup_set_id::text, ''),
    COALESCE(error_code, ''),
    COALESCE(reason_code, ''),
    envelope_schema_id,
    encryption_mode,
    octet_length(sealed_payload)::int
FROM operator_recovery_journal
WHERE operation_id = $1::uuid AND operation = $2
ORDER BY created_at ASC, operator_recovery_journal_id ASC
`, payload.OperationID, operation)
	if err != nil {
		t.Fatalf("query operator recovery journal: %v", err)
	}
	defer rows.Close()
	type journalRow struct {
		result          string
		backupSetID     string
		errorCode       string
		reasonCode      string
		envelopeSchema  string
		encryptionMode  string
		ciphertextBytes int
	}
	var journalRows []journalRow
	for rows.Next() {
		var row journalRow
		if err := rows.Scan(&row.result, &row.backupSetID, &row.errorCode, &row.reasonCode, &row.envelopeSchema, &row.encryptionMode, &row.ciphertextBytes); err != nil {
			t.Fatalf("scan operator recovery journal: %v", err)
		}
		journalRows = append(journalRows, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate operator recovery journal: %v", err)
	}
	if len(journalRows) < 2 || journalRows[0].result != "started" || journalRows[len(journalRows)-1].result != terminalResult {
		t.Fatalf("operator recovery journal rows did not include started and terminal %s rows: %#v", terminalResult, journalRows)
	}
	for _, row := range journalRows {
		if row.envelopeSchema != recovery.OperatorRecoveryJournalSchemaID || row.encryptionMode != recovery.BackupStorageEncryptionModeAESGCM || row.ciphertextBytes <= 0 {
			t.Fatalf("operator recovery journal row is not encrypted envelope evidence: %#v", row)
		}
	}
	last := journalRows[len(journalRows)-1]
	if operation != "restore_verify_due" && payload.BackupSetID != nil && last.backupSetID != *payload.BackupSetID {
		t.Fatalf("operator recovery journal terminal backup_set_id got %q want %s rows=%#v", last.backupSetID, *payload.BackupSetID, journalRows)
	}

	var eventSource string
	var eventKind string
	var afterJSON string
	var reasonCode string
	var requestID string
	if err := db.QueryRowContext(context.Background(), `
SELECT event_source, event_kind, COALESCE(after_json::text, ''), COALESCE(reason_code, ''), COALESCE(request_id, '')
FROM deployment_admin_audit_events
WHERE request_id = $1
ORDER BY created_at DESC, id DESC
LIMIT 1
`, payload.OperationID).Scan(&eventSource, &eventKind, &afterJSON, &reasonCode, &requestID); err != nil {
		t.Fatalf("query operator recovery audit summary: %v", err)
	}
	if eventSource != "operator.recovery."+operation || eventKind != "operator_recovery_"+terminalResult || requestID != payload.OperationID {
		t.Fatalf("unexpected operator recovery audit summary: source=%s kind=%s request=%s after=%s", eventSource, eventKind, requestID, afterJSON)
	}
	if payload.Error != nil && reasonCode != payload.Error.ReasonCode {
		t.Fatalf("operator recovery audit reason got %q want %q", reasonCode, payload.Error.ReasonCode)
	}
	requireOperatorRecordedTimes(t, payload, afterJSON)
	for _, value := range forbidden {
		if strings.TrimSpace(value) == "" {
			continue
		}
		if strings.Contains(afterJSON, value) {
			t.Fatalf("operator recovery audit summary exposed forbidden value %q: %s", value, afterJSON)
		}
	}
}

// requireOperatorRecordedTimes checks a result's times against the audit
// summary of its last terminal record, which commits with that record and
// holds the same two times. A record of the whole operation gives the result
// its times (Core 01 REQ-01-594). A record of one attempt of a due batch does
// not hold the batch's outcome: the batch began before it and ended after it.
func requireOperatorRecordedTimes(t testing.TB, payload operatorRecoveryResult, summaryJSON string) {
	t.Helper()
	var summary struct {
		AttemptID   *string   `json:"attempt_id"`
		StartedAt   time.Time `json:"started_at"`
		CompletedAt time.Time `json:"completed_at"`
	}
	if err := json.Unmarshal([]byte(summaryJSON), &summary); err != nil {
		t.Fatalf("decode operator recovery audit summary: %v", err)
	}
	if summary.StartedAt.IsZero() || summary.CompletedAt.IsZero() {
		t.Fatalf("operator recovery audit summary has no times: %s", summaryJSON)
	}
	if summary.AttemptID != nil {
		if !payload.StartedAt.Before(summary.StartedAt) || !payload.CompletedAt.After(summary.CompletedAt) {
			t.Errorf("%s times %s..%s do not enclose its last attempt's %s..%s", payload.Operation, payload.StartedAt, payload.CompletedAt, summary.StartedAt, summary.CompletedAt)
		}
		return
	}
	if !payload.StartedAt.Equal(summary.StartedAt) || !payload.CompletedAt.Equal(summary.CompletedAt) {
		t.Errorf("%s %s result times %s..%s differ from its terminal record's %s..%s", payload.Operation, payload.Result, payload.StartedAt, payload.CompletedAt, summary.StartedAt, summary.CompletedAt)
	}
}

// requireOperatorReplayedResult checks that an exact retry gave the first
// answer again, times included.
func requireOperatorReplayedResult(t testing.TB, first operatorRecoveryResult, replayed operatorRecoveryResult) {
	t.Helper()
	firstJSON, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	replayedJSON, err := json.Marshal(replayed)
	if err != nil {
		t.Fatal(err)
	}
	if string(firstJSON) != string(replayedJSON) {
		t.Errorf("%s replay changed its result: first=%s replay=%s", first.Operation, firstJSON, replayedJSON)
	}
}

func requireOperatorDueAttemptEvidence(
	t testing.TB,
	dsn string,
	operationID string,
	backupSetIDs []uuid.UUID,
	terminalResults []string,
) {
	t.Helper()
	if len(backupSetIDs) != len(terminalResults) {
		t.Fatalf("due attempt evidence expectation lengths differ: backups=%d results=%d", len(backupSetIDs), len(terminalResults))
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open SQL DB for due attempt evidence: %v", err)
	}
	defer db.Close()
	key, err := recovery.ParseRecoveryEncryptionKey(operatorRecoveryMasterKey)
	if err != nil {
		t.Fatalf("parse due attempt journal key: %v", err)
	}
	parsedOperationID, err := uuid.Parse(operationID)
	if err != nil {
		t.Fatalf("parse due attempt operation ID: %v", err)
	}

	rows, err := db.QueryContext(context.Background(), `
SELECT
    result,
    COALESCE(backup_set_id::text, ''),
    envelope_schema_id,
    encryption_mode,
    key_fingerprint_sha256,
    payload_sha256,
    operator_recovery_journal_id::text,
    sealed_payload
FROM operator_recovery_journal
WHERE operation_id = $1::uuid AND operation = 'restore_verify_due'
ORDER BY created_at ASC, operator_recovery_journal_id ASC
`, operationID)
	if err != nil {
		t.Fatalf("query due attempt journal evidence: %v", err)
	}
	defer rows.Close()

	type attemptPair struct {
		attemptID  string
		backupID   string
		admission  bool
		completion bool
		result     string
	}
	pairs := make([]attemptPair, 0, len(backupSetIDs))
	indexByAttempt := make(map[string]int, len(backupSetIDs))
	for rows.Next() {
		var result string
		var backupID string
		var envelope recovery.OperatorRecoveryJournalEnvelope
		if err := rows.Scan(
			&result,
			&backupID,
			&envelope.SchemaID,
			&envelope.EncryptionMode,
			&envelope.KeyFingerprintSHA256,
			&envelope.PayloadSHA256,
			&envelope.RecordID,
			&envelope.SealedPayload,
		); err != nil {
			t.Fatalf("scan due attempt journal evidence: %v", err)
		}
		recordKind := "completion"
		if result == "started" {
			recordKind = "admission"
		}
		aad := application.RecoveryJournalPayloadSchemaID + "\n" +
			parsedOperationID.String() + "\n" +
			string(application.OperationRestoreVerifyDue) + "\n" +
			recordKind
		body, err := recovery.DecryptOperatorRecoveryJournalPayload(key, aad, envelope)
		if err != nil {
			t.Fatalf("decrypt due attempt %s evidence: %v", recordKind, err)
		}
		var payload struct {
			AttemptID   *string    `json:"attempt_id"`
			BackupSetID *uuid.UUID `json:"backup_set_id"`
			RecordKind  string     `json:"record_kind"`
			Result      string     `json:"result"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatalf("decode due attempt %s evidence: %v", recordKind, err)
		}
		if payload.AttemptID == nil || strings.TrimSpace(*payload.AttemptID) == "" || payload.BackupSetID == nil {
			t.Fatalf("due attempt evidence is missing identities: %s", body)
		}
		if payload.BackupSetID.String() != backupID || payload.RecordKind != recordKind {
			t.Fatalf("due attempt evidence does not match journal row: row_backup=%s payload=%s", backupID, body)
		}
		pairIndex, exists := indexByAttempt[*payload.AttemptID]
		if !exists {
			pairIndex = len(pairs)
			indexByAttempt[*payload.AttemptID] = pairIndex
			pairs = append(pairs, attemptPair{attemptID: *payload.AttemptID, backupID: backupID})
		}
		pair := &pairs[pairIndex]
		if pair.backupID != backupID {
			t.Fatalf("attempt %s changed backup identity from %s to %s", pair.attemptID, pair.backupID, backupID)
		}
		if recordKind == "admission" {
			if pair.admission {
				t.Fatalf("attempt %s has duplicate admission", pair.attemptID)
			}
			pair.admission = true
		} else {
			if pair.completion {
				t.Fatalf("attempt %s has duplicate completion", pair.attemptID)
			}
			pair.completion = true
			pair.result = payload.Result
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate due attempt journal evidence: %v", err)
	}
	if len(pairs) != len(backupSetIDs) {
		t.Fatalf("due attempt pair count got %d want %d: %#v", len(pairs), len(backupSetIDs), pairs)
	}
	for index, pair := range pairs {
		if pair.backupID != backupSetIDs[index].String() ||
			!pair.admission ||
			!pair.completion ||
			pair.result != terminalResults[index] {
			t.Fatalf("due attempt pair %d got %#v want backup=%s result=%s", index, pair, backupSetIDs[index], terminalResults[index])
		}
	}

	var auditCount int
	if err := db.QueryRowContext(context.Background(), `
SELECT count(*)
FROM deployment_admin_audit_events
WHERE request_id = $1
  AND event_source = 'operator.recovery.restore_verify_due'
  AND COALESCE(after_json->>'attempt_id', '') <> ''
`, operationID).Scan(&auditCount); err != nil {
		t.Fatalf("count due attempt audit evidence: %v", err)
	}
	if auditCount != len(backupSetIDs) {
		t.Fatalf("due attempt audit count got %d want %d", auditCount, len(backupSetIDs))
	}
}

func requireOperatorBackupVerificationState(t testing.TB, dsn string, backupSetID uuid.UUID, want recovery.VerificationState) {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open sql DB for backup verification state check: %v", err)
	}
	defer db.Close()
	var state string
	var verifiedAt sql.NullTime
	if err := db.QueryRowContext(context.Background(), `
SELECT verification_state, last_verified_restore_at
FROM backup_sets
WHERE backup_set_id = $1
`, backupSetID).Scan(&state, &verifiedAt); err != nil {
		t.Fatalf("query backup verification state: %v", err)
	}
	if state != string(want) {
		t.Fatalf("backup verification state got %s want %s", state, want)
	}
	if want == recovery.VerificationVerified && !verifiedAt.Valid {
		t.Fatalf("verified backup is missing last_verified_restore_at")
	}
}

type operatorExplicitConfigFixture struct {
	path          string
	objectRoot    string
	backupRoot    string
	temporaryWork string
}

type operatorObjectBlobFixture struct {
	objectBlobID uuid.UUID
	incidentID   uuid.UUID
	recordID     uuid.UUID
	storageKey   string
	storageRef   string
	body         []byte
}

func seedOperatorObjectBlob(t testing.TB, dsn string, actorID uuid.UUID, body []byte) operatorObjectBlobFixture {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open sql DB for object blob seed: %v", err)
	}
	defer db.Close()
	now := time.Now().UTC()
	incidentID := uuid.New()
	recordID := uuid.New()
	blobID := uuid.New()
	storageKey, err := blobref.ObjectBlobStorageKey(incidentID, blobID, uuid.New())
	if err != nil {
		t.Fatalf("build Evidence blob storage key: %v", err)
	}
	sum := sha256.Sum256(body)
	sha := hex.EncodeToString(sum[:])
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO incidents (id, incident_key, incident_key_canonical, title, status, created_by_user_id, updated_by_user_id, created_at, updated_at)
VALUES ($1, $2, $2, $3, 'active', $4, $4, $5, $5)
`, incidentID, "operator-"+blobID.String(), "Operator object fixture", actorID, now); err != nil {
		t.Fatalf("insert operator object incident: %v", err)
	}
	envelopetest.InsertEnvelope(t, db, envelopetest.Envelope{
		RecordID: recordID, IncidentID: incidentID, RecordType: "evidence", CreatedBy: actorID, CreatedAt: now,
	})
	contentType := "application/octet-stream"
	blobfixture.Seed(t, mustOpenOperatorPool(t, dsn), blobfixture.Spec{
		ObjectBlobID: blobID, IncidentID: incidentID, CreatedByUserID: actorID,
		State: blobfixture.Available, StorageKey: storageKey, ByteSize: int64(len(body)),
		ObservedSHA256Hex: &sha, ObservedContentType: &contentType, CreatedAt: now,
	})
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO evidence (
    record_id, incident_id, title, lifecycle_state, upload_state,
    storage_ref, blob_hash, object_blob_id, requested_at, received_at, created_at, updated_at
) VALUES ($1, $2, 'Operator object evidence', 'available', 'available', $3, $4, $5, $6, $6, $6, $6)
`, recordID, incidentID, "object://"+blobID.String(), sha, blobID, now); err != nil {
		t.Fatalf("insert operator evidence row: %v", err)
	}
	return operatorObjectBlobFixture{
		objectBlobID: blobID,
		incidentID:   incidentID,
		recordID:     recordID,
		storageKey:   storageKey,
		storageRef:   "object://" + blobID.String(),
		body:         append([]byte(nil), body...),
	}
}

func injectedOperatorBinary(t testing.TB) string {
	t.Helper()

	bin := strings.TrimSpace(os.Getenv("CARTULARY_OPERATOR_BIN"))
	if bin == "" {
		t.Fatalf("CARTULARY_OPERATOR_BIN is required; run the owning public Make target")
	}
	if !filepath.IsAbs(bin) {
		bin = checkout.Path(t, bin)
	}
	info, err := os.Stat(bin)
	if err != nil {
		t.Fatalf("CARTULARY_OPERATOR_BIN is not usable: %v", err)
	}
	if info.IsDir() {
		t.Fatalf("CARTULARY_OPERATOR_BIN must be a file, got directory: %s", bin)
	}
	if runtime.GOOS != "windows" && info.Mode()&0o111 == 0 {
		t.Fatalf("CARTULARY_OPERATOR_BIN is not executable: %s", bin)
	}
	return bin
}

// operatorProcessSettlement is kept back from the test deadline, so a hung
// operator is killed and reported before the test binary's own timeout.
const operatorProcessSettlement = 30 * time.Second

// operatorProcessFallback bounds a child when the test has no deadline.
const operatorProcessFallback = 5 * time.Minute

// operatorProcessBound is a hang guard only. No caller asserts operator
// timing, so the bound follows the test's remaining deadline instead of a
// fixed duration that host load can exceed.
func operatorProcessBound(t testing.TB) time.Duration {
	if test, ok := t.(interface{ Deadline() (time.Time, bool) }); ok {
		if deadline, bounded := test.Deadline(); bounded {
			return max(time.Until(deadline)-operatorProcessSettlement, time.Second)
		}
	}
	return operatorProcessFallback
}

func runOperatorBinary(t testing.TB, bin string, env map[string]string, args ...string) (string, string, int) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), operatorProcessBound(t))
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = checkout.Root(t)
	cmd.Env = append(os.Environ(), envPairs(env)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return stdout.String(), stderr.String(), 0
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return stdout.String(), stderr.String(), exitErr.ExitCode()
	}
	t.Fatalf("run operator binary: %v\nstdout=%s\nstderr=%s", err, stdout.String(), stderr.String())
	return "", "", 1
}

// runOperatorBinaryWithClosedProgressReader runs the operator with a standard
// error pipe whose read end is already closed, so every progress write fails.
// It returns standard output, the process state text and the exit code, which
// is -1 when a signal ended the process.
func runOperatorBinaryWithClosedProgressReader(t testing.TB, bin string, env map[string]string, args ...string) (string, string, int) {
	t.Helper()

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = writer.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), operatorProcessBound(t))
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = checkout.Root(t)
	cmd.Env = append(os.Environ(), envPairs(env)...)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = writer
	err = cmd.Run()
	if err == nil {
		return stdout.String(), cmd.ProcessState.String(), 0
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return stdout.String(), exitErr.ProcessState.String(), exitErr.ExitCode()
	}
	t.Fatalf("run operator binary with a closed progress reader: %v\nstdout=%s", err, stdout.String())
	return "", "", 1
}

func operatorExplicitConfig(t testing.TB, dsn string, purpose postgres.Purpose) operatorExplicitConfigFixture {
	t.Helper()

	roots := configtest.SetupTempRoots(t)
	configtest.BindPostgresDSNToDatabaseRoot(t, roots.Paths["CARTULARY__ROOTS__DATABASE_STORAGE__PATH"], dsn, purpose)
	contents := string(fixtures.MustRead("config", "valid.toml"))
	replacements := map[string]string{
		"/var/lib/cartulary/postgres":         roots.Paths["CARTULARY__ROOTS__DATABASE_STORAGE__PATH"],
		"/var/lib/cartulary/object-store":     roots.Paths["CARTULARY__ROOTS__OBJECT_STORAGE__PATH"],
		"/var/lib/cartulary/backups":          roots.Paths["CARTULARY__ROOTS__BACKUP_STORAGE__PATH"],
		"/var/lib/cartulary/reference-packs":  roots.Paths["CARTULARY__ROOTS__REFERENCE_PACK_STORAGE__PATH"],
		"/var/lib/cartulary/tmp":              roots.Paths["CARTULARY__ROOTS__TEMPORARY_WORK__PATH"],
		"/var/lib/cartulary/exports":          roots.Paths["CARTULARY__ROOTS__EXPORT_OUTPUTS__PATH"],
		"/etc/cartulary/bootstrap-admin.json": fixtures.Path("bootstrap-admin", "canonical.json"),
	}
	for oldValue, newValue := range replacements {
		contents = strings.ReplaceAll(contents, oldValue, newValue)
	}
	configPath := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(configPath, []byte(contents), 0o644); err != nil {
		t.Fatalf("write explicit operator config: %v", err)
	}
	return operatorExplicitConfigFixture{
		path:          configPath,
		objectRoot:    roots.Paths["CARTULARY__ROOTS__OBJECT_STORAGE__PATH"],
		backupRoot:    roots.Paths["CARTULARY__ROOTS__BACKUP_STORAGE__PATH"],
		temporaryWork: roots.Paths["CARTULARY__ROOTS__TEMPORARY_WORK__PATH"],
	}
}

func operatorManagedS3Config(t testing.TB, dsn string, serviceRef string, purpose postgres.Purpose) operatorExplicitConfigFixture {
	t.Helper()

	roots := configtest.SetupTempRoots(t)
	configtest.BindPostgresDSNToDatabaseRoot(t, roots.Paths["CARTULARY__ROOTS__DATABASE_STORAGE__PATH"], dsn, purpose)
	contents := string(fixtures.MustRead("config", "valid.toml"))
	contents = strings.Replace(contents, `deployment_profile = "disconnected"`, `deployment_profile = "on_prem"`, 1)
	replacements := map[string]string{
		"/var/lib/cartulary/postgres":         roots.Paths["CARTULARY__ROOTS__DATABASE_STORAGE__PATH"],
		"/var/lib/cartulary/backups":          roots.Paths["CARTULARY__ROOTS__BACKUP_STORAGE__PATH"],
		"/var/lib/cartulary/reference-packs":  roots.Paths["CARTULARY__ROOTS__REFERENCE_PACK_STORAGE__PATH"],
		"/var/lib/cartulary/tmp":              roots.Paths["CARTULARY__ROOTS__TEMPORARY_WORK__PATH"],
		"/var/lib/cartulary/exports":          roots.Paths["CARTULARY__ROOTS__EXPORT_OUTPUTS__PATH"],
		"/etc/cartulary/bootstrap-admin.json": fixtures.Path("bootstrap-admin", "canonical.json"),
	}
	for oldValue, newValue := range replacements {
		contents = strings.ReplaceAll(contents, oldValue, newValue)
	}
	objectBlock := strings.Join([]string{
		"[roots.object_storage]",
		"binding_kind = \"filesystem_root\"",
		"path = \"/var/lib/cartulary/object-store\"",
	}, "\n")
	managedBlock := strings.Join([]string{
		"[roots.object_storage]",
		"binding_kind = \"managed_service\"",
		"service_ref = \"" + serviceRef + "\"",
	}, "\n")
	contents = strings.Replace(contents, objectBlock, managedBlock, 1)
	configPath := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(configPath, []byte(contents), 0o644); err != nil {
		t.Fatalf("write managed S3 operator config: %v", err)
	}
	return operatorExplicitConfigFixture{
		path:          configPath,
		objectRoot:    roots.Paths["CARTULARY__ROOTS__OBJECT_STORAGE__PATH"],
		backupRoot:    roots.Paths["CARTULARY__ROOTS__BACKUP_STORAGE__PATH"],
		temporaryWork: roots.Paths["CARTULARY__ROOTS__TEMPORARY_WORK__PATH"],
	}
}

func operatorConfigVariant(t testing.TB, base operatorExplicitConfigFixture, replacements map[string]string) operatorExplicitConfigFixture {
	t.Helper()

	body, err := os.ReadFile(base.path)
	if err != nil {
		t.Fatalf("read base operator config: %v", err)
	}
	contents := string(body)
	for oldValue, newValue := range replacements {
		contents = strings.ReplaceAll(contents, oldValue, newValue)
	}
	configPath := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(configPath, []byte(contents), 0o644); err != nil {
		t.Fatalf("write operator config variant: %v", err)
	}
	return operatorExplicitConfigFixture{
		path:       configPath,
		objectRoot: base.objectRoot,
		backupRoot: base.backupRoot,
	}
}

func mergeOperatorEnv(parts ...map[string]string) map[string]string {
	result := map[string]string{}
	for _, part := range parts {
		for key, value := range part {
			result[key] = value
		}
	}
	return result
}

func mustOpenOperatorPool(t testing.TB, dsn string) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("open operator pgx pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// holdOperatorOperationLock takes the recovery-operation lock in its own
// transaction, as another running operation would, and returns its release.
func holdOperatorOperationLock(t testing.TB, pool *pgxpool.Pool) func() {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin operation lock holder: %v", err)
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(401010)); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("hold the recovery-operation lock: %v", err)
	}
	return func() {
		t.Helper()
		if err := tx.Rollback(ctx); err != nil {
			t.Fatalf("release the recovery-operation lock: %v", err)
		}
	}
}

func loadOperatorConfig(t testing.TB, path string) configassembly.Deployment {
	t.Helper()
	return configtest.LoadPath(t, path, nil).Deployment()
}

// restoreTargetMarkerBody returns an unexpired marker for cfg's target
// bindings, issued for purpose and generationID.
func restoreTargetMarkerBody(t testing.TB, cfg configassembly.Deployment, purpose string, generationID uuid.UUID) []byte {
	t.Helper()
	now := time.Now().UTC()
	digests := recovery.TargetBindingDigestsFor(recovery.TargetBindingInputs{
		ReferencePackStorage: recovery.RootBinding{BindingKind: cfg.Roots.ReferencePackStorage.BindingKind, Path: cfg.Roots.ReferencePackStorage.Path, ServiceRef: cfg.Roots.ReferencePackStorage.ServiceRef},
		ExportOutputs:        recovery.RootBinding{BindingKind: cfg.Roots.ExportOutputs.BindingKind, Path: cfg.Roots.ExportOutputs.Path, ServiceRef: cfg.Roots.ExportOutputs.ServiceRef},
		DatabaseStorage: recovery.RootBinding{
			BindingKind: cfg.Roots.DatabaseStorage.BindingKind,
			Path:        cfg.Roots.DatabaseStorage.Path,
			ServiceRef:  cfg.Roots.DatabaseStorage.ServiceRef,
		},
		ObjectStorage: recovery.RootBinding{
			BindingKind: cfg.Roots.ObjectStorage.BindingKind,
			Path:        cfg.Roots.ObjectStorage.Path,
			ServiceRef:  cfg.Roots.ObjectStorage.ServiceRef,
		},
	})
	body, err := json.Marshal(application.RestoreTargetMarker{
		ApplicationCryptoFormat: recovery.ApplicationCryptoFormatID,
		SchemaID:                application.RestoreTargetMarkerSchemaID,
		Purpose:                 purpose,
		TargetGenerationID:      generationID.String(),
		BindingDigests:          digests,
		IssuedAt:                now.Add(-time.Minute).Format(time.RFC3339Nano),
		ExpiresAt:               now.Add(time.Hour).Format(time.RFC3339Nano),
	})
	if err != nil {
		t.Fatalf("encode restore target marker: %v", err)
	}
	return body
}

// setRestoreTargetMarker stores a marker in the target database's marker
// singleton as the database owner, outside Recovery's compare-and-swap. A nil
// generation and body clear it.
func setRestoreTargetMarker(t testing.TB, dsn string, generationID uuid.UUID, body []byte) {
	t.Helper()
	var generation *string
	if generationID != uuid.Nil {
		value := generationID.String()
		generation = &value
	}
	pool := mustOpenOperatorPool(t, dsn)
	if _, err := pool.Exec(context.Background(), `UPDATE public.recovery_target_marker SET target_generation_id=$1::uuid, marker_body=$2 WHERE singleton`, generation, body); err != nil {
		t.Fatalf("store restore target marker: %v", err)
	}
}

// writeInvalidRestoreVerificationTargetMarker stores an otherwise valid
// restore-verification marker whose purpose names a production target.
func writeInvalidRestoreVerificationTargetMarker(t testing.TB, cfg configassembly.Deployment, dsn string) {
	t.Helper()
	generationID := uuid.New()
	body := restoreTargetMarkerBody(t, cfg, application.RestoreVerificationTargetPurpose, generationID)
	body = bytes.Replace(body, []byte(`"restore_verification_target"`), []byte(`"production_target"`), 1)
	setRestoreTargetMarker(t, dsn, generationID, body)
}

// operatorDatabaseAtAnotherMigrationPosition prepares a fresh database whose
// migration ledger stands one version behind this release's head, and a
// deployment configuration for it.
func operatorDatabaseAtAnotherMigrationPosition(t testing.TB, harness *pgtest.Harness, prefix string) (*pgtest.TestDatabase, operatorExplicitConfigFixture) {
	t.Helper()
	database := harness.PrepareIsolatedDatabaseT(t, prefix)
	db, err := sql.Open("pgx", database.DSN)
	if err != nil {
		t.Fatalf("open database to move its migration ledger: %v", err)
	}
	defer db.Close()
	moved, err := db.ExecContext(context.Background(), `DELETE FROM goose_db_version WHERE version_id = (SELECT max(version_id) FROM goose_db_version)`)
	if err != nil {
		t.Fatalf("move migration ledger back: %v", err)
	}
	if rows, err := moved.RowsAffected(); err != nil || rows != 1 {
		t.Fatalf("moved %d migration ledger rows (%v); want the head's 1", rows, err)
	}
	return database, operatorExplicitConfig(t, database.DSN, postgres.PurposeRecovery)
}

// requireOperatorTargetRefusedUntouched runs one restore command against a
// target at another migration position than the selected backup's. The
// command must be refused with that reason, and the target must hold what it
// held before: no restored row and the same target control row, so no marker.
func requireOperatorTargetRefusedUntouched(t testing.TB, dsn string, operation string, run func() (string, string, int)) {
	t.Helper()
	ctx := context.Background()
	pool := mustOpenOperatorPool(t, dsn)
	before, err := recovery.ReadTargetControl(ctx, pool)
	if err != nil {
		t.Fatalf("read target control before the refused %s: %v", operation, err)
	}
	stdout, stderr, exitCode := run()
	requireOperatorRecoveryFailure(t, stdout, stderr, exitCode, operation, 3, "unsafe_restore_target", "target_migration_position_mismatch")
	requireOperatorRestoreTargetUnmutated(t, dsn)
	after, err := recovery.ReadTargetControl(ctx, pool)
	if err != nil {
		t.Fatalf("read target control after the refused %s: %v", operation, err)
	}
	if after.State != before.State || after.Revision != before.Revision || after.TargetGenerationID != nil {
		t.Fatalf("refused %s changed the target control row from %+v to %+v", operation, before, after)
	}
}

func requireOperatorRestoreTargetUnmutated(t testing.TB, dsn string) {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open target sql for mutation check: %v", err)
	}
	defer db.Close()
	var rowCount int
	if err := db.QueryRowContext(context.Background(), `
SELECT
    (SELECT COUNT(*) FROM users)
  + (SELECT COUNT(*) FROM incidents)
  + (SELECT COUNT(*) FROM records)
  + (SELECT COUNT(*) FROM object_blobs)
`).Scan(&rowCount); err != nil {
		t.Fatalf("query target mutation count: %v", err)
	}
	if rowCount != 0 {
		t.Fatalf("unsafe restore-verification preflight mutated target rows, count=%d", rowCount)
	}
}

const operatorRecoveryMasterKey = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="

func operatorRecoveryEnv() map[string]string {
	return map[string]string{recovery.RecoveryMasterKeyEnv: operatorRecoveryMasterKey}
}

func newOperatorEncryptedBackupStorage(t testing.TB, root string) recovery.BackupStorage {
	t.Helper()
	rawStorage, err := recoveryassembly.NewFilesystemStorage(root)
	if err != nil {
		t.Fatalf("create operator backup storage: %v", err)
	}
	key, err := recovery.ParseRecoveryEncryptionKey(operatorRecoveryMasterKey)
	if err != nil {
		t.Fatalf("parse operator recovery key: %v", err)
	}
	storage, err := recovery.NewEncryptedBackupStorage(rawStorage, key)
	if err != nil {
		t.Fatalf("create encrypted operator backup storage: %v", err)
	}
	return storage
}

func seedOperatorUser(t testing.TB, dsn string, email string, deploymentAdmin bool, active bool) uuid.UUID {
	t.Helper()

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open sql DB for operator user seed: %v", err)
	}
	defer db.Close()
	var userID uuid.UUID
	if err := db.QueryRowContext(context.Background(), `
INSERT INTO users (email, display_name, password_hash, mfa_required, is_active, is_deployment_admin)
VALUES ($1, $2, 'not-used-by-operator', false, $3, $4)
RETURNING id
`, email, email, active, deploymentAdmin).Scan(&userID); err != nil {
		t.Fatalf("seed operator user %s: %v", email, err)
	}
	return userID
}

func seedOperatorIncident(t testing.TB, dsn string, actorID uuid.UUID, incidentKey string) uuid.UUID {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open sql DB for operator incident seed: %v", err)
	}
	defer db.Close()
	incidentID := uuid.New()
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO incidents (
    id,
    incident_key,
    incident_key_canonical,
    title,
    status,
    created_by_user_id,
    updated_by_user_id
)
VALUES ($1, $2, lower($2), $2, 'active', $3, $3)
`, incidentID, incidentKey, actorID); err != nil {
		t.Fatalf("seed operator incident %s: %v", incidentKey, err)
	}
	return incidentID
}

func envPairs(env map[string]string) []string {
	pairs := make([]string, 0, len(env))
	for key, value := range env {
		pairs = append(pairs, key+"="+value)
	}
	return pairs
}

// requireOperationIdentityReuse retries backup creation and export with
// operation IDs that already hold journal evidence. A retried succeeded backup
// creation replays its result and writes nothing. Every other retry fails
// closed with journal_write_failed and writes nothing. The caller's later
// latest-backup check confirms that the replay published no new backup set.
func requireOperationIdentityReuse(t *testing.T, operatorBin string, env map[string]string, dsn string, sourceConfigPath string, created operatorRecoveryResult, exported operatorRecoveryResult) {
	t.Helper()
	retriedAt := time.Now().UTC()
	stdout, stderr, exitCode := runOperatorBinary(t, operatorBin, env,
		"backup", "create", "--source-config-file", sourceConfigPath, "--operation-id", created.OperationID, "--progress", "jsonl")
	if exitCode != 0 {
		t.Fatalf("backup create replay failed: exit=%d stdout=%s stderr=%s", exitCode, stdout, stderr)
	}
	replayed := decodeOperatorRecoveryResult(t, stdout)
	requireOperatorRecoverySuccess(t, replayed, "backup_create", *created.BackupSetID)
	requireOperatorReplayedResult(t, created, replayed)
	requireOperatorRecoveryArtifactKind(t, replayed, "backup_attestation", "cartulary.backup_attestation.v1", 1)
	requireOperatorRecoveryProgress(t, stderr, created.OperationID, []string{"preflight", "journal_write", "finalize"})
	requireOperatorJournalHistory(t, dsn, created.OperationID, "backup_create", []string{"started", "succeeded"})

	retryDirectory := filepath.Join(t.TempDir(), "retried-export")
	stdout, stderr, exitCode = runOperatorBinary(t, operatorBin, env,
		"backup", "export", "latest", "--source-config-file", sourceConfigPath, "--output-directory", retryDirectory, "--operation-id", exported.OperationID)
	requireOperatorRecoveryFailure(t, stdout, stderr, exitCode, "backup_export_latest", 4, "backup_export_failed", "journal_write_failed")
	// A refused retry answers for itself: the record holds another outcome.
	requireOwnTimes := func(stdout string) {
		t.Helper()
		if refused := decodeOperatorRecoveryResult(t, stdout); refused.StartedAt.Before(retriedAt) {
			t.Errorf("refused %s retry of %s states %s..%s", refused.Operation, retriedAt, refused.StartedAt, refused.CompletedAt)
		}
	}
	requireOwnTimes(stdout)
	if _, err := os.Lstat(retryDirectory); !os.IsNotExist(err) {
		t.Fatal("refused export retry touched its output directory", err)
	}
	requireOperatorJournalHistory(t, dsn, exported.OperationID, "backup_export_latest", []string{"started", "succeeded"})

	pool := mustOpenOperatorPool(t, dsn)
	key, err := recovery.ParseRecoveryEncryptionKey(operatorRecoveryMasterKey)
	if err != nil {
		t.Fatal(err)
	}
	repository, err := recoveryassembly.NewRecoveryEvidenceRepository(pool, func() (recovery.RecoveryEncryptionKey, error) { return key, nil })
	if err != nil {
		t.Fatal(err)
	}
	for _, operation := range []struct {
		name, code, reason string
		args               func() []string
	}{
		{"backup_create", "backup_create_failed", "backup_publication_failed", func() []string {
			return []string{"backup", "create", "--source-config-file", sourceConfigPath}
		}},
		{"backup_export_latest", "backup_export_failed", "transfer_copy_failed", func() []string {
			return []string{"backup", "export", "latest", "--source-config-file", sourceConfigPath, "--output-directory", filepath.Join(t.TempDir(), "export")}
		}},
	} {
		for _, prior := range []string{"started", "failed"} {
			operationID := uuid.New()
			startedAt := time.Now().UTC().Add(-time.Hour)
			admission := application.RecoveryAdmissionRecord{OperationID: operationID, Operation: application.Operation(operation.name), StartedAt: startedAt}
			if admission.Operation == application.OperationBackupCreate {
				candidate := uuid.New()
				admission.BackupSetID = &candidate
			}
			if _, err := repository.AppendAdmission(context.Background(), admission, application.AdmitUnused); err != nil {
				t.Fatal(err)
			}
			want := []string{"started"}
			if prior == "failed" {
				code, reason := operation.code, operation.reason
				if err := repository.AppendCompletion(context.Background(), application.RecoveryCompletionRecord{
					OperationID: operationID, Operation: application.Operation(operation.name), StartedAt: startedAt, CompletedAt: startedAt.Add(time.Minute),
					Result: application.ResultFailed, ArtifactCounts: []application.ArtifactCount{}, ErrorCode: &code, ErrorReason: &reason,
				}); err != nil {
					t.Fatal(err)
				}
				want = append(want, "failed")
			}
			stdout, stderr, exitCode := runOperatorBinary(t, operatorBin, env, append(operation.args(), "--operation-id", operationID.String())...)
			category := "backup_create_failed"
			if operation.name == "backup_export_latest" {
				category = "backup_export_failed"
			}
			requireOperatorRecoveryFailure(t, stdout, stderr, exitCode, operation.name, 4, category, "journal_write_failed")
			requireOwnTimes(stdout)
			requireOperatorJournalHistory(t, dsn, operationID.String(), operation.name, want)
		}
	}
}

// requireOperatorJournalHistory checks the exact journal results and the
// single audit summary recorded for one operation identity.
func requireOperatorJournalHistory(t testing.TB, dsn string, operationID string, operation string, want []string) {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.QueryContext(context.Background(), `SELECT result FROM operator_recovery_journal WHERE operation_id = $1::uuid AND operation = $2 ORDER BY created_at, operator_recovery_journal_id`, operationID, operation)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var result string
		if err := rows.Scan(&result); err != nil {
			t.Fatal(err)
		}
		got = append(got, result)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("%s %s journal results %v; want %v", operation, operationID, got, want)
	}
	var audits int
	if err := db.QueryRowContext(context.Background(), `SELECT count(*) FROM deployment_admin_audit_events WHERE request_id = $1`, operationID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if wantAudits := len(want) - 1; audits != wantAudits {
		t.Fatalf("%s %s audit summaries %d; want %d", operation, operationID, audits, wantAudits)
	}
}
