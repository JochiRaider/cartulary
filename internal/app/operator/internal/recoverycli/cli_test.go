package recoverycli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/application"
	"github.com/JochiRaider/cartulary/internal/platform/telemetry"
	telemetryconfiguration "github.com/JochiRaider/cartulary/internal/platform/telemetry/configuration"
	"github.com/JochiRaider/cartulary/internal/platform/telemetry/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

func TestRecoveryCLIParserAndInvalidInvocationContract(t *testing.T) {
	const backupID = "00000000-0000-0000-0000-000000000428"
	const operationID = "00000000-0000-0000-0000-000000000429"
	t.Run("canonical operations use current defaults", func(t *testing.T) {
		tests := []struct {
			name      string
			args      []string
			operation string
			timeout   int
			target    string
			confirm   string
		}{
			{name: "backup inspect latest", args: []string{"backup", "inspect", "latest"}, operation: "backup_inspect_latest", timeout: 30},
			{name: "backup export latest", args: []string{"backup", "export", "latest", "--output-directory", "/tmp/export"}, operation: "backup_export_latest", timeout: 14400},
			{name: "backup create", args: []string{"backup", "create"}, operation: "backup_create", timeout: 14400},
			{name: "backup prune", args: []string{"backup", "prune"}, operation: "backup_prune", timeout: 14400},
			{name: "restore bundle", args: []string{"restore", "bundle", "--bundle-directory", "/tmp/transfer", "--target-config-file", "/tmp/cartulary-target.toml", "--confirm-backup-set-id", backupID}, operation: "restore_bundle", timeout: 14400, target: "/tmp/cartulary-target.toml", confirm: backupID},
			{name: "restore latest", args: []string{"restore", "latest", "--target-config-file", "/tmp/cartulary-target.toml", "--confirm-backup-set-id", backupID}, operation: "restore_latest", timeout: 14400, target: "/tmp/cartulary-target.toml", confirm: backupID},
			{name: "restore verify latest", args: []string{"restore-verify", "latest", "--target-config-file", "/tmp/cartulary-target.toml"}, operation: "restore_verify_latest", timeout: 14400, target: "/tmp/cartulary-target.toml"},
			{name: "restore verify due", args: []string{"restore-verify", "due", "--target-config-file", "/tmp/cartulary-target.toml"}, operation: "restore_verify_due", timeout: 14400, target: "/tmp/cartulary-target.toml"},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				parsed := parseCommand(test.args)
				if !parsed.Handled || parsed.Invalid || parsed.Err != nil {
					t.Fatalf("canonical command got handled=%t invalid=%t err=%#v", parsed.Handled, parsed.Invalid, parsed.Err)
				}
				if parsed.Operation != test.operation || parsed.TimeoutSeconds != test.timeout {
					t.Fatalf("parsed command mismatch: %#v", parsed)
				}
				if parsed.Progress != "" || parsed.SourceConfigPath != "" {
					t.Fatalf("canonical defaults mismatch: %#v", parsed)
				}
				if parsed.TargetConfigPath != test.target || parsed.ConfirmBackupSetID != test.confirm {
					t.Fatalf("canonical target fields mismatch: %#v", parsed)
				}
			})
		}
	})

	t.Run("exact retry operation identity", func(t *testing.T) {
		parsed := parseCommand([]string{"restore", "latest", "--target-config-file", "/tmp/cartulary-target.toml", "--confirm-backup-set-id", backupID, "--operation-id", operationID})
		if parsed.Invalid || parsed.OperationID != operationID {
			t.Fatalf("exact retry operation identity was not retained: %#v", parsed)
		}
		for _, invalid := range []string{"not-a-uuid", "00000000-0000-0000-0000-000000000000", "AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA"} {
			parsed = parseCommand([]string{"restore", "latest", "--target-config-file", "/tmp/cartulary-target.toml", "--confirm-backup-set-id", backupID, "--operation-id", invalid})
			assertInvalidRecoveryCommand(t, parsed, "invalid_flag_value")
		}
	})

	t.Run("export requires confined literal destination", func(t *testing.T) {
		assertInvalidRecoveryCommand(t, parseCommand([]string{"backup", "export", "latest"}), "missing_required_flag")
		for _, path := range []string{"relative", "/tmp/../export", "/tmp/$OUTPUT"} {
			assertInvalidRecoveryCommand(t, parseCommand([]string{"backup", "export", "latest", "--output-directory", path}), "invalid_flag_value")
		}
	})
	t.Run("bundle invocation is source independent and exact", func(t *testing.T) {
		base := []string{"restore", "bundle", "--bundle-directory", "/tmp/transfer", "--target-config-file", "/tmp/target.toml", "--confirm-backup-set-id", backupID}
		for _, extra := range [][]string{{"--source-config-file", "/tmp/source.toml"}, {"--acknowledge-stale-backup", "true"}, {"--confirm-backup-set-id", "AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA"}, {"--bundle-directory", "relative"}} {
			assertInvalidRecoveryCommand(t, parseCommand(append(append([]string{}, base...), extra...)), "invalid_flag_value")
		}
		parsed := parseCommand(append(base, "--acknowledge-stale-backup", backupID, "--operation-id", operationID))
		if parsed.Invalid || parsed.BundleDirectory != "/tmp/transfer" || parsed.AcknowledgeStaleBackup != backupID || parsed.OperationID != operationID {
			t.Fatalf("portable flags lost: %#v", parsed)
		}
	})
	t.Run("prune takes no target, selector or destination", func(t *testing.T) {
		for _, extra := range []struct {
			args   []string
			reason string
		}{
			{[]string{"--target-config-file", "/tmp/target.toml"}, "invalid_flag_value"},
			{[]string{"--confirm-backup-set-id", backupID}, "backup_selector_not_supported"},
			{[]string{"--output-directory", "/tmp/export"}, "invalid_flag_value"},
			{[]string{"--bundle-directory", "/tmp/transfer"}, "invalid_flag_value"},
			{[]string{"latest"}, "invalid_flag_value"},
		} {
			assertInvalidRecoveryCommand(t, parseCommand(append([]string{"backup", "prune"}, extra.args...)), extra.reason)
		}
		// No command takes a selector or a target it does not use.
		assertInvalidRecoveryCommand(t, parseCommand([]string{"backup", "create", "--confirm-backup-set-id", backupID}), "backup_selector_not_supported")
		assertInvalidRecoveryCommand(t, parseCommand([]string{"restore-verify", "latest", "--target-config-file", "/tmp/target.toml", "--confirm-backup-set-id", backupID}), "backup_selector_not_supported")
		assertInvalidRecoveryCommand(t, parseCommand([]string{"backup", "inspect", "latest", "--target-config-file", "/tmp/target.toml"}), "invalid_flag_value")
		for _, timeout := range []struct {
			raw    string
			reason string
		}{{"59", "timeout_below_minimum"}, {"86401", "timeout_above_maximum"}} {
			assertInvalidRecoveryCommand(t, parseCommand([]string{"backup", "prune", "--timeout-seconds", timeout.raw}), timeout.reason)
		}
		for _, timeout := range []string{"60", "86400"} {
			if parsed := parseCommand([]string{"backup", "prune", "--timeout-seconds", timeout, "--operation-id", operationID}); parsed.Invalid || parsed.OperationID != operationID {
				t.Fatalf("backup prune rejected timeout %s: %#v", timeout, parsed)
			}
		}
	})
	t.Run("generic unknown recovery subcommand", func(t *testing.T) {
		parsed := parseCommand([]string{"backup", "unsupported"})
		assertInvalidRecoveryCommand(t, parsed, "unknown_command")
	})

	t.Run("generic unknown flag", func(t *testing.T) {
		parsed := parseCommand([]string{"backup", "create", "--unknown-flag"})
		assertInvalidRecoveryCommand(t, parsed, "invalid_flag_value")
	})

	t.Run("literal absolute target path", func(t *testing.T) {
		parsed := parseCommand([]string{"restore-verify", "latest", "--target-config-file", "/tmp/cartulary-target.toml"})
		if !parsed.Handled || parsed.Invalid || parsed.TargetConfigPath != "/tmp/cartulary-target.toml" {
			t.Fatalf("literal absolute target path was not accepted: %#v", parsed)
		}
	})

	t.Run("unsafe target paths", func(t *testing.T) {
		tests := []struct {
			name string
			path string
		}{
			{name: "relative", path: "relative-target.toml"},
			{name: "tilde", path: "~/target.toml"},
			{name: "shell variable", path: "/tmp/$TARGET.toml"},
			{name: "NUL", path: "/tmp/target\x00.toml"},
			{name: "lexical parent", path: "/tmp/../target.toml"},
			{name: "lexical current", path: "/tmp/./target.toml"},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				parsed := parseCommand([]string{"restore-verify", "latest", "--target-config-file", test.path})
				assertInvalidRecoveryCommand(t, parsed, "invalid_flag_value")
			})
		}
	})

	t.Run("invalid invocation emits one closed failure line", func(t *testing.T) {
		var stdout bytes.Buffer
		var stderr bytes.Buffer
		handled, exitCode := (runner{stdout: &stdout, stderr: &stderr}).run(
			context.Background(),
			[]string{"backup", "unsupported"},
		)
		if !handled || exitCode != 2 {
			t.Fatalf("invalid invocation got handled=%t exit=%d stdout=%s stderr=%s", handled, exitCode, stdout.String(), stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("invalid invocation wrote stderr: %q", stderr.String())
		}
		if got := stdout.String(); !strings.HasSuffix(got, "\n") || strings.Count(got, "\n") != 1 {
			t.Fatalf("stdout must be exactly one JSON line, got %q", got)
		}
		var payload result
		if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
			t.Fatalf("decode recovery result: %v\nstdout=%s", err, stdout.String())
		}
		if payload.SchemaID != resultSchemaID || payload.Result != "failed" || payload.Error == nil {
			t.Fatalf("unexpected recovery result: %#v", payload)
		}
		if payload.Error.Code != "invalid_operator_request" || payload.Error.ReasonCode != "unknown_command" {
			t.Fatalf("unexpected recovery error: %#v", payload.Error)
		}
		if len(payload.ArtifactRefs) != 0 {
			t.Fatalf("failure envelope fabricated artifacts: %#v", payload.ArtifactRefs)
		}
	})
}

func assertInvalidRecoveryCommand(t *testing.T, parsed command, reasonCode string) {
	t.Helper()
	if !parsed.Handled || !parsed.Invalid || parsed.Err == nil {
		t.Fatalf("command was not rejected as Recovery input: %#v", parsed)
	}
	if parsed.Err.ReasonCode != reasonCode {
		t.Fatalf("reason_code got %q want %q", parsed.Err.ReasonCode, reasonCode)
	}
}

func TestOperatorRecoveryFailureKindsMapExhaustivelyToClosedWirePairs(t *testing.T) {
	tests := []struct {
		kind       application.FailureKind
		code       string
		reasonCode string
		exitCode   int
	}{
		{application.FailureTransferInvalid, "backup_integrity_failed", "transfer_invalid", 3},
		{application.FailureTransferReleaseMismatch, "backup_integrity_failed", "release_mismatch", 3},
		{application.FailureTransferCopy, "backup_export_failed", "transfer_copy_failed", 4},
		{application.FailureTransferPublication, "backup_export_failed", "transfer_publication_failed", 4},
		{application.FailureExportJournalWrite, "backup_export_failed", "journal_write_failed", 4},
		{application.FailureStaleBackupUnacknowledged, "invalid_operator_request", "stale_backup_unacknowledged", 2},

		{application.FailureConfirmationMismatch, "invalid_operator_request", "confirmation_mismatch", 2},
		{application.FailureLocalConfigInvalid, "invalid_operator_request", "local_config_invalid", 2},
		{application.FailureSecretReferenceMissing, "recovery_key_unavailable", "secret_reference_missing", 3},
		{application.FailureSecretReferenceUnresolved, "recovery_key_unavailable", "secret_reference_unresolved", 3},
		{application.FailureRecoveryKeyInvalid, "recovery_key_unavailable", "recovery_key_invalid", 3},
		{application.FailureNoSuccessfulRetainedBackup, "backup_set_not_found", "no_successful_retained_backup", 3},
		{application.FailureSelectedBackupNotRetained, "backup_set_not_found", "selected_backup_not_retained", 3},
		{application.FailureArtifactMissing, "backup_integrity_failed", "artifact_missing", 3},
		{application.FailureIntegrityProofMissing, "backup_integrity_failed", "integrity_proof_missing", 3},
		{application.FailureChecksumMismatch, "backup_integrity_failed", "checksum_mismatch", 3},
		{application.FailureAttestationInvalid, "backup_integrity_failed", "attestation_invalid", 3},
		{application.FailureSameDatabaseBinding, "unsafe_restore_target", "same_database_binding", 3},
		{application.FailureSameObjectStoreBinding, "unsafe_restore_target", "same_object_store_binding", 3},
		{application.FailureTargetDatabaseNotFresh, "unsafe_restore_target", "target_database_not_fresh", 3},
		{application.FailureTargetObjectNamespaceNotFresh, "unsafe_restore_target", "target_object_namespace_not_fresh", 3},
		{application.FailureTargetMigrationPosition, "unsafe_restore_target", "target_migration_position_mismatch", 3},
		{application.FailureTargetServingTraffic, "unsafe_restore_target", "target_serving_traffic", 3},
		{application.FailureTargetMarkerMissing, "unsafe_restore_target", "target_marker_missing", 3},
		{application.FailureTargetMarkerInvalid, "unsafe_restore_target", "target_marker_invalid", 3},
		{application.FailureOperationLockUnavailable, "recovery_operation_in_progress", "operation_lock_unavailable", 3},
		{application.FailureTimeoutElapsed, "operation_timed_out", "timeout_elapsed", 4},
		{application.FailureBackupPostgres, "backup_create_failed", "postgres_backup_failed", 4},
		{application.FailureBackupObject, "backup_create_failed", "object_backup_failed", 4},
		{application.FailureBackupIntegrityProof, "backup_create_failed", "integrity_proof_failed", 4},
		{application.FailureBackupArtifactReadback, "backup_create_failed", "artifact_readback_failed", 4},
		{application.FailureBackupAttestationWrite, "backup_create_failed", "attestation_write_failed", 4},
		{application.FailureBackupPublication, "backup_create_failed", "backup_publication_failed", 4},
		{application.FailureBackupJournalWrite, "backup_create_failed", "journal_write_failed", 4},
		{application.FailurePruneArtifactSweep, "backup_prune_failed", "artifact_sweep_failed", 4},
		{application.FailurePruneBackupDisposal, "backup_prune_failed", "backup_disposal_failed", 4},
		{application.FailurePruneJournalWrite, "backup_prune_failed", "journal_write_failed", 4},
		{application.FailureRestorePostgres, "restore_failed", "postgres_restore_failed", 4},
		{application.FailureRestoreObject, "restore_failed", "object_restore_failed", 4},
		{application.FailureRestoreProjectionRebuild, "restore_failed", "projection_rebuild_failed", 4},
		{application.FailureRestoreInvariantCheck, "restore_failed", "invariant_check_failed", 4},
		{application.FailureRestoreJournalWrite, "restore_failed", "journal_write_failed", 4},
		{application.FailureVerificationPostgres, "verification_failed", "postgres_restore_failed", 4},
		{application.FailureVerificationObject, "verification_failed", "object_restore_failed", 4},
		{application.FailureVerificationProjectionRebuild, "verification_failed", "projection_rebuild_failed", 4},
		{application.FailureVerificationInvariantCheck, "verification_failed", "invariant_check_failed", 4},
		{application.FailureVerificationWorkbookProbe, "verification_failed", "workbook_probe_failed", 4},
		{application.FailureVerificationAttestationUpdate, "verification_failed", "attestation_update_failed", 4},
		{application.FailureVerificationJournalWrite, "verification_failed", "journal_write_failed", 4},
	}

	if len(tests) != len(application.AllFailureKinds()) {
		t.Fatalf("typed failure mapping test count got %d want %d", len(tests), len(application.AllFailureKinds()))
	}
	// Each code's class comes from the contract registry, so the classes the
	// operator emits are checked against it (OpenTelemetry NLSpec
	// OTEL-REQ-153), and every code the registry maps is reached.
	classByCode := recoveryOperatorErrorClasses(t)
	reached := make(map[string]struct{}, len(classByCode))
	seen := make(map[application.FailureKind]struct{}, len(tests))
	for _, test := range tests {
		reached[test.code] = struct{}{}
		t.Run(string(test.kind), func(t *testing.T) {
			if _, duplicate := seen[test.kind]; duplicate {
				t.Fatalf("duplicate failure kind %q", test.kind)
			}
			seen[test.kind] = struct{}{}
			payload, exitCode := mapFailureKind(test.kind)
			if exitCode != test.exitCode {
				t.Fatalf("exit code got %d want %d", exitCode, test.exitCode)
			}
			if payload.Code != test.code || payload.ReasonCode != test.reasonCode {
				t.Fatalf("error got %#v", payload)
			}

			// The failure reaches telemetry as one closed result
			// (OpenTelemetry NLSpec OTEL-REQ-060), its code, the code's class
			// (OTEL-REQ-153) and error.type equal to the class, and nothing
			// from its cause.
			want := map[string]string{"recovery_operation_in_progress": "conflict", "operation_timed_out": "timeout"}[test.code]
			if want == "" {
				want = map[int]string{2: "rejected", 3: "rejected", 4: "failed"}[test.exitCode]
			}
			class := classByCode[test.code]
			if class == "" {
				t.Fatalf("code %q has no OTEL-REQ-153 class", test.code)
			}
			errorAttrs := map[string]string{"cartulary.error_code": test.code, "cartulary.error_class": class, "error.type": class}
			run := runWithTelemetry(t, context.Background(), []string{"backup", "create", "--source-config-file", "/tmp/cartulary-source.toml"},
				&telemetryFacade{phases: []string{"preflight", "postgres_backup"}, err: application.NewFailure(test.kind, errors.New("cause /srv/secret-path"))})
			if run.exitCode != test.exitCode {
				t.Fatalf("telemetry changed the exit code: %d", run.exitCode)
			}
			operation := run.requireOperationSpan(t, "backup_create", with(errorAttrs, "cartulary.result", want), true)
			run.requirePhaseSpans(t, operation, "backup_create", []string{"preflight", "postgres_backup"}, want, errorAttrs)
			run.requireDurationPoint(t, "backup_create", want)
		})
	}
	for code := range classByCode {
		if _, ok := reached[code]; !ok {
			t.Errorf("registered Recovery operator code %q is reached by no failure kind", code)
		}
	}

	t.Run("telemetry", func(t *testing.T) {
		target := "/tmp/cartulary-target.toml"
		due := []string{"restore-verify", "due", "--target-config-file", target}

		// Phases repeat for each due verification; progress within a phase
		// opens no new span. A failed target release adds its class and
		// leaves the result alone.
		boundary := &capturedTelemetry{}
		facade := &telemetryFacade{phases: []string{"preflight", "postgres_restore", "invariant_check", "preflight", "postgres_restore", "finalize"}}
		facade.release = func() { boundary.invocation.TargetReleaseFailed() }
		run := runWithBoundary(t, context.Background(), due, facade, boundary)
		if run.exitCode != 0 || boundary.configPath != target || boundary.begins != 1 || boundary.shutdowns != 1 || !boundary.shutdownAfterResult {
			t.Fatalf("telemetry boundary misused: exit=%d %#v", run.exitCode, boundary)
		}
		operation := run.requireOperationSpan(t, "restore_verify_due", map[string]string{"cartulary.result": "success", "cartulary.error_class": "target_release_failed"}, false)
		run.requirePhaseSpans(t, operation, "restore_verify_due", facade.phases, "success", nil)
		run.requireDurationPoint(t, "restore_verify_due", "success")

		// On an error result the code's class stands and the release
		// failure is not on the span.
		failed := &capturedTelemetry{}
		failedFacade := &telemetryFacade{phases: []string{"preflight", "postgres_restore"}, err: application.NewFailure(application.FailureVerificationPostgres, errors.New("restore failed"))}
		failedFacade.release = func() { failed.invocation.TargetReleaseFailed() }
		failedRun := runWithBoundary(t, context.Background(), due, failedFacade, failed)
		failedAttrs := map[string]string{"cartulary.error_code": "verification_failed", "cartulary.error_class": "internal_error", "error.type": "internal_error"}
		failedOperation := failedRun.requireOperationSpan(t, "restore_verify_due", with(failedAttrs, "cartulary.result", "failed"), true)
		failedRun.requirePhaseSpans(t, failedOperation, "restore_verify_due", failedFacade.phases, "failed", failedAttrs)

		noOp := runWithTelemetry(t, context.Background(), []string{"backup", "prune", "--source-config-file", "/tmp/cartulary-source.toml"}, &telemetryFacade{status: application.ResultNoOp})
		noOp.requireOperationSpan(t, "backup_prune", map[string]string{"cartulary.result": "success"}, false)

		// A cancelled invocation is canceled, keeps OTel status unset and
		// carries no error attribute, though its result object carries a
		// code; a failed release still adds its diagnostic class.
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		canceledBoundary := &capturedTelemetry{}
		canceledFacade := &telemetryFacade{phases: []string{"preflight"}, cancel: cancel, err: application.NewFailure(application.FailureBackupPublication, context.Canceled)}
		canceledFacade.release = func() { canceledBoundary.invocation.TargetReleaseFailed() }
		canceled := runWithBoundary(t, ctx, []string{"backup", "create", "--source-config-file", "/tmp/cartulary-source.toml"}, canceledFacade, canceledBoundary)
		canceledOperation := canceled.requireOperationSpan(t, "backup_create", map[string]string{"cartulary.result": "canceled", "cartulary.error_class": "target_release_failed"}, false)
		canceled.requirePhaseSpans(t, canceledOperation, "backup_create", canceledFacade.phases, "canceled", nil)

		// An invalid command line starts no telemetry and emits no signal.
		invalid := &capturedTelemetry{}
		if run := runWithBoundary(t, context.Background(), []string{"backup", "create", "--unknown-flag"}, &telemetryFacade{}, invalid); run.exitCode != 2 || invalid.begins != 0 || len(run.spans) != 0 || len(run.points) != 0 {
			t.Fatalf("invalid invocation emitted telemetry: exit=%d begins=%d spans=%d points=%d", run.exitCode, invalid.begins, len(run.spans), len(run.points))
		}

		// Telemetry that does not start changes neither the result nor the
		// exit code.
		fixed := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
		args := []string{"backup", "create", "--source-config-file", "/tmp/cartulary-source.toml", "--operation-id", uuid.NewString()}
		failing := &telemetryFacade{phases: []string{"preflight"}, err: application.NewFailure(application.FailureBackupObject, errors.New("object store down"))}
		var withoutStdout, offStdout bytes.Buffer
		withoutExit := runnerExit(t, runner{stdout: &withoutStdout, nowFn: func() time.Time { return fixed }, facade: failing}, args)
		off := &capturedTelemetry{off: true}
		offExit := runnerExit(t, runner{stdout: &offStdout, nowFn: func() time.Time { return fixed }, facade: failing, telemetry: off}, args)
		if withoutExit != 4 || offExit != withoutExit || offStdout.String() != withoutStdout.String() || off.shutdowns != 1 {
			t.Fatalf("telemetry that did not start changed the result: %d/%d %q / %q", withoutExit, offExit, withoutStdout.String(), offStdout.String())
		}

		// The operator's own boundary: a configuration that does not load
		// starts nothing, and the default configuration (exporter none)
		// resolves its claims and bootstraps once. This runs last because a
		// bootstrap replaces the process's providers.
		broken := recoveryassembly.NewOperatorTelemetry(func(string) (recoveryassembly.OperatorTelemetrySettings, error) {
			return recoveryassembly.OperatorTelemetrySettings{}, errors.New("configuration did not load")
		})
		if broken.Begin(context.Background(), "backup_create", "/tmp/cartulary-source.toml", time.Now()) != nil {
			t.Fatal("telemetry started without a configuration")
		}
		broken.TargetReleaseFailed()
		broken.Shutdown()
		defaults, findings := telemetryconfiguration.NormalizeAndValidate(telemetryconfiguration.Config{}, absentPresence{})
		if len(findings) != 0 {
			t.Fatalf("default telemetry settings: %#v", findings)
		}
		loads := 0
		working := recoveryassembly.NewOperatorTelemetry(func(path string) (recoveryassembly.OperatorTelemetrySettings, error) {
			loads++
			if path != target {
				t.Errorf("configuration path = %q", path)
			}
			return recoveryassembly.OperatorTelemetrySettings{Telemetry: defaults, DeploymentProfile: "on_prem"}, nil
		})
		first := working.Begin(context.Background(), "restore_verify_due", target, time.Now())
		if first == nil || working.Begin(context.Background(), "restore_verify_due", target, time.Now()) != first || loads != 1 {
			t.Fatalf("default telemetry did not start once: invocation=%v loads=%d", first, loads)
		}
		working.Shutdown()
		working.Shutdown()
	})
}

type absentPresence struct{}

func (absentPresence) Defined(...string) bool { return false }

// telemetryFacade answers every operation alike: it reports its phases, twice
// each with growing counts, runs release and cancel, and returns status and err.
type telemetryFacade struct {
	phases   []string
	status   application.ResultStatus
	recorded *application.RecordedTimes
	err      error
	release  func()
	cancel   func()
}

func (facade *telemetryFacade) answer(progress application.ProgressSink) (application.Result, error) {
	for index, phase := range facade.phases {
		progress.ReportProgress(application.Progress{Phase: phase, Completed: index})
		progress.ReportProgress(application.Progress{Phase: phase, Completed: index + 1})
	}
	if facade.release != nil {
		facade.release()
	}
	if facade.cancel != nil {
		facade.cancel()
	}
	return application.Result{Status: facade.status, Recorded: facade.recorded}, facade.err
}

func (facade *telemetryFacade) RestoreBundle(_ context.Context, _ application.RestoreBundleRequest, progress application.ProgressSink) (application.Result, error) {
	return facade.answer(progress)
}

func (facade *telemetryFacade) BackupInspectLatest(_ context.Context, _ application.BackupInspectLatestRequest, progress application.ProgressSink) (application.Result, error) {
	return facade.answer(progress)
}

func (facade *telemetryFacade) BackupExportLatest(_ context.Context, _ application.BackupExportLatestRequest, progress application.ProgressSink) (application.Result, error) {
	return facade.answer(progress)
}

func (facade *telemetryFacade) BackupCreate(_ context.Context, _ application.BackupCreateRequest, progress application.ProgressSink) (application.Result, error) {
	return facade.answer(progress)
}

func (facade *telemetryFacade) BackupPrune(_ context.Context, _ application.BackupPruneRequest, progress application.ProgressSink) (application.Result, error) {
	return facade.answer(progress)
}

func (facade *telemetryFacade) RestoreLatest(_ context.Context, _ application.RestoreLatestRequest, progress application.ProgressSink) (application.Result, error) {
	return facade.answer(progress)
}

func (facade *telemetryFacade) RestoreVerifyLatest(_ context.Context, _ application.RestoreVerifyLatestRequest, progress application.ProgressSink) (application.Result, error) {
	return facade.answer(progress)
}

func (facade *telemetryFacade) RestoreVerifyDue(_ context.Context, _ application.RestoreVerifyDueRequest, progress application.ProgressSink) (application.Result, error) {
	return facade.answer(progress)
}

// capturedTelemetry stands in for the operator's telemetry boundary after a
// bootstrap that installed the test capture; off stands for one that did not
// start.
type capturedTelemetry struct {
	off                 bool
	begins, shutdowns   int
	configPath          string
	invocation          *recoveryassembly.OperationInvocation
	stdout              *bytes.Buffer
	shutdownAfterResult bool
}

func (boundary *capturedTelemetry) Begin(ctx context.Context, operation string, configPath string, startedAt time.Time) *recoveryassembly.OperationInvocation {
	boundary.begins++
	boundary.configPath = configPath
	if boundary.off {
		return nil
	}
	boundary.invocation = recoveryassembly.BeginOperation(ctx, "1.2.3", operation, startedAt)
	return boundary.invocation
}

func (boundary *capturedTelemetry) Shutdown() {
	boundary.shutdowns++
	boundary.shutdownAfterResult = boundary.stdout != nil && boundary.stdout.Len() > 0
}

type telemetryRun struct {
	exitCode int
	spans    []testsupport.Span
	points   []testsupport.MetricPoint
}

func runWithTelemetry(t *testing.T, ctx context.Context, args []string, facade application.Facade) telemetryRun {
	t.Helper()
	return runWithBoundary(t, ctx, args, facade, &capturedTelemetry{})
}

func runWithBoundary(t *testing.T, ctx context.Context, args []string, facade application.Facade, boundary *capturedTelemetry) telemetryRun {
	t.Helper()
	capture := testsupport.StartCapture()
	defer capture.Close(context.Background())
	var stdout bytes.Buffer
	boundary.stdout = &stdout
	handled, exitCode := (runner{stdout: &stdout, stderr: &bytes.Buffer{}, facade: facade, telemetry: boundary}).run(ctx, args)
	if !handled {
		t.Fatal("recovery command was not handled")
	}
	points, err := capture.MetricPoints(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return telemetryRun{exitCode: exitCode, spans: capture.EndedSpans(), points: points}
}

func runnerExit(t *testing.T, cli runner, args []string) int {
	t.Helper()
	handled, exitCode := cli.run(context.Background(), args)
	if !handled {
		t.Fatal("recovery command was not handled")
	}
	return exitCode
}

// requireOperationSpan finds the one operation span, requires exactly the
// operation token plus extra as its attributes, and returns it.
func (run telemetryRun) requireOperationSpan(t *testing.T, operation string, extra map[string]string, statusError bool) testsupport.Span {
	t.Helper()
	var found []testsupport.Span
	for _, span := range run.spans {
		if span.Name != "recovery.phase" {
			found = append(found, span)
		}
	}
	want := map[string]string{"cartulary.operation": operation}
	maps.Copy(want, extra)
	if len(found) != 1 {
		t.Fatalf("operation spans = %#v", found)
	}
	span := found[0]
	if span.Name != "recovery."+operation || span.Scope != string(telemetry.ScopeRecovery) || span.Kind != "internal" || span.ParentSpanID != "" ||
		span.Links != 0 || span.Events != 0 || span.Description != "" || span.StatusError != statusError || !maps.Equal(span.Attributes, want) {
		t.Fatalf("operation span = %#v, want attributes %v and status error %t", span, want, statusError)
	}
	return span
}

// requirePhaseSpans requires one child phase span per phase entered, in order;
// the last ends with result and lastErrors, and the others succeed.
func (run telemetryRun) requirePhaseSpans(t *testing.T, operation testsupport.Span, token string, phases []string, result string, lastErrors map[string]string) {
	t.Helper()
	var found []testsupport.Span
	for _, span := range run.spans {
		if span.Name == "recovery.phase" {
			found = append(found, span)
		}
	}
	if len(found) != len(phases) {
		t.Fatalf("phase spans = %d, want %d: %#v", len(found), len(phases), found)
	}
	for index, span := range found {
		want := "success"
		if index == len(found)-1 {
			want = result
		}
		attributes := map[string]string{"cartulary.operation": token, "cartulary.phase": phases[index], "cartulary.result": want}
		if index == len(found)-1 {
			maps.Copy(attributes, lastErrors)
		}
		if span.ParentSpanID != operation.SpanID || span.Scope != string(telemetry.ScopeRecovery) || span.Kind != "internal" || span.Links != 0 || span.Events != 0 ||
			span.StatusError != (want != "success" && want != "canceled") || !maps.Equal(span.Attributes, attributes) {
			t.Fatalf("phase span %d = %#v, want attributes %v", index, span, attributes)
		}
	}
}

// with returns a copy of attributes with key set to value.
func with(attributes map[string]string, key string, value string) map[string]string {
	copied := maps.Clone(attributes)
	if copied == nil {
		copied = map[string]string{}
	}
	copied[key] = value
	return copied
}

// requireDurationPoint requires one duration point, carrying only the
// operation and result tokens.
func (run telemetryRun) requireDurationPoint(t *testing.T, operation string, result string) {
	t.Helper()
	if len(run.points) != 1 || run.points[0].Name != telemetry.RecoveryOperationDurationMetricName || !run.points[0].IsFloat || run.points[0].FloatValue < 0 ||
		!maps.Equal(run.points[0].Attributes, map[string]string{"cartulary.operation": operation, "cartulary.result": result}) {
		t.Fatalf("duration points = %#v", run.points)
	}
}

// TestRunnerStatesTheTimesOfTheRecordedOutcome checks both sources of a
// result's times: the terminal record that holds the outcome, for a failure
// as for a success, and otherwise the invocation's own clock.
func TestRunnerStatesTheTimesOfTheRecordedOutcome(t *testing.T) {
	began := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	recorded := &application.RecordedTimes{StartedAt: began.Add(-48 * time.Hour), CompletedAt: began.Add(-47 * time.Hour)}
	failure := application.NewFailure(application.FailurePruneArtifactSweep, errors.New("a leftover could not be removed"))
	for _, test := range []struct {
		name     string
		facade   *telemetryFacade
		exitCode int
	}{
		{"recorded success", &telemetryFacade{status: application.ResultSucceeded, recorded: recorded}, 0},
		{"recorded no-op", &telemetryFacade{status: application.ResultNoOp, recorded: recorded}, 0},
		{"recorded failure", &telemetryFacade{status: application.ResultNoOp, recorded: recorded, err: failure}, 4},
		{"unrecorded success", &telemetryFacade{status: application.ResultSucceeded}, 0},
		{"unrecorded failure", &telemetryFacade{err: failure}, 4},
	} {
		t.Run(test.name, func(t *testing.T) {
			// The clock moves on a second with each reading.
			readings := 0
			clock := func() time.Time {
				readings++
				return began.Add(time.Duration(readings-1) * time.Second)
			}
			var stdout bytes.Buffer
			exitCode := runnerExit(t, runner{stdout: &stdout, nowFn: clock, facade: test.facade}, []string{"backup", "prune", "--source-config-file", "/tmp/cartulary-source.toml"})
			var stated struct {
				StartedAt   time.Time `json:"started_at"`
				CompletedAt time.Time `json:"completed_at"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &stated); err != nil || exitCode != test.exitCode {
				t.Fatalf("exit=%d err=%v stdout=%s", exitCode, err, stdout.String())
			}
			want := application.RecordedTimes{StartedAt: began, CompletedAt: began.Add(time.Second)}
			if test.facade.recorded != nil {
				want = *test.facade.recorded
			}
			if !stated.StartedAt.Equal(want.StartedAt) || !stated.CompletedAt.Equal(want.CompletedAt) {
				t.Fatalf("result states %s..%s; want %s..%s", stated.StartedAt, stated.CompletedAt, want.StartedAt, want.CompletedAt)
			}
		})
	}
}

func TestRunnerLeavesDueInvocationUnboundedForPerAttemptTimeouts(t *testing.T) {
	facade := &deadlineInspectingFacade{t: t}
	var stdout bytes.Buffer
	handled, exitCode := (runner{
		stdout: &stdout,
		facade: facade,
	}).run(context.Background(), []string{
		"restore-verify",
		"due",
		"--target-config-file",
		"/tmp/cartulary-target.toml",
		"--timeout-seconds",
		"60",
	})
	if !handled || exitCode != 0 {
		t.Fatalf("due runner got handled=%t exit=%d stdout=%s", handled, exitCode, stdout.String())
	}
	if !facade.called {
		t.Fatal("due facade was not called")
	}
}

type deadlineInspectingFacade struct {
	t      *testing.T
	called bool
}

func (facade *deadlineInspectingFacade) RestoreBundle(context.Context, application.RestoreBundleRequest, application.ProgressSink) (application.Result, error) {
	return application.Result{}, nil
}

func (facade *deadlineInspectingFacade) BackupInspectLatest(context.Context, application.BackupInspectLatestRequest, application.ProgressSink) (application.Result, error) {
	panic("unexpected BackupInspectLatest call")
}

func (facade *deadlineInspectingFacade) BackupCreate(context.Context, application.BackupCreateRequest, application.ProgressSink) (application.Result, error) {
	panic("unexpected BackupCreate call")
}

func (facade *deadlineInspectingFacade) BackupPrune(context.Context, application.BackupPruneRequest, application.ProgressSink) (application.Result, error) {
	panic("unexpected BackupPrune call")
}

func (facade *deadlineInspectingFacade) RestoreLatest(context.Context, application.RestoreLatestRequest, application.ProgressSink) (application.Result, error) {
	panic("unexpected RestoreLatest call")
}

func (facade *deadlineInspectingFacade) RestoreVerifyLatest(context.Context, application.RestoreVerifyLatestRequest, application.ProgressSink) (application.Result, error) {
	panic("unexpected RestoreVerifyLatest call")
}

func (facade *deadlineInspectingFacade) RestoreVerifyDue(ctx context.Context, request application.RestoreVerifyDueRequest, _ application.ProgressSink) (application.Result, error) {
	facade.called = true
	if _, ok := ctx.Deadline(); ok {
		facade.t.Fatal("restore_verify_due received an outer CLI deadline")
	}
	if request.AttemptTimeout != time.Minute {
		facade.t.Fatalf("attempt timeout got %s want 1m", request.AttemptTimeout)
	}
	if request.OperationID == uuid.Nil {
		facade.t.Fatal("operation ID is empty")
	}
	return application.Result{ArtifactRefs: []application.ArtifactRef{}, Status: application.ResultNoOp}, nil
}

func (facade *deadlineInspectingFacade) BackupExportLatest(context.Context, application.BackupExportLatestRequest, application.ProgressSink) (application.Result, error) {
	panic("unexpected export call")
}

// recoveryOperatorErrorClasses reads the contract's class for each Recovery
// operator code.
func recoveryOperatorErrorClasses(t *testing.T) map[string]string {
	t.Helper()
	//cartulary:reads contracts/otel/error_class_registry.json
	raw, err := os.ReadFile(checkout.Path(t, "contracts/otel/error_class_registry.json"))
	if err != nil {
		t.Fatalf("read error class registry: %v", err)
	}
	var registry struct {
		RecoveryOperatorErrorClasses []struct {
			ErrorClass string   `json:"error_class"`
			ErrorCodes []string `json:"error_codes"`
		} `json:"recovery_operator_error_classes"`
	}
	if err := json.Unmarshal(raw, &registry); err != nil {
		t.Fatalf("decode error class registry: %v", err)
	}
	classByCode := map[string]string{}
	for _, row := range registry.RecoveryOperatorErrorClasses {
		for _, code := range row.ErrorCodes {
			if _, duplicate := classByCode[code]; duplicate || row.ErrorClass == "" {
				t.Fatalf("error class registry maps Recovery operator code %q twice or to no class", code)
			}
			classByCode[code] = row.ErrorClass
		}
	}
	if len(classByCode) == 0 {
		t.Fatal("error class registry maps no Recovery operator code")
	}
	return classByCode
}
