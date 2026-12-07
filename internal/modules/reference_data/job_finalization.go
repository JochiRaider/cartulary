package reference_data

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

var ErrJobFinalizationIndeterminate = errors.New("reference pack job finalization is indeterminate")

// JobMutation is the owner's state change that commits in the transaction of
// a terminal Job transition: success, failure, timeout or cancellation.
type JobMutation func(context.Context, pgx.Tx) error

type JobSuccessFinalization struct {
	Execution     jobs.Execution
	Completion    jobs.SuccessCompletion
	FinalCommitID string
	Mutate        JobMutation
}

type JobFailureFinalization struct {
	Execution  jobs.Execution
	Completion jobs.FailureCompletion
	Mutate     JobMutation
}

type JobCancellationFinalization struct {
	Execution  jobs.Execution
	Completion jobs.CancellationCompletion
	Mutate     JobMutation
}

// ActionFinalizer commits an owner mutation that runs without a Job. When the
// commit outcome is uncertain, the callback reports whether the mutation
// committed.
type ActionFinalizer interface {
	FinalizeReferencePackAction(context.Context, pgx.Tx, func(context.Context) (bool, error)) error
}

// JobSuccessFinalizer is the Reference Pack-owned port for every terminal Job
// transition; the name follows the port of the other extension owners.
// Application assembly adapts the shared proof store without exposing that
// store or Extensions-owned persistence to the profile implementation.
type JobSuccessFinalizer interface {
	ActionFinalizer
	FinalizeReferencePackJobSuccess(context.Context, JobSuccessFinalization) (jobs.Resource, error)
	FinalizeReferencePackJobFailure(context.Context, JobFailureFinalization) (jobs.Resource, error)
	FinalizeReferencePackJobTimeout(context.Context, JobFailureFinalization) (jobs.Resource, error)
	FinalizeReferencePackJobCancellation(context.Context, JobCancellationFinalization) (jobs.Resource, error)
}
