package reference_data

import (
	"context"
	"io"

	"github.com/google/uuid"
)

// Import prepares and admits one container for a user without the HTTP upload
// envelope. It is test support only: production admission always runs
// PrepareImport and then Accept or AcceptLocalOperator, behind the envelope and
// media-type gates.
func (c *Coordinator) Import(ctx context.Context, actor uuid.UUID, clientTxnID string, source io.Reader) (JobAcceptedResult, error) {
	pending, err := c.PrepareImport(ctx, source)
	if err != nil {
		return JobAcceptedResult{}, err
	}
	defer pending.Close()
	return pending.Accept(ctx, actor, clientTxnID)
}

// CollectUnreferencedObjects runs one collection pass without the workspace
// reconciliation that ObjectCollector.Sweep performs first.
var CollectUnreferencedObjects = collectUnreferencedObjects

// Names below are unexported in production; only this package's external tests
// use them.
const (
	ConditionDisabled             = conditionDisabled
	ConditionFailed               = conditionFailed
	ConditionMissing              = conditionMissing
	ConditionVerifiedAvailable    = conditionVerifiedAvailable
	ImportOperation               = importOperation
	MediaTypeOctetStream          = mediaTypeOctetStream
	MediaTypeZip                  = mediaTypeZip
	ResultReferencePackImported   = resultReferencePackImported
	ResultReferencePackReverified = resultReferencePackReverified
	ReverifyJobKind               = reverifyJobKind
	ReverifyOperation             = reverifyOperation
)

type IncidentBundleReferenceValidationError = incidentBundleReferenceValidationError

var PinCurrentTx = pinCurrentTx
