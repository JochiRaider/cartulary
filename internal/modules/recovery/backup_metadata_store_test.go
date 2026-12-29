package recovery_test

import (
	"context"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

func TestBackupMetadataShapeAndRetentionFloors_Unit(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "backup_restore-u-10-01-shape")
	store := recovery.NewStore(db)
	capture := newCurrentMetadataCapture(t, db)
	ctx := context.Background()

	asOf := time.Date(2026, 5, 22, 12, 0, 0, 0, time.UTC)
	createdAt := asOf.Add(-2 * time.Hour)
	consistencyPointAt := asOf.Add(-90 * time.Minute)
	backupSetID := uuid.MustParse("00000000-0000-0000-0000-000000100101")
	retainedUntil := createdAt.Add(31 * 24 * time.Hour)

	created, err := capture.CaptureAndPublish(ctx, recovery.CaptureParams{
		BackupSetID:        backupSetID,
		ConsistencyPointAt: consistencyPointAt,
		CreatedAt:          createdAt,
		RetainedUntil:      retainedUntil,
	})
	if err != nil {
		t.Fatalf("capture successful backup metadata: %v", err)
	}
	if created.BackupSetID != backupSetID {
		t.Fatalf("backup_set_id not stable: got %s want %s", created.BackupSetID, backupSetID)
	}
	if !created.ConsistencyPointAt.Equal(consistencyPointAt) {
		t.Fatalf("unexpected consistency_point_at: got %s want %s", created.ConsistencyPointAt, consistencyPointAt)
	}
	if created.PostgresRestoreAnchor == "" || created.ObjectStoreRestoreAnchor == "" {
		t.Fatalf("successful backup metadata must include both restore anchors: %#v", created)
	}
	requireArtifactProof(t, created)
	if created.VerificationState != recovery.VerificationUnverified {
		t.Fatalf("new backup metadata must default to unverified, got %q", created.VerificationState)
	}
	if created.LastVerifiedRestoreAt != nil {
		t.Fatalf("unverified backup metadata must have null last_verified_restore_at, got %s", created.LastVerifiedRestoreAt)
	}
	requireRetentionFloor(t, created.CreatedAt, created.RetainedUntil, "retained_until")
	requireRetentionFloor(t, created.CreatedAt, created.PostgresRestoreAnchorRetainedUntil, "postgres_restore_anchor_retained_until")
	requireRetentionFloor(t, created.CreatedAt, created.ObjectStoreRestoreAnchorRetainedUntil, "object_store_restore_anchor_retained_until")

	retained, err := store.ListRetainedBackupSetMetadata(ctx)
	if err != nil {
		t.Fatalf("list retained backup metadata: %v", err)
	}
	if len(retained) != 1 || retained[0] != created {
		t.Fatalf("reloaded metadata changed stable identity or anchors:\ncreated=%#v\nretained=%#v", created, retained)
	}

	latest, err := selectedBackupSet(capture.Catalog(t).RestoreCandidateBackup(ctx, asOf))
	if err != nil {
		t.Fatalf("latest successful retained backup: %v", err)
	}
	if latest.BackupSetID != backupSetID || !latest.ConsistencyPointAt.Equal(consistencyPointAt) {
		t.Fatalf("latest lookup returned wrong backup metadata: %#v", latest)
	}
}

func TestVerificationVocabularyAndTimestampRules_Unit(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "backup_restore-u-10-01-state")
	store := recovery.NewStore(db)
	ctx := context.Background()

	createdAt := time.Date(2026, 5, 22, 10, 0, 0, 0, time.UTC)
	backupSetID := uuid.MustParse("00000000-0000-0000-0000-000000100102")
	// A backup set is published only under a backup_set_id that this
	// database's candidate register holds (Core 01 REQ-01-596).
	requireForeignKeyViolationExec(t, db, "backup_sets_backup_set_id_candidate_fkey", `
INSERT INTO backup_sets (
    backup_set_id,
    consistency_point_at,
    postgres_restore_anchor,
    object_store_restore_anchor,
    postgres_artifact_key,
    postgres_artifact_sha256,
    postgres_artifact_size_bytes,
    object_store_artifact_key,
    object_store_artifact_sha256,
    object_store_artifact_size_bytes,
    integrity_manifest_key,
    integrity_manifest_sha256,
    integrity_manifest_size_bytes,
    created_at,
    retained_until,
    postgres_restore_anchor_retained_until,
    object_store_restore_anchor_retained_until
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
`, validBackupSetInsertArgs(backupSetID, createdAt, createdAt.Add(30*24*time.Hour), createdAt.Add(30*24*time.Hour), createdAt.Add(30*24*time.Hour))...)
	if err := recovery.RecordBackupCandidate(ctx, db, backupSetID, uuid.New(), createdAt); err != nil {
		t.Fatal(err)
	}
	var (
		state        string
		verifiedTime pgtype.Timestamptz
	)
	if err := db.QueryRow(ctx, `
INSERT INTO backup_sets (
    backup_set_id,
    consistency_point_at,
    postgres_restore_anchor,
    object_store_restore_anchor,
    postgres_artifact_key,
    postgres_artifact_sha256,
    postgres_artifact_size_bytes,
    object_store_artifact_key,
    object_store_artifact_sha256,
    object_store_artifact_size_bytes,
    integrity_manifest_key,
    integrity_manifest_sha256,
    integrity_manifest_size_bytes,
    created_at,
    retained_until,
    postgres_restore_anchor_retained_until,
    object_store_restore_anchor_retained_until
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
RETURNING verification_state, last_verified_restore_at
`, validBackupSetInsertArgs(backupSetID, createdAt, createdAt.Add(30*24*time.Hour), createdAt.Add(30*24*time.Hour), createdAt.Add(30*24*time.Hour))...).Scan(&state, &verifiedTime); err != nil {
		t.Fatalf("insert backup metadata using DB defaults: %v", err)
	}
	if state != string(recovery.VerificationUnverified) {
		t.Fatalf("verification_state default got %q want %q", state, recovery.VerificationUnverified)
	}
	if verifiedTime.Valid {
		t.Fatalf("unverified default must leave last_verified_restore_at null, got %s", verifiedTime.Time)
	}

	requireCheckViolationExec(t, db, "backup_sets_verification_state_check", `
UPDATE backup_sets
   SET verification_state = 'pending',
       last_verified_restore_at = NULL
 WHERE backup_set_id = $1
`, backupSetID)

	requireCheckViolationExec(t, db, "backup_sets_verification_timestamp_check", `
UPDATE backup_sets
   SET verification_state = 'verified',
       last_verified_restore_at = NULL
 WHERE backup_set_id = $1
`, backupSetID)

	completion := func(state recovery.VerificationState, completedAt time.Time) recovery.CreateRestoreVerificationRunParams {
		params := recovery.CreateRestoreVerificationRunParams{
			RestoreVerificationRunID: uuid.New(),
			BackupSetID:              backupSetID, StartedAt: completedAt.Add(-time.Minute), CompletedAt: completedAt,
			VerificationState: state, VerificationBasisSHA256: strings.Repeat("a", 64),
		}
		if state == recovery.VerificationFailed {
			params.FailureReason, params.FailureMessage = "restore_verification_failed", "restore verification failed"
		}
		return params
	}
	// A completion records an outcome, so neither an unknown state nor
	// "unverified" is admitted.
	for _, state := range []recovery.VerificationState{"pending", recovery.VerificationUnverified} {
		if _, err := store.RecordRestoreVerificationCompletion(ctx, completion(state, createdAt.Add(2*time.Hour))); !errors.Is(err, recovery.ErrInvalidVerificationState) {
			t.Fatalf("%s completion error got %v want %v", state, err, recovery.ErrInvalidVerificationState)
		}
	}

	verifiedAt := createdAt.Add(3 * time.Hour)
	verified, err := store.RecordRestoreVerificationCompletion(ctx, completion(recovery.VerificationVerified, verifiedAt))
	if err != nil {
		t.Fatalf("set verified state: %v", err)
	}
	if verified.VerificationState != recovery.VerificationVerified || verified.LastVerifiedRestoreAt == nil || !verified.LastVerifiedRestoreAt.Equal(verifiedAt) {
		t.Fatalf("verified transition did not persist timestamp: %#v", verified)
	}

	failedAt := createdAt.Add(4 * time.Hour)
	failed, err := store.RecordRestoreVerificationCompletion(ctx, completion(recovery.VerificationFailed, failedAt))
	if err != nil {
		t.Fatalf("set failed state: %v", err)
	}
	if failed.VerificationState != recovery.VerificationFailed || failed.LastVerifiedRestoreAt == nil || !failed.LastVerifiedRestoreAt.Equal(failedAt) {
		t.Fatalf("failed transition did not persist timestamp: %#v", failed)
	}
}

func TestRestoreVerificationAtomicCompletion(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "backup_restore-u-10-04-verification")
	store := recovery.NewStore(db)
	capture := newCurrentMetadataCapture(t, db)
	ctx := context.Background()

	asOf := time.Date(2026, 5, 22, 12, 0, 0, 0, time.UTC)
	createdAt := asOf.Add(-2 * time.Hour)
	backupSetID := uuid.MustParse("00000000-0000-0000-0000-000000100401")
	backupSet, err := capture.CaptureAndPublish(ctx, recovery.CaptureParams{
		BackupSetID:        backupSetID,
		ConsistencyPointAt: asOf.Add(-time.Hour),
		CreatedAt:          createdAt,
		RetainedUntil:      createdAt.Add(31 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("capture backup set for restore verification due selection: %v", err)
	}
	basisA, err := recovery.RestoreVerificationBasis{
		ApplicationCryptoFormat: recovery.ApplicationCryptoFormatID, MechanismID: "test.v1",
		DatabaseBindingSHA256: recovery.SHA256String("database"), ObjectStoreBindingSHA256: recovery.SHA256String("objects"),
		ReferencePackStorageBindingSHA256: recovery.SHA256String("reference-packs"), ExportOutputsBindingSHA256: recovery.SHA256String("exports"),
		BackupStorageBindingSHA256: recovery.SHA256String("root-a"), RecoveryStateCatalogSHA256: currentStateCatalog(t).DigestSHA256(), CodecRegistrySHA256: recovery.CodecRegistrySHA256(),
	}.SHA256()
	if err != nil {
		t.Fatalf("basis A: %v", err)
	}
	completedAt := asOf.Add(-6 * 24 * time.Hour)
	runID := uuid.MustParse("00000000-0000-0000-0000-000000100402")
	completed, err := store.RecordRestoreVerificationCompletion(ctx, recovery.CreateRestoreVerificationRunParams{
		RestoreVerificationRunID: runID,
		BackupSetID:              backupSet.BackupSetID,
		StartedAt:                completedAt.Add(-2 * time.Minute),
		CompletedAt:              completedAt,
		VerificationState:        recovery.VerificationVerified,
		VerificationBasisSHA256:  basisA,
	})
	if err != nil {
		t.Fatalf("record restore verification completion: %v", err)
	}
	if completed.VerificationState != recovery.VerificationVerified ||
		completed.LastVerifiedRestoreAt == nil ||
		!completed.LastVerifiedRestoreAt.Equal(completedAt) ||
		completed.LastVerificationBasisSHA256 != basisA {
		t.Fatalf("restore verification completion did not atomically update backup set: %#v", completed)
	}
	var runBackupSetID uuid.UUID
	var runState, runBasis string
	if err := db.QueryRow(ctx, `
SELECT backup_set_id, verification_state, verification_basis_sha256
  FROM restore_verification_runs
 WHERE restore_verification_run_id = $1
`, runID).Scan(&runBackupSetID, &runState, &runBasis); err != nil {
		t.Fatalf("read restore verification run: %v", err)
	}
	if runBackupSetID != backupSetID ||
		recovery.VerificationState(runState) != recovery.VerificationVerified ||
		runBasis != basisA {
		t.Fatalf("restore verification run history not persisted: %s %s %s", runBackupSetID, runState, runBasis)
	}

	// The run row is what makes a run's stored artifact evidence, so it is
	// looked up by backup set and run ID, and a completion needs its run ID.
	unrecorded := uuid.MustParse("00000000-0000-0000-0000-000000100403")
	for name, test := range map[string]struct {
		backupSetID uuid.UUID
		runIDs      []uuid.UUID
		want        []uuid.UUID
	}{
		"the recorded run among others": {backupSetID, []uuid.UUID{unrecorded, runID}, []uuid.UUID{runID}},
		"an unrecorded run":             {backupSetID, []uuid.UUID{unrecorded}, []uuid.UUID{}},
		"another backup set":            {uuid.MustParse("00000000-0000-0000-0000-000000100404"), []uuid.UUID{runID}, []uuid.UUID{}},
		"no run IDs":                    {backupSetID, nil, []uuid.UUID{}},
	} {
		got, err := store.RecordedRestoreVerificationRuns(ctx, test.backupSetID, test.runIDs)
		if err != nil || !slices.Equal(got, test.want) {
			t.Fatalf("recorded runs for %s got %v err=%v want %v", name, got, err, test.want)
		}
	}
	if _, err := store.RecordRestoreVerificationCompletion(ctx, recovery.CreateRestoreVerificationRunParams{
		BackupSetID: backupSet.BackupSetID, StartedAt: completedAt, CompletedAt: completedAt.Add(time.Minute),
		VerificationState: recovery.VerificationVerified, VerificationBasisSHA256: basisA,
	}); !errors.Is(err, recovery.ErrInvalidBackupMetadata) {
		t.Fatalf("completion without a run ID got %v want %v", err, recovery.ErrInvalidBackupMetadata)
	}
	var runs int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM restore_verification_runs WHERE backup_set_id = $1`, backupSetID).Scan(&runs); err != nil || runs != 1 {
		t.Fatalf("restore verification runs after a refused completion: %d %v", runs, err)
	}
}

func TestLatestSuccessfulRetainedBackupRequiresTwentyFourHourFloor_Unit(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "backup_restore-u-10-01-latest")
	store := recovery.NewStore(db)
	capture := newCurrentMetadataCapture(t, db)
	ctx := context.Background()

	asOf := time.Date(2026, 5, 22, 12, 0, 0, 0, time.UTC)
	staleCreatedAt := asOf.Add(-26 * time.Hour)
	staleBackupSetID := uuid.MustParse("00000000-0000-0000-0000-000000100103")
	if _, err := capture.CaptureAndPublish(ctx, recovery.CaptureParams{
		BackupSetID:        staleBackupSetID,
		ConsistencyPointAt: asOf.Add(-25 * time.Hour),
		CreatedAt:          staleCreatedAt,
		RetainedUntil:      staleCreatedAt.Add(31 * 24 * time.Hour),
	}); err != nil {
		t.Fatalf("create stale retained backup metadata: %v", err)
	}

	catalog := capture.Catalog(t)
	if _, err := catalog.RestoreCandidateBackup(ctx, asOf); !errors.Is(err, recovery.ErrLatestSuccessfulBackupStale) {
		t.Fatalf("stale latest backup error got %v want %v", err, recovery.ErrLatestSuccessfulBackupStale)
	}

	// retained_until is the earliest disposal time, not a selection rule: an
	// expired set stays selectable until prune disposes of it (REQ-01-573).
	expiredCreatedAt := asOf.Add(-40 * 24 * time.Hour)
	expired, err := capture.CaptureAndPublish(ctx, recovery.CaptureParams{
		BackupSetID:        uuid.MustParse("00000000-0000-0000-0000-000000100104"),
		ConsistencyPointAt: asOf.Add(-time.Hour),
		CreatedAt:          expiredCreatedAt,
		RetainedUntil:      expiredCreatedAt.Add(30 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("create expired but otherwise fresh-looking backup metadata: %v", err)
	}
	if !expired.RetainedUntil.Before(asOf) {
		t.Fatalf("fixture is not expired: retained_until %s", expired.RetainedUntil)
	}
	if selected, err := selectedBackupSet(catalog.RestoreCandidateBackup(ctx, asOf)); err != nil || selected.BackupSetID != expired.BackupSetID {
		t.Fatalf("expired newest backup was not selected: %#v %v", selected, err)
	}

	freshCreatedAt := asOf.Add(-3 * time.Hour)
	freshBackupSetID := uuid.MustParse("00000000-0000-0000-0000-000000100105")
	fresh, err := capture.CaptureAndPublish(ctx, recovery.CaptureParams{
		BackupSetID:        freshBackupSetID,
		ConsistencyPointAt: asOf.Add(-30 * time.Minute),
		CreatedAt:          freshCreatedAt,
		RetainedUntil:      freshCreatedAt.Add(31 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("create fresh retained backup metadata: %v", err)
	}
	latest, err := selectedBackupSet(catalog.RestoreCandidateBackup(ctx, asOf))
	if err != nil {
		t.Fatalf("fresh latest backup should satisfy 24-hour floor: %v", err)
	}
	if latest.BackupSetID != fresh.BackupSetID {
		t.Fatalf("latest lookup got %s want fresh backup %s", latest.BackupSetID, fresh.BackupSetID)
	}

	// Prune step 4 disposes only of a set past retained_until that is older
	// than the newest intact set, with its verification runs. The expired set
	// survives while it, or a set older than it, is the newest intact set.
	if _, err := store.RecordRestoreVerificationCompletion(ctx, recovery.CreateRestoreVerificationRunParams{
		RestoreVerificationRunID: uuid.New(),
		BackupSetID:              expired.BackupSetID, StartedAt: asOf.Add(-20 * time.Minute), CompletedAt: asOf.Add(-10 * time.Minute),
		VerificationState: recovery.VerificationFailed, VerificationBasisSHA256: strings.Repeat("a", 64),
		FailureReason: "restore_verification_failed", FailureMessage: "restore verification failed",
	}); err != nil {
		t.Fatalf("record verification of the expired set: %v", err)
	}
	stale, listed := retainedBackupSet(t, store, staleBackupSetID)
	if !listed {
		t.Fatal("stale backup set is not listed")
	}
	for _, newest := range []recovery.BackupSet{stale, expired} {
		disposed, err := store.DisposeExpiredBackupSets(ctx, asOf, newest)
		if err != nil || len(disposed) != 0 {
			t.Fatalf("disposal with newest %s removed %v: %v", newest.BackupSetID, disposed, err)
		}
	}
	disposed, err := store.DisposeExpiredBackupSets(ctx, asOf, fresh)
	if err != nil || len(disposed) != 1 || disposed[0] != expired.BackupSetID {
		t.Fatalf("disposal with the fresh set newest removed %v want only %s: %v", disposed, expired.BackupSetID, err)
	}
	for _, id := range []uuid.UUID{staleBackupSetID, freshBackupSetID} {
		if _, listed := retainedBackupSet(t, store, id); !listed {
			t.Fatalf("disposal removed unexpired set %s", id)
		}
	}
	if _, listed := retainedBackupSet(t, store, expired.BackupSetID); listed {
		t.Fatal("disposed set is still listed")
	}
	var runs int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM restore_verification_runs WHERE backup_set_id = $1`, expired.BackupSetID).Scan(&runs); err != nil || runs != 0 {
		t.Fatalf("disposed set kept %d verification runs: %v", runs, err)
	}
	if retained, err := store.BackupSetRetained(ctx, expired.BackupSetID); err != nil || retained {
		t.Fatalf("disposed set reported retained: %v", err)
	}
	if retained, err := store.BackupSetRetained(ctx, freshBackupSetID); err != nil || !retained {
		t.Fatalf("published set reported disposed: %v", err)
	}
}

func TestDurableCatalogSkipsMetadataWithMissingArtifacts_Unit(t *testing.T) {
	ctx := context.Background()
	fixture := newCapturedBackupContractFixture(t, ctx, pgtest.Start(t), "backup_restore-u-10-01-durable-catalog", uuid.MustParse("00000000-0000-0000-0000-000000100111"))
	asOf := fixture.AsOf.Add(time.Hour)
	older := fixture.BackupSet
	captured, err := fixture.Capture.Capture(ctx, recovery.CaptureParams{
		BackupSetID:        uuid.MustParse("00000000-0000-0000-0000-000000100112"),
		ConsistencyPointAt: asOf.Add(-30 * time.Minute),
		CreatedAt:          asOf,
		RetainedUntil:      asOf.Add(31 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("capture newer durable backup: %v", err)
	}
	if err := recovery.RecordBackupCandidate(ctx, fixture.sourcePool, captured.BackupSetID, uuid.New(), asOf); err != nil {
		t.Fatalf("register newer backup candidate: %v", err)
	}
	newer, err := fixture.Store.PublishCapturedBackup(ctx, captured)
	if err != nil {
		t.Fatal(err)
	}
	catalog := recovery.NewBackupCatalog(fixture.Store, tamperedBackupStorage{
		Inner:   fixture.BackupStorage,
		Missing: map[string]bool{newer.IntegrityManifestKey: true},
	}, testExtensionBackupCatalog(t), currentStateCatalog(t), currentMigrationPosition(t))
	selected, err := selectedBackupSet(catalog.RestoreCandidateBackup(ctx, asOf))
	if err != nil {
		t.Fatalf("select latest durable backup: %v", err)
	}
	if selected.BackupSetID != older.BackupSetID {
		t.Fatalf("catalog selected %s want older durable %s over newer %s", selected.BackupSetID, older.BackupSetID, newer.BackupSetID)
	}
	boundary := older.ConsistencyPointAt.Add(24 * time.Hour)
	if _, err := catalog.RestoreCandidateBackup(ctx, boundary); err != nil {
		t.Fatal("24 hour boundary rejected", err)
	}
	if _, err := catalog.RestoreCandidateBackup(ctx, boundary.Add(time.Nanosecond)); !errors.Is(err, recovery.ErrLatestSuccessfulBackupStale) {
		t.Fatal("stale operating selection accepted", err)
	}
	intact, err := selectedBackupSet(catalog.IntactRetainedBackup(ctx, boundary.Add(time.Hour)))
	if err != nil || intact.BackupSetID != older.BackupSetID {
		t.Fatal("intact stale backup unavailable for export", err)
	}

}

func TestRetentionFloorRejectsShortMetadataAndArtifacts_Unit(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "backup_restore-u-10-01-retention")
	capture := newCurrentMetadataCapture(t, db)
	ctx := context.Background()

	createdAt := time.Date(2026, 5, 22, 10, 0, 0, 0, time.UTC)
	if _, err := capture.CaptureAndPublish(ctx, recovery.CaptureParams{
		BackupSetID:        uuid.MustParse("00000000-0000-0000-0000-000000100106"),
		ConsistencyPointAt: createdAt.Add(-time.Hour),
		CreatedAt:          createdAt,
		RetainedUntil:      createdAt.Add(29 * 24 * time.Hour),
	}); !errors.Is(err, recovery.ErrRetentionFloor) {
		t.Fatalf("short metadata retention error got %v want %v", err, recovery.ErrRetentionFloor)
	}

	requireCheckViolationExec(t, db, "backup_sets_retained_until_floor_check", `
INSERT INTO backup_sets (
    backup_set_id,
    consistency_point_at,
    postgres_restore_anchor,
    object_store_restore_anchor,
    postgres_artifact_key,
    postgres_artifact_sha256,
    postgres_artifact_size_bytes,
    object_store_artifact_key,
    object_store_artifact_sha256,
    object_store_artifact_size_bytes,
    integrity_manifest_key,
    integrity_manifest_sha256,
    integrity_manifest_size_bytes,
    created_at,
    retained_until,
    postgres_restore_anchor_retained_until,
    object_store_restore_anchor_retained_until
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
`, validBackupSetInsertArgs(uuid.MustParse("00000000-0000-0000-0000-000000100107"), createdAt, createdAt.Add(29*24*time.Hour), createdAt.Add(30*24*time.Hour), createdAt.Add(30*24*time.Hour))...)

	requireCheckViolationExec(t, db, "backup_sets_postgres_anchor_retained_until_floor_check", `
INSERT INTO backup_sets (
    backup_set_id,
    consistency_point_at,
    postgres_restore_anchor,
    object_store_restore_anchor,
    postgres_artifact_key,
    postgres_artifact_sha256,
    postgres_artifact_size_bytes,
    object_store_artifact_key,
    object_store_artifact_sha256,
    object_store_artifact_size_bytes,
    integrity_manifest_key,
    integrity_manifest_sha256,
    integrity_manifest_size_bytes,
    created_at,
    retained_until,
    postgres_restore_anchor_retained_until,
    object_store_restore_anchor_retained_until
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
`, validBackupSetInsertArgs(uuid.MustParse("00000000-0000-0000-0000-000000100108"), createdAt, createdAt.Add(30*24*time.Hour), createdAt.Add(29*24*time.Hour), createdAt.Add(30*24*time.Hour))...)
}

type tamperedBackupStorage struct {
	Inner        recovery.BackupStorage
	Missing      map[string]bool
	Replacements map[string][]byte
}

func (storage tamperedBackupStorage) WriteArtifact(ctx context.Context, key string, body []byte, contentType string) (recovery.BackupArtifactProof, error) {
	return storage.Inner.WriteArtifact(ctx, key, body, contentType)
}

func (storage tamperedBackupStorage) ReadArtifact(ctx context.Context, key string, maxBytes int64) ([]byte, error) {
	if storage.Missing[key] {
		return nil, os.ErrNotExist
	}
	if replacement, ok := storage.Replacements[key]; ok {
		return replacement, nil
	}
	return storage.Inner.ReadArtifact(ctx, key, maxBytes)
}

func (storage tamperedBackupStorage) WriteArtifactStream(ctx context.Context, request recovery.BackupArtifactStreamWriteRequest) (recovery.BackupArtifactStreamProof, error) {
	inner, err := recovery.RequireStreamingBackupStorage(storage.Inner)
	if err != nil {
		return recovery.BackupArtifactStreamProof{}, err
	}
	return inner.WriteArtifactStream(ctx, request)
}

func (storage tamperedBackupStorage) ReadArtifactStream(ctx context.Context, proof recovery.BackupArtifactStreamProof, destination io.Writer) error {
	key := proof.LogicalRef
	if storage.Missing[key] {
		return os.ErrNotExist
	}
	if replacement, ok := storage.Replacements[key]; ok {
		// A corrupted plaintext cannot satisfy the retained digest, even if its
		// surrounding storage adapter remains available.
		if recovery.SHA256String(string(replacement)) != proof.PlaintextSHA256 {
			return recovery.ErrInvalidBackupArtifact
		}
		_, err := destination.Write(replacement)
		return err
	}
	inner, err := recovery.RequireStreamingBackupStorage(storage.Inner)
	if err != nil {
		return err
	}
	return inner.ReadArtifactStream(ctx, proof, destination)
}

// ResolveArtifactStream applies the same damage as ReadArtifactStream. A
// replacement that satisfies the retained digest is the stored plaintext, so
// the wrapped storage reads it and returns the proof of its envelope.
func (storage tamperedBackupStorage) ResolveArtifactStream(ctx context.Context, identity recovery.BackupArtifactIdentity, destination io.Writer) (recovery.BackupArtifactStreamProof, error) {
	key := identity.LogicalRef
	if storage.Missing[key] {
		return recovery.BackupArtifactStreamProof{}, os.ErrNotExist
	}
	if replacement, ok := storage.Replacements[key]; ok && recovery.SHA256String(string(replacement)) != identity.PlaintextSHA256 {
		return recovery.BackupArtifactStreamProof{}, recovery.ErrInvalidBackupArtifact
	}
	inner, err := recovery.RequireStreamingBackupStorage(storage.Inner)
	if err != nil {
		return recovery.BackupArtifactStreamProof{}, err
	}
	return inner.ResolveArtifactStream(ctx, identity, destination)
}

func TestCaptureRequiresArtifactProofs_Unit(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "recovery-metadata-artifacts")
	store := recovery.NewStore(db)
	capture := newCurrentMetadataCapture(t, db)
	ctx := context.Background()
	createdAt := time.Date(2026, 5, 22, 10, 0, 0, 0, time.UTC)
	captured, err := capture.Service.Capture(ctx, recovery.CaptureParams{
		BackupSetID:        uuid.MustParse("00000000-0000-0000-0000-000000100109"),
		ConsistencyPointAt: createdAt.Add(-time.Hour), CreatedAt: createdAt,
		RetainedUntil: createdAt.Add(30 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"postgres", "objects", "integrity"} {
		t.Run(kind, func(t *testing.T) {
			invalid := captured
			switch kind {
			case "postgres":
				invalid.PostgresProof = recovery.BackupArtifactStreamProof{}
			case "objects":
				invalid.ObjectManifestProof = recovery.BackupArtifactStreamProof{}
			case "integrity":
				invalid.IntegrityProof = recovery.BackupArtifactStreamProof{}
			}
			if _, err := store.PublishCapturedBackup(ctx, invalid); !errors.Is(err, recovery.ErrInvalidBackupMetadata) {
				t.Fatalf("missing %s proof: %v", kind, err)
			}
			if _, published := retainedBackupSet(t, store, captured.BackupSetID); published {
				t.Fatal("invalid capture published metadata")
			}
		})
	}
}

func TestCaptureRequiresEncryptedBackupStorage_Unit(t *testing.T) {
	rawStorage, err := recoveryassembly.NewFilesystemStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rawStorage.Close() })
	if _, err := recovery.RequireStreamingBackupStorage(rawStorage); !errors.Is(err, recovery.ErrStreamingBackupStorage) {
		t.Fatalf("plaintext storage admitted at current streaming boundary: %v", err)
	}
}

func TestEncryptedBackupStorageFailsClosedWithWrongKey_Unit(t *testing.T) {
	root := t.TempDir()
	storage := newEncryptedBackupStorage(t, root)
	ctx := context.Background()
	proof, err := storage.WriteArtifact(ctx, "backup_sets/wrong-key/proof.json", []byte(`{"marker":"secret incident data"}`), "application/json")
	if err != nil {
		t.Fatalf("write encrypted artifact: %v", err)
	}
	rawStorage, err := recoveryassembly.NewFilesystemStorage(root)
	if err != nil {
		t.Fatalf("open raw storage: %v", err)
	}
	wrongKey, err := recovery.ParseRecoveryEncryptionKey("YWJjZGVmMDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODk=")
	if err != nil {
		t.Fatalf("parse wrong key: %v", err)
	}
	wrongStorage, err := recovery.NewEncryptedBackupStorage(rawStorage, wrongKey)
	if err != nil {
		t.Fatalf("create wrong-key storage: %v", err)
	}
	if _, err := wrongStorage.ReadArtifact(ctx, proof.Key, proof.SizeBytes); !errors.Is(err, recovery.ErrInvalidBackupArtifact) {
		t.Fatalf("wrong-key artifact proof error got %v want %v", err, recovery.ErrInvalidBackupArtifact)
	}
}

const RecoveryMasterKey = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="

func newEncryptedBackupStorage(t testing.TB, root string) recovery.BackupStorage {
	t.Helper()
	rawStorage, err := recoveryassembly.NewFilesystemStorage(root)
	if err != nil {
		t.Fatalf("create backup storage fixture: %v", err)
	}
	key, err := recovery.ParseRecoveryEncryptionKey(RecoveryMasterKey)
	if err != nil {
		t.Fatalf("parse recovery encryption key: %v", err)
	}
	storage, err := recovery.NewEncryptedBackupStorage(rawStorage, key)
	if err != nil {
		t.Fatalf("create encrypted backup storage fixture: %v", err)
	}
	t.Cleanup(func() {
		if err := recovery.CloseBackupStorage(storage); err != nil {
			t.Error(err)
		}
	})
	return storage
}

func requireArtifactProof(t *testing.T, backupSet recovery.BackupSet) {
	t.Helper()
	if backupSet.PostgresArtifactKey == "" || backupSet.ObjectStoreArtifactKey == "" || backupSet.IntegrityManifestKey == "" {
		t.Fatalf("backup metadata must include artifact keys: %#v", backupSet)
	}
	if len(backupSet.PostgresArtifactSHA256) != 64 || len(backupSet.ObjectStoreArtifactSHA256) != 64 || len(backupSet.IntegrityManifestSHA256) != 64 {
		t.Fatalf("backup metadata must include sha256 artifact proofs: %#v", backupSet)
	}
	if backupSet.PostgresArtifactSizeBytes <= 0 || backupSet.ObjectStoreArtifactSizeBytes <= 0 || backupSet.IntegrityManifestSizeBytes <= 0 {
		t.Fatalf("backup metadata must include positive artifact sizes: %#v", backupSet)
	}
}

func validBackupSetInsertArgs(backupSetID uuid.UUID, createdAt time.Time, retainedUntil time.Time, postgresRetainedUntil time.Time, objectRetainedUntil time.Time) []any {
	const (
		postgresSHA  = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
		objectSHA    = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
		manifestSHA  = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
		postgresSize = int64(17)
		objectSize   = int64(19)
		manifestSize = int64(23)
	)
	return []any{
		backupSetID,
		createdAt.Add(-time.Hour),
		"backup-storage://backup_restore/postgres/" + backupSetID.String(),
		"backup-storage://backup_restore/object-store/" + backupSetID.String(),
		"backup_restore/postgres/" + backupSetID.String() + ".json",
		postgresSHA,
		postgresSize,
		"backup_restore/object-store/" + backupSetID.String() + ".json",
		objectSHA,
		objectSize,
		"backup_restore/manifests/" + backupSetID.String() + ".json",
		manifestSHA,
		manifestSize,
		createdAt,
		retainedUntil,
		postgresRetainedUntil,
		objectRetainedUntil,
	}
}

// retainedBackupSet reads backup metadata through the retained listing that
// backup selection uses.
func retainedBackupSet(t testing.TB, store *recovery.Store, backupSetID uuid.UUID) (recovery.BackupSet, bool) {
	t.Helper()
	backupSets, err := store.ListRetainedBackupSetMetadata(t.Context())
	if err != nil {
		t.Fatalf("list retained backup metadata: %v", err)
	}
	for _, backupSet := range backupSets {
		if backupSet.BackupSetID == backupSetID {
			return backupSet, true
		}
	}
	return recovery.BackupSet{}, false
}

func requireRetentionFloor(t *testing.T, createdAt time.Time, retainedUntil time.Time, label string) {
	t.Helper()
	floor := createdAt.Add(recovery.MinimumRetentionDuration)
	if retainedUntil.Before(floor) {
		t.Fatalf("%s got %s, before floor %s", label, retainedUntil, floor)
	}
}

func requireCheckViolation(t *testing.T, err error, constraintName string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected check violation %s, got nil", constraintName)
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("expected postgres check violation %s, got %T: %v", constraintName, err, err)
	}
	if pgErr.Code != "23514" || pgErr.ConstraintName != constraintName {
		t.Fatalf("unexpected postgres error: code=%s constraint=%s message=%s; want check violation %s", pgErr.Code, pgErr.ConstraintName, pgErr.Message, constraintName)
	}
}

type rollbackExecer interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

// requireForeignKeyViolationExec runs sql inside a savepoint and requires it
// to fail on the named foreign key.
func requireForeignKeyViolationExec(t *testing.T, db rollbackExecer, constraintName string, sql string, args ...any) {
	t.Helper()
	ctx := context.Background()
	if _, err := db.Exec(ctx, "SAVEPOINT backup_restore_expected_key_violation"); err != nil {
		t.Fatalf("create key-violation savepoint: %v", err)
	}
	_, err := db.Exec(ctx, sql, args...)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23503" || pgErr.ConstraintName != constraintName {
		t.Errorf("expected foreign key violation %s, got %v", constraintName, err)
	}
	if _, rollbackErr := db.Exec(ctx, "ROLLBACK TO SAVEPOINT backup_restore_expected_key_violation"); rollbackErr != nil {
		t.Fatalf("rollback key-violation savepoint: %v", rollbackErr)
	}
	if _, releaseErr := db.Exec(ctx, "RELEASE SAVEPOINT backup_restore_expected_key_violation"); releaseErr != nil {
		t.Fatalf("release key-violation savepoint: %v", releaseErr)
	}
}

func requireCheckViolationExec(t *testing.T, db rollbackExecer, constraintName string, sql string, args ...any) {
	t.Helper()
	ctx := context.Background()
	if _, err := db.Exec(ctx, "SAVEPOINT backup_restore_expected_check_violation"); err != nil {
		t.Fatalf("create check-violation savepoint: %v", err)
	}
	_, err := db.Exec(ctx, sql, args...)
	requireCheckViolation(t, err, constraintName)
	if _, rollbackErr := db.Exec(ctx, "ROLLBACK TO SAVEPOINT backup_restore_expected_check_violation"); rollbackErr != nil {
		t.Fatalf("rollback check-violation savepoint: %v", rollbackErr)
	}
	if _, releaseErr := db.Exec(ctx, "RELEASE SAVEPOINT backup_restore_expected_check_violation"); releaseErr != nil {
		t.Fatalf("release check-violation savepoint: %v", releaseErr)
	}
}
