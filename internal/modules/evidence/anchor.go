package evidence

// The create-only anchor of an Evidence create (Core 01 REQ-01-713).
import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/contractevidence"
	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
)

// AnchorInputKey is the create-only input that names the anchor record.
const AnchorInputKey = contractevidence.AnchorInputKey

// AnchorFacts reads which records have merged into a survivor, so a merged
// Host or Identity fails as a deleted anchor does (Core 02 REQ-02-273).
type AnchorFacts interface {
	MergedRecordIDsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordIDs []uuid.UUID) (map[uuid.UUID]bool, error)
}

// AnchorAttachment is the validated anchor of one anchored create and the
// Evidence record created for it in the same transaction.
type AnchorAttachment struct {
	IncidentID       uuid.UUID
	AnchorRecordID   uuid.UUID
	AnchorRecordType string
	EvidenceRecordID uuid.UUID
	ActorUserID      uuid.UUID
	ChangeSetID      uuid.UUID
	ClientTxnID      string
	// SequenceNo is the first change-set sequence number the attachment uses.
	SequenceNo int
	// MutationOrdinal orders a record_changed the attachment appends after
	// the created Evidence's own.
	MutationOrdinal int
	Now             time.Time
}

// AnchorAttachmentResult reports the committed association.
type AnchorAttachmentResult struct {
	// FieldKey is the anchor owner's collection the Evidence joined, or nil
	// for a relationship that belongs to no field.
	FieldKey *string
	// NextSequenceNo is the first change-set sequence number left unused.
	NextSequenceNo int
}

// AnchorAttacher writes the one attached_evidence relationship of an
// anchored create in the caller's transaction, as the anchor owner's
// ordinary addition: through the collection the anchor's owner declares for
// it, or as a relationship without a field. It reports an anchor that is no
// longer available with ErrAnchorUnavailable, and an anchor whose owner
// refuses the addition with a LifecycleValidationError.
type AnchorAttacher interface {
	AttachAnchorTx(context.Context, pgx.Tx, AnchorAttachment) (AnchorAttachmentResult, error)
}

// ErrAnchorUnavailable reports an anchor that is not an active, visible,
// unmerged record of the route incident.
var ErrAnchorUnavailable = errors.New("evidence: anchor record is unavailable")

// AnchorReceipt is the committed association an anchored create reports in
// its receipt and replay.
type AnchorReceipt struct {
	AnchorRecordID uuid.UUID
	FieldKey       *string
}

func cloneAnchorReceipt(receipt *AnchorReceipt) *AnchorReceipt {
	if receipt == nil {
		return nil
	}
	cloned := AnchorReceipt{AnchorRecordID: receipt.AnchorRecordID}
	if receipt.FieldKey != nil {
		fieldKey := *receipt.FieldKey
		cloned.FieldKey = &fieldKey
	}
	return &cloned
}

func anchorRejection() error {
	return &ValidationError{Field: AnchorInputKey, ReasonCode: mutationreason.InvalidValue}
}

// anchorRecordTypeAdmitted reports whether the generated matrix admits
// anchors of this record type.
func anchorRecordTypeAdmitted(recordType string) bool {
	return slices.ContainsFunc(contractevidence.AnchorSources, func(source contractevidence.AnchorSource) bool {
		return source.RecordType == recordType && slices.Contains(source.TargetViewSchemaIDs, ViewSchemaID)
	})
}

// validateAnchorTx returns the anchor's record type when it is an active,
// visible, unmerged record of the route incident within the matrix. Every
// other anchor fails alike, naming only the input, so a foreign record
// discloses nothing. The incident comes from the authorized route alone.
func (f *mutationFacade) validateAnchorTx(ctx context.Context, tx pgx.Tx, incidentID, anchorID uuid.UUID) (string, error) {
	envelope, err := f.recordEnvelopes.LoadEnvelopeTx(ctx, tx, anchorID, false)
	if errors.Is(err, recordenvelope.ErrEnvelopeNotFound) {
		return "", anchorRejection()
	}
	if err != nil {
		return "", err
	}
	if envelope.IncidentID != incidentID || envelope.DeletedAt != nil || !anchorRecordTypeAdmitted(envelope.RecordType) {
		return "", anchorRejection()
	}
	merged, err := f.anchorFacts.MergedRecordIDsTx(ctx, tx, incidentID, []uuid.UUID{anchorID})
	if err != nil {
		return "", err
	}
	if merged[anchorID] {
		return "", anchorRejection()
	}
	return envelope.RecordType, nil
}

// attachAnchorTx writes the association and maps an anchor the attacher
// found unavailable under its locks to the same rejection.
func (f *mutationFacade) attachAnchorTx(ctx context.Context, tx pgx.Tx, attachment AnchorAttachment) (AnchorAttachmentResult, error) {
	result, err := f.anchors.AttachAnchorTx(ctx, tx, attachment)
	if errors.Is(err, ErrAnchorUnavailable) {
		return AnchorAttachmentResult{}, anchorRejection()
	}
	if err != nil {
		return AnchorAttachmentResult{}, err
	}
	if result.NextSequenceNo <= attachment.SequenceNo {
		return AnchorAttachmentResult{}, errors.New("evidence: anchor attachment recorded no change-set entry")
	}
	return result, nil
}
