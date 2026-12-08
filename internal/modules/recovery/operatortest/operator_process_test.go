package operatortest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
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
	if _, err := db.ExecContext(ctx, `
INSERT INTO collaboration_event_intents (
    intent_key, incident_id, event_family, canonical_payload, source_identity,
    mutation_ordinal, attempt_count, next_attempt_at, last_error_code,
    created_at, updated_at
) VALUES ($1, $2, $3, $4::jsonb, $5, 0, 12, $6, 'invalid_event_payload', $6, $6)
`, "job_progress:operator-collaboration-requeue", incidentID, "job_progress", intentPayload, "job:operator-collaboration-requeue", seededAt); err != nil {
		t.Fatalf("insert collaboration operator intent: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
INSERT INTO collaboration_incident_stream_cursors (
    incident_id, high_water_stream_seq, failure_count, quarantined_at,
    quarantine_reason, updated_at
) VALUES ($1, 0, 12, $2, 'invalid_event_payload', $2)
`, incidentID, seededAt); err != nil {
		t.Fatalf("insert collaboration operator cursor: %v", err)
	}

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

	backupStorage := newOperatorEncryptedBackupStorage(t, sourceConfig.backupRoot)
	stateCatalog, err := recoveryassembly.CurrentRecoveryStateCatalog()
	if err != nil {
		t.Fatalf("build recovery state catalog: %v", err)
	}
	reloaded, err := recovery.NewBackupCatalog(
		recovery.NewStore(mustOpenOperatorPool(t, sourceDB.DSN)),
		backupStorage,
		operatorExtensionBackupCatalog(t),
		stateCatalog,
	).RestoreCandidateBackup(ctx, time.Now().UTC().Add(time.Minute))
	if err != nil {
		t.Fatalf("created backup did not remain selectable and durable: %v", err)
	}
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

	stdout, stderr, exitCode := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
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
	if replayPayload.OperationID != payload.OperationID {
		t.Fatalf("terminal replay changed operation identity: first=%s replay=%s", payload.OperationID, replayPayload.OperationID)
	}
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
	seedOperatorRecoveryBackupSet(t, ctx, sourcePool, sourceConfig, backupStorage, backupSetID, time.Now().UTC().Add(-time.Minute), "backup_restore-canonical-verify-latest")

	operatorBin := injectedOperatorBinary(t)
	writeInvalidRestoreVerificationTargetMarker(t, loadOperatorConfig(t, targetConfig.path))
	invalidMarkerStdout, invalidMarkerStderr, invalidMarkerExit := runOperatorBinary(t, operatorBin, operatorRecoveryEnv(),
		"restore-verify", "latest",
		"--source-config-file", sourceConfig.path,
		"--target-config-file", targetConfig.path,
	)
	requireOperatorRecoveryFailure(t, invalidMarkerStdout, invalidMarkerStderr, invalidMarkerExit, "restore_verify_latest", 3, "unsafe_restore_target", "target_marker_invalid")
	requireOperatorRestoreTargetUnmutated(t, targetDB.DSN)

	// Delete only the deliberately invalid fixture; the actual owner now issues
	// the successful target's marker after inspecting pristine state.
	for _, name := range []string{"restore-target-marker.json", "restore-target-generation"} {
		if err := os.Remove(filepath.Join(targetConfig.backupRoot, name)); err != nil {
			t.Fatal(err)
		}
	}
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
	matches, err := filepath.Glob(filepath.Join(
		sourceConfig.backupRoot,
		"backup_sets",
		backupSetID.String(),
		"restore-verification-*.json",
	))
	if err != nil || len(matches) != 1 {
		t.Fatalf("restore verification artifact paths got %v err=%v", matches, err)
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
		inventories, operatorExtensionBackupCatalog(t), recoverytest.ProofScratch(t))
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
	for _, value := range forbidden {
		if strings.TrimSpace(value) == "" {
			continue
		}
		if strings.Contains(afterJSON, value) {
			t.Fatalf("operator recovery audit summary exposed forbidden value %q: %s", value, afterJSON)
		}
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
	path       string
	objectRoot string
	backupRoot string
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
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO records (record_id, incident_id, record_type, created_by_user_id, created_at, updated_by_user_id, updated_at, row_version)
VALUES ($1, $2, 'evidence', $3, $4, $3, $4, 1)
`, recordID, incidentID, actorID, now); err != nil {
		t.Fatalf("insert operator object record: %v", err)
	}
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
		path:       configPath,
		objectRoot: roots.Paths["CARTULARY__ROOTS__OBJECT_STORAGE__PATH"],
		backupRoot: roots.Paths["CARTULARY__ROOTS__BACKUP_STORAGE__PATH"],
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
		path:       configPath,
		objectRoot: roots.Paths["CARTULARY__ROOTS__OBJECT_STORAGE__PATH"],
		backupRoot: roots.Paths["CARTULARY__ROOTS__BACKUP_STORAGE__PATH"],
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

func loadOperatorConfig(t testing.TB, path string) configassembly.Deployment {
	t.Helper()
	return configtest.LoadPath(t, path, nil).Deployment()
}

func writeRestoreTargetMarker(t testing.TB, cfg configassembly.Deployment, purpose string) {
	t.Helper()
	markerPath := filepath.Join(cfg.Roots.BackupStorage.Path, "restore-target-marker.json")
	generationPath := filepath.Join(cfg.Roots.BackupStorage.Path, "restore-target-generation")
	if err := os.MkdirAll(filepath.Dir(markerPath), 0o700); err != nil {
		t.Fatalf("create restore target marker directory: %v", err)
	}
	generationID := uuid.New()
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
	if err := os.WriteFile(markerPath, body, 0o600); err != nil {
		t.Fatalf("write restore target marker: %v", err)
	}
	if err := os.WriteFile(generationPath, []byte(generationID.String()+"\n"), 0o600); err != nil {
		t.Fatalf("write restore target generation proof: %v", err)
	}
}

func writeInvalidRestoreVerificationTargetMarker(t testing.TB, cfg configassembly.Deployment) {
	t.Helper()
	writeRestoreTargetMarker(t, cfg, application.RestoreVerificationTargetPurpose)
	markerPath := filepath.Join(cfg.Roots.BackupStorage.Path, "restore-target-marker.json")
	body, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatalf("read restore target marker for invalid fixture: %v", err)
	}
	body = bytes.Replace(body, []byte(`"restore_verification_target"`), []byte(`"production_target"`), 1)
	if err := os.WriteFile(markerPath, body, 0o600); err != nil {
		t.Fatalf("write invalid restore verification target marker: %v", err)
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
