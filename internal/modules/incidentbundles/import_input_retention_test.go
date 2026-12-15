package incidentbundles

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/google/uuid"
)

func testImportInputRetention(t *testing.T) {
	reference, err := ParseBundleStagingRef("incident-bundles/imports/frozen.bundle")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		outcome jobs.Outcome
		readErr error
		remove  bool
	}{
		{"pending", jobs.OutcomePending, nil, false},
		{"ended", jobs.OutcomeEnded, nil, true},
		{"expired", jobs.OutcomeExpired, nil, true},
		{"unknown read", jobs.OutcomeEnded, errors.New("lost acknowledgement"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			storage := &recordingBundleStorage{staged: []byte("frozen input")}
			manager := &recordingJobOperations{outcome: tc.outcome, outcomeErr: tc.readErr}
			worker := &incidentBundleWorker{storage: storage, jobManager: manager, operationTimeout: testAttemptOperationTimeout}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			jobID := uuid.New()
			worker.removeTerminalImportInput(ctx, jobID, reference)
			var wantRemovals []BundleStagingRef
			if tc.remove {
				wantRemovals = []BundleStagingRef{reference}
			}
			if !slices.Equal(manager.outcomeJobs, []uuid.UUID{jobID}) || !slices.Equal(storage.stagedRemovals, wantRemovals) {
				t.Fatalf("observed Jobs=%v, removed inputs=%v; want Job=%v, inputs=%v", manager.outcomeJobs, storage.stagedRemovals, jobID, wantRemovals)
			}
		})
	}
}
