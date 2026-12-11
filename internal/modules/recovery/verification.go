package recovery

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// restoreVerificationsSegment is the child of a backup set's key prefix that
// holds its restore verifications, one child segment per run ID.
const restoreVerificationsSegment = "restore_verifications"

// restoreVerificationArtifactName is the last segment of a verification
// artifact's key.
const restoreVerificationArtifactName = "restore_verification.json"

// Result tokens of a cartulary.restore_verification.v5 artifact, which its
// storage key names.
const (
	restoreVerificationPass = "pass"
	restoreVerificationFail = "fail"
)

// RestoreVerificationsPrefix is the key prefix under which a backup set's
// verification runs store their artifacts.
func RestoreVerificationsPrefix(backupSetID uuid.UUID) string {
	return BackupSetKeyPrefix + "/" + backupSetID.String() + "/" + restoreVerificationsSegment
}

// RestoreVerificationRunPrefix is the key prefix of one verification run,
// which the run itself may clear while no restore-verification run row
// records it.
func RestoreVerificationRunPrefix(backupSetID uuid.UUID, runID uuid.UUID) string {
	return RestoreVerificationsPrefix(backupSetID) + "/" + runID.String()
}

// RestoreVerificationArtifactKey is the storage key of a verification
// artifact: it names the run and the artifact's result, "pass" or "fail"
// (Core 01 REQ-01-578).
func RestoreVerificationArtifactKey(backupSetID uuid.UUID, runID uuid.UUID, result string) string {
	return RestoreVerificationRunPrefix(backupSetID, runID) + "/" + result + "/" + restoreVerificationArtifactName
}

// RestoreVerificationEvidencePath is the key, relative to the backup set's
// RestoreVerificationsPrefix, of the one artifact that a run recorded in
// state is evidence for: the artifact under the result that the state
// records. Every other stored entry under that prefix is a leftover.
func RestoreVerificationEvidencePath(runID uuid.UUID, state VerificationState) (string, error) {
	var result string
	switch state {
	case VerificationVerified:
		result = restoreVerificationPass
	case VerificationFailed:
		result = restoreVerificationFail
	default:
		return "", fmt.Errorf("%w: restore verification run state %q records no result", ErrInvalidBackupMetadata, state)
	}
	return runID.String() + "/" + result + "/" + restoreVerificationArtifactName, nil
}

var errRestoreVerificationRunRecorded = errors.New("recovery: restore verification run is already recorded")

type RestoreVerificationProbe interface {
	ProbeRestoredBackup(ctx context.Context, result *RestoreResult) error
}

type RestoreVerificationTarget struct {
	RestoreTarget
	Probe RestoreVerificationProbe
}

// RestoreVerificationService records verification attempts. storage is the
// backup storage that holds the attempt's verification artifact.
type RestoreVerificationService struct {
	verifications verificationRepository
	runner        *RestoreRunner
	storage       BackupStorage
	now           func() time.Time
}

type RestoreVerificationResult struct {
	BackupSet BackupSet
	// RunID is the attempt's run ID, set only once its completion record
	// committed.
	RunID         uuid.UUID
	ArtifactProof BackupArtifactProof
}

func NewRestoreVerificationService(repository verificationRepository, runner *RestoreRunner, storage BackupStorage) *RestoreVerificationService {
	return &RestoreVerificationService{
		verifications: repository,
		runner:        runner,
		storage:       storage,
		now: func() time.Time {
			return time.Now().UTC()
		},
	}
}

func (service *RestoreVerificationService) AdmitRestore(ctx context.Context, capability TargetControlCapability, target RestoreVerificationTarget, verified *VerifiedBackup, identity RestoreTargetIdentity, writeAdmission func(context.Context) error) (*FencedRestore, error) {
	if service == nil || service.runner == nil {
		return nil, ErrInvalidBackupMetadata
	}
	return service.runner.AdmitRestore(ctx, capability, target.RestoreTarget, verified, identity, writeAdmission)
}

func (service *RestoreVerificationService) VerifyBackupSetAttempt(
	ctx context.Context,
	target RestoreVerificationTarget,
	backupSet BackupSet,
	verificationBasis RestoreVerificationBasis,
	runID uuid.UUID,
) (RestoreVerificationResult, error) {
	if service == nil || service.verifications == nil || service.runner == nil {
		return RestoreVerificationResult{}, fmt.Errorf("%w: restore verification requires store and runner", ErrInvalidBackupMetadata)
	}
	if runID == uuid.Nil {
		return RestoreVerificationResult{}, fmt.Errorf("%w: restore verification attempt ID is required", ErrInvalidBackupMetadata)
	}
	verificationBasisSHA256, err := verificationBasis.SHA256()
	if err != nil {
		return RestoreVerificationResult{}, err
	}
	startedAt := service.now().UTC()

	restoreTarget := target.RestoreTarget
	restoreResult, restoreErr := service.runner.RestoreBackupSet(ctx, restoreTarget, backupSet)
	if restoreResult.RecoveryStateCatalogSHA256 != "" && restoreResult.CodecRegistrySHA256 != "" {
		verificationBasis.RecoveryStateCatalogSHA256 = restoreResult.RecoveryStateCatalogSHA256
		verificationBasis.CodecRegistrySHA256 = restoreResult.CodecRegistrySHA256
		verificationBasisSHA256, err = verificationBasis.SHA256()
		if err != nil {
			return RestoreVerificationResult{}, err
		}
	}
	var selectedIncidentID *string
	var incidentErr error
	var probeErr error
	if restoreErr == nil {
		service.runner.phases.start(PhaseWorkbookProbe)
		selectedIncidentID, incidentErr = selectRestoreVerificationIncidentID(ctx, restoreTarget.Postgres)
		restoreResult.SelectedIncidentID = selectedIncidentID
		if incidentErr != nil {
			restoreErr = incidentErr
		} else if selectedIncidentID != nil {
			if target.Probe == nil {
				probeErr = fmt.Errorf("%w: restore verification probe is required when incidents exist", ErrInvalidBackupArtifact)
			} else {
				probeErr = target.Probe.ProbeRestoredBackup(ctx, &restoreResult)
			}
			if probeErr != nil {
				restoreErr = probeErr
			}
		}
	}

	service.runner.phases.start(PhaseAttestationUpdate)
	return service.updateAttestation(ctx, verificationOutcome{
		runID:              runID,
		backupSet:          backupSet,
		restoreResult:      restoreResult,
		restoreErr:         restoreErr,
		incidentErr:        incidentErr,
		probeErr:           probeErr,
		selectedIncidentID: selectedIncidentID,
		basis:              verificationBasis,
		basisSHA256:        verificationBasisSHA256,
		startedAt:          startedAt,
	})
}

// RecordUnreadableBackup records a due attempt that failed before admission
// because the backup's artifacts or generation cannot be read. The completion
// record is the same one a failed restore writes. It returns cause, with a
// recording failure only added to the message, as for other failed
// verifications.
func (service *RestoreVerificationService) RecordUnreadableBackup(
	ctx context.Context,
	backupSet BackupSet,
	verificationBasis RestoreVerificationBasis,
	runID uuid.UUID,
	startedAt time.Time,
	cause error,
) error {
	if cause == nil {
		return nil
	}
	if service == nil || service.verifications == nil {
		return fmt.Errorf("%w; additionally failed to record restore verification failure: %v", cause, ErrInvalidBackupMetadata)
	}
	basisSHA256, err := verificationBasis.SHA256()
	if err == nil {
		_, err = service.verifications.RecordRestoreVerificationCompletion(ctx, CreateRestoreVerificationRunParams{
			RestoreVerificationRunID: runID,
			BackupSetID:              backupSet.BackupSetID,
			StartedAt:                startedAt,
			CompletedAt:              service.now().UTC(),
			VerificationState:        VerificationFailed,
			VerificationBasisSHA256:  basisSHA256,
			FailureReason:            restoreVerificationFailureReason(cause),
			FailureMessage:           "restore verification failed; inspect protected run logs for details",
		})
	}
	if err != nil {
		return fmt.Errorf("%w; additionally failed to record restore verification failure: %v", cause, err)
	}
	return cause
}

// verificationOutcome is what an attempt established before its attestation
// update. restoreErr already includes an incident-selection or probe failure.
type verificationOutcome struct {
	runID              uuid.UUID
	backupSet          BackupSet
	restoreResult      RestoreResult
	restoreErr         error
	incidentErr        error
	probeErr           error
	selectedIncidentID *string
	basis              RestoreVerificationBasis
	basisSHA256        string
	startedAt          time.Time
}

// updateAttestation writes the verification artifact and records the
// completion. When one of those fails after a passing verification, the
// failure carries RestoreStepAttestationUpdate. An earlier failure stays
// primary, and a later attestation failure is only added to its message.
//
// The run row is the authority for what the run's key prefix holds. A run
// that is already recorded keeps its artifact, and this attempt fails without
// touching it. An unrecorded run owns its prefix: whatever an earlier attempt
// under the same ID left there is cleared before the exclusive write, and a
// write that fails leaves nothing behind.
func (service *RestoreVerificationService) updateAttestation(ctx context.Context, outcome verificationOutcome) (RestoreVerificationResult, error) {
	restoreErr := outcome.restoreErr
	recorded, lookupErr := service.verifications.RecordedRestoreVerificationRuns(ctx, outcome.backupSet.BackupSetID, []uuid.UUID{outcome.runID})
	if lookupErr == nil && len(recorded) != 0 {
		if restoreErr == nil {
			return RestoreVerificationResult{}, restoreStageFailure(RestoreStepAttestationUpdate, errRestoreVerificationRunRecorded)
		}
		return RestoreVerificationResult{}, fmt.Errorf("%w; additionally %v", restoreErr, errRestoreVerificationRunRecorded)
	}
	// Without an answer the prefix is not known to be this attempt's, so
	// nothing is cleared and the exclusive write decides.
	ownsPrefix := lookupErr == nil
	completedAt := service.now().UTC()
	var artifactProof BackupArtifactProof
	var artifactErr error
	if ownsPrefix {
		artifactErr = service.clearRunArtifacts(ctx, outcome.backupSet.BackupSetID, outcome.runID)
	}
	if artifactErr == nil {
		artifactProof, artifactErr = service.writeRestoreVerificationArtifact(
			ctx,
			outcome.runID,
			outcome.backupSet,
			outcome.restoreResult,
			restoreErr,
			outcome.incidentErr,
			outcome.probeErr,
			outcome.selectedIncidentID,
			outcome.basis,
			outcome.basisSHA256,
			completedAt,
		)
		if artifactErr != nil && ownsPrefix {
			// A write can report an error after it stored the artifact.
			if clearErr := service.clearRunArtifacts(ctx, outcome.backupSet.BackupSetID, outcome.runID); clearErr != nil {
				artifactErr = fmt.Errorf("%w; additionally failed to clear the run's stored artifacts: %v", artifactErr, clearErr)
			}
		}
	}
	if artifactErr != nil {
		if restoreErr == nil {
			restoreErr = restoreStageFailure(RestoreStepAttestationUpdate, artifactErr)
		} else {
			restoreErr = fmt.Errorf("%w; additionally failed to write restore verification artifact: %v", restoreErr, artifactErr)
		}
		completedAt = service.now().UTC()
	}
	if restoreErr != nil {
		runParams := CreateRestoreVerificationRunParams{
			RestoreVerificationRunID: outcome.runID,
			BackupSetID:              outcome.backupSet.BackupSetID,
			StartedAt:                outcome.startedAt,
			CompletedAt:              completedAt,
			VerificationState:        VerificationFailed,
			VerificationBasisSHA256:  outcome.basisSHA256,
			FailureReason:            restoreVerificationFailureReason(restoreErr),
			FailureMessage:           "restore verification failed; inspect protected run logs for details",
		}
		updated, recordErr := service.verifications.RecordRestoreVerificationCompletion(ctx, runParams)
		if recordErr != nil {
			return RestoreVerificationResult{}, fmt.Errorf("%w; additionally failed to record restore verification failure: %v", restoreErr, recordErr)
		}
		return RestoreVerificationResult{
			BackupSet:     updated,
			RunID:         runParams.RestoreVerificationRunID,
			ArtifactProof: artifactProof,
		}, restoreErr
	}

	runParams := CreateRestoreVerificationRunParams{
		RestoreVerificationRunID: outcome.runID,
		BackupSetID:              outcome.restoreResult.BackupSet.BackupSetID,
		StartedAt:                outcome.startedAt,
		CompletedAt:              completedAt,
		VerificationState:        VerificationVerified,
		VerificationBasisSHA256:  outcome.basisSHA256,
	}
	updated, err := service.verifications.RecordRestoreVerificationCompletion(ctx, runParams)
	if err != nil {
		return RestoreVerificationResult{}, restoreStageFailure(RestoreStepAttestationUpdate, err)
	}
	return RestoreVerificationResult{
		BackupSet:     updated,
		RunID:         runParams.RestoreVerificationRunID,
		ArtifactProof: artifactProof,
	}, nil
}

// clearRunArtifacts removes whatever one unrecorded run stored under its key
// prefix. An empty prefix is not an error.
func (service *RestoreVerificationService) clearRunArtifacts(ctx context.Context, backupSetID uuid.UUID, runID uuid.UUID) error {
	if service == nil || service.storage == nil {
		return fmt.Errorf("%w: restore verification artifact requires backup storage", ErrInvalidBackupMetadata)
	}
	inventory, err := RequireBackupArtifactInventory(service.storage)
	if err != nil {
		return err
	}
	if err := inventory.DeleteArtifactTree(ctx, RestoreVerificationRunPrefix(backupSetID, runID)); err != nil {
		return fmt.Errorf("clear restore verification run artifacts: %w", err)
	}
	return nil
}

func (service *RestoreVerificationService) writeRestoreVerificationArtifact(
	ctx context.Context,
	runID uuid.UUID,
	backupSet BackupSet,
	restoreResult RestoreResult,
	restoreErr error,
	incidentErr error,
	probeErr error,
	selectedIncidentID *string,
	verificationBasis RestoreVerificationBasis,
	verificationBasisSHA256 string,
	completedAt time.Time,
) (BackupArtifactProof, error) {
	if service == nil || service.storage == nil {
		return BackupArtifactProof{}, fmt.Errorf("%w: restore verification artifact requires backup storage", ErrInvalidBackupMetadata)
	}
	artifact := buildRestoreVerificationArtifact(
		runID,
		backupSet,
		restoreResult,
		restoreErr,
		incidentErr,
		probeErr,
		selectedIncidentID,
		verificationBasis,
		verificationBasisSHA256,
		completedAt,
	)
	body, err := EncodeRestoreVerificationArtifact(artifact)
	if err != nil {
		return BackupArtifactProof{}, fmt.Errorf("encode restore verification artifact: %w", err)
	}
	// Self-check: the stored body must satisfy the strict decoder that readers use.
	if _, err := DecodeRestoreVerificationArtifact(body); err != nil {
		return BackupArtifactProof{}, err
	}
	key := RestoreVerificationArtifactKey(backupSet.BackupSetID, runID, artifact.Result)
	proof, err := service.storage.WriteArtifact(ctx, key, body, "application/json")
	if err != nil {
		return BackupArtifactProof{}, fmt.Errorf("write restore verification artifact: %w", err)
	}
	return proof, nil
}

func buildRestoreVerificationArtifact(
	runID uuid.UUID,
	backupSet BackupSet,
	restoreResult RestoreResult,
	restoreErr error,
	incidentErr error,
	probeErr error,
	selectedIncidentID *string,
	verificationBasis RestoreVerificationBasis,
	verificationBasisSHA256 string,
	completedAt time.Time,
) RestoreVerificationArtifact {
	workbookProbe := RestoreVerificationWorkbookProbeArtifact{
		Status: "skipped",
		Reason: "no_incidents",
	}
	if restoreErr != nil && selectedIncidentID == nil {
		workbookProbe.Reason = "verification_failed_before_probe"
	}
	if selectedIncidentID != nil && restoreResult.WorkbookProbe == nil {
		workbookProbe.Reason = "verification_failed_before_probe"
	}
	if selectedIncidentID != nil && restoreResult.WorkbookProbe != nil {
		workbookProbe = RestoreVerificationWorkbookProbeArtifact{Status: "executed"}
		executed := restoreResult.WorkbookProbe
		rowCount := executed.RowCount
		workbookProbe.RegistrationID = executed.RegistrationID
		workbookProbe.ViewSchemaID = executed.ViewSchemaID
		workbookProbe.RowCount = &rowCount
	}

	result := restoreVerificationPass
	if restoreErr != nil || incidentErr != nil || probeErr != nil {
		result = restoreVerificationFail
	}
	return RestoreVerificationArtifact{
		SchemaID:                   RestoreVerificationArtifactSchemaID,
		VerificationAttemptID:      runID.String(),
		BackupSetID:                backupSet.BackupSetID.String(),
		ConsistencyPointAt:         backupSet.ConsistencyPointAt,
		VerificationBasis:          verificationBasis,
		VerificationBasisSHA256:    verificationBasisSHA256,
		RecoveryStateCatalogSHA256: verificationBasis.RecoveryStateCatalogSHA256,
		CodecRegistrySHA256:        verificationBasis.CodecRegistrySHA256,
		ManifestSHA256:             restoreVerificationManifestSHA256(backupSet, restoreResult),
		RestoredObjectCount:        restoreResult.RestoredObjectCount,
		SelectedIncidentID:         selectedIncidentID,
		WorkbookProbe:              workbookProbe,
		Result:                     result,
		CompletedAt:                completedAt,
	}
}

func restoreVerificationManifestSHA256(backupSet BackupSet, result RestoreResult) string {
	if validSHA256Hex(result.IntegrityManifestSHA256) {
		return result.IntegrityManifestSHA256
	}
	return backupSet.IntegrityManifestSHA256
}

func selectRestoreVerificationIncidentID(ctx context.Context, target postgresQueryer) (*string, error) {
	if target == nil {
		return nil, fmt.Errorf("%w: restore verification target postgres is required", ErrInvalidBackupArtifact)
	}
	var incidentID string
	if err := target.QueryRow(ctx, `
SELECT id::text
FROM incidents
ORDER BY id::text ASC
LIMIT 1
`).Scan(&incidentID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("select restore verification incident: %w", err)
	}
	return &incidentID, nil
}

type postgresQueryer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func restoreVerificationFailureReason(err error) string {
	switch {
	case errors.Is(err, ErrInvalidBackupArtifact):
		return "invalid_backup_artifact"
	default:
		return "restore_verification_failed"
	}
}
