package incidentbundles

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/crossownertransaction"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

var ErrJobFinalizationIndeterminate = errors.New("incident bundle job finalization is indeterminate")

type JobFinalizationMutation func(context.Context, pgx.Tx) error

type JobSuccessFinalization struct {
	Publications  []stagedobjects.PublicationPlan
	Execution     jobs.Execution
	Completion    jobs.SuccessCompletion
	FinalCommitID string
	Mutate        JobFinalizationMutation
}

type JobFailureFinalization struct {
	Execution  jobs.Execution
	Completion jobs.FailureCompletion
	Mutate     JobFinalizationMutation
}

type JobCancellationFinalization struct {
	Execution  jobs.Execution
	Completion jobs.CancellationCompletion
	Mutate     JobFinalizationMutation
}

// JobSuccessFinalizer is the Incident Bundles-owned port that writes a job's
// terminal outcome: success, with or without the cross-owner transaction,
// failure, timeout or cancellation. Application assembly adapts the shared
// proof store while keeping physical transaction access out of the module.
type JobSuccessFinalizer interface {
	FinalizeIncidentBundleJobSuccess(context.Context, JobSuccessFinalization) (jobs.Resource, error)
	FinalizeIncidentBundleJobSuccessTx(context.Context, crossownertransaction.FinalizationCapability, JobSuccessFinalization) (jobs.Resource, error)
	FinalizeIncidentBundleJobFailure(context.Context, JobFailureFinalization) (jobs.Resource, error)
	FinalizeIncidentBundleJobTimeout(context.Context, JobFailureFinalization) (jobs.Resource, error)
	FinalizeIncidentBundleJobCancellation(context.Context, JobCancellationFinalization) (jobs.Resource, error)
}

type importJobTransactionFinalizer struct {
	publications   []stagedobjects.PublicationPlan
	finalizer      JobSuccessFinalizer
	execution      jobs.Execution
	manifestSHA256 string
}

func (f importJobTransactionFinalizer) Publish(
	ctx context.Context,
	capability crossownertransaction.FinalizationCapability,
	values map[string]any,
) error {
	result, ok := values[ImportTransactionParticipantID].(importTransactionResult)
	if !ok || result.IncidentID == uuid.Nil {
		return crossownertransaction.ErrWrite
	}
	_, err := f.finalizer.FinalizeIncidentBundleJobSuccessTx(
		ctx,
		capability,
		JobSuccessFinalization{
			Execution:    f.execution,
			Publications: f.publications,
			Completion:   importSuccessCompletion(result.IncidentID),
			FinalCommitID: "incident_portability.import:" +
				result.IncidentID.String() + ":" + f.manifestSHA256,
		},
	)
	return err
}
