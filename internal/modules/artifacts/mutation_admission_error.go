package artifacts

import "github.com/JochiRaider/cartulary/internal/gen/mutationreason"

// AdmissionError is an immutable owner error. Workbook maps these facts to its
// public MutationFailure and transport response.
type AdmissionError struct {
	reason          mutationreason.Reason
	field           string
	collectionField string
	requestedCount  int
	maximumCount    int
	hasLimit        bool
}

func (err *AdmissionError) Error() string { return "artifacts: invalid mutation admission" }

func (err *AdmissionError) ReasonCode() mutationreason.Reason {
	if err == nil {
		return mutationreason.Reason{}
	}
	return err.reason
}

func (err *AdmissionError) Field() (string, bool) {
	if err == nil || err.field == "" {
		return "", false
	}
	return err.field, true
}

func (err *AdmissionError) CollectionField() (string, bool) {
	if err == nil || err.collectionField == "" {
		return "", false
	}
	return err.collectionField, true
}

func (err *AdmissionError) RequestedCount() (int, bool) {
	if err == nil || !err.hasLimit {
		return 0, false
	}
	return err.requestedCount, true
}

func (err *AdmissionError) MaximumCount() (int, bool) {
	if err == nil || !err.hasLimit {
		return 0, false
	}
	return err.maximumCount, true
}

func newAdmissionError(field string, reason mutationreason.Reason) *AdmissionError {
	return &AdmissionError{field: field, reason: reason}
}

func newAdmissionLimitError(field string, collectionField string, reason mutationreason.Reason, requested int, maximum int) *AdmissionError {
	return &AdmissionError{
		field:           field,
		collectionField: collectionField,
		reason:          reason,
		requestedCount:  requested,
		maximumCount:    maximum,
		hasLimit:        true,
	}
}
