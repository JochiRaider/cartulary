package recovery

import (
	"context"

	"github.com/google/uuid"
)

// EvidenceObjectState is the Recovery-owned projection of one finalized durable
// Evidence blob. Evidence remains responsible for realizing this projection
// from its private persistence model.
type EvidenceObjectState struct {
	ObjectBlobID      uuid.UUID
	StorageKey        string
	ByteSize          int64
	ObservedSize      *int64
	ExpectedSHA256Hex *string
	ObservedSHA256Hex *string
	BlobHash          *string
}

type EvidenceRecoveryProvider interface {
	ListRequiredRecoveryObjects(context.Context) ([]EvidenceObjectState, error)
}
