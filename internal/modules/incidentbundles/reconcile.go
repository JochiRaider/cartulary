package incidentbundles

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/platform/maintenance"
)

const (
	// reconciliationInterval is the cadence of the serving sweep.
	reconciliationInterval = time.Minute
	// reconciliationTimeout bounds each pass of a sweep, at startup and on
	// each tick. Every pass has its own budget, so a pass that walks a
	// namespace that only grows cannot starve the others.
	reconciliationTimeout = 30 * time.Second
	// reconciliationBatch bounds the payload rows one query returns and the
	// stored objects one query checks.
	reconciliationBatch = 100
)

// storageReconciler returns the bytes that no job can still use. Each pass
// keeps an object whose use it cannot prove ended, and names the object in
// the error it returns.
type storageReconciler struct {
	store   reconciliationStore
	storage BundleStorage
	jobs    jobOutcomes
	// passTimeout is each pass's budget, reconciliationTimeout in production.
	passTimeout time.Duration
	observer    ReconciliationObserver
}

// reconciliationStore is the payload and descriptor reads and the one write
// reconciliation needs.
type reconciliationStore interface {
	stagedInputs(ctx context.Context, after uuid.UUID, limit int) ([]stagedInput, error)
	clearStagedInput(context.Context, stagedInput) error
	recordedStagedInputs(context.Context, []BundleStagingRef) (map[BundleStagingRef]bool, error)
	settledJobs(ctx context.Context, after uuid.UUID, limit int) ([]uuid.UUID, error)
	deleteJobState(context.Context, uuid.UUID) error
	describedBundles(context.Context, []uuid.UUID) (map[uuid.UUID]bool, error)
	exportIntents(context.Context, []uuid.UUID) (map[uuid.UUID]uuid.UUID, error)
	// tryRemovalFence takes the Recovery capture fence for archive removal
	// without waiting. It reports false while a backup capture holds it.
	tryRemovalFence(context.Context) (io.Closer, bool, error)
}

// jobOutcomes is the Jobs read reconciliation needs: how far each of a page
// of jobs has come, in one query, whatever their kinds' definitions.
type jobOutcomes interface {
	Outcomes(context.Context, []uuid.UUID) (map[uuid.UUID]jobs.Outcome, error)
}

// startupSweep runs before routes serve and before Jobs dispatch. The process
// is the deployment's only server, so no upload or export is writing: it also
// removes unfinished writes and staged uploads that no job names, which a
// crash or an indeterminate admission leaves behind.
//
// It returns two errors. refusal joins the failures that keep the server from
// starting: those of the passes bounded by in-flight work, the reclaim of
// ended jobs' inputs and the staged namespace (OQ-007). failure joins every
// failure, refusal's included. The published-archive walk covers every bundle
// the deployment keeps, and a stored object this storage did not write
// belongs to another writer; neither refuses the start.
func (r *storageReconciler) startupSweep(ctx context.Context) (refusal, failure error) {
	ctx, end := r.observer.BeginReconciliation(ctx)
	defer func() { end(reconciliationResult(ctx, failure)) }()
	inFlight := errors.Join(r.pass(ctx, r.reclaimTerminalInputs), r.pass(ctx, r.collectStaged))
	published := r.pass(ctx, func(ctx context.Context) error { return r.collectPublished(ctx, true) })
	return withoutUnexpectedObjects(inFlight), errors.Join(inFlight, published)
}

// servingSweep repeats the passes that are safe while uploads and exports
// write, and applies retention. Retention runs before the published-archive
// pass, so an expired export's archive goes in the same sweep.
func (r *storageReconciler) servingSweep(ctx context.Context) (err error) {
	ctx, end := r.observer.BeginReconciliation(ctx)
	defer func() { end(reconciliationResult(ctx, err)) }()
	return errors.Join(
		r.pass(ctx, r.reclaimTerminalInputs),
		r.pass(ctx, r.expireJobState),
		r.pass(ctx, func(ctx context.Context) error { return r.collectPublished(ctx, false) }),
	)
}

// pass runs one pass within its own budget.
func (r *storageReconciler) pass(ctx context.Context, run func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, r.passTimeout)
	defer cancel()
	return run(ctx)
}

// withoutUnexpectedObjects returns err without the unexpected-object reports
// it joins, or nil when nothing else remains. A part whose chain holds such a
// report is that report, however the storage wrapped it.
func withoutUnexpectedObjects(err error) error {
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		var kept []error
		for _, part := range joined.Unwrap() {
			if part = withoutUnexpectedObjects(part); part != nil {
				kept = append(kept, part)
			}
		}
		return errors.Join(kept...)
	}
	var unexpected *UnexpectedStoredObjectsError
	if errors.As(err, &unexpected) {
		return nil
	}
	return err
}

// reclaimTerminalInputs removes the upload of every job that has ended, then
// clears the payload's reference to it.
func (r *storageReconciler) reclaimTerminalInputs(ctx context.Context) error {
	var result error
	after := uuid.Nil
	for {
		if err := ctx.Err(); err != nil {
			return errors.Join(result, err)
		}
		page, err := r.store.stagedInputs(ctx, after, reconciliationBatch)
		if err != nil {
			return errors.Join(result, err)
		}
		if len(page) == 0 {
			return result
		}
		jobIDs := make([]uuid.UUID, len(page))
		for i, input := range page {
			jobIDs[i] = input.jobID
		}
		outcomes, err := r.jobs.Outcomes(ctx, jobIDs)
		if err != nil {
			return errors.Join(result, fmt.Errorf("read the jobs of %d staged incident bundles from job %s: %w", len(page), page[0].jobID, err))
		}
		for _, input := range page {
			if !outcomes[input.jobID].Ended() {
				continue
			}
			if err := r.reclaimInput(ctx, input); err != nil {
				result = errors.Join(result, fmt.Errorf("staged incident bundle %s of job %s: %w", input.ref, input.jobID, err))
			}
		}
		if len(page) < reconciliationBatch {
			return result
		}
		after = page[len(page)-1].jobID
	}
}

// expireJobState deletes the state of every job Jobs no longer shows: its
// payload row and the export descriptor it committed (Core 01 REQ-01-685).
// The archive that descriptor named is then unreferenced, and
// collectPublished removes it. A crash between the two leaves exactly that
// unreferenced archive, so the next sweep converges. A job whose payload still
// names a staged upload waits for reclaimTerminalInputs.
func (r *storageReconciler) expireJobState(ctx context.Context) error {
	var result error
	after := uuid.Nil
	for {
		if err := ctx.Err(); err != nil {
			return errors.Join(result, err)
		}
		page, err := r.store.settledJobs(ctx, after, reconciliationBatch)
		if err != nil {
			return errors.Join(result, err)
		}
		if len(page) == 0 {
			return result
		}
		outcomes, err := r.jobs.Outcomes(ctx, page)
		if err != nil {
			return errors.Join(result, fmt.Errorf("read %d settled jobs from job %s: %w", len(page), page[0], err))
		}
		for _, jobID := range page {
			if outcomes[jobID] != jobs.OutcomeExpired {
				continue
			}
			if err := r.store.deleteJobState(ctx, jobID); err != nil {
				result = errors.Join(result, fmt.Errorf("state of job %s: %w", jobID, err))
			}
		}
		if len(page) < reconciliationBatch {
			return result
		}
		after = page[len(page)-1]
	}
}

// reclaimInput removes the upload of a job that has ended.
func (r *storageReconciler) reclaimInput(ctx context.Context, input stagedInput) error {
	if err := r.storage.RemoveStaged(ctx, input.ref); err != nil {
		return err
	}
	return r.store.clearStagedInput(ctx, input)
}

// collectPublished removes every published archive that no export can
// reference, and unfinished writes when withUnfinished is set. It checks the
// archives in batches, each after the visit has reported it.
func (r *storageReconciler) collectPublished(ctx context.Context, withUnfinished bool) error {
	var result error
	batch := make([]StoredBundle, 0, reconciliationBatch)
	collect := func() {
		result = errors.Join(result, r.collectPublishedBatch(ctx, batch))
		batch = batch[:0]
	}
	err := r.storage.VisitPublished(ctx, func(object StoredBundle) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if object.Unfinished {
			if withUnfinished {
				result = errors.Join(result, r.removePublished(ctx, object))
			}
			return nil
		}
		if batch = append(batch, object); len(batch) == reconciliationBatch {
			collect()
		}
		return nil
	})
	// A visit that failed after reporting objects, or that found entries this
	// storage did not write, still checks the objects it reported.
	if len(batch) > 0 && ctx.Err() == nil {
		collect()
	}
	return errors.Join(result, err)
}

func (r *storageReconciler) collectPublishedBatch(ctx context.Context, objects []StoredBundle) error {
	bundleIDs := make([]uuid.UUID, len(objects))
	for i, object := range objects {
		bundleIDs[i] = object.BundleID
	}
	unused, err := r.unusedBundles(ctx, bundleIDs)
	if err != nil {
		return fmt.Errorf("check %d published incident bundles from %s: %w", len(objects), objects[0].Ref, err)
	}
	var removable []StoredBundle
	for _, object := range objects {
		if unused[object.BundleID] {
			removable = append(removable, object)
		}
	}
	if len(removable) == 0 {
		return nil
	}
	// A backup capture whose snapshot listed one of these archives holds the
	// capture fence until it has copied the archive (Core 04 REQ-04-113).
	// Removal takes the fence without waiting and, while a capture holds it,
	// leaves the archives to a later sweep. Being unused is final: an archive
	// whose descriptor is gone and whose job has ended never gains one.
	fence, acquired, err := r.store.tryRemovalFence(ctx)
	if err != nil {
		return fmt.Errorf("take the capture fence for %d published incident bundles from %s: %w", len(removable), removable[0].Ref, err)
	}
	if !acquired {
		return nil
	}
	var result error
	for _, object := range removable {
		result = errors.Join(result, r.removePublished(ctx, object))
	}
	return errors.Join(result, fence.Close())
}

func (r *storageReconciler) removePublished(ctx context.Context, object StoredBundle) error {
	if err := r.storage.RemovePublished(ctx, object.Ref); err != nil {
		return fmt.Errorf("published incident bundle %s: %w", object.Ref, err)
	}
	return nil
}

// unusedBundles returns the bundles whose archives no export can reference.
// An attempt records its bundle in the job's payload before it writes the
// archive, and only that attempt can commit the bundle's descriptor. An
// archive that neither a descriptor nor a running job names therefore never
// gains a reference: a newer attempt's record, or the job's end, has fenced
// its attempt. The job is read before the descriptor, and a descriptor
// commits with its job's success, so a job seen ended has already committed
// any descriptor it will have.
func (r *storageReconciler) unusedBundles(ctx context.Context, bundleIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	described, err := r.store.describedBundles(ctx, bundleIDs)
	if err != nil {
		return nil, err
	}
	candidates := make([]uuid.UUID, 0, len(bundleIDs))
	for _, bundleID := range bundleIDs {
		if !described[bundleID] {
			candidates = append(candidates, bundleID)
		}
	}
	if len(candidates) == 0 {
		return nil, nil
	}
	intents, err := r.store.exportIntents(ctx, candidates)
	if err != nil {
		return nil, err
	}
	var outcomes map[uuid.UUID]jobs.Outcome
	if len(intents) > 0 {
		jobIDs := make([]uuid.UUID, 0, len(intents))
		for _, jobID := range intents {
			jobIDs = append(jobIDs, jobID)
		}
		if outcomes, err = r.jobs.Outcomes(ctx, jobIDs); err != nil {
			return nil, fmt.Errorf("read the jobs of %d recorded bundles: %w", len(jobIDs), err)
		}
	}
	ended := candidates[:0]
	for _, bundleID := range candidates {
		if jobID, recorded := intents[bundleID]; recorded && !outcomes[jobID].Ended() {
			continue
		}
		ended = append(ended, bundleID)
	}
	if described, err = r.store.describedBundles(ctx, ended); err != nil {
		return nil, err
	}
	unused := make(map[uuid.UUID]bool, len(ended))
	for _, bundleID := range ended {
		unused[bundleID] = !described[bundleID]
	}
	return unused, nil
}

// collectStaged removes staged uploads that no payload names, and unfinished
// uploads. Only the startup sweep runs it: while routes serve, an upload is
// stored before its admission names it.
func (r *storageReconciler) collectStaged(ctx context.Context) error {
	var result error
	batch := make([]BundleStagingRef, 0, reconciliationBatch)
	collect := func() {
		result = errors.Join(result, r.collectStagedBatch(ctx, batch))
		batch = batch[:0]
	}
	err := r.storage.VisitStaged(ctx, func(object StoredStaging) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if object.Unfinished {
			result = errors.Join(result, r.removeStaged(ctx, object.Ref))
			return nil
		}
		if batch = append(batch, object.Ref); len(batch) == reconciliationBatch {
			collect()
		}
		return nil
	})
	// A visit that failed after reporting objects, or that found entries this
	// storage did not write, still checks the objects it reported.
	if len(batch) > 0 && ctx.Err() == nil {
		collect()
	}
	return errors.Join(result, err)
}

func (r *storageReconciler) collectStagedBatch(ctx context.Context, references []BundleStagingRef) error {
	recorded, err := r.store.recordedStagedInputs(ctx, references)
	if err != nil {
		return fmt.Errorf("check %d staged incident bundles from %s: %w", len(references), references[0], err)
	}
	var result error
	for _, reference := range references {
		if !recorded[reference] {
			result = errors.Join(result, r.removeStaged(ctx, reference))
		}
	}
	return result
}

func (r *storageReconciler) removeStaged(ctx context.Context, reference BundleStagingRef) error {
	if err := r.storage.RemoveStaged(ctx, reference); err != nil {
		return fmt.Errorf("staged incident bundle %s: %w", reference, err)
	}
	return nil
}

// jobEnded reads whether one job has an authoritative terminal outcome. Jobs
// never deletes a job: expiry compacts it to a tombstone that Jobs no longer
// shows. Only an ended job expires, so a job Jobs does not show has ended.
func jobEnded(ctx context.Context, operations jobOutcomes, jobID uuid.UUID) (bool, error) {
	outcomes, err := operations.Outcomes(ctx, []uuid.UUID{jobID})
	if err != nil {
		return false, err
	}
	return outcomes[jobID].Ended(), nil
}

// ReconcileStorage runs the startup sweep. The caller runs it after the
// worker is registered and before routes serve or Jobs dispatch. Its error
// names each object of an in-flight pass it failed to remove, or the first
// object of a batch it could not check; the server does not start. A failure
// of the published-archive walk or an unexpected stored object does not
// refuse the start.
func (m *Module) ReconcileStorage(ctx context.Context) error {
	refusal, _ := m.reconciler.startupSweep(ctx)
	return refusal
}

// Maintenance builds the serving sweep: terminal inputs, the state of expired
// jobs and unattributed published archives, every reconciliationInterval once
// serving starts. A
// sweep that fails keeps what it could not prove unused, reports its outcome
// to the ReconciliationObserver, and the next tick runs it again. lost reports
// a loop that panicked or returned unasked.
func (m *Module) Maintenance(lost func()) (maintenance.Group, error) {
	return m.reconciler.maintenance(lost, maintenance.SystemTicker)
}

func (r *storageReconciler) maintenance(lost func(), ticker maintenance.Ticker) (maintenance.Group, error) {
	loop, err := maintenance.NewLoop(maintenance.LoopOptions{
		Interval: reconciliationInterval,
		// The sweep reports its own outcome to the observer.
		Run:    func(ctx context.Context) { _ = r.servingSweep(ctx) },
		Lost:   lost,
		Ticker: ticker,
	})
	if err != nil {
		return nil, err
	}
	return maintenance.Group{loop}, nil
}
