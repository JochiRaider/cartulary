package incidentbundles

import (
	"context"
	"errors"
	"io/fs"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/crossownertransaction"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/google/uuid"
)

// stagedInputResource names the import's frozen upload. It is held first, so
// it is released last, once the job's outcome is durable.
const stagedInputResource = "staged input"

// errStagedUploadUnavailable reports that the upload an import admitted is no
// longer stored. Backups do not capture admitted uploads, so a restored import
// that had not ended meets this on its next attempt (Core 01 REQ-01-448,
// REQ-01-486 stage (2)).
var errStagedUploadUnavailable = errors.New("incident bundle: the admitted upload is no longer stored")

const (
	corePreparationResource      = "core preparation"
	extensionPreparationResource = "extension preparation"
	// extensionScratchResource is the extensions' preparation scratch, which
	// the attempt still releases after commit.
	extensionScratchResource = "extension preparation scratch"
)

// importRun is one attempt of an import job.
type importRun struct {
	*incidentBundleWorker
	execution jobs.Execution
	payload   importPayload
	started   time.Time
	held      heldResources

	// stage sets these from the staged upload.
	memberScope  *stagedobjects.Scope
	members      *memberStore
	verified     verifiedBundle
	bundleReader *retiringMembers
	payloads     *payloadMembers
}

// importPreparation is what an import prepares before its final transaction.
type importPreparation struct {
	params     importParams
	core       *preparedImport
	extensions *preparedPortability
	// stores enter the final transaction together with the bundle members.
	stores []*memberStore
}

func (w *incidentBundleWorker) executeImportJob(ctx context.Context, execution jobs.Execution, payload importPayload) error {
	run := &importRun{incidentBundleWorker: w, execution: execution, payload: payload, started: time.Now()}
	err := run.run(ctx)
	if fatalFailure(err) || errors.Is(err, ErrJobFinalizationIndeterminate) {
		run.held.outcomeUnknown()
	}
	run.held.release(ctx, w.operationTimeout)
	return err
}

func (r *importRun) run(ctx context.Context) error {
	if r.payload.BundleStagingRef == nil {
		return r.fail(ctx, r.execution, importJob, errors.New("incident bundle import job has no staged input"))
	}
	input := *r.payload.BundleStagingRef
	r.held.holdForOutcome(stagedInputResource, func(ctx context.Context) error {
		return r.removeTerminalImportInput(ctx, r.payload.JobID, input)
	})
	if claimed, err := r.prepareClaimedJob(ctx, r.execution); !claimed {
		return err
	}
	if err := r.observed(ctx, r.execution, r.stage); err != nil {
		return r.fail(ctx, r.execution, importJob, err)
	}
	return r.referencePacks.RunImportExecution(ctx, r.execution, r.started, func(scopeCtx context.Context, scope *reference_data.IncidentReferenceExecution) error {
		return r.complete(ctx, scopeCtx, scope)
	})
}

// stage opens the frozen upload, proves it is the admitted one, and stages and
// verifies its members.
func (r *importRun) stage(ctx context.Context) error {
	archive, archiveSize, err := r.storage.OpenStaged(ctx, *r.payload.BundleStagingRef, r.limits.storedArchiveBytes())
	if errors.Is(err, fs.ErrNotExist) {
		return errStagedUploadUnavailable
	}
	if err != nil {
		return err
	}
	r.held.hold("archive", func(context.Context) error { return archive.Close() })
	if err := verifyStagedArchiveDigest(ctx, archive, archiveSize, r.payload.UploadedSHA256); err != nil {
		return err
	}
	memberScope, err := stagedobjects.NewScope(r.payload.JobID.String(), ProfileID, r.staging)
	if err != nil {
		return err
	}
	r.held.holdForOutcome("members", memberScope.Abandon)
	members, err := newMemberStore(r.payload.JobID.String(), memberScope, archiveBound{r.limits})
	if err != nil {
		return err
	}
	members.observeReads("bundle", r.memberReads)
	if err := stageBundleArchive(ctx, archive, archiveSize, r.limits, members); err != nil {
		return err
	}
	members.Seal()
	verified, err := verifyBundle(ctx, members)
	if err != nil {
		return err
	}
	// Every preparation reads the bundle through this reader. It retires before
	// the final transaction begins, so steps 7 through 9 cannot reopen a bundle
	// member (Core 01 REQ-01-641).
	r.bundleReader = newRetiringMembers(verified.Members)
	verified.Members = r.bundleReader
	// Opaque payloads stay readable through their own view after the row
	// reader retires, limited to members preparation admitted.
	r.payloads = newPayloadMembers(members)
	r.memberScope, r.members, r.verified = memberScope, members, verified
	return nil
}

// complete prepares and commits the import inside the reference scope, then
// settles the attempt's outcome.
func (r *importRun) complete(attemptCtx, ctx context.Context, scope *reference_data.IncidentReferenceExecution) error {
	committed, err := r.prepareAndCommit(ctx, scope)
	return r.settleOutcome(attemptCtx, scope, committed, err)
}

// settleOutcome has the scope complete the release of everything held after
// the staged input, what staging acquired and what preparation added, then
// ends a job whose commit is proven absent with err's classified outcome. The
// outcome stands whatever a release leaves (Core 01 REQ-01-486): a committed
// import returns only its own result, and a verdict or a retryable conflict
// keeps its outcome. Only a fatal cleanup lifetime, which selected process
// termination, ends the attempt without one.
func (r *importRun) settleOutcome(attemptCtx context.Context, scope importCompletionScope, committed bool, err error) error {
	cleanupErr := r.held.releaseAfter(stagedInputResource, scope.CompleteCleanup)
	switch {
	case fatalFailure(err):
		return err
	case fatalFailure(cleanupErr):
		return cleanupErr
	case err == nil || committed:
		return err
	}
	return r.finishImportFailure(attemptCtx, scope, r.execution, err)
}

// prepareAndCommit reports whether the import committed. A commit whose
// finality is unknown keeps the resources the outcome may need for recovery.
func (r *importRun) prepareAndCommit(ctx context.Context, scope *reference_data.IncidentReferenceExecution) (bool, error) {
	var preparation importPreparation
	if err := r.observed(ctx, r.execution, func(ctx context.Context) (err error) {
		preparation, err = r.prepare(ctx, scope)
		return err
	}); err != nil {
		return false, err
	}
	coreParticipant := newImportTransactionParticipant(preparation.core, preparation.params, r.execution, r.verified.ManifestSHA256)
	participants := append([]crossownertransaction.Participant{coreParticipant}, preparation.extensions.Participants...)
	// The final-commit protocol starts here (EXT-REQ-219 step 3). Opens after
	// this point are bundle reopens that REQ-01-641 forbids.
	r.bundleReader.retire()
	r.payloads.closeAdmission()
	r.members.enterFinalTransaction()
	for _, store := range preparation.stores {
		store.enterFinalTransaction()
	}
	result, err := r.transactions.Execute(ctx, crossownertransaction.Operation{
		OperationID: r.payload.JobID.String(), NormalizedRequestSHA256: r.verified.ManifestSHA256,
		Participants: participants,
		Finalizer: importJobTransactionFinalizer{
			finalizer: r.jobFinalizer, execution: r.execution,
			manifestSHA256: r.verified.ManifestSHA256,
			publications:   append([]stagedobjects.PublicationPlan{preparation.core.stagedObjects.Plan()}, preparation.extensions.Publications...),
		},
	})
	if err != nil {
		if fatalFailure(err) {
			r.held.outcomeUnknown()
		}
		return false, err
	}
	// Execute has proved commit. The committed incident references the
	// prepared objects, so output-shape checks cannot authorize deleting them.
	// Only the extensions' preparation scratch is left to release.
	r.held.keep(corePreparationResource, extensionPreparationResource)
	r.held.hold(extensionScratchResource, preparation.extensions.committed)
	return true, committedImportResult(result, preparation.core.IncidentID)
}

// committedImportResult checks that a committed import's core participant
// reported the incident its preparation wrote. The commit is final either
// way: a mismatch is reported to the Jobs runner and ends no job.
func committedImportResult(result crossownertransaction.Result, incidentID uuid.UUID) error {
	value, ok := result.ParticipantValues[ImportTransactionParticipantID].(importTransactionResult)
	if !ok || value.IncidentID != incidentID {
		return errors.New("incident import committed result mismatch")
	}
	return nil
}

// prepare runs core and extension preparation. Each prepared state is held
// until the commit references it.
func (r *importRun) prepare(ctx context.Context, scope *reference_data.IncidentReferenceExecution) (importPreparation, error) {
	operationID := r.payload.JobID.String()
	requestID := importBundleRequestID(r.payload.JobID)
	params := importParams{
		Execution:          r.execution,
		ExecutionStarted:   r.started,
		ReferenceExecution: scope,
		ActorUserID:        r.payload.ActorUserID,
		PublishedAt:        r.now().UTC(),
		RequestID:          &requestID,
		OperationID:        r.payload.JobID,
		Payloads:           r.payloads,
	}
	rewritten, err := newMemberStore(operationID, r.memberScope, archiveBound{r.limits})
	if err != nil {
		return importPreparation{}, err
	}
	rewritten.observeReads("rewritten", r.memberReads)
	params.RewrittenMembers = rewritten
	// Core ports stage write-ready rows and attribution here while preparing;
	// the member scope abandons them after commit or failure.
	corePreparation, err := newMemberStore(operationID, r.memberScope, archiveBound{r.limits})
	if err != nil {
		return importPreparation{}, err
	}
	corePreparation.pathPrefix = "prepared/core/"
	corePreparation.observeReads("prepared", r.memberReads)
	params.PreparationMembers = corePreparation
	core, err := r.importer.prepareImport(ctx, r.verified, params)
	if err != nil {
		return importPreparation{}, err
	}
	r.held.holdForOutcome(corePreparationResource, core.cleanup)
	extensions, err := r.portability.prepareImport(ctx, PortabilityImportContext{
		OperationID: operationID, IncidentID: core.IncidentID, ActorUserID: r.payload.ActorUserID,
		Actors: core.importContext.Actors, PreparedSources: core,
	}, r.verified.Members)
	if err != nil {
		return importPreparation{}, err
	}
	r.held.holdForOutcome(extensionPreparationResource, extensions.abandon)
	return importPreparation{
		params: params, core: core, extensions: &extensions,
		stores: []*memberStore{rewritten, corePreparation},
	}, nil
}

// A handler return is not a durable outcome. Jobs may recover an interrupted
// attempt, including after cancellation or a lost completion acknowledgement.
// Only an authoritative terminal read permits deletion of its frozen input.
// Removing it here reclaims the space as the job ends; reconciliation clears
// the payload's reference, and removes the input of a job that ended without
// this handler.
func (w *incidentBundleWorker) removeTerminalImportInput(ctx context.Context, jobID uuid.UUID, reference BundleStagingRef) error {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), w.operationTimeout)
	defer cancel()
	ended, err := jobEnded(cleanupCtx, w.jobManager, jobID)
	if err != nil || !ended {
		return err
	}
	return w.storage.RemoveStaged(cleanupCtx, reference)
}
