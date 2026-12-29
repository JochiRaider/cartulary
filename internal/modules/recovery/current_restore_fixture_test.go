package recovery_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/application"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/platform/recoverystate"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

type currentRestoreAdmissionFixture struct {
	Fence               *recovery.FencedRestore
	Admission           application.TargetServingAdmission
	Identity            recovery.RestoreTargetIdentity
	Repository          application.RecoveryEvidenceRepository
	AdmissionRepository application.RecoveryEvidenceRepository
	StartedAt           time.Time
	state               *recoverystate.Catalog
}

func openCurrentRestorePool(t testing.TB, database *pgtest.TestDatabase) postgres.AdmittedPool {
	t.Helper()
	dsn, err := database.DSNForPurpose(postgres.PurposeRecovery)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := postgres.Setup(t.Context(), postgres.Settings{BindingKind: "managed_service", DSN: dsn, Purpose: postgres.PurposeRecovery, ExpectedRole: "cartulary_recovery"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// This fixture composes current owner entry points. It does not manufacture
// snapshot bytes, replace restore algorithms, or publish a healthy control row.
func admitCurrentRestore(t testing.TB, source capturedBackupContractFixture, runner *recovery.RestoreRunner, target recovery.RestoreTarget) currentRestoreAdmissionFixture {
	t.Helper()
	fixture, err := tryAdmitCurrentRestore(t, source, source.BackupStorage, runner, target, source.BackupSet)
	if err != nil {
		t.Fatal(err)
	}
	return fixture
}

// tryAdmitCurrentRestore verifies selected once on storage and admits the
// verified backup, as an operator restore does.
func tryAdmitCurrentRestore(t testing.TB, source capturedBackupContractFixture, storage recovery.BackupStorage, runner *recovery.RestoreRunner, target recovery.RestoreTarget, selected recovery.BackupSet) (currentRestoreAdmissionFixture, error) {
	t.Helper()
	fixture := prepareCurrentRestoreAdmission(t, source, target)
	err := fixture.admit(t, storage, runner, target, selected)
	return fixture, err
}

func prepareCurrentRestoreAdmission(t testing.TB, source capturedBackupContractFixture, target recovery.RestoreTarget) currentRestoreAdmissionFixture {
	t.Helper()
	ctx := t.Context()
	pool, ok := target.Postgres.(postgres.AdmittedPool)
	if !ok {
		t.Fatal("current restore fixture requires an admitted Recovery pool")
	}
	admission, err := recoveryassembly.AcquireTargetServingAdmission(ctx, pool, 5*time.Second, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		settle, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := admission.Release(settle); err != nil {
			t.Error(err)
		}
	})
	// The identity takes its generation from the verified backup, in admit.
	identity := recovery.RestoreTargetIdentity{TargetGenerationID: uuid.New(), Purpose: "restore_target", Operation: "restore_latest", OperationID: uuid.New(), BackupSetID: source.BackupSet.BackupSetID, BindingDigests: recovery.TargetBindingDigests{DatabaseSHA256: strings.Repeat("1", 64), ObjectStoreSHA256: strings.Repeat("2", 64), ReferencePackStorageSHA256: strings.Repeat("3", 64), ExportOutputsSHA256: strings.Repeat("4", 64)}}
	key, err := recovery.ParseRecoveryEncryptionKey("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	if err != nil {
		t.Fatal(err)
	}
	repository, err := recoveryassembly.NewRecoveryEvidenceRepository(source.sourcePool, func() (recovery.RecoveryEncryptionKey, error) { return key, nil })
	if err != nil {
		t.Fatal(err)
	}
	targetRepository, err := recoveryassembly.NewRecoveryEvidenceRepository(pool, func() (recovery.RecoveryEncryptionKey, error) { return key, nil })
	if err != nil {
		t.Fatal(err)
	}
	return currentRestoreAdmissionFixture{Admission: admission, Identity: identity, Repository: targetRepository, AdmissionRepository: repository, StartedAt: time.Now().UTC(), state: source.state}
}

// admit verifies selected once on storage and admits the verified backup under
// that backup's generation. A backup that fails verification is refused before
// the target is read.
func (fixture *currentRestoreAdmissionFixture) admit(t testing.TB, storage recovery.BackupStorage, runner *recovery.RestoreRunner, target recovery.RestoreTarget, selected recovery.BackupSet) error {
	t.Helper()
	verified, err := recovery.NewBackupCatalog(nil, storage, testExtensionBackupCatalog(t), fixture.state, currentMigrationPosition(t)).VerifyBackupSet(t.Context(), selected)
	if err != nil {
		return err
	}
	generation := verified.GenerationIdentity()
	fixture.Identity.RecoveryStateCatalogSHA256, fixture.Identity.CodecRegistrySHA256 = generation.RecoveryStateCatalogSHA256, generation.CodecRegistrySHA256
	identity := fixture.Identity
	fence, err := runner.AdmitRestore(t.Context(), fixture.Admission, target, verified, identity, func(work context.Context) error {
		_, err := fixture.AdmissionRepository.AppendAdmission(work, application.RecoveryAdmissionRecord{OperationID: identity.OperationID, Operation: application.Operation(identity.Operation), StartedAt: fixture.StartedAt, BackupSetID: &identity.BackupSetID, ArtifactKinds: []string{}}, application.AdmitUncompleted)
		return err
	})
	if err != nil {
		return err
	}
	fixture.Fence = fence
	t.Cleanup(func() {
		if err := fence.Close(); err != nil {
			t.Error(err)
		}
	})
	return nil
}

// Complete writes the completion record the way the operator does: its
// generation evidence comes from the admitted identity, not the restore result.
func (fixture currentRestoreAdmissionFixture) Complete(t testing.TB, backupSet recovery.BackupSet) {
	t.Helper()
	point := backupSet.ConsistencyPointAt
	generation := recovery.RestoreGenerationEvidence{TargetGenerationID: fixture.Identity.TargetGenerationID, RecoveryStateCatalogSHA256: fixture.Identity.RecoveryStateCatalogSHA256, CodecRegistrySHA256: fixture.Identity.CodecRegistrySHA256}
	record := application.RecoveryCompletionRecord{OperationID: fixture.Identity.OperationID, Operation: application.Operation(fixture.Identity.Operation), StartedAt: fixture.StartedAt, CompletedAt: time.Now().UTC(), Result: application.ResultSucceeded, BackupSetID: &fixture.Identity.BackupSetID, ConsistencyPointAt: &point, ArtifactCounts: []application.ArtifactCount{}, RestoreGeneration: &generation, TargetBindings: &fixture.Identity.BindingDigests}
	if err := fixture.Repository.AppendCompletion(t.Context(), record); err != nil {
		t.Fatal(err)
	}
	body, err := application.EncodeRecoveryCompletion(record)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(body)
	if err := fixture.Fence.Complete(t.Context(), recovery.TargetCompletionProof{Identity: fixture.Identity, EvidenceSHA256: hex.EncodeToString(digest[:])}); err != nil {
		t.Fatal(err)
	}
}
