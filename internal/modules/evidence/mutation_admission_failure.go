package evidence

import "github.com/JochiRaider/cartulary/internal/gen/mutationreason"

// AdmissionFailure is an immutable, transport-neutral Evidence admission
// failure. Workbook maps these facts to its public failure vocabulary.
type AdmissionFailure struct {
	reason          mutationreason.Reason
	field           string
	collectionField string
	requestedCount  int
	maximumCount    int
	hasLimit        bool
}

func (*AdmissionFailure) Error() string { return "evidence: invalid mutation admission" }

func (failure *AdmissionFailure) ReasonCode() mutationreason.Reason {
	if failure == nil {
		return mutationreason.Reason{}
	}
	return failure.reason
}

func (failure *AdmissionFailure) Field() (string, bool) {
	if failure == nil || failure.field == "" {
		return "", false
	}
	return failure.field, true
}

func (failure *AdmissionFailure) CollectionField() (string, bool) {
	if failure == nil || failure.collectionField == "" {
		return "", false
	}
	return failure.collectionField, true
}

func (failure *AdmissionFailure) RequestedCount() (int, bool) {
	if failure == nil || !failure.hasLimit {
		return 0, false
	}
	return failure.requestedCount, true
}

func (failure *AdmissionFailure) MaximumCount() (int, bool) {
	if failure == nil || !failure.hasLimit {
		return 0, false
	}
	return failure.maximumCount, true
}

func newAdmissionFailure(field string, reason mutationreason.Reason) *AdmissionFailure {
	return &AdmissionFailure{field: field, reason: reason}
}

func newAdmissionLimitFailure(field string, reason mutationreason.Reason, requested int, maximum int) *AdmissionFailure {
	return &AdmissionFailure{field: field, reason: reason, requestedCount: requested, maximumCount: maximum, hasLimit: true}
}
