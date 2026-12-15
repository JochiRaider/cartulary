package incidentbundles

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

// publishedBundleResource names the archive an export attempt published. The
// committed descriptor references it; a proven-absent commit leaves it
// unreferenced, and the attempt removes it. Each attempt publishes under its
// own bundle ID, recorded before the archive is written, so reconciliation
// removes the archive of an attempt that stopped before settling it.
const publishedBundleResource = "published bundle"

// exportRun is one attempt of an export job.
type exportRun struct {
	*incidentBundleWorker
	execution jobs.Execution
	payload   jobPayload
	held      heldResources
}

func (w *incidentBundleWorker) executeExportJob(ctx context.Context, execution jobs.Execution, payload jobPayload) error {
	run := &exportRun{incidentBundleWorker: w, execution: execution, payload: payload}
	return run.end(ctx, run.run(ctx))
}

// end releases what the attempt still holds and joins the release errors to
// the attempt's result.
func (r *exportRun) end(ctx context.Context, err error) error {
	return errors.Join(err, r.held.release(ctx))
}

func (r *exportRun) run(ctx context.Context) error {
	if r.payload.IncidentID == nil {
		return r.fail(ctx, r.execution, exportJob, errors.New("incident bundle export job has no incident"))
	}
	incidentID := *r.payload.IncidentID
	if claimed, err := r.prepareClaimedJob(ctx, r.execution); !claimed {
		return err
	}
	var normalized struct {
		ReferencePackMode    string   `json:"reference_pack_mode"`
		OptionalSections     []string `json:"optional_sections"`
		RequiredCapabilities []string `json:"required_capabilities"`
	}
	if err := json.Unmarshal(r.payload.RequestJSON, &normalized); err != nil {
		return r.fail(ctx, r.execution, exportJob, err)
	}
	request := exportRequest{
		IncidentID:           incidentID,
		ReferencePackMode:    normalized.ReferencePackMode,
		OptionalSections:     normalized.OptionalSections,
		RequiredCapabilities: normalized.RequiredCapabilities,
	}
	bundleID := uuid.New()
	exportedAt := r.now().UTC()
	var built builtIncidentBundle
	var published PublishedBundle
	err := r.observed(ctx, r.execution, func(ctx context.Context) error {
		var err error
		if built, err = r.exporter.build(ctx, incidentID, request, bundleID, exportedAt); err != nil {
			return err
		}
		r.held.hold("export staging", built.scope.Abandon)
		if err = r.store.recordExportIntent(ctx, r.execution, r.payload.JobID, bundleID); err != nil {
			return err
		}
		published, err = r.storage.Publish(ctx, bundleID, incidentBundleArchiveByteLimit(r.limits.IncidentBundles.MaxExtractedBytes), built.Archive.Write)
		if err != nil {
			return err
		}
		r.holdPublished(published.BundleStorageRef)
		return nil
	})
	if err != nil {
		if fatalImportFailure(err) {
			// Grace exhaustion selected process termination; publish nothing.
			return err
		}
		return r.fail(ctx, r.execution, exportJob, err)
	}
	completeParams := exportCompleteParams{
		JobID: r.payload.JobID, ActorUserID: r.payload.ActorUserID,
		IncidentID: incidentID, BundleID: bundleID, ExportedAt: exportedAt,
		ManifestSHA256:       built.Archive.ManifestSHA256,
		ReferencePackMode:    built.Archive.Manifest.ReferencePackMode,
		OptionalSections:     built.Archive.Manifest.OptionalSections,
		RequiredCapabilities: built.Archive.Manifest.RequiredCapabilities,
		BundleSHA256:         published.SHA256, BundleByteSize: published.ByteSize,
		BundleStorageRef: published.BundleStorageRef, ManifestFiles: built.Archive.Manifest.Files,
	}
	_, err = r.jobFinalizer.FinalizeIncidentBundleJobSuccess(ctx, JobSuccessFinalization{
		Execution:  r.execution,
		Completion: exportSuccessCompletion(bundleID),
		FinalCommitID: "incident_portability.export:" +
			bundleID.String() + ":" + built.Archive.ManifestSHA256,
		Mutate: func(ctx context.Context, tx pgx.Tx) error {
			found, lockErr := r.publicationLock.LockIncidentTx(ctx, tx, incidentID)
			if lockErr != nil {
				return lockErr
			}
			if !found {
				return errNotFound
			}
			if guardErr := r.portability.ValidatePublication(ctx, tx, incidentID); guardErr != nil {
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
