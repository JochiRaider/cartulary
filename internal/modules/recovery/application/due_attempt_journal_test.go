package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

// A due attempt whose backup passed retained_until after selection fails
// before target admission. It still receives its own journal admission and
// terminal record, and the batch continues. Only a journal failure stops it.
// The catalog and the verification service are nil: neither may be reached,
// because the expired backup is neither read nor recorded as a failed
// verification.
func TestDueAttemptPastRetentionIsJournaledAndContinues_Unit(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	backupSet := recovery.BackupSet{
		BackupSetID:        uuid.MustParse("00000000-0000-0000-0000-000000123401"),
		ConsistencyPointAt: now.Add(-31 * 24 * time.Hour),
		RetainedUntil:      now.Add(-time.Second),
	}
	attemptID := uuid.MustParse("00000000-0000-0000-0000-000000123411")
	attemptIDText := attemptID.String()
	backupSetID := backupSet.BackupSetID
	consistencyPointAt := backupSet.ConsistencyPointAt
	request := operationRequest{
		OperationID:        uuid.MustParse("00000000-0000-0000-0000-000000123421"),
		Operation:          OperationRestoreVerifyDue,
		AttemptID:          &attemptIDText,
		StartedAt:          now.Add(-time.Minute),
		BackupSetID:        &backupSetID,
		ConsistencyPointAt: &consistencyPointAt,
		ArtifactKinds:      []string{"restore_verification"},
	}

	tests := []struct {
		name            string
		journal         recordingDueJournal
		wantKind        FailureKind
		wantStop        bool
		wantAdmissions  int
		wantCompletions int
	}{
		{
			name:            "journaled failure continues the batch",
			wantKind:        FailureSelectedBackupNotRetained,
			wantAdmissions:  1,
			wantCompletions: 1,
		},
		{
			name:     "used attempt stops before any journal write",
			journal:  recordingDueJournal{completed: true},
			wantKind: FailureVerificationJournalWrite,
			wantStop: true,
		},
		{
			name:     "failed admission write stops",
			journal:  recordingDueJournal{admissionErr: errors.New("injected admission failure")},
			wantKind: FailureVerificationJournalWrite,
			wantStop: true,
		},
		{
			name:           "failed terminal write stops",
			journal:        recordingDueJournal{completionErr: errors.New("injected completion failure")},
			wantKind:       FailureVerificationJournalWrite,
			wantStop:       true,
			wantAdmissions: 1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			journal := test.journal
			service := Service{
				Now: func() time.Time { return now },
				NewEvidenceRepository: func(PostgresPool) (RecoveryEvidenceRepository, error) {
					return &journal, nil
				},
				ProjectFailureEvidence: func(kind FailureKind) (string, string) {
					return "backup_set_not_found", string(kind)
				},
			}
			_, ended := service.checkDueBackupBeforeAdmission(context.Background(), nil, request, nil, nil, backupSet, recovery.RestoreVerificationBasis{}, attemptID)
			if ended == nil {
				t.Fatal("expired backup went on to target admission")
			}
			if kind, ok := FailureKindOf(ended.err); !ok || kind != test.wantKind || ended.stop != test.wantStop {
				t.Fatalf("attempt ended with (%q, %t) stop=%t want (%q, true) stop=%t: %v", kind, ok, ended.stop, test.wantKind, test.wantStop, ended.err)
			}
			if len(journal.admissions) != test.wantAdmissions || len(journal.completions) != test.wantCompletions {
				t.Fatalf("journal got %d admissions and %d completions want %d and %d", len(journal.admissions), len(journal.completions), test.wantAdmissions, test.wantCompletions)
			}
			for _, admission := range journal.admissions {
				if admission.AttemptID == nil || *admission.AttemptID != attemptIDText || admission.BackupSetID == nil || *admission.BackupSetID != backupSetID {
					t.Fatalf("admission does not name the attempt and backup: %#v", admission)
				}
			}
			for _, completion := range journal.completions {
				if completion.Result != ResultFailed ||
					completion.AttemptID == nil || *completion.AttemptID != attemptIDText ||
					completion.BackupSetID == nil || *completion.BackupSetID != backupSetID ||
					completion.ErrorCode == nil || *completion.ErrorCode != "backup_set_not_found" ||
					completion.ErrorReason == nil || *completion.ErrorReason != string(FailureSelectedBackupNotRetained) ||
					completion.TargetBindings != nil || completion.RestoreGeneration != nil {
					t.Fatalf("terminal record is not the attempt's untouched-target failure: %#v", completion)
				}
			}
		})
	}
}

// recordingDueJournal records the evidence one due attempt writes.
type recordingDueJournal struct {
	completed     bool
	admissionErr  error
	completionErr error
	admissions    []RecoveryAdmissionRecord
	completions   []RecoveryCompletionRecord
}

func (journal *recordingDueJournal) AppendAdmission(_ context.Context, record RecoveryAdmissionRecord) error {
	if journal.admissionErr != nil {
		return journal.admissionErr
	}
	journal.admissions = append(journal.admissions, record)
	return nil
}

func (journal *recordingDueJournal) AppendCompletion(_ context.Context, record RecoveryCompletionRecord) error {
	if journal.completionErr != nil {
		return journal.completionErr
	}
	journal.completions = append(journal.completions, record)
	return nil
}

func (journal *recordingDueJournal) FindCompletion(context.Context, uuid.UUID, Operation, *string) (*RecoveryCompletionRecord, error) {
	if journal.completed {
		return &RecoveryCompletionRecord{}, nil
	}
	return nil, nil
}
