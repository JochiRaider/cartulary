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

	before, err := rowstore.ListActiveFieldReferencesTx(ctx, tx, command.IncidentID, command.SrcRecordID, command.FieldKey, command.LinkType)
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

// ApplyReferenceCollectionTx applies the command's actions atomically and in
// request order (Core 01 REQ-01-069), then publishes their projection effects.
// It first locks the source and every added record in one statement and
// admits them once; the actions then write without further admission.
func (s *Store) ApplyReferenceCollectionTx(ctx context.Context, tx pgx.Tx, command ReferenceCollectionCommand) (CollectionMutationResult, error) {
	if err := validateLinkCollectionPolicy(command.FieldKey, command.LinkType); err != nil {
		return CollectionMutationResult{}, err
	}
	if command.IncidentID == uuid.Nil || command.SourceRecordID == uuid.Nil || command.ActorUserID == uuid.Nil || command.Now.IsZero() {
		return CollectionMutationResult{}, collectionValidationError(command.FieldKey)
	}
	if err := s.admitReferenceCollectionTx(ctx, tx, command); err != nil {
		return CollectionMutationResult{}, err
	}
	now := command.Now.UTC()
	result := newCollectionMutationResult()
	for _, action := range command.Actions {
		mutation, changed, err := applyReferenceActionTx(ctx, tx, command, action, now)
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
		changed = append([]uuid.UUID{command.SourceRecordID}, result.targets...)
	}
	return result, s.publishProjectionEffectsTx(ctx, tx, command.IncidentID, changed)
}

// admitReferenceCollectionTx locks the source and the added records in one
// statement, in canonical UUID order, and admits them: every added record as
// a collection target, the source of an assignment field as a record of the
// field's family, and the source of any addition as a fresh link endpoint.
// A command that only removes references locks no records unless it targets
// an assignment field.
func (s *Store) admitReferenceCollectionTx(ctx context.Context, tx pgx.Tx, command ReferenceCollectionCommand) error {
	family, _, assignment := partyassignment.Field(command.FieldKey)
	if assignment && (command.LinkType != vocabulary.LinkTypeReferencesRecord || command.ExpectedTargetType != "party") {
		return collectionValidationError(command.FieldKey)
	}
	additions := referenceAdditions(command.Actions)
	if len(additions) == 0 && !assignment {
		return nil
	}
	envelopes, merged, err := s.lockCollectionRecordsTx(ctx, tx, command.IncidentID, append([]uuid.UUID{command.SourceRecordID}, additions...))
	if err != nil {
		return err
	}
	if err := admitCollectionTargets(envelopes, merged, command.IncidentID, additions, command.ExpectedTargetType, command.FieldKey); err != nil {
		return err
	}
	if assignment {
		if err := admitCollectionTargets(envelopes, merged, command.IncidentID, []uuid.UUID{command.SourceRecordID}, family, command.FieldKey); err != nil {
			return err
		}
	}
	if len(additions) == 0 {
		return nil
	}
	for _, recordID := range additions {
		if err := validateRecordLinkCommand(command.LinkType, vocabulary.LinkProvenanceManual, nil, command.SourceRecordID, recordID); err != nil {
			return err
		}
	}
	if !activeIncidentEnvelope(envelopes[command.SourceRecordID], command.IncidentID) || merged[command.SourceRecordID] {
		return &EndpointUnavailableError{Role: EndpointSource, RecordID: command.SourceRecordID}
	}
	return nil
}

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
func applyReferenceActionTx(ctx context.Context, tx pgx.Tx, command ReferenceCollectionCommand, action ReferenceAction, now time.Time) (Mutation, bool, error) {
	if !action.remove {
		created, inserted, err := rowstore.InsertFieldReferenceTx(ctx, tx, newFieldReference(command.IncidentID, command.SourceRecordID, action.recordID, command.FieldKey, command.LinkType, command.ActorUserID, now))
		if err != nil || !inserted {
			return Mutation{}, false, err
		}
		mutation, err := mutationvalue.NewRecordLink(valuecodec.OperationCreate, nil, &created)
		return mutation, err == nil, err
	}
	before, err := rowstore.GetActiveLinkTx(ctx, tx, rowstore.LinkKey{
		IncidentID:  command.IncidentID,
		SrcRecordID: command.SourceRecordID,
		DstRecordID: action.recordID,
		LinkType:    command.LinkType,
		FieldKey:    &command.FieldKey,
	})
	if errors.Is(err, rowstore.ErrNotFound) {
		return Mutation{}, false, collectionValidationError(command.FieldKey)
	}
	if err != nil {
		return Mutation{}, false, err
	}
	after, err := rowstore.TombstoneFieldReferenceTx(ctx, tx, before.RecordLinkID, command.ExpectedTargetType, command.ActorUserID, now)
	if errors.Is(err, rowstore.ErrNotFound) {
		return Mutation{}, false, collectionValidationError(command.FieldKey)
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
	before, err := rowstore.GetActiveTagTx(ctx, tx, command.IncidentID, command.RecordID, action.ref.RecordTagID)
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
