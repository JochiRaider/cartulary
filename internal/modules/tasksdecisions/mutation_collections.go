package tasksdecisions

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/sourcecatalog"
)

// applyPreparedCollectionsTx writes a create's prepared collections in
// field-key order.
func applyPreparedCollectionsTx(ctx context.Context, collections map[string]*links.PreparedReferenceCollection, recordID uuid.UUID, actorID uuid.UUID, now time.Time) ([]links.Mutation, error) {
	fieldKeys := make([]string, 0, len(collections))
	for fieldKey := range collections {
		fieldKeys = append(fieldKeys, fieldKey)
	}
	slices.Sort(fieldKeys)
	mutations := make([]links.Mutation, 0)
	for _, fieldKey := range fieldKeys {
		_, applied, err := applyPreparedCollectionTx(ctx, collections[fieldKey], recordID, actorID, now)
		if err != nil {
			return nil, err
		}
		mutations = append(mutations, applied...)
	}
	return mutations, nil
}

// prepareCollectionTx parses one record-reference payload under the field's
// descriptor and has Links admit it. sourceRecordID is the record being
// patched, or uuid.Nil for a create.
func prepareCollectionTx(ctx context.Context, tx pgx.Tx, linkStore LinkCapability, viewSchemaID string, incidentID uuid.UUID, sourceRecordID uuid.UUID, fieldKey string, payload CollectionActionPayload) (*links.PreparedReferenceCollection, error) {
	descriptor, ok := lookupCollectionDescriptor(fieldKey)
	if !ok || descriptor.ViewSchemaID != viewSchemaID {
		return nil, &ValidationError{Field: fieldKey, ReasonCode: mutationreason.InvalidValue}
	}
	actions, err := recordRefActions(descriptor, payload)
	if err != nil {
		return nil, err
	}
	linkType, err := vocabulary.ParseLinkType(descriptor.LinkType)
	if err != nil {
		return nil, err
	}
	return linkStore.PrepareReferenceCollectionTx(ctx, tx, links.ReferenceCollection{
		IncidentID: incidentID, SourceRecordID: sourceRecordID, FieldKey: descriptor.FieldKey,
		LinkType: linkType, ExpectedTargetType: descriptor.ExpectedTargetType, Actions: actions,
	})
}

// applyPreparedCollectionTx writes one prepared collection to the record and
// reports whether it changed anything.
func applyPreparedCollectionTx(ctx context.Context, collection *links.PreparedReferenceCollection, recordID uuid.UUID, actorID uuid.UUID, now time.Time) (bool, []links.Mutation, error) {
	result, err := collection.ApplyTx(ctx, links.ReferenceCollectionWrite{SourceRecordID: recordID, ActorUserID: actorID, Now: now})
	if err != nil {
		return false, nil, err
	}
	return len(result.Mutations()) > 0, result.Mutations(), nil
}

func (f *MutationFacade) appendRecordLinkMutationsTx(ctx context.Context, tx pgx.Tx, changeSetID uuid.UUID, startSequence int, mutations []links.Mutation) error {
	for index, mutation := range mutations {
		if err := f.revisions.AppendMutationTx(ctx, tx, revisions.AppendNonRowMutationParams{
			ChangeSetID:   changeSetID,
			SequenceNo:    startSequence + index,
			TargetKind:    mutation.TargetKind(),
			TargetID:      mutation.TargetID(),
			OperationKind: mutation.OperationKind(),
			BeforeValue:   mutation.BeforeValue(),
			AfterValue:    mutation.AfterValue(),
		}); err != nil {
			return err
		}
	}
	return nil
}

type collectionDescriptor struct {
	ViewSchemaID       string
	FieldKey           string
	LinkType           string
	ExpectedTargetType string
	AllowedOperations  []string
}

func isRecordRefCollectionField(fieldKey string) bool {
	_, ok := lookupCollectionDescriptor(fieldKey)
	return ok
}

func allowsCollectionOp(fieldKey string, op string) bool {
	descriptor, ok := lookupCollectionDescriptor(fieldKey)
	if !ok {
		return false
	}
	return slices.Contains(descriptor.AllowedOperations, op)
}

func lookupCollectionDescriptor(fieldKey string) (collectionDescriptor, bool) {
	catalog, err := sourcecatalog.Load()
	if err != nil {
		return collectionDescriptor{}, false
	}
	field, ok := catalog.Field(fieldKey)
	if !ok || field.Kind != sourcecatalog.FieldKindCollection || field.Collection.Family != "record_ref" {
		return collectionDescriptor{}, false
	}
	return collectionDescriptor{
		ViewSchemaID: field.ViewSchemaID, FieldKey: field.FieldKey, LinkType: field.Collection.LinkType,
		ExpectedTargetType: field.Collection.ExpectedTargetRecordType,
		AllowedOperations:  slices.Clone(field.Collection.AllowedOperations),
	}, true
}

// recordRefActions parses a record-reference payload into Links actions in
// request order (Core 01 REQ-01-069). Tasks/Decisions reports an action it
// cannot parse as its own validation error.
func recordRefActions(descriptor collectionDescriptor, payload CollectionActionPayload) ([]links.ReferenceAction, error) {
	actions := make([]links.ReferenceAction, 0, len(payload.Actions))
	for _, action := range payload.Actions {
		switch action.Op {
		case "add_record_ref":
			if action.LinkedRecordID == nil {
				return nil, &ValidationError{Field: descriptor.FieldKey, ReasonCode: mutationreason.InvalidValue}
			}
			actions = append(actions, links.AddReference(*action.LinkedRecordID))
		case "remove_record_ref":
			recordID, err := links.ParseRecordRefItemRef(action.ItemRef)
			if err != nil {
				return nil, &ValidationError{Field: descriptor.FieldKey, ReasonCode: mutationreason.InvalidValue}
			}
			actions = append(actions, links.RemoveReference(recordID))
		default:
			return nil, &ValidationError{Field: descriptor.FieldKey, ReasonCode: mutationreason.InvalidValue}
		}
	}
	return actions, nil
}
