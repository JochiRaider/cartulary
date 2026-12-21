package links

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/rowstore"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

// ErrAssociationNotFound reports that the incident has no active null-field
// link with the ID.
var ErrAssociationNotFound = errors.New("links: association not found")

// AssociationLookup is a bounded keyset read of explicit-route (null-field)
// links. The source owner decides which relationship semantics to expose.
type AssociationLookup struct {
	IncidentID uuid.UUID
	RecordID   uuid.UUID
	LinkType   vocabulary.LinkType
	Incoming   bool
	Outgoing   bool
	Limit      int
	BeforeTime *time.Time
	BeforeID   uuid.UUID
}

// AssociationLink is one active null-field link. ListAssociationsTx sets
// CounterpartID to the endpoint other than the addressed record.
type AssociationLink struct {
	ID            uuid.UUID
	SourceID      uuid.UUID
	TargetID      uuid.UUID
	CounterpartID uuid.UUID
	CreatedAt     time.Time
}

// ListAssociationsTx returns one keyset window of the active null-field links
// of one type at the addressed record, newest first. It refuses a limit outside
// 1 to 501, a lookup with no direction and the invalid link type.
func (s *Store) ListAssociationsTx(ctx context.Context, tx pgx.Tx, q AssociationLookup) ([]AssociationLink, error) {
	if q.Limit < 1 || q.Limit > 501 || (!q.Incoming && !q.Outgoing) || q.LinkType == vocabulary.LinkTypeInvalid {
		return nil, fmt.Errorf("links: invalid association window")
	}
	associations, err := rowstore.ListAssociationsTx(ctx, tx, rowstore.AssociationWindow{
		IncidentID: q.IncidentID, RecordID: q.RecordID, LinkType: q.LinkType,
		Outgoing: q.Outgoing, Incoming: q.Incoming,
		BeforeTime: q.BeforeTime, BeforeID: q.BeforeID, Limit: q.Limit,
	})
	if err != nil {
		return nil, err
	}
	result := make([]AssociationLink, len(associations))
	for index, association := range associations {
		result[index] = associationLink(association)
		// A link's endpoints differ, so the counterpart is the other one.
		result[index].CounterpartID = association.SrcRecordID
		if association.SrcRecordID == q.RecordID {
			result[index].CounterpartID = association.DstRecordID
		}
	}
	return result, nil
}

// LoadAssociationTx loads one active null-field link of the incident and its
// type. It returns ErrAssociationNotFound when there is none.
func (s *Store) LoadAssociationTx(ctx context.Context, tx pgx.Tx, incidentID, linkID uuid.UUID) (AssociationLink, vocabulary.LinkType, error) {
	association, err := rowstore.LoadAssociationTx(ctx, tx, incidentID, linkID)
	if errors.Is(err, rowstore.ErrNotFound) {
		return AssociationLink{}, vocabulary.LinkTypeInvalid, ErrAssociationNotFound
	}
	if err != nil {
		return AssociationLink{}, vocabulary.LinkTypeInvalid, err
	}
	return associationLink(association), association.LinkType, nil
}

func associationLink(association rowstore.Association) AssociationLink {
	return AssociationLink{
		ID:        association.RecordLinkID,
		SourceID:  association.SrcRecordID,
		TargetID:  association.DstRecordID,
		CreatedAt: association.CreatedAt,
	}
}

// EnsureAssociationTx makes the null-field link the command names active. An
// active link is returned unchanged, with no history entry, whatever its
// provenance and confidence: ensure never changes a link the incident already
// has. Otherwise ensure admits the endpoints and creates the link, as
// UpsertLinkCommandTx does. Its one lookup locks the link it finds. Callers
// hold the endpoint locks in canonical order for the entire operation, so the
// link lock is always taken after them.
func (s *Store) EnsureAssociationTx(ctx context.Context, tx pgx.Tx, command UpsertLinkCommand) (RecordLinkCommandResult, error) {
	if err := validateUpsertLinkCommand(command); err != nil {
		return RecordLinkCommandResult{}, err
	}
	existing, err := lockRelationshipLinkTx(ctx, tx, command)
	if err == nil {
		return newRecordLinkCommandResult(existing, nil), nil
	}
	if !errors.Is(err, rowstore.ErrNotFound) {
		return RecordLinkCommandResult{}, err
	}
	if err := s.validateFreshLinkEndpointsTx(ctx, tx, command.IncidentID, command.SrcRecordID, command.DstRecordID); err != nil {
		return RecordLinkCommandResult{}, err
	}
	return s.insertLinkTx(ctx, tx, freshRelationshipLink(command))
}
