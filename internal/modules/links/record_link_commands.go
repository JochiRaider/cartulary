package links

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/mutationvalue"
	"github.com/JochiRaider/cartulary/internal/modules/links/internal/rowstore"
	"github.com/JochiRaider/cartulary/internal/modules/links/internal/valuecodec"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

// UpsertLinkCommandTx creates or updates a typed link after admitting its
// endpoints. An active link with the same provenance and confidence is returned
// unchanged, with no history entry.
func (s *Store) UpsertLinkCommandTx(ctx context.Context, tx pgx.Tx, command UpsertLinkCommand) (RecordLinkCommandResult, error) {
	if err := validateUpsertLinkCommand(command); err != nil {
		return RecordLinkCommandResult{}, err
	}
	if err := s.validateFreshLinkEndpointsTx(ctx, tx, command.IncidentID, command.SrcRecordID, command.DstRecordID); err != nil {
		return RecordLinkCommandResult{}, err
	}
	existing, err := lockRelationshipLinkTx(ctx, tx, command)
	if errors.Is(err, rowstore.ErrNotFound) {
		return s.insertLinkTx(ctx, tx, freshRelationshipLink(command))
	}
	if err != nil {
		return RecordLinkCommandResult{}, err
	}
	if existing.HasProvenanceAndConfidence(command.Provenance, command.Confidence) {
		return newRecordLinkCommandResult(existing, nil), nil
	}
	updated, err := rowstore.UpdateLinkMetadataTx(ctx, tx, existing.RecordLinkID, command.Provenance, command.Confidence, command.OwnerUserID, command.Now.UTC())
	if err != nil {
		return RecordLinkCommandResult{}, err
	}
	mutation, err := mutationvalue.NewRecordLink(valuecodec.OperationPatch, &existing, &updated)
	if err != nil {
		return RecordLinkCommandResult{}, err
	}
	return newRecordLinkCommandResult(updated, &mutation), s.publishProjectionEffectsTx(ctx, tx, command.IncidentID, linkEndpoints(updated))
}

// validateUpsertLinkCommand admits an upsert or ensure command without
// reading: its link tuple, provenance and confidence, identity and time.
func validateUpsertLinkCommand(command UpsertLinkCommand) error {
	if err := validateRecordLinkCommand(command.LinkType, command.Provenance, command.Confidence, command.SrcRecordID, command.DstRecordID); err != nil {
		return err
	}
	return validateCommandIdentity(command.IncidentID, command.OwnerUserID, command.Now)
}

// validateCommandIdentity admits what every link command names besides its
// link: the incident, the acting user and the time.
func validateCommandIdentity(incidentID, userID uuid.UUID, now time.Time) error {
	if incidentID == uuid.Nil || userID == uuid.Nil || now.IsZero() {
		return fmt.Errorf("%w: missing command identity or time", errInvalidRecordLink)
	}
	return nil
}

// lockRelationshipLinkTx locks and returns the active null-field link the
// command names.
func lockRelationshipLinkTx(ctx context.Context, tx pgx.Tx, command UpsertLinkCommand) (valuecodec.RecordLinkMutationValue, error) {
	return rowstore.LockActiveLinkTx(ctx, tx, rowstore.LinkKey{
		IncidentID:  command.IncidentID,
		SrcRecordID: command.SrcRecordID,
		DstRecordID: command.DstRecordID,
		LinkType:    command.LinkType,
	})
}

// freshRelationshipLink is the null-field link an upsert or ensure command
// creates. Its owner is also its creator.
func freshRelationshipLink(command UpsertLinkCommand) valuecodec.RecordLinkMutationValue {
	now := command.Now.UTC()
	return valuecodec.RecordLinkMutationValue{
		IncidentID:      command.IncidentID,
		SrcRecordID:     command.SrcRecordID,
		DstRecordID:     command.DstRecordID,
		LinkType:        command.LinkType,
		Provenance:      command.Provenance,
		Confidence:      command.Confidence,
		OwnerUserID:     command.OwnerUserID,
		CreatedByUserID: command.OwnerUserID,
		DecidedAt:       now,
		CreatedAt:       now,
	}
}

// insertLinkTx stores a fresh link with its create entry and publishes its
// projection effects. The caller has admitted its endpoints.
func (s *Store) insertLinkTx(ctx context.Context, tx pgx.Tx, link valuecodec.RecordLinkMutationValue) (RecordLinkCommandResult, error) {
	created, err := rowstore.InsertLinkTx(ctx, tx, link)
	if err != nil {
		return RecordLinkCommandResult{}, err
	}
	mutation, err := mutationvalue.NewRecordLink(valuecodec.OperationCreate, nil, &created)
	if err != nil {
		return RecordLinkCommandResult{}, err
	}
	return newRecordLinkCommandResult(created, &mutation), s.publishProjectionEffectsTx(ctx, tx, created.IncidentID, linkEndpoints(created))
}

// InsertSupersedesCommandTx records a supersedes link after checking that both
// endpoints may take part in it.
func (s *Store) InsertSupersedesCommandTx(ctx context.Context, tx pgx.Tx, command InsertSupersedesCommand) (RecordLinkCommandResult, error) {
	now := command.Now.UTC()
	if err := validateLinkTuple(vocabulary.LinkTypeSupersedes, command.ReplacementRecordID, command.SupersededRecordID); err != nil {
		return RecordLinkCommandResult{}, err
	}
	if err := validateCommandIdentity(command.IncidentID, command.OwnerUserID, command.Now); err != nil {
		return RecordLinkCommandResult{}, err
	}
	if err := validateSupersedesEndpointsTx(ctx, tx, command.IncidentID, command.ReplacementRecordID, command.SupersededRecordID); err != nil {
		return RecordLinkCommandResult{}, err
	}
	return s.insertLinkTx(ctx, tx, valuecodec.RecordLinkMutationValue{
		IncidentID:      command.IncidentID,
		SrcRecordID:     command.ReplacementRecordID,
		DstRecordID:     command.SupersededRecordID,
		LinkType:        vocabulary.LinkTypeSupersedes,
		Provenance:      vocabulary.LinkProvenanceManual,
		OwnerUserID:     command.OwnerUserID,
		CreatedByUserID: command.OwnerUserID,
		DecidedAt:       now,
		CreatedAt:       now,
	})
}

// TombstoneActiveLinkCommandTx deletes the matching active link. It reports
// false, with no error, when none is active.
func (s *Store) TombstoneActiveLinkCommandTx(ctx context.Context, tx pgx.Tx, command TombstoneActiveLinkCommand) (RecordLinkCommandResult, bool, error) {
	if err := validateLinkTuple(command.LinkType, command.SrcRecordID, command.DstRecordID); err != nil {
		return RecordLinkCommandResult{}, false, err
	}
	if err := validateCommandIdentity(command.IncidentID, command.ActorUserID, command.Now); err != nil {
		return RecordLinkCommandResult{}, false, err
	}
	existing, err := rowstore.LockActiveLinkTx(ctx, tx, rowstore.LinkKey{
		IncidentID:  command.IncidentID,
		SrcRecordID: command.SrcRecordID,
		DstRecordID: command.DstRecordID,
		LinkType:    command.LinkType,
	})
	if errors.Is(err, rowstore.ErrNotFound) {
		return RecordLinkCommandResult{}, false, nil
	}
	if err != nil {
		return RecordLinkCommandResult{}, false, err
	}
	updated, err := rowstore.TombstoneLinkTx(ctx, tx, existing.RecordLinkID, command.ActorUserID, command.Now.UTC())
	if err != nil {
		return RecordLinkCommandResult{}, false, err
	}
	mutation, err := mutationvalue.NewRecordLink(valuecodec.OperationDelete, &existing, &updated)
	if err != nil {
		return RecordLinkCommandResult{}, false, err
	}
	return newRecordLinkCommandResult(updated, &mutation), true, s.publishProjectionEffectsTx(ctx, tx, command.IncidentID, linkEndpoints(updated))
}

// linkEndpoints lists the two records a link joins.
func linkEndpoints(link valuecodec.RecordLinkMutationValue) []uuid.UUID {
	return []uuid.UUID{link.SrcRecordID, link.DstRecordID}
}

func newRecordLinkCommandResult(link valuecodec.RecordLinkMutationValue, mutation *Mutation) RecordLinkCommandResult {
	return RecordLinkCommandResult{
		RecordLinkID: link.RecordLinkID,
		SrcRecordID:  link.SrcRecordID,
		DstRecordID:  link.DstRecordID,
		LinkType:     link.LinkType,
		mutation:     mutation,
	}
}
