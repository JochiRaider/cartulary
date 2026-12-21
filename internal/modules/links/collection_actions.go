package links

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/partyassignment"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
)

// ReferenceAction is one action of a reference collection command: it adds or
// removes the reference to one record. AddReference and RemoveReference build
// it.
type ReferenceAction struct {
	remove   bool
	recordID uuid.UUID
}

// AddReference returns the action that references recordID. Adding a record
// the field already references changes nothing (Core 01 REQ-01-063).
func AddReference(recordID uuid.UUID) ReferenceAction {
	return ReferenceAction{recordID: recordID}
}

// RemoveReference returns the action that removes the field's active
// reference to recordID. The command fails if no such reference is active
// when the action runs.
func RemoveReference(recordID uuid.UUID) ReferenceAction {
	return ReferenceAction{remove: true, recordID: recordID}
}

// ReferenceCollectionCommand applies ordered actions to one record- or
// party-reference collection field of a source record. ExpectedTargetType,
// when set, is the record type every referenced record must have.
type ReferenceCollectionCommand struct {
	IncidentID         uuid.UUID
	SourceRecordID     uuid.UUID
	ActorUserID        uuid.UUID
	FieldKey           string
	LinkType           vocabulary.LinkType
	ExpectedTargetType string
	Actions            []ReferenceAction
	Now                time.Time
}

// ReferenceCollectionValidation names the records that a reference collection
// command would add.
type ReferenceCollectionValidation struct {
	IncidentID         uuid.UUID
	FieldKey           string
	LinkType           vocabulary.LinkType
	ExpectedTargetType string
	AddRecordIDs       []uuid.UUID
}

// TagAction is one action of a tag collection command: it adds a tag or
// removes one existing tag. AddTag and RemoveTag build it.
type TagAction struct {
	remove bool
	add    TagText
	ref    RecordTagRef
}

// AddTag returns the action that adds a tag. Adding a tag whose normalized
// text the record already carries changes nothing (Core 01 REQ-01-063).
func AddTag(tag TagText) TagAction {
	return TagAction{add: tag}
}

// RemoveTag returns the action that removes one active tag of the record. The
// command fails if the tag is not active when the action runs.
func RemoveTag(ref RecordTagRef) TagAction {
	return TagAction{remove: true, ref: ref}
}

// TagText is the text of a tag as entered and its normalized key.
type TagText struct {
	RawText        string
	NormalizedText string
}

// TagCollectionCommand applies ordered actions to the tags of one record.
type TagCollectionCommand struct {
	IncidentID  uuid.UUID
	RecordID    uuid.UUID
	ActorUserID uuid.UUID
	FieldKey    string
	Actions     []TagAction
	Now         time.Time
}

// RecordTagRef identifies one existing tag of a record.
type RecordTagRef struct {
	RecordID    uuid.UUID
	RecordTagID uuid.UUID
}

// CollectionValidationError reports a collection action that the field's
// policy, its targets or the collection's current state refuse. Field names
// the field. Owners report it as an invalid value of that field.
type CollectionValidationError struct {
	Field string
}

// Error returns a fixed message; Field carries the detail.
func (e *CollectionValidationError) Error() string {
	return "links: invalid collection action"
}

// ValidateReferenceCollectionTx checks the field's link policy, then locks
// each added record and refuses one that is not an active, unmerged record of
// the expected type in the incident. It writes nothing.
func (s *Store) ValidateReferenceCollectionTx(ctx context.Context, tx pgx.Tx, command ReferenceCollectionValidation) error {
	if err := validateLinkCollectionPolicy(command.FieldKey, command.LinkType); err != nil {
		return err
	}
	envelopes, merged, err := s.lockCollectionRecordsTx(ctx, tx, command.IncidentID, command.AddRecordIDs)
	if err != nil {
		return err
	}
	return admitCollectionTargets(envelopes, merged, command.IncidentID, command.AddRecordIDs, command.ExpectedTargetType, command.FieldKey)
}

// ValidateTagCollection checks the field's tag policy and that every action is
// complete. It reads no state.
func ValidateTagCollection(fieldKey string, actions []TagAction) error {
	if fieldKey == "" {
		return collectionValidationError("field_key")
	}
	for _, action := range actions {
		if action.remove && (action.ref.RecordID == uuid.Nil || action.ref.RecordTagID == uuid.Nil) ||
			!action.remove && (action.add.RawText == "" || action.add.NormalizedText == "") {
			return collectionValidationError(fieldKey)
		}
	}
	return nil
}

func validateLinkCollectionPolicy(fieldKey string, linkType vocabulary.LinkType) error {
	if fieldKey == "" {
		return collectionValidationError("field_key")
	}
	if linkType.String() == "" {
		return collectionValidationError(fieldKey)
	}
	if partyassignment.IsField(fieldKey) && linkType != vocabulary.LinkTypeReferencesRecord {
		return collectionValidationError(fieldKey)
	}
	return nil
}

// lockCollectionRecordsTx locks the records in one statement, in canonical
// UUID order, and then reads which of them are merged Hosts or Identities.
// The merged read follows the locks, so a merge that commits first is seen.
func (s *Store) lockCollectionRecordsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordIDs []uuid.UUID) (map[uuid.UUID]recordenvelope.Envelope, map[uuid.UUID]bool, error) {
	if len(recordIDs) == 0 {
		return map[uuid.UUID]recordenvelope.Envelope{}, map[uuid.UUID]bool{}, nil
	}
	envelopes, err := records.NewStore().LoadEnvelopesForNoKeyUpdateTx(ctx, tx, recordIDs)
	if err != nil {
		return nil, nil, fmt.Errorf("lock collection records: %w", err)
	}
	merged, err := s.mergedRecordIDsTx(ctx, tx, incidentID, recordIDs)
	if err != nil {
		return nil, nil, err
	}
	return envelopes, merged, nil
}

// admitCollectionTargets admits records a collection action adds: active
// records of the incident of the expected type, none a merged Host or
// Identity (Core 02 REQ-02-273). A merged record fails exactly as a
// soft-deleted one does.
func admitCollectionTargets(envelopes map[uuid.UUID]recordenvelope.Envelope, merged map[uuid.UUID]bool, incidentID uuid.UUID, recordIDs []uuid.UUID, expectedType string, field string) error {
	for _, recordID := range recordIDs {
		envelope := envelopes[recordID]
		if !activeIncidentEnvelope(envelope, incidentID) || (expectedType != "" && envelope.RecordType != expectedType) {
			return collectionValidationError(field)
		}
	}
	for _, recordID := range recordIDs {
		if merged[recordID] {
			return collectionValidationError(field)
		}
	}
	return nil
}

func collectionValidationError(field string) *CollectionValidationError {
	return &CollectionValidationError{Field: field}
}
