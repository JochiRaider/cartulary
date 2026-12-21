package links

import (
	"context"
	"fmt"
	"slices"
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

// ReferenceCollection is the ordered actions of one record- or
// party-reference collection field, as a request states them.
// ExpectedTargetType, when set, is the record type every referenced record
// must have. SourceRecordID names the record whose field the actions change.
// Leave it zero only when the same request creates that record and prepares
// the collection before creating it.
type ReferenceCollection struct {
	IncidentID         uuid.UUID
	SourceRecordID     uuid.UUID
	FieldKey           string
	LinkType           vocabulary.LinkType
	ExpectedTargetType string
	Actions            []ReferenceAction
}

// PreparedReferenceCollection is a reference collection that
// PrepareReferenceCollectionTx admitted. Its additions, and its source when
// the collection names one, stay locked in the preparing transaction until it
// ends. Only PrepareReferenceCollectionTx makes one, and it applies once, in
// that transaction.
type PreparedReferenceCollection struct {
	store          *Store
	tx             pgx.Tx
	collection     ReferenceCollection
	additions      []uuid.UUID
	family         string
	assignment     bool
	sourceAdmitted bool
	applied        bool
}

// ReferenceCollectionWrite names the source record a prepared collection
// writes to, the actor and the time. A collection prepared with a source
// applies only to that source.
type ReferenceCollectionWrite struct {
	SourceRecordID uuid.UUID
	ActorUserID    uuid.UUID
	Now            time.Time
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

// PrepareReferenceCollectionTx admits a reference collection without writing
// it. It checks the field's link policy, then locks the added records, and the
// source when the collection names one, in one statement in canonical UUID
// order. It refuses an addition that is not an active, unmerged record of the
// expected type in the incident. A named source is admitted as well: as a
// record of the field's family for an assignment field, and as an available
// link endpoint when there are additions. A collection that only removes
// references from a field that is not an assignment field locks nothing.
// Applying the result writes the actions without admitting them again.
func (s *Store) PrepareReferenceCollectionTx(ctx context.Context, tx pgx.Tx, collection ReferenceCollection) (*PreparedReferenceCollection, error) {
	if err := validateLinkCollectionPolicy(collection.FieldKey, collection.LinkType); err != nil {
		return nil, err
	}
	if collection.IncidentID == uuid.Nil {
		return nil, collectionValidationError(collection.FieldKey)
	}
	family, _, assignment := partyassignment.Field(collection.FieldKey)
	if assignment && (collection.LinkType != vocabulary.LinkTypeReferencesRecord || collection.ExpectedTargetType != "party") {
		return nil, collectionValidationError(collection.FieldKey)
	}
	collection.Actions = slices.Clone(collection.Actions)
	prepared := &PreparedReferenceCollection{
		store: s, tx: tx, collection: collection,
		additions: referenceAdditions(collection.Actions), family: family, assignment: assignment,
	}
	locked := slices.Clone(prepared.additions)
	if collection.SourceRecordID != uuid.Nil && prepared.locksSource() {
		locked = append(locked, collection.SourceRecordID)
	}
	envelopes, merged, err := s.lockCollectionRecordsTx(ctx, tx, collection.IncidentID, locked)
	if err != nil {
		return nil, err
	}
	if err := admitCollectionTargets(envelopes, merged, collection.IncidentID, prepared.additions, collection.ExpectedTargetType, collection.FieldKey); err != nil {
		return nil, err
	}
	if collection.SourceRecordID != uuid.Nil {
		if err := prepared.admitSource(envelopes, merged, collection.SourceRecordID); err != nil {
			return nil, err
		}
		prepared.sourceAdmitted = true
	}
	return prepared, nil
}

// locksSource reports whether writing the collection needs its source locked
// and admitted: an assignment field always does, and any field with additions
// does.
func (p *PreparedReferenceCollection) locksSource() bool {
	return p.assignment || len(p.additions) > 0
}

// admitSource admits the locked source: as a record of the field's family for
// an assignment field, and, when there are additions, as an available endpoint
// of a link to each of them.
func (p *PreparedReferenceCollection) admitSource(envelopes map[uuid.UUID]recordenvelope.Envelope, merged map[uuid.UUID]bool, sourceRecordID uuid.UUID) error {
	collection := p.collection
	if p.assignment {
		if err := admitCollectionTargets(envelopes, merged, collection.IncidentID, []uuid.UUID{sourceRecordID}, p.family, collection.FieldKey); err != nil {
			return err
		}
	}
	if len(p.additions) == 0 {
		return nil
	}
	for _, recordID := range p.additions {
		if err := validateRecordLinkCommand(collection.LinkType, vocabulary.LinkProvenanceManual, nil, sourceRecordID, recordID); err != nil {
			return err
		}
	}
	if !activeIncidentEnvelope(envelopes[sourceRecordID], collection.IncidentID) || merged[sourceRecordID] {
		return &EndpointUnavailableError{Role: EndpointSource, RecordID: sourceRecordID}
	}
	return nil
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
