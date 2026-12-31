package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

type Operation string

const (
	OperationBackupInspectLatest Operation = "backup_inspect_latest"
	OperationBackupCreate        Operation = "backup_create"
	OperationBackupPrune         Operation = "backup_prune"
	OperationBackupExportLatest  Operation = "backup_export_latest"
	OperationRestoreBundle       Operation = "restore_bundle"
	OperationRestoreLatest       Operation = "restore_latest"
	OperationRestoreVerifyLatest Operation = "restore_verify_latest"
	OperationRestoreVerifyDue    Operation = "restore_verify_due"
)

type BackupInspectLatestRequest struct {
	OperationID      uuid.UUID
	SourceConfigPath string
}

type BackupExportLatestRequest struct {
	OperationID      uuid.UUID
	SourceConfigPath string
	OutputDirectory  string
}

type BackupCreateRequest struct {
	OperationID      uuid.UUID
	SourceConfigPath string
}

type BackupPruneRequest struct {
	OperationID      uuid.UUID
	SourceConfigPath string
}

type RestoreLatestRequest struct {
	OperationID        uuid.UUID
	SourceConfigPath   string
	TargetConfigPath   string
	ConfirmedBackupSet uuid.UUID
}

type RestoreVerifyLatestRequest struct {
	OperationID      uuid.UUID
	SourceConfigPath string
	TargetConfigPath string
}

type RestoreVerifyDueRequest struct {
	OperationID      uuid.UUID
	SourceConfigPath string
	TargetConfigPath string
	AttemptTimeout   time.Duration
}

type RestoreBundleRequest struct {
	OperationID             uuid.UUID
	BundleDirectory         string
	TargetConfigPath        string
	ConfirmedBackupSet      uuid.UUID
	AcknowledgedStaleBackup uuid.UUID
}

type Facade interface {
	RestoreBundle(context.Context, RestoreBundleRequest, ProgressSink) (Result, error)
	BackupExportLatest(context.Context, BackupExportLatestRequest, ProgressSink) (Result, error)
	BackupInspectLatest(context.Context, BackupInspectLatestRequest, ProgressSink) (Result, error)
	BackupCreate(context.Context, BackupCreateRequest, ProgressSink) (Result, error)
	BackupPrune(context.Context, BackupPruneRequest, ProgressSink) (Result, error)
	RestoreLatest(context.Context, RestoreLatestRequest, ProgressSink) (Result, error)
	RestoreVerifyLatest(context.Context, RestoreVerifyLatestRequest, ProgressSink) (Result, error)
	RestoreVerifyDue(context.Context, RestoreVerifyDueRequest, ProgressSink) (Result, error)
}

type ResultStatus string

const (
	ResultSucceeded ResultStatus = "succeeded"
	ResultNoOp      ResultStatus = "no_op"
	ResultFailed    ResultStatus = "failed"
)

// RecordedTimes are the started and completed timestamps of a terminal
// journal record.
type RecordedTimes struct {
	StartedAt   time.Time
	CompletedAt time.Time
}

type Result struct {
	// Recorded is the times of the terminal journal record that holds the
	// outcome this result reports, a failure included. It is nil when no
	// record holds it, and the operation's times are then the caller's own
	// (Core 01 REQ-01-594).
	Recorded           *RecordedTimes
	BackupSetID        *uuid.UUID
	ConsistencyPointAt *time.Time
	ArtifactRefs       []ArtifactRef
	Status             ResultStatus
	restoreGeneration  *recovery.RestoreGenerationEvidence
	targetBindings     *recovery.TargetBindingDigests
}

type ArtifactRef struct {
	Kind        string
	SchemaID    string
	RefID       string
	BackupSetID *uuid.UUID
}

type Progress struct {
	Phase     string
	Completed int
	Total     *int
}

type ProgressSink interface {
	ReportProgress(Progress)
}

type ProgressSinkFunc func(Progress)

func (sink ProgressSinkFunc) ReportProgress(progress Progress) {
	if sink != nil {
		sink(progress)
	}
}

func reportProgress(sink ProgressSink, phase string, completed int, total *int) {
	if sink == nil {
		return
	}
	sink.ReportProgress(Progress{Phase: phase, Completed: completed, Total: total})
}

func intPtr(value int) *int {
	return &value
}

// phaseProgress reports each payload phase to sink as that phase starts.
func phaseProgress(sink ProgressSink) recovery.PhaseReporter {
	return func(phase string) { reportProgress(sink, phase, 0, nil) }
}

type FailureKind string

const (
	FailureTransferInvalid               FailureKind = "transfer_invalid"
	FailureTransferReleaseMismatch       FailureKind = "release_mismatch"
	FailureTransferCopy                  FailureKind = "transfer_copy_failed"
	FailureTransferPublication           FailureKind = "transfer_publication_failed"
	FailureExportJournalWrite            FailureKind = "export_journal_write_failed"
	FailureStaleBackupUnacknowledged     FailureKind = "stale_backup_unacknowledged"
	FailureConfirmationMismatch          FailureKind = "confirmation_mismatch"
	FailureLocalConfigInvalid            FailureKind = "local_config_invalid"
	FailureSecretReferenceMissing        FailureKind = "secret_reference_missing"
	FailureSecretReferenceUnresolved     FailureKind = "secret_reference_unresolved"
	FailureRecoveryKeyInvalid            FailureKind = "recovery_key_invalid"
	FailureNoSuccessfulRetainedBackup    FailureKind = "no_successful_retained_backup"
	FailureSelectedBackupNotRetained     FailureKind = "selected_backup_not_retained"
	FailureArtifactMissing               FailureKind = "artifact_missing"
	FailureIntegrityProofMissing         FailureKind = "integrity_proof_missing"
	FailureChecksumMismatch              FailureKind = "checksum_mismatch"
	FailureAttestationInvalid            FailureKind = "attestation_invalid"
	FailureSameDatabaseBinding           FailureKind = "same_database_binding"
	FailureSameObjectStoreBinding        FailureKind = "same_object_store_binding"
	FailureTargetDatabaseNotFresh        FailureKind = "target_database_not_fresh"
	FailureTargetObjectNamespaceNotFresh FailureKind = "target_object_namespace_not_fresh"
	FailureTargetServingTraffic          FailureKind = "target_serving_traffic"
	FailureTargetMarkerMissing           FailureKind = "target_marker_missing"
	FailureTargetMarkerInvalid           FailureKind = "target_marker_invalid"
	// FailureTargetMigrationPosition reports a restore target that is not at
	// the migration position the selected backup records (Core 04 REQ-04-113
	// item 3).
	FailureTargetMigrationPosition       FailureKind = "target_migration_position_mismatch"
	FailureOperationLockUnavailable      FailureKind = "operation_lock_unavailable"
	FailureTimeoutElapsed                FailureKind = "timeout_elapsed"
	FailureBackupPostgres                FailureKind = "backup_postgres_failed"
	FailureBackupObject                  FailureKind = "backup_object_failed"
	FailureBackupIntegrityProof          FailureKind = "backup_integrity_proof_failed"
	FailureBackupArtifactReadback        FailureKind = "backup_artifact_readback_failed"
	FailureBackupAttestationWrite        FailureKind = "backup_attestation_write_failed"
	FailureBackupPublication             FailureKind = "backup_publication_failed"
	FailureBackupJournalWrite            FailureKind = "backup_journal_write_failed"
	FailurePruneArtifactSweep            FailureKind = "prune_artifact_sweep_failed"
	FailurePruneBackupDisposal           FailureKind = "prune_backup_disposal_failed"
	FailurePruneJournalWrite             FailureKind = "prune_journal_write_failed"
	FailureRestorePostgres               FailureKind = "restore_postgres_failed"
	FailureRestoreObject                 FailureKind = "restore_object_failed"
	FailureRestoreProjectionRebuild      FailureKind = "restore_projection_rebuild_failed"
	FailureRestoreInvariantCheck         FailureKind = "restore_invariant_check_failed"
	FailureRestoreJournalWrite           FailureKind = "restore_journal_write_failed"
	FailureVerificationPostgres          FailureKind = "verification_postgres_failed"
	FailureVerificationObject            FailureKind = "verification_object_failed"
	FailureVerificationProjectionRebuild FailureKind = "verification_projection_rebuild_failed"
	FailureVerificationInvariantCheck    FailureKind = "verification_invariant_check_failed"
	FailureVerificationWorkbookProbe     FailureKind = "verification_workbook_probe_failed"
	FailureVerificationAttestationUpdate FailureKind = "verification_attestation_update_failed"
	FailureVerificationJournalWrite      FailureKind = "verification_journal_write_failed"
)

var allFailureKinds = []FailureKind{
	FailureTransferInvalid, FailureTransferReleaseMismatch, FailureTransferCopy, FailureTransferPublication, FailureExportJournalWrite, FailureStaleBackupUnacknowledged,
	FailureConfirmationMismatch,
	FailureLocalConfigInvalid,
	FailureSecretReferenceMissing,
	FailureSecretReferenceUnresolved,
	FailureRecoveryKeyInvalid,
	FailureNoSuccessfulRetainedBackup,
	FailureSelectedBackupNotRetained,
	FailureArtifactMissing,
	FailureIntegrityProofMissing,
	FailureChecksumMismatch,
	FailureAttestationInvalid,
	FailureSameDatabaseBinding,
	FailureSameObjectStoreBinding,
	FailureTargetDatabaseNotFresh,
	FailureTargetObjectNamespaceNotFresh,
	FailureTargetMigrationPosition,
	FailureTargetServingTraffic,
	FailureTargetMarkerMissing,
	FailureTargetMarkerInvalid,
	FailureOperationLockUnavailable,
	FailureTimeoutElapsed,
	FailureBackupPostgres,
	FailureBackupObject,
	FailureBackupIntegrityProof,
	FailureBackupArtifactReadback,
	FailureBackupAttestationWrite,
	FailureBackupPublication,
	FailureBackupJournalWrite,
	FailurePruneArtifactSweep,
	FailurePruneBackupDisposal,
	FailurePruneJournalWrite,
	FailureRestorePostgres,
	FailureRestoreObject,
	FailureRestoreProjectionRebuild,
	FailureRestoreInvariantCheck,
	FailureRestoreJournalWrite,
	FailureVerificationPostgres,
	FailureVerificationObject,
	FailureVerificationProjectionRebuild,
	FailureVerificationInvariantCheck,
	FailureVerificationWorkbookProbe,
	FailureVerificationAttestationUpdate,
	FailureVerificationJournalWrite,
}

func AllFailureKinds() []FailureKind {
	return append([]FailureKind(nil), allFailureKinds...)
}

func (kind FailureKind) valid() bool {
	for _, candidate := range allFailureKinds {
		if kind == candidate {
			return true
		}
	}
	return false
}

type failure struct {
	Kind  FailureKind
	Cause error
	// recorded marks a failure whose kind terminal evidence already holds, so
	// no later step decides its kind again.
	recorded bool
}

func (failure *failure) Error() string {
	if failure == nil {
		return "recovery operation failed"
	}
	if failure.Cause == nil {
		return fmt.Sprintf("recovery operation failed: %s", failure.Kind)
	}
	return failure.Cause.Error()
}

func (failure *failure) Unwrap() error {
	if failure == nil {
		return nil
	}
	return failure.Cause
}

func NewFailure(kind FailureKind, cause error) error {
	if !kind.valid() {
		panic(fmt.Sprintf("invalid recovery failure kind %q", kind))
	}
	if cause == nil {
		cause = errors.New(string(kind))
	}
	// A failure that the loss of the recovery-operation lock caused is that
	// failure, whichever step met it.
	if errors.Is(cause, errOperationLockLost) {
		kind = FailureOperationLockUnavailable
	}
	return &failure{Kind: kind, Cause: cause}
}

func FailureKindOf(err error) (FailureKind, bool) {
	var failure *failure
	if !errors.As(err, &failure) || failure == nil || !failure.Kind.valid() {
		return "", false
	}
	return failure.Kind, true
}

// operationFailure decides the kind an operation reports for err. An expired
// operation deadline is timeout_elapsed whichever step observed it (Core 01
// REQ-01-595), and err stays in the chain. Two failures stand even then: one
// that terminal evidence already recorded, so the journal and the result agree,
// and a journal write failure, because missing evidence must be reported.
// Caller cancellation is not a timeout. Otherwise a typed failure stands and an
// untyped one gets the operation's default kind.
func operationFailure(ctx context.Context, operation Operation, err error) error {
	if err == nil {
		return nil
	}
	var failure *failure
	if errors.As(err, &failure) && failure != nil && (failure.recorded || failure.Kind.journalWrite()) {
		return err
	}
	if ctx != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		if kind, _ := FailureKindOf(err); kind == FailureTimeoutElapsed {
			return err
		}
		return NewFailure(FailureTimeoutElapsed, err)
	}
	return ensureFailure(defaultFailureKind(operation), err)
}

// journalLookupFailure is the failure of a journal read made before any
// evidence write. A read that failed after the operation deadline is the
// timeout; any other failed read keeps the journal kind.
func journalLookupFailure(ctx context.Context, kind FailureKind, err error) error {
	if ctx != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return NewFailure(FailureTimeoutElapsed, err)
	}
	return NewFailure(kind, err)
}

// recordedFailure marks err as held by terminal evidence. Its kind is final.
func recordedFailure(err error) error {
	kind, ok := FailureKindOf(err)
	if !ok {
		return err
	}
	return &failure{Kind: kind, Cause: err, recorded: true}
}

func (kind FailureKind) journalWrite() bool {
	switch kind {
	case FailureBackupJournalWrite, FailurePruneJournalWrite, FailureExportJournalWrite, FailureRestoreJournalWrite, FailureVerificationJournalWrite:
		return true
	default:
		return false
	}
}

func ensureFailure(defaultKind FailureKind, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := FailureKindOf(err); ok {
		return err
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return NewFailure(FailureTimeoutElapsed, err)
	}
	return NewFailure(defaultKind, err)
}

func resultForBackupSet(backupSet recovery.BackupSet, kind string, schemaID string) Result {
	result := resultForStoredBackupSet(backupSet)
	result.ArtifactRefs = append(result.ArtifactRefs, artifactRefFor(
		kind,
		schemaID,
		kind+":"+backupSet.BackupSetID.String(),
		result.BackupSetID,
	))
	return result
}

func resultForStoredBackupSet(backupSet recovery.BackupSet) Result {
	if backupSet.BackupSetID == uuid.Nil {
		return Result{ArtifactRefs: []ArtifactRef{}}
	}
	backupSetID := backupSet.BackupSetID
	consistencyPointAt := backupSet.ConsistencyPointAt.UTC()
	return Result{
		BackupSetID:        &backupSetID,
		ConsistencyPointAt: &consistencyPointAt,
		ArtifactRefs:       []ArtifactRef{},
	}
}

func resultForCandidate(backupSetID uuid.UUID, consistencyPointAt time.Time) Result {
	id := backupSetID
	at := consistencyPointAt.UTC()
	return Result{BackupSetID: &id, ConsistencyPointAt: &at, ArtifactRefs: []ArtifactRef{}}
}

func artifactRefFor(kind string, schemaID string, refID string, backupSetID *uuid.UUID) ArtifactRef {
	return ArtifactRef{Kind: kind, SchemaID: schemaID, RefID: refID, BackupSetID: backupSetID}
}
