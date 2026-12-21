package links

import (
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/mutationvalue"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

// Mutation is the history entry of one Links write: its target, operation,
// and before and after values.
type Mutation = mutationvalue.Value

// UpsertLinkCommand creates a typed link, or updates the provenance and
// confidence of the active link with the same endpoints and type.
type UpsertLinkCommand struct {
	IncidentID  uuid.UUID
	SrcRecordID uuid.UUID
	DstRecordID uuid.UUID
	LinkType    vocabulary.LinkType
	Provenance  vocabulary.LinkProvenance
	Confidence  *int
	OwnerUserID uuid.UUID
	Now         time.Time
}

// SyncFieldReferenceCommand sets the one record a scalar reference field holds.
// A nil TargetID clears the field.
type SyncFieldReferenceCommand struct {
	IncidentID  uuid.UUID
	SrcRecordID uuid.UUID
	TargetID    *uuid.UUID
	FieldKey    string
	LinkType    vocabulary.LinkType
	ActorUserID uuid.UUID
	Now         time.Time
}

// InsertSupersedesCommand records that a replacement record supersedes another
// record of the same family.
type InsertSupersedesCommand struct {
	IncidentID          uuid.UUID
	ReplacementRecordID uuid.UUID
	SupersededRecordID  uuid.UUID
	OwnerUserID         uuid.UUID
	Now                 time.Time
}

// TombstoneActiveLinkCommand deletes the active link with the given endpoints
// and type.
type TombstoneActiveLinkCommand struct {
	IncidentID  uuid.UUID
	SrcRecordID uuid.UUID
	DstRecordID uuid.UUID
	LinkType    vocabulary.LinkType
	ActorUserID uuid.UUID
	Now         time.Time
}

// RecordLinkCommandResult identifies the link a command addressed.
type RecordLinkCommandResult struct {
	RecordLinkID uuid.UUID
	SrcRecordID  uuid.UUID
	DstRecordID  uuid.UUID
	LinkType     vocabulary.LinkType
	mutation     *Mutation
}

// Mutation returns the command's history entry, and false when the command
// changed nothing.
func (result RecordLinkCommandResult) Mutation() (Mutation, bool) {
	if result.mutation == nil {
		return Mutation{}, false
	}
	copy := mutationvalue.Copy([]Mutation{*result.mutation})
	return copy[0], true
}
