package recoverycli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/application"
)

const (
	resultSchemaID   = "cartulary.operator_recovery_result.v2"
	progressSchemaID = "cartulary.operator_recovery_progress.v2"
)

type result struct {
	SchemaID           string        `json:"schema_id"`
	OperationID        string        `json:"operation_id"`
	Operation          string        `json:"operation"`
	Result             string        `json:"result"`
	StartedAt          time.Time     `json:"started_at"`
	CompletedAt        time.Time     `json:"completed_at"`
	BackupSetID        *string       `json:"backup_set_id"`
	ConsistencyPointAt *time.Time    `json:"consistency_point_at"`
	ArtifactRefs       []artifactRef `json:"artifact_refs"`
	Error              *errorPayload `json:"error"`
}

type artifactRef struct {
	Kind        string  `json:"kind"`
	SchemaID    string  `json:"schema_id"`
	RefID       string  `json:"ref_id"`
	BackupSetID *string `json:"backup_set_id"`
}

type errorPayload struct {
	Code       string `json:"code"`
	ReasonCode string `json:"reason_code"`
	Message    string `json:"message"`
}

type progressRecord struct {
	SchemaID    string    `json:"schema_id"`
	OperationID string    `json:"operation_id"`
	Phase       string    `json:"phase"`
	Completed   int       `json:"completed"`
	Total       *int      `json:"total"`
	EmittedAt   time.Time `json:"emitted_at"`
}

type command struct {
	BundleDirectory        string
	AcknowledgeStaleBackup string
	OutputDirectory        string
	OperationID            string
	Handled                bool
	Invalid                bool
	Operation              string
	SourceConfigPath       string
	TargetConfigPath       string
	ConfirmBackupSetID     string
	Progress               string
	TimeoutSeconds         int
	Err                    *errorPayload
}

type runner struct {
	stdout    io.Writer
	stderr    io.Writer
	nowFn     func() time.Time
	facade    application.Facade
	telemetry telemetryBoundary
}

// telemetryBoundary is the operator process's telemetry boundary for a Recovery
// command. Begin runs once the command line is valid: it loads the
// configuration at configPath, starts telemetry and the operation span at
// startedAt, and returns nil when telemetry does not run. Shutdown runs once,
// after the result is written. Neither changes a result, exit code, journal
// record or progress record.
type telemetryBoundary interface {
	Begin(ctx context.Context, operation string, configPath string, startedAt time.Time) *recoveryassembly.OperationInvocation
	Shutdown()
}

func Run(
	ctx context.Context,
	args []string,
	stdout io.Writer,
	stderr io.Writer,
	now func() time.Time,
	facade application.Facade,
	telemetry telemetryBoundary,
) (bool, int) {
	return (runner{stdout: stdout, stderr: stderr, nowFn: now, facade: facade, telemetry: telemetry}).run(ctx, args)
}

func (runner runner) run(ctx context.Context, args []string) (bool, int) {
	// The operation span starts at argument validation; this reading carries
	// the monotonic clock its duration is measured on.
	began := time.Now()
	parsed := parseCommand(args)
	if !parsed.Handled {
		return false, 0
	}

	now := runner.now()
	operationID := uuid.New()
	if parsed.OperationID != "" {
		operationID = uuid.MustParse(parsed.OperationID)
	}
	startedAt := now().UTC()
	parsed.OperationID = operationID.String()
	if parsed.Invalid {
		errPayload := parsed.Err
		if errPayload == nil {
			errPayload = newErrorPayload("invalid_operator_request", "unknown_command", "unsupported recovery command")
		}
		return true, runner.emitResult(result{
			SchemaID:     resultSchemaID,
			OperationID:  operationID.String(),
			Operation:    parsed.Operation,
			Result:       "failed",
			StartedAt:    startedAt,
			CompletedAt:  now().UTC(),
			ArtifactRefs: []artifactRef{},
			Error:        errPayload,
		}, 2)
	}

	// Telemetry starts only for a valid command line, after its configuration
	// loads; an invalid one above emits no signal.
	var invocation *recoveryassembly.OperationInvocation
	if runner.telemetry != nil {
		defer runner.telemetry.Shutdown()
		configPath := parsed.SourceConfigPath
		if configPath == "" {
			configPath = parsed.TargetConfigPath
		}
		invocation = runner.telemetry.Begin(ctx, parsed.Operation, configPath, began)
	}
	finish := func(payload result, exitCode int) (bool, int) {
		code := ""
		if payload.Error != nil {
			code = payload.Error.Code
		}
		exitCode = runner.emitResult(payload, exitCode)
		invocation.End(recoveryassembly.OperationOutcome{Result: payload.Result, ErrorCode: code, ExitCode: exitCode, Canceled: ctx.Err() != nil})
		return true, exitCode
	}

	runCtx := ctx
	cancel := func() {}
	if parsed.TimeoutSeconds > 0 && parsed.Operation != "restore_verify_due" {
		runCtx, cancel = context.WithTimeout(ctx, time.Duration(parsed.TimeoutSeconds)*time.Second)
	}
	defer cancel()

	emitter := &progressEmitter{
		enabled:     parsed.Progress == "jsonl",
		writer:      normalizeWriter(runner.stderr),
		operationID: operationID.String(),
		now:         now,
		invocation:  invocation,
	}
	outcome, err := runner.runOperation(
		runCtx,
		operationID,
		parsed,
		application.ProgressSinkFunc(emitter.reportProgress),
	)
	// The record that holds the outcome gives the result its times; without
	// one they are this invocation's (Core 01 REQ-01-594).
	completedAt := now().UTC()
	if recorded := outcome.Recorded; recorded != nil {
		startedAt, completedAt = recorded.StartedAt.UTC(), recorded.CompletedAt.UTC()
	}
	if err != nil {
		kind, ok := application.FailureKindOf(err)
		if !ok {
			kind = fallbackFailureKind(parsed.Operation)
		}
		errPayload, exitCode := mapFailureKind(kind)
		backupSetID, consistencyPointAt, artifactRefs := wireResultFields(outcome)
		return finish(result{
			SchemaID:           resultSchemaID,
			OperationID:        operationID.String(),
			Operation:          parsed.Operation,
			Result:             "failed",
			StartedAt:          startedAt,
			CompletedAt:        completedAt,
			BackupSetID:        backupSetID,
			ConsistencyPointAt: consistencyPointAt,
			ArtifactRefs:       sortedArtifactRefs(artifactRefs),
			Error:              errPayload,
		}, exitCode)
	}
	resultCode := string(outcome.Status)
	if resultCode == "" {
		resultCode = "succeeded"
	}
	backupSetID, consistencyPointAt, artifactRefs := wireResultFields(outcome)
	return finish(result{
		SchemaID:           resultSchemaID,
		OperationID:        operationID.String(),
		Operation:          parsed.Operation,
		Result:             resultCode,
		StartedAt:          startedAt,
		CompletedAt:        completedAt,
		BackupSetID:        backupSetID,
		ConsistencyPointAt: consistencyPointAt,
		ArtifactRefs:       sortedArtifactRefs(artifactRefs),
		Error:              nil,
	}, 0)
}

func parseCommand(args []string) command {
	if len(args) == 0 {
		return command{Handled: false}
	}
	if len(args) < 2 {
		switch args[0] {
		case "backup", "restore", "restore-verify":
			return invalidCommand("unknown", "unknown_command", "unsupported recovery command")
		default:
			return command{Handled: false}
		}
	}
	switch {
	case args[0] == "backup" && args[1] == "export" && len(args) >= 3 && args[2] == "latest":
		return parseFlags("backup_export_latest", args[3:], false, false)
	case args[0] == "backup" && args[1] == "inspect" && len(args) >= 3 && args[2] == "latest":
		return parseFlags("backup_inspect_latest", args[3:], false, false)
	case args[0] == "backup" && args[1] == "create":
		return parseFlags("backup_create", args[2:], false, false)
	case args[0] == "backup" && args[1] == "prune":
		return parseFlags("backup_prune", args[2:], false, false)
	case args[0] == "restore" && args[1] == "bundle":
		return parseFlags("restore_bundle", args[2:], true, true)
	case args[0] == "restore" && args[1] == "latest":
		return parseFlags("restore_latest", args[2:], true, true)
	case args[0] == "restore-verify" && args[1] == "latest":
		return parseFlags("restore_verify_latest", args[2:], true, false)
	case args[0] == "restore-verify" && args[1] == "due":
		return parseFlags("restore_verify_due", args[2:], true, false)
	case args[0] == "backup" || args[0] == "restore" || args[0] == "restore-verify":
		return invalidCommand("unknown", "unknown_command", "unsupported recovery command")
	default:
		return command{Handled: false}
	}
}

func parseFlags(operation string, args []string, requiresTarget bool, requiresConfirm bool) command {
	flags := flag.NewFlagSet("operator "+operation, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	bundleDirectory := flags.String("bundle-directory", "", "absolute encrypted bundle directory")
	acknowledgeStaleBackup := flags.String("acknowledge-stale-backup", "", "exact stale backup UUID")
	outputDirectory := flags.String("output-directory", "", "absolute export directory")
	output := flags.String("output", "json", "output mode")
	progress := flags.String("progress", "", "progress mode")
	timeoutRaw := flags.String("timeout-seconds", "", "operation timeout")
	sourceConfig := flags.String("source-config-file", "", "source config file")
	targetConfig := flags.String("target-config-file", "", "target config file")
	confirmBackupSetID := flags.String("confirm-backup-set-id", "", "confirmed backup set id")
	operationIDRaw := flags.String("operation-id", "", "stable operation id for an exact retry")
	if err := flags.Parse(args); err != nil {
		return invalidCommand(operation, "invalid_flag_value", "invalid recovery flag")
	}
	if flags.NArg() != 0 {
		return invalidCommand(operation, "invalid_flag_value", "unexpected recovery argument")
	}
	if *output != "json" {
		return invalidCommand(operation, "unsupported_output_mode", "unsupported output mode")
	}
	if *progress != "" && *progress != "jsonl" {
		return invalidCommand(operation, "unsupported_progress_mode", "unsupported progress mode")
	}
	timeout, errPayload := parseTimeout(operation, *timeoutRaw)
	if errPayload != nil {
		return command{Handled: true, Invalid: true, Operation: operation, Err: errPayload}
	}
	if operation == "backup_export_latest" {
		if *outputDirectory == "" {
			return invalidCommand(operation, "missing_required_flag", "output-directory is required")
		}
		if validateTargetConfigPath(*outputDirectory) != nil {
			return invalidCommand(operation, "invalid_flag_value", "output-directory must be a literal absolute path")
		}
	} else if *outputDirectory != "" {
		return invalidCommand(operation, "invalid_flag_value", "output-directory is only valid for export")
	}
	if operation == "restore_bundle" {
		if *bundleDirectory == "" {
			return invalidCommand(operation, "missing_required_flag", "bundle-directory is required")
		}
		if validateTargetConfigPath(*bundleDirectory) != nil || *sourceConfig != "" {
			return invalidCommand(operation, "invalid_flag_value", "portable restore requires a literal bundle path and target configuration only")
		}
		if *acknowledgeStaleBackup != "" {
			id, err := uuid.Parse(*acknowledgeStaleBackup)
			if err != nil || id == uuid.Nil || id.String() != *acknowledgeStaleBackup {
				return invalidCommand(operation, "invalid_flag_value", "acknowledge-stale-backup must be an exact canonical UUID")
			}
		}
	} else if *bundleDirectory != "" || *acknowledgeStaleBackup != "" {
		return invalidCommand(operation, "invalid_flag_value", "bundle flags require restore bundle")
	}
	target := strings.TrimSpace(*targetConfig)
	if !requiresTarget && target != "" {
		return invalidCommand(operation, "invalid_flag_value", "target-config-file is only valid for restore commands")
	}
	if requiresTarget {
		if target == "" {
			return invalidCommand(operation, "missing_required_flag", "target-config-file is required")
		}
		if err := validateTargetConfigPath(target); err != nil {
			return invalidCommand(operation, "invalid_flag_value", err.Error())
		}
	}
	confirm := strings.TrimSpace(*confirmBackupSetID)
	if !requiresConfirm && confirm != "" {
		return invalidCommand(operation, "backup_selector_not_supported", "confirm-backup-set-id is only valid for restore latest and restore bundle")
	}
	if requiresConfirm {
		if confirm == "" {
			return invalidCommand(operation, "missing_required_flag", "confirm-backup-set-id is required")
		}
		if id, err := uuid.Parse(confirm); err != nil || id == uuid.Nil || id.String() != confirm {
			return invalidCommand(operation, "invalid_flag_value", "confirm-backup-set-id must be an exact UUID")
		}
	}
	operationID := strings.TrimSpace(*operationIDRaw)
	if operationID != "" {
		parsedOperationID, err := uuid.Parse(operationID)
		if err != nil || parsedOperationID == uuid.Nil || parsedOperationID.String() != operationID {
			return invalidCommand(operation, "invalid_flag_value", "operation-id must be an exact canonical UUID")
		}
	}
	return command{
		OutputDirectory:        *outputDirectory,
		BundleDirectory:        *bundleDirectory,
		AcknowledgeStaleBackup: *acknowledgeStaleBackup,
		Handled:                true,
		Operation:              operation,
		OperationID:            operationID,
		SourceConfigPath:       strings.TrimSpace(*sourceConfig),
		TargetConfigPath:       target,
		ConfirmBackupSetID:     confirm,
		Progress:               *progress,
		TimeoutSeconds:         timeout,
	}
}

func parseTimeout(operation string, raw string) (int, *errorPayload) {
	defaultValue, minimum, maximum := timeoutBounds(operation)
	if strings.TrimSpace(raw) == "" {
		return defaultValue, nil
	}
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, newErrorPayload("invalid_operator_request", "invalid_flag_value", "timeout-seconds must be an integer")
	}
	if value < minimum {
		return 0, newErrorPayload("invalid_operator_request", "timeout_below_minimum", "timeout-seconds is below the operation minimum")
	}
	if value > maximum {
		return 0, newErrorPayload("invalid_operator_request", "timeout_above_maximum", "timeout-seconds is above the operation maximum")
	}
	return value, nil
}

func timeoutBounds(operation string) (int, int, int) {
	switch operation {
	case "backup_inspect_latest":
		return 30, 1, 3600
	case "restore_bundle", "backup_export_latest", "backup_create", "backup_prune", "restore_latest", "restore_verify_latest", "restore_verify_due":
		return 14400, 60, 86400
	default:
		return 30, 1, 3600
	}
}

func validateTargetConfigPath(path string) error {
	if strings.ContainsRune(path, '\x00') {
		return errors.New("target-config-file must not contain NUL")
	}
	if path == "~" || strings.HasPrefix(path, "~/") || strings.Contains(path, "$") {
		return errors.New("target-config-file must be a literal absolute path")
	}
	if !filepath.IsAbs(path) {
		return errors.New("target-config-file must be absolute")
	}
	for _, part := range strings.Split(path, string(filepath.Separator)) {
		if part == "." || part == ".." {
			return errors.New("target-config-file must not contain . or .. segments")
		}
	}
	return nil
}

func invalidCommand(operation string, reason string, message string) command {
	return command{
		Handled:   true,
		Invalid:   true,
		Operation: operation,
		Err:       newErrorPayload("invalid_operator_request", reason, message),
	}
}

func newErrorPayload(code string, reasonCode string, message string) *errorPayload {
	return &errorPayload{Code: code, ReasonCode: reasonCode, Message: message}
}

// progressEmitter writes progress records. Progress is advisory: when its
// reader goes away the emitter stops writing and the operation carries on to
// its recorded result.
type progressEmitter struct {
	enabled     bool
	writer      io.Writer
	operationID string
	now         func() time.Time
	stopped     atomic.Bool
	// invocation receives every phase, whether or not records are written.
	invocation *recoveryassembly.OperationInvocation
}

func (emitter *progressEmitter) reportProgress(progress application.Progress) {
	emitter.invocation.ReportProgress(progress.Phase)
	if !emitter.enabled || emitter.stopped.Load() {
		return
	}
	if err := json.NewEncoder(emitter.writer).Encode(progressRecord{
		SchemaID:    progressSchemaID,
		OperationID: emitter.operationID,
		Phase:       progress.Phase,
		Completed:   progress.Completed,
		Total:       progress.Total,
		EmittedAt:   emitter.now().UTC(),
	}); err != nil {
		emitter.stopped.Store(true)
	}
}

func (runner runner) runOperation(ctx context.Context, operationID uuid.UUID, parsed command, progress application.ProgressSink) (application.Result, error) {
	if runner.facade == nil {
		return application.Result{}, application.NewFailure(
			fallbackFailureKind(parsed.Operation),
			errors.New("operator recovery facade is unavailable"),
		)
	}
	switch parsed.Operation {
	case "restore_bundle":
		acknowledged := uuid.Nil
		if parsed.AcknowledgeStaleBackup != "" {
			acknowledged = uuid.MustParse(parsed.AcknowledgeStaleBackup)
		}
		return runner.facade.RestoreBundle(ctx, application.RestoreBundleRequest{OperationID: operationID, BundleDirectory: parsed.BundleDirectory, TargetConfigPath: parsed.TargetConfigPath, ConfirmedBackupSet: uuid.MustParse(parsed.ConfirmBackupSetID), AcknowledgedStaleBackup: acknowledged}, progress)
	case "backup_export_latest":
		return runner.facade.BackupExportLatest(ctx, application.BackupExportLatestRequest{OperationID: operationID, SourceConfigPath: parsed.SourceConfigPath, OutputDirectory: parsed.OutputDirectory}, progress)
	case "backup_inspect_latest":
		return runner.facade.BackupInspectLatest(ctx, application.BackupInspectLatestRequest{
			OperationID:      operationID,
			SourceConfigPath: parsed.SourceConfigPath,
		}, progress)
	case "backup_create":
		return runner.facade.BackupCreate(ctx, application.BackupCreateRequest{
			OperationID:      operationID,
			SourceConfigPath: parsed.SourceConfigPath,
		}, progress)
	case "backup_prune":
		return runner.facade.BackupPrune(ctx, application.BackupPruneRequest{
			OperationID:      operationID,
			SourceConfigPath: parsed.SourceConfigPath,
		}, progress)
	case "restore_latest":
		confirmed, err := uuid.Parse(parsed.ConfirmBackupSetID)
		if err != nil {
			return application.Result{}, application.NewFailure(application.FailureConfirmationMismatch, err)
		}
		return runner.facade.RestoreLatest(ctx, application.RestoreLatestRequest{
			OperationID:        operationID,
			SourceConfigPath:   parsed.SourceConfigPath,
			TargetConfigPath:   parsed.TargetConfigPath,
			ConfirmedBackupSet: confirmed,
		}, progress)
	case "restore_verify_latest":
		return runner.facade.RestoreVerifyLatest(ctx, application.RestoreVerifyLatestRequest{
			OperationID:      operationID,
			SourceConfigPath: parsed.SourceConfigPath,
			TargetConfigPath: parsed.TargetConfigPath,
		}, progress)
	case "restore_verify_due":
		return runner.facade.RestoreVerifyDue(ctx, application.RestoreVerifyDueRequest{
			OperationID:      operationID,
			SourceConfigPath: parsed.SourceConfigPath,
			TargetConfigPath: parsed.TargetConfigPath,
			AttemptTimeout:   time.Duration(parsed.TimeoutSeconds) * time.Second,
		}, progress)
	default:
		return application.Result{}, application.NewFailure(
			fallbackFailureKind(parsed.Operation),
			errors.New("unsupported recovery operation"),
		)
	}
}

type failureMapping struct {
	Code       string
	ReasonCode string
	Message    string
	ExitCode   int
}

func mapFailureKind(kind application.FailureKind) (*errorPayload, int) {
	mapping, ok := failureMappingForKind(kind)
	if !ok {
		return newErrorPayload("invalid_operator_request", "unknown_command", "unsupported recovery failure"), 2
	}
	return newErrorPayload(mapping.Code, mapping.ReasonCode, mapping.Message), mapping.ExitCode
}

func FailureEvidenceFields(kind application.FailureKind) (string, string) {
	mapping, ok := failureMappingForKind(kind)
	if !ok {
		return "", ""
	}
	return mapping.Code, mapping.ReasonCode
}

func failureMappingForKind(kind application.FailureKind) (failureMapping, bool) {
	switch kind {
	case application.FailureTransferInvalid:
		return failureMapping{"backup_integrity_failed", "transfer_invalid", "invalid encrypted transfer bundle", 3}, true
	case application.FailureTransferReleaseMismatch:
		return failureMapping{"backup_integrity_failed", "release_mismatch", "matching release is required", 3}, true
	case application.FailureTransferCopy:
		return failureMapping{"backup_export_failed", "transfer_copy_failed", "encrypted transfer copy failed", 4}, true
	case application.FailureTransferPublication:
		return failureMapping{"backup_export_failed", "transfer_publication_failed", "encrypted transfer publication failed", 4}, true
	case application.FailureExportJournalWrite:
		return failureMapping{"backup_export_failed", "journal_write_failed", "transfer evidence publication failed", 4}, true
	case application.FailureStaleBackupUnacknowledged:
		return failureMapping{"invalid_operator_request", "stale_backup_unacknowledged", "stale backup requires acknowledgement", 2}, true
	case application.FailureConfirmationMismatch:
		return failureMapping{"invalid_operator_request", "confirmation_mismatch", "confirmed backup_set_id does not match selected backup", 2}, true
	case application.FailureLocalConfigInvalid:
		return failureMapping{"invalid_operator_request", "local_config_invalid", "local configuration is invalid", 2}, true
	case application.FailureSecretReferenceMissing:
		return failureMapping{"recovery_key_unavailable", "secret_reference_missing", "recovery master key is unavailable", 3}, true
	case application.FailureSecretReferenceUnresolved:
		return failureMapping{"recovery_key_unavailable", "secret_reference_unresolved", "recovery master key reference cannot be resolved", 3}, true
	case application.FailureRecoveryKeyInvalid:
		return failureMapping{"recovery_key_unavailable", "recovery_key_invalid", "recovery master key is invalid", 3}, true
	case application.FailureNoSuccessfulRetainedBackup:
		return failureMapping{"backup_set_not_found", "no_successful_retained_backup", "no successful retained backup is available", 3}, true
	case application.FailureSelectedBackupNotRetained:
		return failureMapping{"backup_set_not_found", "selected_backup_not_retained", "selected backup is not retained", 3}, true
	case application.FailureArtifactMissing:
		return failureMapping{"backup_integrity_failed", "artifact_missing", "backup artifact is unavailable", 3}, true
	case application.FailureIntegrityProofMissing:
		return failureMapping{"backup_integrity_failed", "integrity_proof_missing", "backup integrity proof is unavailable", 3}, true
	case application.FailureChecksumMismatch:
		return failureMapping{"backup_integrity_failed", "checksum_mismatch", "backup checksum verification failed", 3}, true
	case application.FailureAttestationInvalid:
		return failureMapping{"backup_integrity_failed", "attestation_invalid", "backup attestation is invalid", 3}, true
	case application.FailureSameDatabaseBinding:
		return failureMapping{"unsafe_restore_target", "same_database_binding", "restore target database binding is not distinct", 3}, true
	case application.FailureSameObjectStoreBinding:
		return failureMapping{"unsafe_restore_target", "same_object_store_binding", "restore target object-store binding is not distinct", 3}, true
	case application.FailureTargetDatabaseNotFresh:
		return failureMapping{"unsafe_restore_target", "target_database_not_fresh", "restore target database is not fresh", 3}, true
	case application.FailureTargetObjectNamespaceNotFresh:
		return failureMapping{"unsafe_restore_target", "target_object_namespace_not_fresh", "restore target object namespace is not fresh", 3}, true
	case application.FailureTargetServingTraffic:
		return failureMapping{"unsafe_restore_target", "target_serving_traffic", "restore target is serving traffic", 3}, true
	case application.FailureTargetMarkerMissing:
		return failureMapping{"unsafe_restore_target", "target_marker_missing", "restore target marker is missing", 3}, true
	case application.FailureTargetMarkerInvalid:
		return failureMapping{"unsafe_restore_target", "target_marker_invalid", "restore target marker is invalid", 3}, true
	case application.FailureTargetMigrationPosition:
		return failureMapping{"unsafe_restore_target", "target_migration_position_mismatch", "restore target is at another migration position than the backup", 3}, true
	case application.FailureOperationLockUnavailable:
		return failureMapping{"recovery_operation_in_progress", "operation_lock_unavailable", "another recovery operation is in progress", 3}, true
	case application.FailureTimeoutElapsed:
		return failureMapping{"operation_timed_out", "timeout_elapsed", "operation timed out", 4}, true
	case application.FailureBackupPostgres:
		return failureMapping{"backup_create_failed", "postgres_backup_failed", "PostgreSQL backup failed", 4}, true
	case application.FailureBackupObject:
		return failureMapping{"backup_create_failed", "object_backup_failed", "object-store backup failed", 4}, true
	case application.FailureBackupIntegrityProof:
		return failureMapping{"backup_create_failed", "integrity_proof_failed", "backup integrity proof creation failed", 4}, true
	case application.FailureBackupArtifactReadback:
		return failureMapping{"backup_create_failed", "artifact_readback_failed", "backup artifact readback failed", 4}, true
	case application.FailureBackupAttestationWrite:
		return failureMapping{"backup_create_failed", "attestation_write_failed", "backup attestation write failed", 4}, true
	case application.FailureBackupPublication:
		return failureMapping{"backup_create_failed", "backup_publication_failed", "backup publication failed", 4}, true
	case application.FailureBackupJournalWrite:
		return failureMapping{"backup_create_failed", "journal_write_failed", "backup terminal evidence write failed", 4}, true
	case application.FailurePruneArtifactSweep:
		return failureMapping{"backup_prune_failed", "artifact_sweep_failed", "backup artifact sweep failed", 4}, true
	case application.FailurePruneBackupDisposal:
		return failureMapping{"backup_prune_failed", "backup_disposal_failed", "backup disposal failed", 4}, true
	case application.FailurePruneJournalWrite:
		return failureMapping{"backup_prune_failed", "journal_write_failed", "prune terminal evidence write failed", 4}, true
	case application.FailureRestorePostgres:
		return failureMapping{"restore_failed", "postgres_restore_failed", "PostgreSQL restore failed", 4}, true
	case application.FailureRestoreObject:
		return failureMapping{"restore_failed", "object_restore_failed", "object-store restore failed", 4}, true
	case application.FailureRestoreProjectionRebuild:
		return failureMapping{"restore_failed", "projection_rebuild_failed", "restore projection rebuild failed", 4}, true
	case application.FailureRestoreInvariantCheck:
		return failureMapping{"restore_failed", "invariant_check_failed", "restore invariant check failed", 4}, true
	case application.FailureRestoreJournalWrite:
		return failureMapping{"restore_failed", "journal_write_failed", "restore terminal evidence write failed", 4}, true
	case application.FailureVerificationPostgres:
		return failureMapping{"verification_failed", "postgres_restore_failed", "verification PostgreSQL restore failed", 4}, true
	case application.FailureVerificationObject:
		return failureMapping{"verification_failed", "object_restore_failed", "verification object-store restore failed", 4}, true
	case application.FailureVerificationProjectionRebuild:
		return failureMapping{"verification_failed", "projection_rebuild_failed", "verification projection rebuild failed", 4}, true
	case application.FailureVerificationInvariantCheck:
		return failureMapping{"verification_failed", "invariant_check_failed", "restore verification invariant check failed", 4}, true
	case application.FailureVerificationWorkbookProbe:
		return failureMapping{"verification_failed", "workbook_probe_failed", "restore verification workbook probe failed", 4}, true
	case application.FailureVerificationAttestationUpdate:
		return failureMapping{"verification_failed", "attestation_update_failed", "restore verification attestation update failed", 4}, true
	case application.FailureVerificationJournalWrite:
		return failureMapping{"verification_failed", "journal_write_failed", "verification terminal evidence write failed", 4}, true
	default:
		return failureMapping{}, false
	}
}

func fallbackFailureKind(operation string) application.FailureKind {
	switch operation {
	case "backup_export_latest":
		return application.FailureTransferCopy
	case "backup_inspect_latest":
		return application.FailureArtifactMissing
	case "backup_create":
		return application.FailureBackupPublication
	case "backup_prune":
		return application.FailurePruneArtifactSweep
	case "restore_bundle", "restore_latest":
		return application.FailureRestoreInvariantCheck
	case "restore_verify_latest", "restore_verify_due":
		return application.FailureVerificationInvariantCheck
	default:
		return application.FailureLocalConfigInvalid
	}
}

func wireResultFields(result application.Result) (*string, *time.Time, []artifactRef) {
	var backupSetID *string
	if result.BackupSetID != nil {
		value := result.BackupSetID.String()
		backupSetID = &value
	}
	var consistencyPointAt *time.Time
	if result.ConsistencyPointAt != nil {
		value := result.ConsistencyPointAt.UTC()
		consistencyPointAt = &value
	}
	artifactRefs := make([]artifactRef, 0, len(result.ArtifactRefs))
	for _, ref := range result.ArtifactRefs {
		var refBackupSetID *string
		if ref.BackupSetID != nil {
			value := ref.BackupSetID.String()
			refBackupSetID = &value
		}
		artifactRefs = append(artifactRefs, artifactRef{
			Kind:        ref.Kind,
			SchemaID:    ref.SchemaID,
			RefID:       ref.RefID,
			BackupSetID: refBackupSetID,
		})
	}
	return backupSetID, consistencyPointAt, artifactRefs
}

func sortedArtifactRefs(refs []artifactRef) []artifactRef {
	if len(refs) == 0 {
		return []artifactRef{}
	}
	out := append([]artifactRef(nil), refs...)
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if artifactRefLess(out[j], out[i]) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

func artifactRefLess(left artifactRef, right artifactRef) bool {
	if left.Kind != right.Kind {
		return left.Kind < right.Kind
	}
	if left.SchemaID != right.SchemaID {
		return left.SchemaID < right.SchemaID
	}
	return left.RefID < right.RefID
}

func (runner runner) emitResult(payload result, exitCode int) int {
	encoder := json.NewEncoder(normalizeWriter(runner.stdout))
	if err := encoder.Encode(payload); err != nil {
		return 4
	}
	return exitCode
}

func (runner runner) now() func() time.Time {
	if runner.nowFn != nil {
		return runner.nowFn
	}
	return func() time.Time { return time.Now().UTC() }
}

func normalizeWriter(writer io.Writer) io.Writer {
	if writer == nil {
		return io.Discard
	}
	return writer
}
