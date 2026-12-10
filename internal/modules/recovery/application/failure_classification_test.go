package application

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
		{"admission finds nothing to select", classifyAdmissionFailure(recovery.ErrNoSuccessfulRetainedBackup), FailureNoSuccessfulRetainedBackup},
	} {
		t.Run(test.name, func(t *testing.T) {
			if kind, ok := FailureKindOf(test.err); !ok || kind != test.want {
				t.Fatalf("failure kind got (%q, %t) want %q: %v", kind, ok, test.want, test.err)
			}
		})
	}

	// A selected backup stays selectable until prune disposes of it, however
	// long ago its retained_until passed. A failed lookup is not a disposal.
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		name   string
		lookup retainedLookup
		want   FailureKind
	}{
		{"published long past retention", retainedLookup{retained: true}, ""},
		{"disposed of before the attempt", retainedLookup{}, FailureSelectedBackupNotRetained},
		{"lookup failed", retainedLookup{err: errors.New("injected lookup failure")}, FailureAttestationInvalid},
	} {
		t.Run(test.name, func(t *testing.T) {
			catalog := recovery.NewBackupCatalog(test.lookup, nil, nil, nil)
			err := requireSelectedBackupRetained(context.Background(), catalog, recovery.BackupSet{BackupSetID: uuid.New(), RetainedUntil: now.Add(-time.Hour)})
			if test.want == "" {
				if err != nil {
					t.Fatalf("published backup was rejected: %v", err)
				}
				return
			}
			if kind, ok := FailureKindOf(err); !ok || kind != test.want {
				t.Fatalf("retained check got (%q, %t) want %q: %v", kind, ok, test.want, err)
			}
		})
	}
	// A portable journal record that cannot be read keeps the storage cause.
	// One that was read but does not authenticate is an invalid transfer.
	key, err := recovery.ParseRecoveryEncryptionKey("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	if err != nil {
		t.Fatal(err)
	}
	operation := uuid.MustParse("00000000-0000-0000-0000-000000009401")
	journal := &portableJournalFake{records: map[PortableRecordKind]recovery.OperatorRecoveryJournalEnvelope{}}
	if _, err := readPortableRecord(t.Context(), journal, key, operation, PortableRecordCompletion); !errors.Is(err, ErrPortableRecordNotFound) {
		t.Fatalf("missing portable record: %v", err)
	}
	intent := []byte(`{"record":"intent"}`)
	if err := writePortableIntent(t.Context(), journal, key, operation, intent); err != nil {
		t.Fatalf("write portable record: %v", err)
	}
	journal.readErr = cause
	if _, err := readPortableRecord(t.Context(), journal, key, operation, PortableRecordIntent); !errors.Is(err, cause) || errors.Is(err, recovery.ErrInvalidTransfer) {
		t.Fatalf("read storage failure: %v", err)
	}
	journal.records = map[PortableRecordKind]recovery.OperatorRecoveryJournalEnvelope{}
	if err := writePortableIntent(t.Context(), journal, key, operation, intent); !errors.Is(err, cause) || errors.Is(err, recovery.ErrInvalidTransfer) {
		t.Fatalf("readback storage failure: %v", err)
	}
	journal.readErr = nil
	// The authenticated context binds the record kind: an intent stored as
	// the terminal record does not open.
	journal.records[PortableRecordCompletion] = journal.records[PortableRecordIntent]
	if _, err := readPortableRecord(t.Context(), journal, key, operation, PortableRecordCompletion); !errors.Is(err, recovery.ErrInvalidTransfer) {
		t.Fatalf("intent read as terminal record: %v", err)
	}
	sealed := journal.records[PortableRecordIntent].SealedPayload
	sealed[len(sealed)/2] ^= 1
	if _, err := readPortableRecord(t.Context(), journal, key, operation, PortableRecordIntent); !errors.Is(err, recovery.ErrInvalidTransfer) {
		t.Fatalf("unauthenticated portable record: %v", err)
	}
	t.Run("lost operation lock", func(t *testing.T) {
		// A held lock lets publication proceed. A lost one fails closed with
		// operation_lock_unavailable, also inside the verification attestation
		// stage, and the verification store is never reached (it is nil here).
		if err := (&operationLock{tx: lockTx{}}).assertHeld(context.Background()); err != nil {
			t.Fatalf("held lock: %v", err)
		}
		lost := &operationLock{tx: lockTx{err: errors.New("conn closed")}}
		err := lost.assertHeld(context.Background())
		if kind, _ := FailureKindOf(err); kind != FailureOperationLockUnavailable {
			t.Fatalf("lost lock: %v", err)
		}
		_, err = lockedVerifications{lock: lost}.RecordRestoreVerificationCompletion(context.Background(), recovery.CreateRestoreVerificationRunParams{})
		staged := classifyRestoreFailure(&recovery.RestoreStageError{Stage: recovery.RestoreStepAttestationUpdate, Cause: err}, true)
		if kind, _ := FailureKindOf(staged); kind != FailureOperationLockUnavailable {
			t.Fatalf("verification publication under a lost lock: %v", staged)
		}
	})
}

type portableJournalFake struct {
	records map[PortableRecordKind]recovery.OperatorRecoveryJournalEnvelope
	readErr error
}

func (journal *portableJournalFake) ReadRecord(_ context.Context, _ uuid.UUID, kind PortableRecordKind) (recovery.OperatorRecoveryJournalEnvelope, error) {
	if journal.readErr != nil {
		return recovery.OperatorRecoveryJournalEnvelope{}, journal.readErr
	}
	sealed, ok := journal.records[kind]
	if !ok {
		return recovery.OperatorRecoveryJournalEnvelope{}, ErrPortableRecordNotFound
	}
	return sealed, nil
}

func (journal *portableJournalFake) AppendIntent(_ context.Context, _ uuid.UUID, sealed recovery.OperatorRecoveryJournalEnvelope) error {
	journal.records[PortableRecordIntent] = sealed
	return nil
}

func (journal *portableJournalFake) AppendCompletion(_ context.Context, sealed recovery.OperatorRecoveryJournalEnvelope, _ RecoveryCompletionRecord) error {
	journal.records[PortableRecordCompletion] = sealed
	return nil
}

// lockTx answers the lock assertion's query. Any other use panics on the nil
// embedded transaction.
type lockTx struct {
	pgx.Tx
	err error
}

func (tx lockTx) QueryRow(context.Context, string, ...any) pgx.Row { return lockRow(tx) }

type lockRow lockTx

func (row lockRow) Scan(destination ...any) error {
	if row.err != nil {
		return row.err
	}
	*destination[0].(*int) = 1
	return nil
}
