package reference_data

import (
	"context"
	"errors"

	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

// OperationObserver receives only closed tokens. Request data and errors never
// cross this port; telemetry failure cannot change an operation's result.
type OperationObserver interface {
	BeginReferenceOperation(context.Context, string) (context.Context, func(string))
}

// operationName is one name of the closed operation vocabulary. Observers emit
// no signal for any other name.
type operationName string

const (
	operationImport        operationName = "reference_pack.import"
	operationVerify        operationName = "reference_pack.verify"
	operationReverify      operationName = "reference_pack.reverify"
	operationActivate      operationName = "reference_pack.activate"
	operationDisable       operationName = "reference_pack.disable"
	operationRefresh       operationName = "reference_pack.refresh"
	operationReconcile     operationName = "reference_pack.reconcile"
	operationRemove        operationName = "reference_pack.remove"
	operationInvalidate    operationName = "reference_pack.invalidate"
	operationCollection    operationName = "reference_pack.collection"
	operationLookup        operationName = "reference_pack.lookup"
	operationIntegrityScan operationName = "reference_pack.integrity_scan"
)

// CollectionOperation and IntegrityScanOperation name the two maintenance
// loops, for an observer that tracks when each last succeeded.
const (
	CollectionOperation    = string(operationCollection)
	IntegrityScanOperation = string(operationIntegrityScan)
)

// ReferenceOperationNames is the closed operation vocabulary, in its published
// order.
func ReferenceOperationNames() []string {
	names := []operationName{operationImport, operationVerify, operationReverify, operationActivate, operationDisable, operationRefresh, operationReconcile, operationRemove, operationInvalidate, operationCollection, operationLookup, operationIntegrityScan}
	result := make([]string, len(names))
	for i, name := range names {
		result[i] = string(name)
	}
	return result
}

// lifecycleOperation names the operation of an administrative action or of a
// retained verification by its operation kind. An unknown kind has no name,
// and observers emit nothing for it.
func lifecycleOperation(kind string) operationName {
	switch kind {
	case "activate":
		return operationActivate
	case "disable":
		return operationDisable
	case "remove":
		return operationRemove
	case "reverify":
		return operationReverify
	case "refresh":
		return operationRefresh
	}
	return ""
}

// ReferenceOperationResults is the closed result vocabulary. Observers record
// any other result as failed.
func ReferenceOperationResults() []string {
	return []string{"success", "rejected", "conflict", "canceled", "failed", "timeout"}
}

// observeReferenceOperation passes only module-owned tokens; the observer
// validates them against the vocabularies above.
func observeReferenceOperation(ctx context.Context, observer OperationObserver, operation operationName) (context.Context, func(string)) {
	if observer == nil {
		return ctx, func(string) {}
	}
	return observer.BeginReferenceOperation(ctx, string(operation))
}

func referenceOutcome(err error) string {
	if err == nil {
		return "success"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, jobs.ErrCancellationRequested) {
		return "canceled"
	}
	var content *ContentRejection
	var rejected *OperationRejection
	var consumer *ConsumerError
	if errors.As(err, &content) || errors.As(err, &rejected) {
		return "rejected"
	}
	if errors.As(err, &consumer) && consumer.Code != "pack_unavailable" {
		return "rejected"
	}
	return "failed"
}

type observedConsumer struct {
	Consumer
	observer OperationObserver
}

func observeConsumer(consumer Consumer, observer OperationObserver) Consumer {
	if observer == nil {
		return consumer
	}
	return &observedConsumer{consumer, observer}
}

func (c *observedConsumer) ResolveCurrentPackSet(ctx context.Context) ConsumerResult[PackSet] {
	ctx, end := observeReferenceOperation(ctx, c.observer, operationLookup)
	result := c.Consumer.ResolveCurrentPackSet(ctx)
	end(consumerOutcome(result.Error))
	return result
}
func (c *observedConsumer) GetPackEntry(ctx context.Context, request GetPackEntryRequest) ConsumerResult[PackEntry] {
	ctx, end := observeReferenceOperation(ctx, c.observer, operationLookup)
	result := c.Consumer.GetPackEntry(ctx, request)
	end(consumerOutcome(result.Error))
	return result
}
func (c *observedConsumer) LookupPackEntries(ctx context.Context, request LookupPackEntriesRequest) ConsumerResult[PackEntryPage] {
	ctx, end := observeReferenceOperation(ctx, c.observer, operationLookup)
	result := c.Consumer.LookupPackEntries(ctx, request)
	end(consumerOutcome(result.Error))
	return result
}
func (c *observedConsumer) EvaluateIndicatorValue(ctx context.Context, request EvaluateIndicatorRequest) ConsumerResult[IndicatorEvaluation] {
	ctx, end := observeReferenceOperation(ctx, c.observer, operationLookup)
	result := c.Consumer.EvaluateIndicatorValue(ctx, request)
	end(consumerOutcome(result.Error))
	return result
}
func (c *observedConsumer) GetPackProvenance(ctx context.Context, request GetPackProvenanceRequest) ConsumerResult[PackProvenance] {
	ctx, end := observeReferenceOperation(ctx, c.observer, operationLookup)
	result := c.Consumer.GetPackProvenance(ctx, request)
	end(consumerOutcome(result.Error))
	return result
}
func consumerOutcome(err *ConsumerError) string {
	if err == nil {
		return "success"
	}
	return referenceOutcome(err)
}

func (c *observedConsumer) GetPackDescriptor(ctx context.Context, request GetPackDescriptorRequest) ConsumerResult[PackDescriptor] {
	ctx, end := observeReferenceOperation(ctx, c.observer, operationLookup)
	result := c.Consumer.GetPackDescriptor(ctx, request)
	end(consumerOutcome(result.Error))
	return result
}
