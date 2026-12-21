package links

import (
	"context"
	"errors"
	"fmt"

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
	now := command.Now.UTC()
	if err := validateRecordLinkCommand(command.LinkType, command.Provenance, command.Confidence, command.SrcRecordID, command.DstRecordID); err != nil {
		return RecordLinkCommandResult{}, err
	}
	if command.IncidentID == uuid.Nil || command.OwnerUserID == uuid.Nil || command.Now.IsZero() {
		return RecordLinkCommandResult{}, fmt.Errorf("%w: missing command identity or time", errInvalidRecordLink)
	}
	if err := s.validateFreshLinkEndpointsTx(ctx, tx, command.IncidentID, command.SrcRecordID, command.DstRecordID); err != nil {
		return RecordLinkCommandResult{}, err
	}

	existing, err := rowstore.GetActiveLinkTx(ctx, tx, rowstore.LinkKey{
		IncidentID:  command.IncidentID,
		SrcRecordID: command.SrcRecordID,
		DstRecordID: command.DstRecordID,
		LinkType:    command.LinkType,
	})
	if err == nil {
		if existing.Provenance == command.Provenance && intPointersEqual(existing.Confidence, command.Confidence) {
			return newRecordLinkCommandResult(existing, nil), nil
		}
		updated, err := rowstore.UpdateLinkMetadataTx(ctx, tx, existing.RecordLinkID, command.Provenance, command.Confidence, command.OwnerUserID, now)
		if err != nil {
			return RecordLinkCommandResult{}, err
		}
		mutation, err := mutationvalue.NewRecordLink(valuecodec.OperationPatch, &existing, &updated)
		if err != nil {
			return RecordLinkCommandResult{}, err
		}
		return newRecordLinkCommandResult(updated, &mutation), s.publishProjectionEffectsTx(ctx, tx, command.IncidentID, linkEndpoints(updated))
	}
	if !errors.Is(err, rowstore.ErrNotFound) {
		return RecordLinkCommandResult{}, err
	}

	created, err := rowstore.InsertLinkTx(ctx, tx, valuecodec.RecordLinkMutationValue{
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
	})
	if err != nil {
		return RecordLinkCommandResult{}, fmt.Errorf("insert link: %w", err)
	}
	mutation, err := mutationvalue.NewRecordLink(valuecodec.OperationCreate, nil, &created)
	if err != nil {
		return RecordLinkCommandResult{}, err
	}
	return newRecordLinkCommandResult(created, &mutation), s.publishProjectionEffectsTx(ctx, tx, command.IncidentID, linkEndpoints(created))
}

// InsertSupersedesCommandTx records a supersedes link after checking that both
// endpoints may take part in it.
func (s *Store) InsertSupersedesCommandTx(ctx context.Context, tx pgx.Tx, command InsertSupersedesCommand) (RecordLinkCommandResult, error) {
	now := command.Now.UTC()
	if err := validateRecordLinkCommand(vocabulary.LinkTypeSupersedes, vocabulary.LinkProvenanceManual, nil, command.ReplacementRecordID, command.SupersededRecordID); err != nil {
		return RecordLinkCommandResult{}, err
	}
	if command.IncidentID == uuid.Nil || command.OwnerUserID == uuid.Nil || command.Now.IsZero() {
		return RecordLinkCommandResult{}, fmt.Errorf("%w: missing command identity or time", errInvalidRecordLink)
	}
	if err := validateSupersedesEndpointsTx(ctx, tx, command.IncidentID, command.ReplacementRecordID, command.SupersededRecordID); err != nil {
		return RecordLinkCommandResult{}, err
	}
	created, err := rowstore.InsertLinkTx(ctx, tx, valuecodec.RecordLinkMutationValue{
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
	if err != nil {
		return RecordLinkCommandResult{}, fmt.Errorf("insert supersedes link: %w", err)
	}
	mutation, err := mutationvalue.NewRecordLink(valuecodec.OperationCreate, nil, &created)
	if err != nil {
		return RecordLinkCommandResult{}, err
	}
	return newRecordLinkCommandResult(created, &mutation), s.publishProjectionEffectsTx(ctx, tx, command.IncidentID, linkEndpoints(created))
}

// TombstoneActiveLinkCommandTx deletes the matching active link. It reports
// false, with no error, when none is active.
func (s *Store) TombstoneActiveLinkCommandTx(ctx context.Context, tx pgx.Tx, command TombstoneActiveLinkCommand) (RecordLinkCommandResult, bool, error) {
	if command.IncidentID == uuid.Nil || command.ActorUserID == uuid.Nil || command.Now.IsZero() {
		return RecordLinkCommandResult{}, false, fmt.Errorf("%w: missing command identity or time", errInvalidRecordLink)
	}
	if command.LinkType.String() == "" || command.SrcRecordID == uuid.Nil || command.DstRecordID == uuid.Nil || command.SrcRecordID == command.DstRecordID {
		return RecordLinkCommandResult{}, false, fmt.Errorf("%w: invalid link tuple", errInvalidRecordLink)
	}
	existing, err := rowstore.GetActiveLinkTx(ctx, tx, rowstore.LinkKey{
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
