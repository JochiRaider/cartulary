package reporting

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

type compositionPreviewJobPort struct {
	runner       reportingJobRunner
	transactions reportingJobAdmission
	references   reference_data.RetainedBindingValidator
	graphs       *GraphSourceRegistry
	templates    *TemplatePackRegistry
}

func NewCompositionPreviewJobPort(runner reportingJobRunner, transactions reportingJobAdmission, references reference_data.RetainedBindingValidator, templates *TemplatePackRegistry, providers ...GraphSourceProvider) (reportcomposition.PreviewJobPort, error) {
	if runner == nil || transactions == nil || references == nil || templates == nil {
		return nil, errors.New("reporting composition preview port requires job runner and transaction service")
	}
	graphs, err := NewGraphSourceRegistry(providers...)
	if err != nil {
		return nil, err
	}
	return compositionPreviewJobPort{runner: runner, transactions: transactions, references: references, graphs: graphs, templates: templates}, nil
}

// AdmitPreviewJob queues a preview Job scoped to the source's incident,
// submitted by its creator at its creation time.
func (port compositionPreviewJobPort) AdmitPreviewJob(
	ctx context.Context,
	tx pgx.Tx,
	request reportcomposition.PreviewJobAdmission,
) (uuid.UUID, error) {
	source := request.Source
	key := request.IdempotencyKey
	normalized, apiErr := reportcomposition.DecodeNormalizedPreviewRequest(request.Normalized)
	if apiErr != nil || key.RouteKey != "report_compositions.preview" || key.ActorUserID != source.CreatedByUserID || key.ScopeKey != source.CompositionID.String() || key.ClientTxnID != normalized.ClientTxnID {
		return uuid.Nil, errors.New("reporting: inconsistent preview idempotency")
	}
	payload, err := buildPreviewAdmissionTx(ctx, port.transactions, tx, source, request.Normalized, port.templates)
	if err != nil {
		return uuid.Nil, err
	}
	if err := port.references.ValidateBindingTx(ctx, tx, payload.ReferencePacks); err != nil {
		return uuid.Nil, err
	}
	scope := jobs.Scope{Kind: jobs.ScopeKindIncident, IncidentID: &source.IncidentID}
	admission, err := jobs.NewExtensionJobAdmission(
		ProfileID,
		jobs.NewRouteIdempotencyKey(key.RouteKey, key.ActorUserID, key.ScopeKey, key.ClientTxnID),
		scope,
		request.Normalized,
	)
	if err != nil {
		return uuid.Nil, err
	}
	resource, err := port.transactions.CreateQueuedTx(ctx, tx, jobs.EnqueueParams{
		JobKind:           CompositionPreviewJobKind,
		Scope:             scope,
		SubmittedByUserID: source.CreatedByUserID,
		Cancelable:        true,
		Progress:          jobs.Progress{Completed: 0},
		Extension:         admission,
	}, source.CreatedAt.UTC())
	if err != nil {
		return uuid.Nil, err
	}
	jobID, err := uuid.Parse(resource.JobID)
	if err != nil {
		return uuid.Nil, err
	}
	refs, err := decodeSourceProjectionRefs(payload.GraphProjectionRefs)
	if err != nil {
		return uuid.Nil, err
	}
	payload.GraphSources, err = port.graphs.FreezeTx(ctx, tx, source.IncidentID, refs)
	if err != nil {
		var rejected *InvalidReleaseRequestError
		if errors.As(err, &rejected) {
			return uuid.Nil, reportcomposition.ErrPreviewInputRejected
		}
		return uuid.Nil, err
	}
	payload.GraphSourcesSHA256, err = graphSourcesDigest(payload.GraphSources)
	if err != nil {
		return uuid.Nil, err
	}
	if err := insertRenderAdmissionTx(ctx, tx, jobID, reportingJobKindCompositionPreview, source.CreatedAt, payload); err != nil {
		return uuid.Nil, err
	}
	return jobID, nil
}

func (port compositionPreviewJobPort) DispatchPreviewJob(jobID uuid.UUID) {
	port.runner.Notify(jobID)
}
