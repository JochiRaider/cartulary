package reportcomposition

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition/deckpdf"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/renderprocess"
)

// The export Job's bounds. The renderer stage has the longer share; the
// rest of the Job reads the input, makes the images and stores the PDF.
const (
	exportJobTimeout      = 15 * time.Minute
	exportRenderTimeout   = 10 * time.Minute
	exportTerminalTimeout = 5 * time.Second
)

// ExportJobManager observes and reports on a running export Job.
type ExportJobManager interface {
	ObserveExecution(context.Context, jobs.Execution) (jobs.Resource, error)
}

// ExportJobTransactions are the Jobs reads the worker makes inside its own
// transactions.
type ExportJobTransactions interface {
	ExtensionFinalizationContextTx(context.Context, pgx.Tx, jobs.Execution) (jobs.ExtensionFinalizationContext, error)
}

// ExportJobRunner runs the export worker and wakes it for a new Job.
type ExportJobRunner interface {
	RegisterHandler(string, jobs.HandlerFunc) error
	Notify(uuid.UUID)
}

// ExportJobMutation is Report Composition's state change, which the shared
// extension finalizer commits with the Job's terminal state.
type ExportJobMutation func(context.Context, pgx.Tx) error

type ExportJobSuccess struct {
	Execution     jobs.Execution
	Completion    jobs.SuccessCompletion
	FinalCommitID string
	Mutate        ExportJobMutation
}

type ExportJobFailure struct {
	Execution  jobs.Execution
	Completion jobs.FailureCompletion
	Mutate     ExportJobMutation
	TimedOut   bool
}

type ExportJobCancellation struct {
	Execution  jobs.Execution
	Completion jobs.CancellationCompletion
	Mutate     ExportJobMutation
}

// ExportJobFinalizer is the port to the shared extension Job finalization
// transaction.
type ExportJobFinalizer interface {
	FinalizeExportJobSuccess(context.Context, ExportJobSuccess) (jobs.Resource, error)
	FinalizeExportJobFailure(context.Context, ExportJobFailure) (jobs.Resource, error)
	FinalizeExportJobCancellation(context.Context, ExportJobCancellation) (jobs.Resource, error)
}

// exportFailure is a failed export (REQ-RC-134): its Table 11-B reason and,
// when a slide is at fault, the slide and block.
type exportFailure struct {
	ReasonCode  string
	ImageReason string
	Construct   *string
	// SlideNumber counts from 1; 0 when no slide is at fault.
	SlideNumber int
	SlideID     string
	BlockID     string
}

func (f *exportFailure) Error() string {
	return fmt.Sprintf("reportcomposition: export failed: %s", f.ReasonCode)
}

func (f *exportFailure) at(index int, slide Slide, blockID string) {
	f.SlideNumber, f.SlideID, f.BlockID = index+1, slide.SlideID, blockID
}

// details are the Job error's Table 15-B details.
func (f *exportFailure) details() map[string]any {
	details := map[string]any{"reason_code": f.ReasonCode}
	if f.ImageReason != "" {
		details["image_reason"] = f.ImageReason
	}
	if f.SlideNumber > 0 {
		details["slide_number"] = f.SlideNumber
		details["slide_id"] = f.SlideID
	}
	if f.BlockID != "" {
		details["block_id"] = f.BlockID
	}
	if f.Construct != nil {
		details["construct"] = *f.Construct
	}
	return details
}

func failedWith(reasonCode string) *exportFailure { return &exportFailure{ReasonCode: reasonCode} }

var (
	errExportTooLarge = failedWith("export_too_large")
	errAccessLost     = failedWith("access_lost")
)

// exportWorker runs export Jobs (REQ-RC-131 to REQ-RC-135).
type exportWorker struct {
	db           dbport.DB
	intents      ResourceIntentAppender
	transactions ExportJobTransactions
	manager      ExportJobManager
	finalizer    ExportJobFinalizer
	images       ImageReader
	renderer     DeckRenderRuntime
	now          func() time.Time
	// ticks paces the checks that a render's Job is still running and not
	// asked to cancel.
	ticks func() (<-chan time.Time, func())
}

func (w *exportWorker) handle(parent context.Context, execution jobs.Execution) error {
	ctx, cancel := context.WithTimeout(parent, exportJobTimeout)
	defer cancel()
	job, err := w.manager.ObserveExecution(ctx, execution)
	if err != nil {
		return err
	}
	switch job.Status {
	case jobs.StatusRunning:
	case jobs.StatusCancelRequested:
		return w.cancel(parent, execution, jobs.Progress{Completed: 0, Total: job.Progress.Total})
	default:
		return nil
	}
	progress := jobs.Progress{Completed: 0, Total: job.Progress.Total}
	var input exportInput
	var deck Deck
	var rendered storedExport
	workErr, control := w.whileCurrent(ctx, execution, func(work context.Context) error {
		var err error
		if input, err = w.readAdmittedInput(work, execution); err != nil {
			return err
		}
		if deck, err = decodeStoredDeck(input.Document); err != nil {
			return err
		}
		rendered, err = w.render(work, input, deck)
		return err
	})
	if control != nil {
		return w.afterControl(ctx, parent, execution, progress, control)
	}
	var failure *exportFailure
	switch {
	case errors.As(workErr, &failure):
		return w.fail(parent, execution, failure, progress, false)
	case workErr != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) && parent.Err() == nil:
		return w.fail(parent, execution, failedWith("render_failed"), progress, true)
	case workErr != nil:
		// A fault of the server, such as an unreachable database or object
		// store, is neither the deck's nor the renderer's: the Jobs runtime
		// ends the attempt, and the next export start removes the input.
		return workErr
	}
	completed := progress
	if completed.Total != nil {
		completed.Completed = *completed.Total
	}
	_, err = w.finalizer.FinalizeExportJobSuccess(ctx, ExportJobSuccess{
		Execution: execution,
		Completion: jobs.SuccessCompletion{
			Progress: completed,
			ResultSummary: jobs.ResultSummary{
				Code:    exportedCode,
				Message: "Deck exported.",
				ResourceRefs: []jobs.ResourceRef{{
					Kind:  exportResourceKind,
					ID:    input.ExportID.String(),
					Route: exportRoute(input.IncidentID, input.CompositionID, input.ExportID),
				}},
			},
		},
		FinalCommitID: exportOperationKind + ":" + input.ExportID.String(),
		Mutate: func(ctx context.Context, tx pgx.Tx) error {
			actor, err := w.requireAccessTx(ctx, tx, execution)
			if err != nil {
				return err
			}
			_, err = storeExportTx(ctx, tx, w.intents, execution.JobID(), actor, rendered, w.now().UTC().Truncate(time.Microsecond))
			return err
		},
	})
	switch {
	case errors.Is(err, jobs.ErrCancellationRequested):
		return w.cancel(parent, execution, progress)
	case errors.As(err, &failure):
		return w.fail(parent, execution, failure, progress, false)
	}
	return err
}

// render makes the images and draws the deck.
func (w *exportWorker) render(ctx context.Context, input exportInput, deck Deck) (storedExport, error) {
	images, err := w.makeImages(ctx, input.IncidentID, deck)
	if err != nil {
		return storedExport{}, err
	}
	return renderDeck(ctx, w.renderer, input.Document, deck, input.Pages, images)
}

// renderDeck runs the deck stage in the renderer and checks its answer and
// the PDF.
func renderDeck(ctx context.Context, renderer DeckRenderRuntime, document storedDocument, deck Deck, pages string, images []deckStageImage) (storedExport, error) {
	expected := expectedPages(deck, pages)
	request, err := newDeckStageRequest(document, pages, expected, images)
	if err != nil {
		return storedExport{}, err
	}
	stageCtx, cancel := context.WithTimeout(ctx, exportRenderTimeout)
	defer cancel()
	result, err := renderer.Run(stageCtx, request, []renderprocess.Output{{Path: deckStageOutput, MaxBytes: maxExportPDFBytes, Optional: true}})
	if errors.Is(err, renderprocess.ErrOutputLimit) && !errors.Is(err, renderprocess.ErrCleanup) {
		return storedExport{}, errExportTooLarge
	}
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return storedExport{}, ctxErr
		}
		return storedExport{}, failedWith("render_failed")
	}
	if len(result.NetworkObservations) != 1 {
		return storedExport{}, failedWith("render_failed")
	}
	if observation := result.NetworkObservations[0]; !observation.Allowed || observation.Kind != "loopback_allowed" || observation.DestinationClass != "loopback" || observation.Count < 1 {
		return storedExport{}, failedWith("render_failed")
	}
	pdf, present := result.Files[deckStageOutput]
	answer, err := decodeDeckStageResult(result.Protocol, document, images, present)
	if err != nil {
		return storedExport{}, failedWith("render_failed")
	}
	if answer.Outcome == "refused" {
		failure, err := refusalFailure(deck, *answer.Refusal)
		if err != nil {
			return storedExport{}, failedWith("render_failed")
		}
		return storedExport{}, &failure
	}
	sum := sha256.Sum256(pdf)
	digest := hex.EncodeToString(sum[:])
	summary, err := deckpdf.Inspect(pdf)
	if err != nil || *answer.PDFSHA256 != digest || *answer.PageCount != expected || summary.Pages != expected || len(pdf) == 0 {
		return storedExport{}, failedWith("render_failed")
	}
	return storedExport{PDF: pdf, PDFSHA256: digest, PageCount: expected}, nil
}

// makeImages makes every image block's pixels in slide order, within
// REQ-RC-133's image bounds.
func (w *exportWorker) makeImages(ctx context.Context, incidentID uuid.UUID, deck Deck) ([]deckStageImage, error) {
	var images []deckStageImage
	var total int
	for index, slide := range deck.Slides {
		for _, row := range slide.Rows {
			for _, column := range row.Columns {
				for _, block := range column.Blocks {
					if block.Image == nil {
						continue
					}
					if len(images) == maxExportImages {
						return nil, errExportTooLarge
					}
					png, failure, err := exportImagePNG(ctx, w.images, incidentID, *block.Image)
					if err != nil {
						return nil, err
					}
					if failure != nil {
						failed := &exportFailure{ReasonCode: failure.ReasonCode, ImageReason: failure.ImageReason}
						failed.at(index, slide, block.BlockID)
						return nil, failed
					}
					if total += len(png); total > maxExportImageBytes {
						return nil, errExportTooLarge
					}
					images = append(images, stageImage(block.BlockID, png))
				}
			}
		}
	}
	return images, nil
}

// readAdmittedInput reads the Job's frozen input after REQ-RC-131's first
// check, in the transaction that fences the execution and locks the
// requester's membership while it reads.
func (w *exportWorker) readAdmittedInput(ctx context.Context, execution jobs.Execution) (exportInput, error) {
	tx, err := w.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return exportInput{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := w.requireAccessTx(ctx, tx, execution); err != nil {
		return exportInput{}, err
	}
	input, err := readExportInput(ctx, tx, execution.JobID())
	if err != nil {
		return exportInput{}, err
	}
	return input, tx.Commit(ctx)
}

// requireAccessTx derives the requester from the Job's fenced admission and
// requires an active user with at least the start route's role in the
// incident (REQ-RC-131). It returns the requester.
func (w *exportWorker) requireAccessTx(ctx context.Context, tx pgx.Tx, execution jobs.Execution) (uuid.UUID, error) {
	metadata, err := w.transactions.ExtensionFinalizationContextTx(ctx, tx, execution)
	if err != nil {
		return uuid.Nil, err
	}
	if metadata.Definition.JobKind != ExportJobKind || metadata.Scope.Kind != jobs.ScopeKindIncident ||
		metadata.Scope.IncidentID == nil || metadata.ActorUserID == uuid.Nil {
		return uuid.Nil, jobs.ErrInvalidJobDefinition
	}
	_, err = admission.NewChecker(w.db).CheckTx(ctx, tx, *metadata.Scope.IncidentID, metadata.ActorUserID,
		admission.Requirement{AllowedRoles: editorRole.roles, Lifecycle: admission.LifecycleAny})
	var denied *admission.Denied
	if errors.As(err, &denied) {
		return uuid.Nil, errAccessLost
	}
	if err != nil {
		return uuid.Nil, err
	}
	active, err := authn.NewStore(w.db).IsActiveUserTx(ctx, tx, metadata.ActorUserID)
	if err != nil {
		return uuid.Nil, err
	}
	if !active {
		return uuid.Nil, errAccessLost
	}
	return metadata.ActorUserID, nil
}

// whileCurrent runs work while checking each tick that the Job still runs.
// A cancel request or a lost execution cancels the work and is returned as
// control; the work has stopped when it returns.
func (w *exportWorker) whileCurrent(ctx context.Context, execution jobs.Execution, work func(context.Context) error) (error, error) {
	workCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- work(workCtx) }()
	ticks, stop := w.ticks()
	defer stop()
	interrupt := func(control error) (error, error) {
		cancel()
		return <-done, control
	}
	for {
		select {
		case result := <-done:
			if errors.Is(ctx.Err(), context.Canceled) {
				return result, ctx.Err()
			}
			return result, nil
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return <-done, nil
			}
			return interrupt(ctx.Err())
		case <-ticks:
			resource, err := w.manager.ObserveExecution(ctx, execution)
			if err != nil {
				return interrupt(err)
			}
			switch resource.Status {
			case jobs.StatusRunning:
			case jobs.StatusCancelRequested:
				return interrupt(jobs.ErrCancellationRequested)
			default:
				return interrupt(jobs.ErrExecutionLost)
			}
		}
	}
}

func (w *exportWorker) afterControl(ctx, parent context.Context, execution jobs.Execution, progress jobs.Progress, control error) error {
	if errors.Is(control, jobs.ErrCancellationRequested) {
		return w.cancel(parent, execution, progress)
	}
	return control
}

// fail ends the Job with composition_export_failed and removes its frozen
// input; nothing is stored (REQ-RC-134).
func (w *exportWorker) fail(parent context.Context, execution jobs.Execution, failure *exportFailure, progress jobs.Progress, timedOut bool) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), exportTerminalTimeout)
	defer cancel()
	_, err := w.finalizer.FinalizeExportJobFailure(ctx, ExportJobFailure{
		Execution: execution,
		TimedOut:  timedOut,
		Completion: jobs.FailureCompletion{
			Progress: progress,
			ErrorSummary: jobs.ErrorSummary{
				Code: exportFailedCode, Message: "Deck export failed.", Details: failure.details(),
			},
		},
		Mutate: func(ctx context.Context, tx pgx.Tx) error { return deleteExportInputTx(ctx, tx, execution.JobID()) },
	})
	if errors.Is(err, jobs.ErrCancellationRequested) {
		return w.cancel(parent, execution, progress)
	}
	return err
}

// cancel ends a Job whose cancellation was requested and removes its frozen
// input; nothing is stored.
func (w *exportWorker) cancel(parent context.Context, execution jobs.Execution, progress jobs.Progress) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), exportTerminalTimeout)
	defer cancel()
	_, err := w.finalizer.FinalizeExportJobCancellation(ctx, ExportJobCancellation{
		Execution: execution,
		Completion: jobs.CancellationCompletion{
			Progress:      progress,
			ResultSummary: jobs.ResultSummary{Code: "job_canceled", Message: "Deck export canceled."},
		},
		Mutate: func(ctx context.Context, tx pgx.Tx) error { return deleteExportInputTx(ctx, tx, execution.JobID()) },
	})
	return err
}

func exportRoute(incidentID, compositionID, exportID uuid.UUID) string {
	return "/api/v1/incidents/" + incidentID.String() + "/report-compositions/" + compositionID.String() + "/exports/" + exportID.String()
}

func everySecond() (<-chan time.Time, func()) {
	ticker := time.NewTicker(time.Second)
	return ticker.C, ticker.Stop
}
