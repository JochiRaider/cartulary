package incidentbundles

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

// publishedBundleResource names the archive an export attempt published. The
// committed descriptor references it; a proven-absent commit leaves it
// unreferenced, and the attempt removes it. Each attempt publishes under its
// own bundle ID, recorded before the archive is written, so reconciliation
// removes the archive of an attempt that stopped before settling it.
const publishedBundleResource = "published bundle"

// exportStagingResource names the export attempt's staged member scope, held
// before the build writes into it and released when the attempt ends.
const exportStagingResource = "export staging"

// exportRun is one attempt of an export job.
type exportRun struct {
	*incidentBundleWorker
	execution jobs.Execution
	payload   exportPayload
	held      heldResources
}

func (w *incidentBundleWorker) executeExportJob(ctx context.Context, execution jobs.Execution, payload exportPayload) error {
	run := &exportRun{incidentBundleWorker: w, execution: execution, payload: payload}
	return run.end(ctx, run.run(ctx))
}

// end releases what the attempt still holds and returns the attempt's result.
func (r *exportRun) end(ctx context.Context, err error) error {
	r.held.release(ctx, r.operationTimeout)
	return err
}

func (r *exportRun) run(ctx context.Context) error {
	incidentID := r.payload.IncidentID
	if claimed, err := r.prepareClaimedJob(ctx, r.execution); !claimed {
		return err
	}
	var selection exportSelection
	if err := json.Unmarshal(r.payload.RequestJSON, &selection); err != nil {
		return r.fail(ctx, r.execution, exportJob, err)
	}
	bundleID := uuid.New()
	// PostgreSQL keeps microseconds, so the manifest and the descriptor name
	// one instant only at that precision.
	exportedAt := r.now().UTC().Truncate(time.Microsecond)
	var archive bundleArchive
	var published PublishedBundle
	err := r.observed(ctx, r.execution, func(ctx context.Context) error {
		scope, err := stagedobjects.NewScope(exportOperationID(bundleID), ProfileID, r.staging)
		if err != nil {
			return err
		}
		r.held.hold(exportStagingResource, scope.Abandon)
		if archive, err = r.exporter.build(ctx, scope, incidentID, selection, bundleID, exportedAt); err != nil {
			return err
		}
		if err = r.store.recordExportIntent(ctx, r.execution, r.payload.JobID, bundleID); err != nil {
			return err
		}
		published, err = r.storage.Publish(ctx, bundleID, r.limits.storedArchiveBytes(), func(destination io.Writer) error {
			return writeZIPMembers(ctx, destination, archive.members)
		})
		if err != nil {
			return err
		}
		r.holdPublished(published.BundleStorageRef)
		return nil
	})
	if err != nil {
		if fatalFailure(err) {
			// Grace exhaustion selected process termination; publish nothing.
			return err
		}
		return r.fail(ctx, r.execution, exportJob, err)
	}
	completeParams := exportCompleteParams{
		JobID: r.payload.JobID, IncidentID: incidentID, BundleID: bundleID, ExportedAt: exportedAt,
		ManifestSHA256:       archive.ManifestSHA256,
		ReferencePackMode:    archive.Manifest.ReferencePackMode,
		OptionalSections:     archive.Manifest.OptionalSections,
		RequiredCapabilities: archive.Manifest.RequiredCapabilities,
		BundleSHA256:         published.SHA256, BundleByteSize: published.ByteSize,
		BundleStorageRef: published.BundleStorageRef,
	}
	_, err = r.jobFinalizer.FinalizeIncidentBundleJobSuccess(ctx, JobSuccessFinalization{
		Execution:  r.execution,
		Completion: exportSuccessCompletion(bundleID),
		FinalCommitID: "incident_portability.export:" +
			bundleID.String() + ":" + archive.ManifestSHA256,
		Mutate: func(ctx context.Context, tx pgx.Tx) error {
			found, lockErr := r.publicationLock.LockIncidentTx(ctx, tx, incidentID)
			if lockErr != nil {
				return lockErr
			}
			if !found {
				return errNotFound
			}
			if guardErr := r.portability.validatePublication(ctx, tx, incidentID); guardErr != nil {
				return guardErr
			}
			return r.store.completeExportDescriptorTx(ctx, tx, completeParams)
		},
	})
	return r.finalized(ctx, err)
}

// holdPublished holds the archive the attempt published until its outcome
// settles it.
func (r *exportRun) holdPublished(reference BundleStorageRef) {
	r.held.holdForOutcome(publishedBundleResource, func(ctx context.Context) error {
		return r.storage.RemovePublished(ctx, reference)
	})
}

// finalized settles the published archive once success finalization returns
// err. A committed descriptor references the archive. An indeterminate commit
// leaves the job and its archive to Jobs recovery. A proven-absent commit
// ends the job with the classified failure, and the attempt's release removes
// the archive it published.
func (r *exportRun) finalized(ctx context.Context, err error) error {
	switch {
	case err == nil:
		r.held.keep(publishedBundleResource)
		return nil
	case errors.Is(err, ErrJobFinalizationIndeterminate):
		r.held.outcomeUnknown()
		return err
	}
	return r.fail(ctx, r.execution, exportJob, err)
}
