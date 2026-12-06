package extensionassembly

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/extensionstore"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

// referencePackMutationFinalizer commits Reference Pack owner mutations that
// run without a Job: Base reconciliation, integrity invalidation and terminal
// Job reconciliation. It uses Extensions' commit-proof rules.
type referencePackMutationFinalizer struct {
	finalizer *extensionstore.OwnerFinalizer
}

// referencePackJobFinalizer adds lifecycle Job finalization to the mutation
// finalizer. It is built only from a store-backed owner finalizer, so a Job
// path can never reach a mutation-only adapter.
type referencePackJobFinalizer struct {
	referencePackMutationFinalizer
}

// NewReferencePackMutationFinalizer keeps Base integrity mutations available
// when the administration profile is unclaimed.
func NewReferencePackMutationFinalizer(fatalSink func(error)) (reference_data.ActionFinalizer, error) {
	finalizer, err := extensionstore.NewOwnerMutationFinalizer(fatalSink)
	if err != nil {
		return nil, err
	}
	return referencePackMutationFinalizer{finalizer: finalizer}, nil
}

func NewReferencePackJobSuccessFinalizer(finalizer *extensionstore.OwnerFinalizer) (reference_data.JobSuccessFinalizer, error) {
	if finalizer == nil {
		return nil, errors.New("reference pack: store-backed job finalizer required")
	}
	return referencePackJobFinalizer{referencePackMutationFinalizer{finalizer: finalizer}}, nil
}

// jobFinalizationError classifies an indeterminate Job finalization commit
// under the Reference Pack sentinel and keeps the store's cause.
func jobFinalizationError(err error) error {
	if errors.Is(err, extensionstore.ErrIndeterminateCommit) {
		return fmt.Errorf("%w: %v", reference_data.ErrJobFinalizationIndeterminate, err)
	}
	return err
}

func (adapter referencePackJobFinalizer) FinalizeReferencePackJobSuccess(ctx context.Context, request reference_data.JobSuccessFinalization) (jobs.Resource, error) {
	resource, err := adapter.finalizer.FinalizeSuccess(ctx, extensionstore.JobFinalizationRequest{Execution: request.Execution, Completion: request.Completion, FinalCommitID: request.FinalCommitID, Mutate: extensionstore.OwnerMutation(request.Mutate)})
	return resource, jobFinalizationError(err)
}

func (adapter referencePackJobFinalizer) FinalizeReferencePackJobFailure(ctx context.Context, request reference_data.JobFailureFinalization) (jobs.Resource, error) {
	resource, err := adapter.finalizer.FinalizeFailure(ctx, extensionstore.JobFailureFinalizationRequest{Execution: request.Execution, Completion: request.Completion, Mutate: extensionstore.OwnerMutation(request.Mutate)})
	return resource, jobFinalizationError(err)
}

func (adapter referencePackJobFinalizer) FinalizeReferencePackJobTimeout(ctx context.Context, request reference_data.JobFailureFinalization) (jobs.Resource, error) {
	resource, err := adapter.finalizer.FinalizeTimeout(ctx, extensionstore.JobFailureFinalizationRequest{Execution: request.Execution, Completion: request.Completion, Mutate: extensionstore.OwnerMutation(request.Mutate)})
	return resource, jobFinalizationError(err)
}

func (adapter referencePackJobFinalizer) FinalizeReferencePackJobCancellation(ctx context.Context, request reference_data.JobCancellationFinalization) (jobs.Resource, error) {
	resource, err := adapter.finalizer.FinalizeCancellation(ctx, extensionstore.JobCancellationFinalizationRequest{Execution: request.Execution, Completion: request.Completion, Mutate: extensionstore.OwnerMutation(request.Mutate)})
	return resource, jobFinalizationError(err)
}

// FinalizeReferencePackAction reports an indeterminate owner-mutation commit
// as the bare sentinel; callers classify it as fatal.
func (adapter referencePackMutationFinalizer) FinalizeReferencePackAction(ctx context.Context, tx pgx.Tx, proof func(context.Context) (bool, error)) error {
	err := adapter.finalizer.CommitOwnerMutation(ctx, tx, proof)
	if errors.Is(err, extensionstore.ErrIndeterminateCommit) {
		return reference_data.ErrJobFinalizationIndeterminate
	}
	return err
}
