package mutationadmission

import "github.com/JochiRaider/cartulary/internal/gen/mutationreason"

// Failure contains only source-owner semantic admission facts. Wire status,
// code, message, and detail-map construction belong to the consuming boundary.
type Failure struct {
	reason          mutationreason.Reason
	field           string
	collectionField string
	requestedCount  int
	maximumCount    int
	hasCounts       bool
}

func New(field string, reason mutationreason.Reason) *Failure {
	return &Failure{field: field, reason: reason}
}

func NewLimit(
	field string,
	reason mutationreason.Reason,
	requestedCount int,
	maximumCount int,
	collectionField string,
) *Failure {
	return &Failure{
		reason:          reason,
		field:           field,
		collectionField: collectionField,
		requestedCount:  requestedCount,
		maximumCount:    maximumCount,
		hasCounts:       true,
	}
}

func (failure *Failure) Error() string {
	return "invalid mutation payload"
}

func (failure *Failure) ReasonCode() mutationreason.Reason {
	if failure == nil {
		return mutationreason.Reason{}
	}
	return failure.reason
}

func (failure *Failure) Field() (string, bool) {
	if failure == nil || failure.field == "" {
		return "", false
	}
	return failure.field, true
}

func (failure *Failure) CollectionField() (string, bool) {
	if failure == nil || failure.collectionField == "" {
		return "", false
	}
	return failure.collectionField, true
}

func (failure *Failure) RequestedCount() (int, bool) {
	if failure == nil || !failure.hasCounts {
		return 0, false
	}
	return failure.requestedCount, true
}

func (failure *Failure) MaximumCount() (int, bool) {
	if failure == nil || !failure.hasCounts {
		return 0, false
	}
	return failure.maximumCount, true
}
