package application

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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
			catalog := recovery.NewBackupCatalog(test.lookup, nil, nil, nil, recovery.MigrationPosition{})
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
		requireRecoveryStateGoesThroughTheLock(t)
		// A held lock lets a storage step proceed. A lost one fails closed
		// with operation_lock_unavailable. So does every statement on the
		// lock's session, whatever kind the step that ran it reports: here the
		// verification attestation stage, which never reaches the database.
		if err := (&operationLock{session: &lockSessionFake{}}).assertHeld(context.Background()); err != nil {
			t.Fatalf("held lock: %v", err)
		}
		lost := &operationLock{session: &lockSessionFake{err: errors.New("conn closed"), ended: true}}
		err := lost.assertHeld(context.Background())
		if kind, _ := FailureKindOf(err); kind != FailureOperationLockUnavailable {
			t.Fatalf("lost lock: %v", err)
		}
		_, err = lost.store().ListRetainedBackupSetMetadata(context.Background())
		if !errors.Is(err, errOperationLockLost) {
			t.Fatalf("store statement on a lost lock's session: %v", err)
		}
		staged := classifyRestoreFailure(&recovery.RestoreStageError{Stage: recovery.RestoreStepAttestationUpdate, Cause: err}, true)
		if kind, _ := FailureKindOf(staged); kind != FailureOperationLockUnavailable {
			t.Fatalf("verification publication under a lost lock: %v", staged)
		}
		// A statement that fails on a live session is not a lost lock, and
		// neither is one that a cancelled context ended.
		live := &operationLock{session: &lockSessionFake{err: errors.New("constraint violated")}}
		if _, err := live.Exec(context.Background(), "SELECT 1"); err == nil || errors.Is(err, errOperationLockLost) {
			t.Fatalf("statement failure on a live session: %v", err)
		}
		cancelled, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := lost.Exec(cancelled, "SELECT 1"); err == nil || errors.Is(err, errOperationLockLost) {
			t.Fatalf("statement under a cancelled context: %v", err)
		}
		// The session runs one transaction at a time: a second one would join
		// the first on the server and commit with it.
		held := &operationLock{session: &lockSessionFake{}}
		tx, err := held.BeginTx(context.Background(), pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := held.BeginTx(context.Background(), pgx.TxOptions{}); !errors.Is(err, errLockSessionInTransaction) {
			t.Fatalf("second transaction on the lock session: %v", err)
		}
		if _, err := held.Exec(context.Background(), "SELECT 1"); !errors.Is(err, errLockSessionInTransaction) {
			t.Fatalf("statement beside an open transaction: %v", err)
		}
		if err := tx.Rollback(context.Background()); err != nil {
			t.Fatal(err)
		}
		if _, err := held.Exec(context.Background(), "SELECT 1"); err != nil {
			t.Fatalf("statement after the transaction ended: %v", err)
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

// lockSessionFake is a lock session whose every statement returns err.
type lockSessionFake struct {
	err   error
	ended bool
}

func (session *lockSessionFake) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, session.err
}

func (session *lockSessionFake) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.Join(errors.New("unexpected Query"), session.err)
}

func (session *lockSessionFake) QueryRow(context.Context, string, ...any) pgx.Row {
	return lockRowFake{err: session.err}
}

func (session *lockSessionFake) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	if session.err != nil {
		return nil, session.err
	}
	return lockTxFake{}, nil
}

func (session *lockSessionFake) Ended() bool                                   { return session.ended }
func (session *lockSessionFake) HoldIdentity(context.Context, uuid.UUID) error { return session.err }
func (*lockSessionFake) ReleaseIdentity(context.Context, uuid.UUID) error      { return nil }
func (*lockSessionFake) End()                                                  {}

// lockTxFake ends cleanly. Any other use panics on the nil embedded
// transaction.
type lockTxFake struct{ pgx.Tx }

func (lockTxFake) Commit(context.Context) error   { return nil }
func (lockTxFake) Rollback(context.Context) error { return nil }

type lockRowFake struct{ err error }

func (row lockRowFake) Scan(destination ...any) error {
	if row.err != nil {
		return row.err
	}
	*destination[0].(*int) = 1
	return nil
}

// requireRecoveryStateGoesThroughTheLock pins the only places that build a
// Recovery store, and the only callers that read or journal without an
// operation lock. Every other use of Recovery state in this package has an
// operation lock to get its store and journal route from.
func requireRecoveryStateGoesThroughTheLock(t *testing.T) {
	t.Helper()
	allowed := map[string][]string{
		"recovery.NewStore": {"operationLock.store", "unlockedStore"},
		"unlockedStore":     {"Service.backupInspectLatest", "Service.runRestoreVerifyDue"},
		"unlockedJournal":   {"Service.runRestoreVerifyDue"},
	}
	found := map[string][]string{}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), entry.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Body == nil {
				continue
			}
			name := function.Name.Name
			if function.Recv != nil && len(function.Recv.List) == 1 {
				name = strings.TrimPrefix(types.ExprString(function.Recv.List[0].Type), "*") + "." + name
			}
			ast.Inspect(function.Body, func(node ast.Node) bool {
				if call, ok := node.(*ast.CallExpr); ok {
					callee := types.ExprString(call.Fun)
					if _, tracked := allowed[callee]; tracked && !slices.Contains(found[callee], name) {
						found[callee] = append(found[callee], name)
					}
				}
				return true
			})
		}
	}
	for callee, want := range allowed {
		got := found[callee]
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s is called from %q; want only %q", callee, got, want)
		}
	}
}
