package rollbackcontract

import "github.com/google/uuid"

// SnapshotAdmission is a source owner's admission of its own row snapshot,
// the check that Revisions applies when it captures one. It accepts the
// complete source row with its Records envelope, and nothing less (Core 02
// REQ-02-265). A row provider restores what its owner's admission accepts,
// whole, so it reads no member as absent and keeps none of the stored row.
type SnapshotAdmission func(record, source map[string]any) error

// RetainedSource returns the source of a retained value that the admission
// accepts, and refuses any other value.
func (admit SnapshotAdmission) RetainedSource(value map[string]any) (map[string]any, error) {
	record, hasRecord := value["record"].(map[string]any)
	source, hasSource := value["source"].(map[string]any)
	if admit == nil || !hasRecord || !hasSource || admit(record, source) != nil {
		return nil, ErrTargetNotReversible
	}
	return source, nil
}

// RetainedSourceOf returns the retained source of the named record, and
// refuses the source of another one.
func (admit SnapshotAdmission) RetainedSourceOf(recordID uuid.UUID, value map[string]any) (map[string]any, error) {
	source, err := admit.RetainedSource(value)
	if err != nil {
		return nil, err
	}
	if source["record_id"] != recordID.String() {
		return nil, ErrTargetNotReversible
	}
	return source, nil
}
