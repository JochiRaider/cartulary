package links

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/mutationvalue"
	"github.com/JochiRaider/cartulary/internal/modules/links/internal/rowstore"
	"github.com/JochiRaider/cartulary/internal/modules/links/internal/valuecodec"
	"github.com/JochiRaider/cartulary/internal/modules/links/partyassignment"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

// CollectionMutationResult carries the history entries of one collection or
// field-reference write.
type CollectionMutationResult struct {
	mutations []Mutation
	targets   []uuid.UUID
}

// Mutations returns a copy of the history entries in write order.
func (result CollectionMutationResult) Mutations() []Mutation {
	return slices.Clone(result.mutations)
}

// ChangedTargetIDs returns the distinct records whose reference a reference
// collection command created or deleted, in the order first written. A tag
// command changes no reference and returns none.
func (result CollectionMutationResult) ChangedTargetIDs() []uuid.UUID {
	return slices.Clone(result.targets)
}

// SyncFieldReferenceTx makes a scalar reference field hold exactly TargetID:
// it tombstones every other active binding of the field and creates the new
// one. Party assignment fields are collections, so it refuses them.
func (s *Store) SyncFieldReferenceTx(ctx context.Context, tx pgx.Tx, command SyncFieldReferenceCommand) (CollectionMutationResult, error) {
	// Assignment fields are collections, never scalar references. A scalar
	// replacement would silently remove other assignments of the same kind.
	if partyassignment.IsField(command.FieldKey) {
		return CollectionMutationResult{}, collectionValidationError(command.FieldKey)
	}
	if err := validateLinkCollectionPolicy(command.FieldKey, command.LinkType); err != nil {
		return CollectionMutationResult{}, err
	}
	if command.IncidentID == uuid.Nil || command.SrcRecordID == uuid.Nil || command.ActorUserID == uuid.Nil || command.Now.IsZero() {
		return CollectionMutationResult{}, collectionValidationError(command.FieldKey)
	}
	if command.TargetID != nil {
		if err := validateRecordLinkCommand(command.LinkType, vocabulary.LinkProvenanceManual, nil, command.SrcRecordID, *command.TargetID); err != nil {
			return CollectionMutationResult{}, err
		}
		if err := s.validateFreshLinkEndpointsTx(ctx, tx, command.IncidentID, command.SrcRecordID, *command.TargetID); err != nil {
			return CollectionMutationResult{}, err
		}
	}

	before, err := rowstore.LockActiveFieldReferencesTx(ctx, tx, command.IncidentID, command.SrcRecordID, command.FieldKey, command.LinkType)
	if err != nil {
		return CollectionMutationResult{}, err
	}
	result := newCollectionMutationResult()
	var changed []uuid.UUID
	retainedTarget := false
	for _, binding := range before {
		if command.TargetID != nil && binding.DstRecordID == *command.TargetID {
			retainedTarget = true
			continue
		}
		after, err := rowstore.TombstoneLinkTx(ctx, tx, binding.RecordLinkID, command.ActorUserID, command.Now.UTC())
		if err != nil {
			return CollectionMutationResult{}, err
		}
		mutation, err := mutationvalue.NewRecordLink(valuecodec.OperationDelete, &binding, &after)
		if err != nil {
			return CollectionMutationResult{}, err
		}
		result.mutations = append(result.mutations, mutation)
		changed = append(changed, linkEndpoints(binding)...)
	}
	if command.TargetID == nil || retainedTarget {
		return result, s.publishProjectionEffectsTx(ctx, tx, command.IncidentID, changed)
	}
	created, inserted, err := rowstore.InsertFieldReferenceTx(ctx, tx, newFieldReference(command.IncidentID, command.SrcRecordID, *command.TargetID, command.FieldKey, command.LinkType, command.ActorUserID, command.Now.UTC()))
	if err != nil {
		return CollectionMutationResult{}, err
	}
	if inserted {
		mutation, err := mutationvalue.NewRecordLink(valuecodec.OperationCreate, nil, &created)
		if err != nil {
			return CollectionMutationResult{}, err
		}
		result.mutations = append(result.mutations, mutation)
		changed = append(changed, linkEndpoints(created)...)
	}
	return result, s.publishProjectionEffectsTx(ctx, tx, command.IncidentID, changed)
}

// ApplyTx writes the prepared actions to the source atomically and in request
// order (Core 01 REQ-01-069), in the transaction that prepared them, then
// publishes their projection effects. A collection prepared without a source
// locks and admits the write's source first, as preparation admits a named
// one. The actions then write without further admission.
func (p *PreparedReferenceCollection) ApplyTx(ctx context.Context, write ReferenceCollectionWrite) (CollectionMutationResult, error) {
	if p == nil || p.store == nil {
		return CollectionMutationResult{}, errReferenceCollectionNotPrepared
	}
	if p.applied {
		return CollectionMutationResult{}, errReferenceCollectionApplied
	}
	collection := p.collection
	if write.SourceRecordID == uuid.Nil || write.ActorUserID == uuid.Nil || write.Now.IsZero() {
		return CollectionMutationResult{}, collectionValidationError(collection.FieldKey)
	}
	if collection.SourceRecordID != uuid.Nil && collection.SourceRecordID != write.SourceRecordID {
		return CollectionMutationResult{}, errReferenceCollectionSource
	}
	p.applied = true
	if !p.sourceAdmitted && p.locksSource() {
		envelopes, merged, err := p.store.lockCollectionRecordsTx(ctx, p.tx, collection.IncidentID, []uuid.UUID{write.SourceRecordID})
		if err != nil {
			return CollectionMutationResult{}, err
		}
		if err := p.admitSource(envelopes, merged, write.SourceRecordID); err != nil {
			return CollectionMutationResult{}, err
		}
	}
	write.Now = write.Now.UTC()
	result := newCollectionMutationResult()
	for _, action := range collection.Actions {
		mutation, changed, err := applyReferenceActionTx(ctx, p.tx, collection, write, action)
		if err != nil {
			return CollectionMutationResult{}, err
		}
		if changed {
			result.mutations = append(result.mutations, mutation)
			if !slices.Contains(result.targets, action.recordID) {
				result.targets = append(result.targets, action.recordID)
			}
		}
	}
	// Every link the actions wrote joins the source to a changed target.
	var changed []uuid.UUID
	if len(result.targets) > 0 {
		changed = append([]uuid.UUID{write.SourceRecordID}, result.targets...)
	}
	return result, p.store.publishProjectionEffectsTx(ctx, p.tx, collection.IncidentID, changed)
}

var (
	errReferenceCollectionNotPrepared = errors.New("links: reference collection was not prepared")
	errReferenceCollectionApplied     = errors.New("links: prepared reference collection applied twice")
	errReferenceCollectionSource      = errors.New("links: prepared reference collection applied to another source")
)

// referenceAdditions returns the distinct records the actions add, in the
// order they first appear.
func referenceAdditions(actions []ReferenceAction) []uuid.UUID {
	seen := make(map[uuid.UUID]bool, len(actions))
	additions := make([]uuid.UUID, 0, len(actions))
	for _, action := range actions {
		if !action.remove && !seen[action.recordID] {
			seen[action.recordID] = true
			additions = append(additions, action.recordID)
		}
	}
	return additions
}

// applyReferenceActionTx applies one admitted action to the collection as the
// earlier actions left it. It reports whether the action changed it.
func applyReferenceActionTx(ctx context.Context, tx pgx.Tx, collection ReferenceCollection, write ReferenceCollectionWrite, action ReferenceAction) (Mutation, bool, error) {
	if !action.remove {
		created, inserted, err := rowstore.InsertFieldReferenceTx(ctx, tx, newFieldReference(collection.IncidentID, write.SourceRecordID, action.recordID, collection.FieldKey, collection.LinkType, write.ActorUserID, write.Now))
		if err != nil || !inserted {
			return Mutation{}, false, err
		}
		mutation, err := mutationvalue.NewRecordLink(valuecodec.OperationCreate, nil, &created)
		return mutation, err == nil, err
	}
	before, err := rowstore.LockActiveLinkTx(ctx, tx, rowstore.LinkKey{
		IncidentID:  collection.IncidentID,
		SrcRecordID: write.SourceRecordID,
		DstRecordID: action.recordID,
		LinkType:    collection.LinkType,
		FieldKey:    &collection.FieldKey,
	})
	if errors.Is(err, rowstore.ErrNotFound) {
		return Mutation{}, false, collectionValidationError(collection.FieldKey)
	}
	if err != nil {
		return Mutation{}, false, err
	}
	after, err := rowstore.TombstoneFieldReferenceTx(ctx, tx, before.RecordLinkID, collection.ExpectedTargetType, write.ActorUserID, write.Now)
	if errors.Is(err, rowstore.ErrNotFound) {
		return Mutation{}, false, collectionValidationError(collection.FieldKey)
	}
	if err != nil {
		return Mutation{}, false, err
	}
	mutation, err := mutationvalue.NewRecordLink(valuecodec.OperationDelete, &before, &after)
	return mutation, err == nil, err
}

// newFieldReference returns a fresh manual binding of a reference field,
// owned and created by the actor.
func newFieldReference(incidentID, srcRecordID, dstRecordID uuid.UUID, fieldKey string, linkType vocabulary.LinkType, actorUserID uuid.UUID, now time.Time) valuecodec.RecordLinkMutationValue {
	return valuecodec.RecordLinkMutationValue{
		IncidentID:      incidentID,
		SrcRecordID:     srcRecordID,
		DstRecordID:     dstRecordID,
		LinkType:        linkType,
		FieldKey:        &fieldKey,
		Provenance:      vocabulary.LinkProvenanceManual,
		OwnerUserID:     actorUserID,
		CreatedByUserID: actorUserID,
		DecidedAt:       now,
		CreatedAt:       now,
	}
}

// ApplyTagCollectionTx applies the command's actions to the record's tags
// atomically and in request order (Core 01 REQ-01-069).
func (s *Store) ApplyTagCollectionTx(ctx context.Context, tx pgx.Tx, command TagCollectionCommand) (CollectionMutationResult, error) {
	if err := ValidateTagCollection(command.FieldKey, command.Actions); err != nil {
		return CollectionMutationResult{}, err
	}
	if command.IncidentID == uuid.Nil || command.RecordID == uuid.Nil || command.ActorUserID == uuid.Nil || command.Now.IsZero() {
		return CollectionMutationResult{}, collectionValidationError(command.FieldKey)
	}
	now := command.Now.UTC()
	result := newCollectionMutationResult()
	for _, action := range command.Actions {
		mutation, changed, err := applyTagActionTx(ctx, tx, command, action, now)
		if err != nil {
			return CollectionMutationResult{}, err
		}
		if changed {
			result.mutations = append(result.mutations, mutation)
		}
	}
	return result, nil
}

// applyTagActionTx applies one action to the tags as the earlier actions left
// them. It reports whether the action changed them.
func applyTagActionTx(ctx context.Context, tx pgx.Tx, command TagCollectionCommand, action TagAction, now time.Time) (Mutation, bool, error) {
	if !action.remove {
		created, inserted, err := rowstore.InsertTagTx(ctx, tx, valuecodec.RecordTagMutationValue{
			IncidentID:        command.IncidentID,
			RecordID:          command.RecordID,
			TagName:           action.add.RawText,
			NormalizedTagName: action.add.NormalizedText,
			CreatedByUserID:   command.ActorUserID,
			CreatedAt:         now,
			UpdatedAt:         now,
		})
		if err != nil || !inserted {
			return Mutation{}, false, err
		}
		mutation, err := newRecordTagCreateMutation(created)
		return mutation, err == nil, err
	}
	if action.ref.RecordID != command.RecordID {
		return Mutation{}, false, collectionValidationError(command.FieldKey)
	}
	before, err := rowstore.LockActiveTagTx(ctx, tx, command.IncidentID, command.RecordID, action.ref.RecordTagID)
	if errors.Is(err, rowstore.ErrNotFound) {
		return Mutation{}, false, collectionValidationError(command.FieldKey)
	}
	if err != nil {
		return Mutation{}, false, err
	}
	after, err := rowstore.TombstoneTagTx(ctx, tx, action.ref.RecordTagID, command.ActorUserID, now)
	if errors.Is(err, rowstore.ErrNotFound) {
		return Mutation{}, false, collectionValidationError(command.FieldKey)
	}
	if err != nil {
		return Mutation{}, false, err
	}
	mutation, err := newRecordTagDeleteMutation(before, after)
	return mutation, err == nil, err
}

func newCollectionMutationResult() CollectionMutationResult {
	return CollectionMutationResult{mutations: make([]Mutation, 0)}
}

// newRecordTagCreateMutation addresses the created tag's record (Core 02
// REQ-02-268).
func newRecordTagCreateMutation(after valuecodec.RecordTagMutationValue) (Mutation, error) {
	return mutationvalue.NewRecordTag(valuecodec.OperationCreate, valuecodec.RecordTagTargetID(after.RecordID, after.RecordTagID), nil, &after)
}

// newRecordTagDeleteMutation addresses the tag's record before deletion (Core
// 02 REQ-02-268).
func newRecordTagDeleteMutation(before, after valuecodec.RecordTagMutationValue) (Mutation, error) {
	return mutationvalue.NewRecordTag(valuecodec.OperationDelete, valuecodec.RecordTagTargetID(before.RecordID, before.RecordTagID), &before, &after)
}
