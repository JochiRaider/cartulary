package incidentbundles

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

// reconcileStore is reconciliation's view of the database: payloads that
// name staged uploads, recorded uploads, descriptors and export intents.
type reconcileStore struct {
	inputs    []stagedInput // in job order
	recorded  map[BundleStagingRef]bool
	described map[uuid.UUID]bool
	intents   map[uuid.UUID]uuid.UUID

	// settled lists, in job order, the jobs whose payload names no upload.
	settled []uuid.UUID

	pageErr, clearErr, recordedErr, describedErr, settledErr, deleteErr error
	blockPages                                                          bool

	// captureHolds stands for a backup capture holding the capture fence;
	// fenceErr fails the attempt to take it. fenceHeld is set while
	// reconciliation holds it.
	captureHolds bool
	fenceErr     error
	fenceHeld    bool

	pages, settledPages int
	cleared             []stagedInput
	deleted             []uuid.UUID
}

func (s *reconcileStore) settledJobs(_ context.Context, after uuid.UUID, limit int) ([]uuid.UUID, error) {
	s.settledPages++
	if s.settledErr != nil {
		return nil, s.settledErr
	}
	var page []uuid.UUID
	for _, jobID := range s.settled {
		if slices.Compare(jobID[:], after[:]) > 0 && len(page) < limit {
			page = append(page, jobID)
		}
	}
	return page, nil
}

// deleteJobState removes the job's payload, so its intent, and the
// descriptor of the bundle it recorded.
func (s *reconcileStore) deleteJobState(_ context.Context, jobID uuid.UUID) error {
	if s.deleteErr != nil {
		return s.deleteErr
	}
	s.deleted = append(s.deleted, jobID)
	s.settled = slices.DeleteFunc(s.settled, func(id uuid.UUID) bool { return id == jobID })
	for bundleID, owner := range s.intents {
		if owner == jobID {
			delete(s.intents, bundleID)
			delete(s.described, bundleID)
		}
	}
	return nil
}

func (s *reconcileStore) stagedInputs(ctx context.Context, after uuid.UUID, limit int) ([]stagedInput, error) {
	s.pages++
	if s.blockPages {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if s.pageErr != nil {
		return nil, s.pageErr
	}
	var page []stagedInput
	for _, input := range s.inputs {
		if slices.Compare(input.jobID[:], after[:]) > 0 && len(page) < limit {
			page = append(page, input)
		}
	}
	return page, nil
}

func (s *reconcileStore) clearStagedInput(_ context.Context, input stagedInput) error {
	if s.clearErr != nil {
		return s.clearErr
	}
	s.cleared = append(s.cleared, input)
	return nil
}

func (s *reconcileStore) recordedStagedInputs(_ context.Context, references []BundleStagingRef) (map[BundleStagingRef]bool, error) {
	if s.recordedErr != nil {
		return nil, s.recordedErr
	}
	return s.recorded, nil
}

func (s *reconcileStore) describedBundles(_ context.Context, bundleIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	if s.describedErr != nil {
		return nil, s.describedErr
	}
	return s.described, nil
}

func (s *reconcileStore) exportIntents(context.Context, []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	return s.intents, nil
}

func (s *reconcileStore) tryRemovalFence(context.Context) (io.Closer, bool, error) {
	if s.fenceErr != nil {
		return nil, false, s.fenceErr
	}
	if s.captureHolds || s.fenceHeld {
		return nil, false, nil
	}
	s.fenceHeld = true
	return closerFunc(func() error { s.fenceHeld = false; return nil }), true, nil
}

type closerFunc func() error

func (f closerFunc) Close() error { return f() }

// reconcileStorage holds the two namespaces. A visit reports every object,
// then the unexpected entries, then visitErr.
type reconcileStorage struct {
	recordingBundleStorage
	staged              []StoredStaging
	published           []StoredBundle
	unexpectedStaged    []string
	unexpectedPublished []string
	stagedVisitErr      error
	publishedVisitErr   error
	removeErr           map[string]error
	// fence, when set, records each archive removed without its fence held.
	fence *reconcileStore

	removedStaged, removedPublished, removedUnfenced []string
}

func (s *reconcileStorage) RemoveStaged(_ context.Context, reference BundleStagingRef) error {
	if err := s.removeErr[reference.String()]; err != nil {
		return err
	}
	s.removedStaged = append(s.removedStaged, reference.String())
	return nil
}

func (s *reconcileStorage) RemovePublished(_ context.Context, reference BundleStorageRef) error {
	if err := s.removeErr[reference.String()]; err != nil {
		return err
	}
	s.removedPublished = append(s.removedPublished, reference.String())
	if s.fence != nil && !s.fence.fenceHeld {
		s.removedUnfenced = append(s.removedUnfenced, reference.String())
	}
	return nil
}

func (s *reconcileStorage) VisitStaged(_ context.Context, visit func(StoredStaging) error) error {
	for _, object := range s.staged {
		if err := visit(object); err != nil {
			return err
		}
	}
	return visitEnd(s.unexpectedStaged, s.stagedVisitErr)
}

func (s *reconcileStorage) VisitPublished(_ context.Context, visit func(StoredBundle) error) error {
	for _, object := range s.published {
		if err := visit(object); err != nil {
			return err
		}
	}
	return visitEnd(s.unexpectedPublished, s.publishedVisitErr)
}

func visitEnd(unexpected []string, err error) error {
	if err != nil {
		return err
	}
	if len(unexpected) > 0 {
		return &UnexpectedStoredObjectsError{Keys: unexpected}
	}
	return nil
}

// reconcileJobs answers each job's outcome from its status; a job it does not
// hold is expired. fail fails every read, and reads records each read's jobs.
type reconcileJobs struct {
	status map[uuid.UUID]string
	fail   error
	reads  *[][]uuid.UUID
}

func (j reconcileJobs) Outcomes(_ context.Context, jobIDs []uuid.UUID) (map[uuid.UUID]jobs.Outcome, error) {
	if j.reads != nil {
		*j.reads = append(*j.reads, slices.Clone(jobIDs))
	}
	if j.fail != nil {
		return nil, j.fail
	}
	outcomes := make(map[uuid.UUID]jobs.Outcome, len(jobIDs))
	for _, jobID := range jobIDs {
		switch status, shown := j.status[jobID]; {
		case !shown:
			outcomes[jobID] = jobs.OutcomeExpired
		case status == jobs.StatusSucceeded || status == jobs.StatusFailed || status == jobs.StatusCanceled:
			outcomes[jobID] = jobs.OutcomeEnded
		default:
			outcomes[jobID] = jobs.OutcomePending
		}
	}
	return outcomes, nil
}

// sequentialID returns the i-th of an ascending series of IDs.
func sequentialID(series byte, i int) uuid.UUID {
	var id uuid.UUID
	id[0] = series
	binary.BigEndian.PutUint64(id[8:], uint64(i))
	return id
}

func stagingRef(t *testing.T, name string) BundleStagingRef {
	t.Helper()
	reference, err := ParseBundleStagingRef("incident-bundles/imports/" + name + ".bundle")
	if err != nil {
		t.Fatal(err)
	}
	return reference
}

func publishedObject(t *testing.T, bundleID uuid.UUID, unfinished bool) StoredBundle {
	t.Helper()
	reference, err := ParseBundleStorageRef("incident-bundles/exports/" + bundleID.String() + ".zip")
	if err != nil {
		t.Fatal(err)
	}
	return StoredBundle{Ref: reference, BundleID: bundleID, Unfinished: unfinished}
}

func newTestReconciler(store *reconcileStore, storage *reconcileStorage, operations reconcileJobs) *storageReconciler {
	return &storageReconciler{store: store, storage: storage, jobs: operations, passTimeout: reconciliationTimeout, observer: discardReconciliation{}}
}

type sweepMarker struct{}

// recordingReconciliation records each sweep's outcome and marks the context
// it hands the passes.
type recordingReconciliation struct {
	begun   int
	results []ReconciliationResult
}

func (r *recordingReconciliation) BeginReconciliation(ctx context.Context) (context.Context, func(ReconciliationResult)) {
	r.begun++
	return context.WithValue(ctx, sweepMarker{}, r.begun), func(result ReconciliationResult) { r.results = append(r.results, result) }
}

// markedStore fails the page read unless it runs in the observed sweep's
// context.
type markedStore struct{ reconcileStore }

func (s *markedStore) stagedInputs(ctx context.Context, after uuid.UUID, limit int) ([]stagedInput, error) {
	if ctx.Value(sweepMarker{}) == nil {
		return nil, errors.New("pass ran outside the observed sweep")
	}
	return s.reconcileStore.stagedInputs(ctx, after, limit)
}

func requireErrorNames(t *testing.T, err error, names ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want one naming %q", names)
	}
	for _, name := range names {
		if !strings.Contains(err.Error(), name) {
			t.Fatalf("error %q does not name %q", err, name)
		}
	}
}

// TestStorageReconcilerKeepsWhatItCannotProveUnused_Unit holds each failure
// path of reconciliation: what a pass keeps, what its error names, which
// failures refuse the start, and that every pass has its own budget.
func TestStorageReconcilerKeepsWhatItCannotProveUnused_Unit(t *testing.T) {
	t.Run("reclaim reads past a full page, one Jobs read per page, and keeps running jobs' inputs", func(t *testing.T) {
		store := &reconcileStore{}
		var reads [][]uuid.UUID
		operations := reconcileJobs{status: map[uuid.UUID]string{}, reads: &reads}
		running := 0
		for i := 1; i <= reconciliationBatch+1; i++ {
			input := stagedInput{jobID: sequentialID(1, i), ref: stagingRef(t, sequentialID(2, i).String())}
			store.inputs = append(store.inputs, input)
			switch {
			case i == 7:
				operations.status[input.jobID] = jobs.StatusRunning
				running = i
			case i%2 == 0:
				operations.status[input.jobID] = jobs.StatusSucceeded
			default:
				// Hidden: Jobs shows no expired job, and only an ended job expires.
			}
		}
		storage := &reconcileStorage{}
		if err := newTestReconciler(store, storage, operations).reclaimTerminalInputs(context.Background()); err != nil {
			t.Fatal(err)
		}
		if store.pages != 2 || len(store.cleared) != reconciliationBatch || len(storage.removedStaged) != reconciliationBatch {
			t.Fatalf("pages %d, cleared %d, removed %d; want 2, %d, %d", store.pages, len(store.cleared), len(storage.removedStaged), reconciliationBatch, reconciliationBatch)
		}
		if slices.Contains(storage.removedStaged, store.inputs[running-1].ref.String()) {
			t.Fatal("the running job's input was removed")
		}
		if len(reads) != 2 || len(reads[0]) != reconciliationBatch || len(reads[1]) != 1 {
			t.Fatalf("read Jobs %d times; want once per page, %d jobs then 1", len(reads), reconciliationBatch)
		}
	})

	t.Run("reclaim keeps an input whose removal fails and names it", func(t *testing.T) {
		removalFails, clearFails, reclaimed := sequentialID(1, 2), sequentialID(1, 3), sequentialID(1, 4)
		store := &reconcileStore{inputs: []stagedInput{
			{jobID: removalFails, ref: stagingRef(t, "removal-fails")},
			{jobID: clearFails, ref: stagingRef(t, "clear-fails")},
			{jobID: reclaimed, ref: stagingRef(t, "reclaimed")},
		}}
		operations := reconcileJobs{
			status: map[uuid.UUID]string{removalFails: jobs.StatusFailed, clearFails: jobs.StatusCanceled, reclaimed: jobs.StatusSucceeded},
		}
		storage := &reconcileStorage{removeErr: map[string]error{"incident-bundles/imports/removal-fails.bundle": errors.New("removal failed")}}
		reconciler := newTestReconciler(store, storage, operations)
		err := reconciler.reclaimTerminalInputs(context.Background())
		requireErrorNames(t, err, "removal-fails.bundle", removalFails.String(), "removal failed")
		if len(store.cleared) != 2 || store.cleared[0].jobID != clearFails || store.cleared[1].jobID != reclaimed {
			t.Fatalf("cleared %v, want the clear-fails and reclaimed inputs", store.cleared)
		}

		store.cleared, storage.removedStaged = nil, nil
		store.clearErr = errors.New("clear failed")
		err = reconciler.reclaimTerminalInputs(context.Background())
		requireErrorNames(t, err, "clear-fails.bundle", "clear failed")
	})

	t.Run("a failing Jobs read keeps the page and names its first job", func(t *testing.T) {
		// Jobs answers a page in one read, so a failed read decides nothing
		// for the page: every input and every job's state stays.
		first, second := sequentialID(1, 1), sequentialID(1, 2)
		store := &reconcileStore{
			inputs:  []stagedInput{{jobID: first, ref: stagingRef(t, "first")}, {jobID: second, ref: stagingRef(t, "second")}},
			settled: []uuid.UUID{first, second},
		}
		storage := &reconcileStorage{}
		reconciler := newTestReconciler(store, storage, reconcileJobs{fail: errors.New("jobs read failed")})
		requireErrorNames(t, reconciler.reclaimTerminalInputs(context.Background()), "2 staged incident bundles", first.String(), "jobs read failed")
		requireErrorNames(t, reconciler.expireJobState(context.Background()), "2 settled jobs", first.String(), "jobs read failed")
		if len(storage.removedStaged) != 0 || len(store.cleared) != 0 || len(store.deleted) != 0 {
			t.Fatalf("removed %v, cleared %v, deleted %v after a failed Jobs read", storage.removedStaged, store.cleared, store.deleted)
		}
	})

	t.Run("an unexpected-object report refuses no start, however wrapped", func(t *testing.T) {
		report := &UnexpectedStoredObjectsError{Keys: []string{"incident-bundles/imports/stray"}}
		failure := errors.New("removal failed")
		if err := withoutUnexpectedObjects(fmt.Errorf("visit staged uploads: %w", report)); err != nil {
			t.Fatalf("a wrapped report alone = %v; want nil", err)
		}
		kept := withoutUnexpectedObjects(errors.Join(failure, errors.Join(fmt.Errorf("visit: %w", report), report)))
		if !errors.Is(kept, failure) || errors.As(kept, new(*UnexpectedStoredObjectsError)) {
			t.Fatalf("a joined failure and reports = %v; want the failure alone", kept)
		}
	})

	t.Run("reclaim stops at a failing page read or a cancelled context", func(t *testing.T) {
		store := &reconcileStore{pageErr: errors.New("page read failed"), inputs: []stagedInput{{jobID: sequentialID(1, 1), ref: stagingRef(t, "kept")}}}
		storage := &reconcileStorage{}
		reconciler := newTestReconciler(store, storage, reconcileJobs{})
		requireErrorNames(t, reconciler.reclaimTerminalInputs(context.Background()), "page read failed")
		if len(storage.removedStaged) != 0 {
			t.Fatalf("removed %v after a failing page read", storage.removedStaged)
		}

		store.pageErr, store.pages = nil, 0
		cancelled, cancel := context.WithCancel(context.Background())
		cancel()
		if err := reconciler.reclaimTerminalInputs(cancelled); !errors.Is(err, context.Canceled) || store.pages != 0 {
			t.Fatalf("cancelled pass = %v after %d pages, want context.Canceled before any page", err, store.pages)
		}
	})

	t.Run("published archives are kept unless no export can reference them", func(t *testing.T) {
		described, running, ended, hidden, unrecorded := sequentialID(3, 1), sequentialID(3, 2), sequentialID(3, 3), sequentialID(3, 4), sequentialID(3, 5)
		runningJob, endedJob, hiddenJob := sequentialID(4, 1), sequentialID(4, 2), sequentialID(4, 3)
		store := &reconcileStore{
			described: map[uuid.UUID]bool{described: true},
			intents:   map[uuid.UUID]uuid.UUID{running: runningJob, ended: endedJob, hidden: hiddenJob},
		}
		operations := reconcileJobs{status: map[uuid.UUID]string{runningJob: jobs.StatusRunning, endedJob: jobs.StatusFailed}}
		storage := &reconcileStorage{}
		for _, bundleID := range []uuid.UUID{described, running, ended, hidden, unrecorded} {
			storage.published = append(storage.published, publishedObject(t, bundleID, false))
		}
		for i := range reconciliationBatch {
			storage.published = append(storage.published, publishedObject(t, sequentialID(5, i), false))
		}
		unfinished := publishedObject(t, sequentialID(6, 1), true)
		storage.published = append(storage.published, unfinished)
		reconciler := newTestReconciler(store, storage, operations)
		if err := reconciler.collectPublished(context.Background(), false); err != nil {
			t.Fatal(err)
		}
		want := []string{storage.published[2].Ref.String(), storage.published[3].Ref.String(), storage.published[4].Ref.String()}
		for i := range reconciliationBatch {
			want = append(want, publishedObject(t, sequentialID(5, i), false).Ref.String())
		}
		if !slices.Equal(storage.removedPublished, want) {
			t.Fatalf("serving sweep removed %d archives, want the ended, hidden and unrecorded ones and the second batch (%d)", len(storage.removedPublished), len(want))
		}
		storage.removedPublished = nil
		if err := reconciler.collectPublished(context.Background(), true); err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(storage.removedPublished, unfinished.Ref.String()) {
			t.Fatal("the startup pass kept an unfinished write")
		}
	})

	t.Run("a failing batch query keeps the batch and names its first object", func(t *testing.T) {
		first := publishedObject(t, sequentialID(3, 1), false)
		store := &reconcileStore{describedErr: errors.New("descriptor read failed")}
		storage := &reconcileStorage{published: []StoredBundle{first, publishedObject(t, sequentialID(3, 2), false)}}
		err := newTestReconciler(store, storage, reconcileJobs{}).collectPublished(context.Background(), false)
		requireErrorNames(t, err, "check 2 published incident bundles from "+first.Ref.String(), "descriptor read failed")
		if len(storage.removedPublished) != 0 {
			t.Fatalf("removed %v after a failing batch query", storage.removedPublished)
		}

		staged := StoredStaging{Ref: stagingRef(t, "staged-first")}
		store = &reconcileStore{recordedErr: errors.New("payload read failed")}
		storage = &reconcileStorage{staged: []StoredStaging{staged}}
		err = newTestReconciler(store, storage, reconcileJobs{}).collectStaged(context.Background())
		requireErrorNames(t, err, "check 1 staged incident bundles from "+staged.Ref.String(), "payload read failed")
		if len(storage.removedStaged) != 0 {
			t.Fatalf("removed %v after a failing batch query", storage.removedStaged)
		}
	})

	t.Run("a visit that fails or finds foreign entries still checks what it reported", func(t *testing.T) {
		unrecorded, recorded, unfinished := StoredStaging{Ref: stagingRef(t, "unrecorded")}, StoredStaging{Ref: stagingRef(t, "recorded")}, StoredStaging{Ref: stagingRef(t, "unfinished"), Unfinished: true}
		store := &reconcileStore{recorded: map[BundleStagingRef]bool{recorded.Ref: true}}
		storage := &reconcileStorage{staged: []StoredStaging{unrecorded, recorded, unfinished}, unexpectedStaged: []string{"incident-bundles/imports/foreign"}}
		reconciler := newTestReconciler(store, storage, reconcileJobs{})
		err := reconciler.collectStaged(context.Background())
		var unexpected *UnexpectedStoredObjectsError
		if !errors.As(err, &unexpected) || len(unexpected.Keys) != 1 {
			t.Fatalf("collectStaged = %v, want the unexpected entry reported", err)
		}
		if want := []string{unfinished.Ref.String(), unrecorded.Ref.String()}; !slices.Equal(storage.removedStaged, want) {
			t.Fatalf("removed %v, want %v", storage.removedStaged, want)
		}

		storage = &reconcileStorage{published: []StoredBundle{publishedObject(t, sequentialID(3, 1), false)}, publishedVisitErr: errors.New("directory read failed")}
		err = newTestReconciler(&reconcileStore{}, storage, reconcileJobs{}).collectPublished(context.Background(), false)
		requireErrorNames(t, err, "directory read failed")
		if len(storage.removedPublished) != 1 {
			t.Fatalf("removed %v, want the reported unrecorded archive", storage.removedPublished)
		}
	})

	t.Run("only the in-flight passes refuse the start", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			arrange func(*reconcileStore, *reconcileStorage)
			refuses bool
		}{
			{name: "a clean sweep", arrange: func(*reconcileStore, *reconcileStorage) {}},
			{name: "a foreign published entry", arrange: func(_ *reconcileStore, storage *reconcileStorage) {
				storage.unexpectedPublished = []string{"incident-bundles/exports/foreign"}
			}},
			{name: "a foreign staged entry", arrange: func(_ *reconcileStore, storage *reconcileStorage) {
				storage.unexpectedStaged = []string{"incident-bundles/imports/foreign"}
			}},
			{name: "a failing published walk", arrange: func(_ *reconcileStore, storage *reconcileStorage) {
				storage.publishedVisitErr = errors.New("published walk failed")
			}},
			{name: "a failing reclaim", refuses: true, arrange: func(store *reconcileStore, _ *reconcileStorage) {
				store.pageErr = errors.New("page read failed")
			}},
			{name: "a failing staged walk", refuses: true, arrange: func(_ *reconcileStore, storage *reconcileStorage) {
				storage.stagedVisitErr = errors.New("staged walk failed")
			}},
			{name: "a failing staged walk beside a foreign entry", refuses: true, arrange: func(_ *reconcileStore, storage *reconcileStorage) {
				storage.unexpectedPublished = []string{"incident-bundles/exports/foreign"}
				storage.stagedVisitErr = errors.New("staged walk failed")
			}},
		} {
			// The start is refused by what Module.ReconcileStorage returns;
			// the sweep's own failure, on fresh fakes, joins every pass.
			store, storage := &reconcileStore{}, &reconcileStorage{}
			tc.arrange(store, storage)
			refusal := (&Module{reconciler: newTestReconciler(store, storage, reconcileJobs{})}).ReconcileStorage(context.Background())
			store, storage = &reconcileStore{}, &reconcileStorage{}
			tc.arrange(store, storage)
			_, failure := newTestReconciler(store, storage, reconcileJobs{}).startupSweep(context.Background())
			if (refusal != nil) != tc.refuses || (failure == nil) != (tc.name == "a clean sweep") {
				t.Fatalf("%s: refusal %v, failure %v; want refusal %v", tc.name, refusal, failure, tc.refuses)
			}
			var unexpected *UnexpectedStoredObjectsError
			if refusal != nil && errors.As(refusal, &unexpected) {
				t.Fatalf("%s: refusal %v carries an unexpected-object report", tc.name, refusal)
			}
		}
	})

	t.Run("each sweep reports one closed outcome", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			arrange func(*storageReconciler, *markedStore, *reconcileStorage) context.Context
			serving ReconciliationResult
			startup ReconciliationResult
		}{
			{name: "clean", serving: ReconciliationSucceeded, startup: ReconciliationSucceeded,
				arrange: func(*storageReconciler, *markedStore, *reconcileStorage) context.Context { return context.Background() }},
			{name: "a failing pass", serving: ReconciliationFailed, startup: ReconciliationFailed,
				arrange: func(_ *storageReconciler, store *markedStore, _ *reconcileStorage) context.Context {
					store.pageErr = errors.New("page read failed")
					return context.Background()
				}},
			{name: "a foreign published entry", serving: ReconciliationFailed, startup: ReconciliationFailed,
				arrange: func(_ *storageReconciler, _ *markedStore, storage *reconcileStorage) context.Context {
					storage.unexpectedPublished = []string{"incident-bundles/exports/foreign"}
					return context.Background()
				}},
			{name: "a pass out of budget", serving: ReconciliationTimedOut, startup: ReconciliationTimedOut,
				arrange: func(reconciler *storageReconciler, store *markedStore, _ *reconcileStorage) context.Context {
					reconciler.passTimeout = 10 * time.Millisecond
					store.blockPages = true
					return context.Background()
				}},
			{name: "shutdown", serving: ReconciliationCanceled, startup: ReconciliationCanceled,
				arrange: func(*storageReconciler, *markedStore, *reconcileStorage) context.Context {
					ctx, cancel := context.WithCancel(context.Background())
					cancel()
					return ctx
				}},
		} {
			store, storage, observer := &markedStore{}, &reconcileStorage{}, &recordingReconciliation{}
			reconciler := &storageReconciler{store: store, storage: storage, jobs: reconcileJobs{}, passTimeout: reconciliationTimeout, observer: observer}
			ctx := tc.arrange(reconciler, store, storage)
			_ = reconciler.servingSweep(ctx)
			_, _ = reconciler.startupSweep(ctx)
			if want := []ReconciliationResult{tc.serving, tc.startup}; observer.begun != 2 || !slices.Equal(observer.results, want) {
				t.Fatalf("%s: %d sweeps reported %v, want %v", tc.name, observer.begun, observer.results, want)
			}
		}
	})

	t.Run("retention deletes the state of jobs Jobs no longer shows, and their archives in the same sweep", func(t *testing.T) {
		expired, visible, pending, expiredImport := sequentialID(1, 1), sequentialID(1, 2), sequentialID(1, 3), sequentialID(1, 4)
		expiredBundle, visibleBundle, pendingBundle := sequentialID(3, 1), sequentialID(3, 2), sequentialID(3, 3)
		store := &reconcileStore{
			settled:   []uuid.UUID{expired, visible, pending, expiredImport},
			described: map[uuid.UUID]bool{expiredBundle: true, visibleBundle: true, pendingBundle: true},
			intents:   map[uuid.UUID]uuid.UUID{expiredBundle: expired, visibleBundle: visible, pendingBundle: pending},
		}
		for i := 5; i <= reconciliationBatch+5; i++ {
			store.settled = append(store.settled, sequentialID(1, i))
		}
		var reads [][]uuid.UUID
		operations := reconcileJobs{status: map[uuid.UUID]string{visible: jobs.StatusSucceeded, pending: jobs.StatusRunning}, reads: &reads}
		storage := &reconcileStorage{published: []StoredBundle{
			publishedObject(t, expiredBundle, false), publishedObject(t, visibleBundle, false), publishedObject(t, pendingBundle, false),
		}}
		if err := newTestReconciler(store, storage, operations).servingSweep(context.Background()); err != nil {
			t.Fatal(err)
		}
		if store.settledPages != 2 || len(store.deleted) != reconciliationBatch+3 || store.deleted[0] != expired || store.deleted[1] != expiredImport {
			t.Fatalf("read %d pages and deleted %d jobs starting %v; want 2 pages and the expired export, the expired import and the second page", store.settledPages, len(store.deleted), store.deleted[:2])
		}
		if slices.Contains(store.deleted, visible) || slices.Contains(store.deleted, pending) {
			t.Fatal("retention deleted the state of a job Jobs shows")
		}
		if len(reads) < 2 || len(reads[0]) != reconciliationBatch || len(reads[1]) != 5 {
			t.Fatalf("retention read Jobs as %d reads; want one per page, %d jobs then 5", len(reads), reconciliationBatch)
		}
		if want := []string{publishedObject(t, expiredBundle, false).Ref.String()}; !slices.Equal(storage.removedPublished, want) {
			t.Fatalf("removed archives %v, want only the expired export's %v", storage.removedPublished, want)
		}
	})

	t.Run("retention converges after the rows go and the archive stays", func(t *testing.T) {
		expired, expiredBundle := sequentialID(1, 1), sequentialID(3, 1)
		archive := publishedObject(t, expiredBundle, false)
		store := &reconcileStore{
			settled: []uuid.UUID{expired}, described: map[uuid.UUID]bool{expiredBundle: true}, intents: map[uuid.UUID]uuid.UUID{expiredBundle: expired},
		}
		storage := &reconcileStorage{published: []StoredBundle{archive}, removeErr: map[string]error{archive.Ref.String(): errors.New("removal failed")}}
		reconciler := newTestReconciler(store, storage, reconcileJobs{})
		requireErrorNames(t, reconciler.servingSweep(context.Background()), archive.Ref.String(), "removal failed")
		if !slices.Equal(store.deleted, []uuid.UUID{expired}) || len(storage.removedPublished) != 0 {
			t.Fatalf("after the first sweep deleted %v and removed %v; want the rows gone and the archive kept", store.deleted, storage.removedPublished)
		}
		storage.removeErr = nil
		if err := reconciler.servingSweep(context.Background()); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(storage.removedPublished, []string{archive.Ref.String()}) {
			t.Fatalf("the next sweep removed %v, want the unreferenced archive", storage.removedPublished)
		}
	})

	t.Run("archive removal waits for a backup capture to release the capture fence", func(t *testing.T) {
		// Retention deletes the expired export's descriptor, then its archive.
		// A capture whose snapshot listed the archive holds the fence until
		// it has copied it: the sweep keeps the archive without failing, and
		// the next sweep, after the capture, removes it under the fence. An
		// unfinished write was never described, so no capture lists it.
		expired, expiredBundle := sequentialID(1, 1), sequentialID(3, 1)
		archive, unfinished := publishedObject(t, expiredBundle, false), publishedObject(t, sequentialID(6, 1), true)
		store := &reconcileStore{
			settled: []uuid.UUID{expired}, described: map[uuid.UUID]bool{expiredBundle: true}, intents: map[uuid.UUID]uuid.UUID{expiredBundle: expired},
			captureHolds: true,
		}
		storage := &reconcileStorage{published: []StoredBundle{archive, unfinished}, fence: store}
		reconciler := newTestReconciler(store, storage, reconcileJobs{})
		if err := reconciler.servingSweep(context.Background()); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(store.deleted, []uuid.UUID{expired}) || len(storage.removedPublished) != 0 {
			t.Fatalf("during the capture deleted %v and removed %v; want the rows gone and the archive kept", store.deleted, storage.removedPublished)
		}
		if _, err := reconciler.startupSweep(context.Background()); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(storage.removedPublished, []string{unfinished.Ref.String()}) {
			t.Fatalf("startup during the capture removed %v, want only the unfinished write", storage.removedPublished)
		}
		store.captureHolds = false
		storage.removedPublished, storage.removedUnfenced = nil, nil
		storage.published = []StoredBundle{archive}
		if err := reconciler.servingSweep(context.Background()); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(storage.removedPublished, []string{archive.Ref.String()}) || len(storage.removedUnfenced) != 0 || store.fenceHeld {
			t.Fatalf("after the capture removed %v, %v without the fence, fence still held %v", storage.removedPublished, storage.removedUnfenced, store.fenceHeld)
		}
		store.fenceErr = errors.New("fence unavailable")
		storage.removedPublished = nil
		requireErrorNames(t, reconciler.collectPublished(context.Background(), false), archive.Ref.String(), "fence unavailable")
		if len(storage.removedPublished) != 0 {
			t.Fatal("removed an archive without the capture fence")
		}
	})

	t.Run("a content read that loses its archive to retention answers not found", func(t *testing.T) {
		// Retention deletes the descriptor before the archive, so an archive
		// gone along with its descriptor was removed after the read found the
		// descriptor. One gone under a remaining descriptor is a fault.
		bundleID := sequentialID(3, 1)
		record := descriptorRecord{BundleID: bundleID, BundleStorageRef: publishedObject(t, bundleID, false).Ref, BundleByteSize: 1, BundleSHA256: strings.Repeat("a", 64)}
		absent := fmt.Errorf("open archive: %w", fs.ErrNotExist)
		for _, tc := range []struct {
			name      string
			openErr   error
			described map[uuid.UUID]bool
			readErr   error
			status    int
		}{
			{"archive and descriptor gone", absent, nil, nil, http.StatusNotFound},
			{"archive gone under its descriptor", absent, map[uuid.UUID]bool{bundleID: true}, nil, http.StatusInternalServerError},
			{"descriptor recheck fails", absent, nil, errors.New("database unavailable"), http.StatusInternalServerError},
			{"archive unreadable", errors.New("integrity mismatch"), nil, nil, http.StatusInternalServerError},
		} {
			t.Run(tc.name, func(t *testing.T) {
				storage := &openFailingStorage{err: tc.openErr}
				_, apiErr := openContent(t.Context(), storage, &reconcileStore{described: tc.described, describedErr: tc.readErr}, record)
				if apiErr == nil || apiErr.Status != tc.status {
					t.Fatalf("content open = %#v, want status %d", apiErr, tc.status)
				}
				if tc.status == http.StatusNotFound && apiErr.Code != "incident_bundle_not_found" {
					t.Fatalf("code %q, want incident_bundle_not_found", apiErr.Code)
				}
			})
		}
	})

	t.Run("a failing retention read or delete keeps the state and its archive", func(t *testing.T) {
		expired, expiredBundle := sequentialID(1, 1), sequentialID(3, 1)
		for name, arrange := range map[string]func(*reconcileStore){
			"page read": func(store *reconcileStore) { store.settledErr = errors.New("payload page failed") },
			"delete":    func(store *reconcileStore) { store.deleteErr = errors.New("delete failed") },
		} {
			store := &reconcileStore{
				settled: []uuid.UUID{expired}, described: map[uuid.UUID]bool{expiredBundle: true}, intents: map[uuid.UUID]uuid.UUID{expiredBundle: expired},
			}
			arrange(store)
			storage := &reconcileStorage{published: []StoredBundle{publishedObject(t, expiredBundle, false)}}
			if err := newTestReconciler(store, storage, reconcileJobs{}).servingSweep(context.Background()); err == nil {
				t.Fatalf("%s: the sweep reported no failure", name)
			}
			if len(store.deleted) != 0 || len(storage.removedPublished) != 0 {
				t.Fatalf("%s: deleted %v, removed %v; want both kept", name, store.deleted, storage.removedPublished)
			}
		}
	})

	t.Run("a pass that overruns its budget leaves the next pass its own", func(t *testing.T) {
		unrecorded := publishedObject(t, sequentialID(3, 1), false)
		staged := StoredStaging{Ref: stagingRef(t, "unrecorded")}
		store := &reconcileStore{blockPages: true}
		storage := &reconcileStorage{published: []StoredBundle{unrecorded}, staged: []StoredStaging{staged}}
		reconciler := newTestReconciler(store, storage, reconcileJobs{})
		reconciler.passTimeout = 20 * time.Millisecond

		if err := reconciler.servingSweep(context.Background()); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("serving sweep = %v, want the reclaim pass's deadline", err)
		}
		if !slices.Equal(storage.removedPublished, []string{unrecorded.Ref.String()}) {
			t.Fatalf("serving sweep removed %v, want the unrecorded archive", storage.removedPublished)
		}
		storage.removedPublished = nil
		refusal, _ := reconciler.startupSweep(context.Background())
		if !errors.Is(refusal, context.DeadlineExceeded) {
			t.Fatalf("startup refusal = %v, want the reclaim pass's deadline", refusal)
		}
		if !slices.Equal(storage.removedStaged, []string{staged.Ref.String()}) || len(storage.removedPublished) != 1 {
			t.Fatalf("startup removed staged %v, published %v; want each pass to finish its own work", storage.removedStaged, storage.removedPublished)
		}
	})
}

// openFailingStorage fails every published-archive open with err.
type openFailingStorage struct {
	reconcileStorage
	err error
}

func (s *openFailingStorage) OpenPublished(context.Context, uuid.UUID, BundleStorageRef, ArchiveContent) (io.ReadCloser, error) {
	return nil, s.err
}
