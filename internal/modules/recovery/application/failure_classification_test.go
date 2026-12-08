package application

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

// TestCaptureAndVerificationCausesMapToRegistryReasons_Unit checks the typed
// causes that choose the capture-stage, attestation-update and retention
// reasons of the Core 01 operator failure registry.
func TestCaptureAndVerificationCausesMapToRegistryReasons_Unit(t *testing.T) {
	cause := errors.New("injected cause")
	captureStage := func(stage recovery.CaptureStage) error {
		return fmt.Errorf("capture backup: %w", &recovery.CaptureStageError{Stage: stage, Cause: cause})
	}
	verificationStage := func(stage recovery.RestoreStep, cause error) error {
		return &recovery.RestoreStageError{Stage: stage, Cause: cause}
	}
	for _, test := range []struct {
		name string
		err  error
		want FailureKind
	}{
		{"capture Postgres stage", classifyCaptureFailure(captureStage(recovery.CaptureStagePostgresBackup)), FailureBackupPostgres},
		{"capture object stage", classifyCaptureFailure(captureStage(recovery.CaptureStageObjectBackup)), FailureBackupObject},
		{"capture integrity stage", classifyCaptureFailure(captureStage(recovery.CaptureStageIntegrityProof)), FailureBackupIntegrityProof},
		{"capture outside every stage", classifyCaptureFailure(fmt.Errorf("capture backup: %w", recovery.ErrTargetIncomplete)), FailureBackupPublication},
		{"verification attestation update", classifyRestoreFailure(verificationStage(recovery.RestoreStepAttestationUpdate, cause), true), FailureVerificationAttestationUpdate},
		{"verification record finds no backup", classifyRestoreFailure(verificationStage(recovery.RestoreStepAttestationUpdate, recovery.ErrBackupSetNotFound), true), FailureSelectedBackupNotRetained},
		{"verification Postgres stage", classifyRestoreFailure(verificationStage(recovery.RestoreStepPostgresRestore, cause), true), FailureVerificationPostgres},
		{"admission finds no backup row", classifyAdmissionFailure(recovery.ErrBackupSetNotFound), FailureSelectedBackupNotRetained},
		{"admission finds nothing to select", classifyAdmissionFailure(recovery.ErrNoSuccessfulRetainedBackup), FailureNoSuccessfulRetainedBackup},
	} {
		t.Run(test.name, func(t *testing.T) {
			if kind, ok := FailureKindOf(test.err); !ok || kind != test.want {
				t.Fatalf("failure kind got (%q, %t) want %q: %v", kind, ok, test.want, test.err)
			}
		})
	}

	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		name          string
		retainedUntil time.Time
		retained      bool
	}{
		{"retention ended before the attempt", now.Add(-time.Second), false},
		{"retention ends at the attempt", now, true},
		{"retention ends after the attempt", now.Add(time.Hour), true},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := requireSelectedBackupRetained(recovery.BackupSet{RetainedUntil: test.retainedUntil}, now)
			if test.retained {
				if err != nil {
					t.Fatalf("retained backup was rejected: %v", err)
				}
				return
			}
			if kind, ok := FailureKindOf(err); !ok || kind != FailureSelectedBackupNotRetained {
				t.Fatalf("expired backup got (%q, %t) want %q: %v", kind, ok, FailureSelectedBackupNotRetained, err)
			}
		})
	}
}
