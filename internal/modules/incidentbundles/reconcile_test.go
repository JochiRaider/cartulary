package incidentbundles

import (
	"context"
	"encoding/binary"
	"errors"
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

	removedStaged, removedPublished []string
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

// reconcileJobs answers each job's status; a job it does not hold is hidden,
// as an expired job is.
type reconcileJobs struct {
	status map[uuid.UUID]string
	err    map[uuid.UUID]error
}

func (j reconcileJobs) Get(_ context.Context, jobID uuid.UUID) (jobs.Resource, error) {
	if err := j.err[jobID]; err != nil {
		return jobs.Resource{}, err
	}
	status, shown := j.status[jobID]
	if !shown {
		return jobs.Resource{}, jobs.ErrNotFound
	}
	return jobs.Resource{Status: status}, nil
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
	t.Run("reclaim reads past a full page and keeps running jobs' inputs", func(t *testing.T) {
		store := &reconcileStore{}
		operations := reconcileJobs{status: map[uuid.UUID]string{}}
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
	})

	t.Run("reclaim keeps an input whose job or removal fails and names it", func(t *testing.T) {
		jobFails, removalFails, clearFails, reclaimed := sequentialID(1, 1), sequentialID(1, 2), sequentialID(1, 3), sequentialID(1, 4)
		store := &reconcileStore{inputs: []stagedInput{
			{jobID: jobFails, ref: stagingRef(t, "job-fails")},
			{jobID: removalFails, ref: stagingRef(t, "removal-fails")},
			{jobID: clearFails, ref: stagingRef(t, "clear-fails")},
			{jobID: reclaimed, ref: stagingRef(t, "reclaimed")},
		}}
		operations := reconcileJobs{
			status: map[uuid.UUID]string{removalFails: jobs.StatusFailed, clearFails: jobs.StatusCanceled, reclaimed: jobs.StatusSucceeded},
			err:    map[uuid.UUID]error{jobFails: errors.New("jobs read failed")},
		}
		storage := &reconcileStorage{removeErr: map[string]error{"incident-bundles/imports/removal-fails.bundle": errors.New("removal failed")}}
		reconciler := newTestReconciler(store, storage, operations)
		err := reconciler.reclaimTerminalInputs(context.Background())
		requireErrorNames(t, err, "job-fails.bundle", jobFails.String(), "jobs read failed", "removal-fails.bundle", "removal failed")
		if len(store.cleared) != 2 || store.cleared[0].jobID != clearFails || store.cleared[1].jobID != reclaimed {
			t.Fatalf("cleared %v, want the clear-fails and reclaimed inputs", store.cleared)
		}

		store.cleared, storage.removedStaged = nil, nil
		store.clearErr = errors.New("clear failed")
		err = reconciler.reclaimTerminalInputs(context.Background())
		requireErrorNames(t, err, "clear-fails.bundle", "clear failed")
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
			store, storage := &reconcileStore{}, &reconcileStorage{}
			tc.arrange(store, storage)
			refusal, failure := newTestReconciler(store, storage, reconcileJobs{}).startupSweep(context.Background())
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
		expired, visible, unreadable, expiredImport := sequentialID(1, 1), sequentialID(1, 2), sequentialID(1, 3), sequentialID(1, 4)
		expiredBundle, visibleBundle, unreadableBundle := sequentialID(3, 1), sequentialID(3, 2), sequentialID(3, 3)
		store := &reconcileStore{
			settled:   []uuid.UUID{expired, visible, unreadable, expiredImport},
			described: map[uuid.UUID]bool{expiredBundle: true, visibleBundle: true, unreadableBundle: true},
			intents:   map[uuid.UUID]uuid.UUID{expiredBundle: expired, visibleBundle: visible, unreadableBundle: unreadable},
		}
		for i := 5; i <= reconciliationBatch+5; i++ {
			store.settled = append(store.settled, sequentialID(1, i))
		}
		operations := reconcileJobs{
			status: map[uuid.UUID]string{visible: jobs.StatusSucceeded},
			err:    map[uuid.UUID]error{unreadable: errors.New("jobs read failed")},
		}
		storage := &reconcileStorage{published: []StoredBundle{
			publishedObject(t, expiredBundle, false), publishedObject(t, visibleBundle, false), publishedObject(t, unreadableBundle, false),
		}}
		err := newTestReconciler(store, storage, operations).servingSweep(context.Background())
		requireErrorNames(t, err, "state of job "+unreadable.String(), "jobs read failed")
		if store.settledPages != 2 || len(store.deleted) != reconciliationBatch+3 || store.deleted[0] != expired || store.deleted[1] != expiredImport {
			t.Fatalf("read %d pages and deleted %d jobs starting %v; want 2 pages and the expired export, the expired import and the second page", store.settledPages, len(store.deleted), store.deleted[:2])
		}
		if slices.Contains(store.deleted, visible) || slices.Contains(store.deleted, unreadable) {
			t.Fatal("retention deleted the state of a job Jobs shows or could not read")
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
