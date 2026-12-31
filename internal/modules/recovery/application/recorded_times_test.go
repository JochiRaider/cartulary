package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// TestOutcomeCarriesItsTerminalRecordsTimes_Unit checks the one step that
// writes a terminal record: the record that was written gives the outcome its
// times, whatever the result, and an outcome that no record holds has none.
func TestOutcomeCarriesItsTerminalRecordsTimes_Unit(t *testing.T) {
	startedAt := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	completedAt := startedAt.Add(90 * time.Second)
	stage := NewFailure(FailurePruneArtifactSweep, errors.New("a leftover could not be removed"))
	unwritable := errors.New("injected terminal evidence failure")
	for _, test := range []struct {
		name        string
		status      ResultStatus
		failure     error
		recordsErr  error
		failuresErr error
		want        ResultStatus
	}{
		{name: "succeeded", status: ResultSucceeded, want: ResultSucceeded},
		{name: "nothing to do", status: ResultNoOp, want: ResultNoOp},
		{name: "failed", status: ResultNoOp, failure: stage, want: ResultFailed},
		{name: "lock lost before the succeeded record", status: ResultSucceeded, recordsErr: errOperationLockLost, want: ResultFailed},
		{name: "succeeded record not written", status: ResultSucceeded, recordsErr: unwritable},
		{name: "failed record not written", status: ResultNoOp, failure: stage, failuresErr: unwritable},
	} {
		t.Run(test.name, func(t *testing.T) {
			// The route's two sides are told apart by their handle.
			records, failures := &recordingDueJournal{completionErr: test.recordsErr}, &recordingDueJournal{completionErr: test.failuresErr}
			route := journalRoute{records: &operationLock{}, failures: nil}
			service := Service{
				Now: func() time.Time { return completedAt },
				NewEvidenceRepository: func(db dbport.DB) (RecoveryEvidenceRepository, error) {
					if db == route.records {
						return records, nil
					}
					return failures, nil
				},
				ProjectFailureEvidence: func(kind FailureKind) (string, string) { return "backup_prune_failed", string(kind) },
			}
			outcome, failure := Result{Status: test.status}, test.failure
			service.finishJournalAndAudit(context.Background(), route, operationRequest{
				OperationID: uuid.MustParse("00000000-0000-0000-0000-000000009401"),
				Operation:   OperationBackupPrune,
				StartedAt:   startedAt,
			}, &outcome, &failure)

			written := append(records.completions, failures.completions...)
			if test.want == "" {
				if len(written) != 0 || failure == nil || outcome.Recorded != nil {
					t.Fatalf("an unwritten record left times %v, records %#v and failure %v", outcome.Recorded, written, failure)
				}
				return
			}
			if len(written) != 1 || written[0].Result != test.want || (test.want == ResultFailed) != (failure != nil) {
				t.Fatalf("terminal records %#v with failure %v; want one %s", written, failure, test.want)
			}
			if outcome.Recorded == nil || *outcome.Recorded != (RecordedTimes{StartedAt: written[0].StartedAt, CompletedAt: written[0].CompletedAt}) ||
				!outcome.Recorded.StartedAt.Equal(startedAt) || !outcome.Recorded.CompletedAt.Equal(completedAt) {
				t.Fatalf("outcome times %v; want its record's %s..%s", outcome.Recorded, startedAt, completedAt)
			}
		})
	}
}
