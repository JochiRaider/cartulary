package links

import (
	"context"
	"fmt"
	"github.com/JochiRaider/cartulary/internal/modules/links/partyassignment"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
	"github.com/JochiRaider/cartulary/internal/modules/records"
)

// RecordRefCollectionValidation is the input of ValidateRecordRefCollectionTx.
type RecordRefCollectionValidation struct {
	IncidentID         uuid.UUID
	FieldKey           string
	LinkType           vocabulary.LinkType
	ExpectedTargetType string
	AddRecordIDs       []uuid.UUID
	RemoveRecordIDs    []uuid.UUID
}

// RecordRefCollectionCommand adds and removes record references in one
// collection field of a source record.
type RecordRefCollectionCommand struct {
	IncidentID         uuid.UUID
	SourceRecordID     uuid.UUID
	ActorUserID        uuid.UUID
	FieldKey           string
	LinkType           vocabulary.LinkType
	ExpectedTargetType string
	AddRecordIDs       []uuid.UUID
	RemoveRecordIDs    []uuid.UUID
	Now                time.Time
}

// PartyRefCollectionValidation is the input of ValidatePartyRefCollectionTx.
type PartyRefCollectionValidation struct {
	IncidentID         uuid.UUID
	FieldKey           string
	LinkType           vocabulary.LinkType
	ExpectedTargetType string
	AddPartyIDs        []uuid.UUID
	RemovePartyIDs     []uuid.UUID
}

// PartyRefCollectionCommand adds and removes party references in one
// collection field of a source record.
type PartyRefCollectionCommand struct {
	IncidentID         uuid.UUID
	SourceRecordID     uuid.UUID
	ActorUserID        uuid.UUID
	FieldKey           string
	LinkType           vocabulary.LinkType
	ExpectedTargetType string
	AddPartyIDs        []uuid.UUID
	RemovePartyIDs     []uuid.UUID
	Now                time.Time
}

// TagCollectionValidation is the input of ValidateTagCollectionTx.
type TagCollectionValidation struct {
	FieldKey   string
	AddTags    []TagCollectionAdd
	RemoveTags []RecordTagRef
}

// TagCollectionCommand adds and removes tags of one record.
type TagCollectionCommand struct {
	IncidentID  uuid.UUID
	RecordID    uuid.UUID
	ActorUserID uuid.UUID
	FieldKey    string
	AddTags     []TagCollectionAdd
	RemoveTags  []RecordTagRef
	Now         time.Time
}

// TagCollectionAdd is one tag to add: the text as entered and its normalized
// key.
type TagCollectionAdd struct {
	RawText        string
	NormalizedText string
}

// RecordTagRef identifies one existing tag of a record.
type RecordTagRef struct {
	RecordID    uuid.UUID
	RecordTagID uuid.UUID
}

// CollectionValidationError reports a collection action that the field's
// policy or its targets refuse. Field names the field; ReasonCode is the
// owner-facing reason.
type CollectionValidationError struct {
	Field      string
	ReasonCode string
}

// Error returns a fixed message; Field and ReasonCode carry the detail.
func (e *CollectionValidationError) Error() string {
	return "links: invalid collection action"
}

// ValidateRecordRefCollectionTx checks the field's link policy, then locks each
// added record and refuses one that is not an active, unmerged record of the
// expected type in the incident. It writes nothing.
func (s *Store) ValidateRecordRefCollectionTx(ctx context.Context, tx pgx.Tx, command RecordRefCollectionValidation) error {
	if err := validateLinkCollectionPolicy(command.FieldKey, command.LinkType); err != nil {
		return err
	}
	return s.validateCollectionTargetRecordsTx(ctx, tx, command.IncidentID, command.AddRecordIDs, command.ExpectedTargetType, command.FieldKey)
}

// ValidatePartyRefCollectionTx applies the checks of
// ValidateRecordRefCollectionTx to added party records.
func (s *Store) ValidatePartyRefCollectionTx(ctx context.Context, tx pgx.Tx, command PartyRefCollectionValidation) error {
	if err := validateLinkCollectionPolicy(command.FieldKey, command.LinkType); err != nil {
		return err
	}
	return s.validateCollectionTargetRecordsTx(ctx, tx, command.IncidentID, command.AddPartyIDs, command.ExpectedTargetType, command.FieldKey)
}

// ValidateTagCollectionTx checks the field's tag policy and that every
// addition and removal is complete. It reads no state.
func (s *Store) ValidateTagCollectionTx(ctx context.Context, tx pgx.Tx, command TagCollectionValidation) error {
	_ = ctx
	_ = tx
	if err := validateTagCollectionPolicy(command.FieldKey); err != nil {
		return err
	}
	for _, tag := range command.AddTags {
		if tag.RawText == "" || tag.NormalizedText == "" {
			return collectionValidationError(command.FieldKey)
		}
	}
	for _, tag := range command.RemoveTags {
		if tag.RecordID == uuid.Nil || tag.RecordTagID == uuid.Nil {
			return collectionValidationError(command.FieldKey)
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

func validateTagCollectionPolicy(fieldKey string) error {
	if fieldKey == "" {
		return collectionValidationError("field_key")
	}
	return nil
}

// validateCollectionTargetRecordsTx admits records a collection action adds:
// active records of the incident of the expected type, none a merged Host or
// Identity (Core 02 REQ-02-273). A merged record fails exactly as a
// soft-deleted one does.
func (s *Store) validateCollectionTargetRecordsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordIDs []uuid.UUID, expectedType string, field string) error {
	envelopes, err := records.NewStore().LoadEnvelopesForNoKeyUpdateTx(ctx, tx, recordIDs)
	if err != nil {
		return fmt.Errorf("validate collection target: %w", err)
	}
	for _, recordID := range recordIDs {
		envelope := envelopes[recordID]
		if !activeIncidentEnvelope(envelope, incidentID) || (expectedType != "" && envelope.RecordType != expectedType) {
			return collectionValidationError(field)
		}
	}
	if len(recordIDs) == 0 {
		return nil
	}
	merged, err := s.mergedRecordIDsTx(ctx, tx, incidentID, recordIDs)
	if err != nil {
		return err
	}
	for _, recordID := range recordIDs {
		if merged[recordID] {
			return collectionValidationError(field)
		}
	}
	return nil
}

func collectionValidationError(field string) *CollectionValidationError {
	return &CollectionValidationError{Field: field, ReasonCode: "invalid_value"}
}
