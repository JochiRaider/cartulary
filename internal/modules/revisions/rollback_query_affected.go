package revisions

import (
	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

func rollbackDescriptorAffected(descriptor rollbackcontract.TargetDescriptor, describeErr error, fallback uuid.UUID) ([]uuid.UUID, error, error) {
	if describeErr != nil {
		adapted := adaptRowRollbackProviderError(describeErr)
		if !deferableRollbackProviderError(adapted) {
			return nil, nil, adapted
		}
		affected := canonicalRecordIDs(descriptor.AffectedRecordIDs)
		if len(affected) == 0 && fallback != uuid.Nil {
			affected = []uuid.UUID{fallback}
		}
		return affected, adapted, nil
	}
	affected := canonicalRecordIDs(descriptor.AffectedRecordIDs)
	if len(affected) == 0 {
		return nil, nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	return affected, nil, nil
}
