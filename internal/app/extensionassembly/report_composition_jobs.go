package extensionassembly

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
	"github.com/JochiRaider/cartulary/internal/platform/extensionstore"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

// ReportCompositionReceiptReconciler is the receipt owner of Report
// Composition's export Jobs: the export start route's receipt carries the
// common Job resource.
type ReportCompositionReceiptReconciler struct{}

func (ReportCompositionReceiptReconciler) ReconcileFinalIdempotencyOutcomeTx(ctx context.Context, tx pgx.Tx, key jobs.RouteIdempotencyKey, requestHash []byte, resource jobs.Resource) (bool, error) {
	if key.RouteKey != "report_compositions.exports.start" {
		return false, errors.New("report composition finalizer has no receipt owner for route")
	}
	return (JobOwnerTransactionAdapters{}).ReconcileFinalIdempotencyOutcomeTx(ctx, tx, key, requestHash, resource)
}

type reportCompositionExportJobFinalizer struct {
	finalizer *extensionstore.OwnerFinalizer
}

// NewReportCompositionExportJobFinalizer ends export Jobs through the shared
// extension finalization transaction.
func NewReportCompositionExportJobFinalizer(finalizer *extensionstore.OwnerFinalizer) reportcomposition.ExportJobFinalizer {
	if finalizer == nil {
		return nil
	}
	return reportCompositionExportJobFinalizer{finalizer: finalizer}
}

func (adapter reportCompositionExportJobFinalizer) FinalizeExportJobSuccess(ctx context.Context, request reportcomposition.ExportJobSuccess) (jobs.Resource, error) {
	return adapter.finalizer.FinalizeSuccess(ctx, extensionstore.JobFinalizationRequest{
		Execution: request.Execution, Completion: request.Completion,
		FinalCommitID: request.FinalCommitID,
		Mutate:        extensionstore.OwnerMutation(request.Mutate),
	})
}

func (adapter reportCompositionExportJobFinalizer) FinalizeExportJobFailure(ctx context.Context, request reportcomposition.ExportJobFailure) (jobs.Resource, error) {
	failure := extensionstore.JobFailureFinalizationRequest{
		Execution: request.Execution, Completion: request.Completion,
		Mutate: extensionstore.OwnerMutation(request.Mutate),
	}
	if request.TimedOut {
		return adapter.finalizer.FinalizeTimeout(ctx, failure)
	}
	return adapter.finalizer.FinalizeFailure(ctx, failure)
}

func (adapter reportCompositionExportJobFinalizer) FinalizeExportJobCancellation(ctx context.Context, request reportcomposition.ExportJobCancellation) (jobs.Resource, error) {
	return adapter.finalizer.FinalizeCancellation(ctx, extensionstore.JobCancellationFinalizationRequest{
		Execution: request.Execution, Completion: request.Completion,
		Mutate: extensionstore.OwnerMutation(request.Mutate),
	})
}
