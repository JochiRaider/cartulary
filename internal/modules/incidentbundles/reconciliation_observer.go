package incidentbundles

import (
	"context"
	"errors"
)

// ReconciliationObserver reports each storage reconciliation sweep, the
// module's only unattended work. Begin starts one sweep and returns the
// context its passes run in; the returned function ends it with the sweep's
// closed outcome. The observer never receives an identifier, a storage
// reference or an error's text (OpenTelemetry NLSpec OTEL-REQ-060), and
// nothing it does changes a sweep's outcome or the startup decision.
type ReconciliationObserver interface {
	BeginReconciliation(context.Context) (context.Context, func(ReconciliationResult))
}

// ReconciliationResult is a sweep's closed outcome.
type ReconciliationResult string

const (
	ReconciliationSucceeded ReconciliationResult = "success"
	ReconciliationFailed    ReconciliationResult = "failed"
	ReconciliationTimedOut  ReconciliationResult = "timeout"
	ReconciliationCanceled  ReconciliationResult = "canceled"
)

// ReconciliationResults lists every outcome, in the order the OpenTelemetry
// NLSpec names them.
func ReconciliationResults() []ReconciliationResult {
	return []ReconciliationResult{ReconciliationSucceeded, ReconciliationFailed, ReconciliationTimedOut, ReconciliationCanceled}
}

// reconciliationResult classifies a sweep: shutdown cancels it, a pass that
// ran out of its budget times it out, and any other error fails it, an
// unexpected stored object included.
func reconciliationResult(ctx context.Context, err error) ReconciliationResult {
	switch {
	case err == nil:
		return ReconciliationSucceeded
	case ctx.Err() != nil:
		return ReconciliationCanceled
	case errors.Is(err, context.DeadlineExceeded):
		return ReconciliationTimedOut
	default:
		return ReconciliationFailed
	}
}
