package artifacts

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/artifacts/internal/sourcecatalog"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
)

// preparedCollection is one collection field of a request after validation:
// its parsed actions and, for a reference field, the Links collection admitted
// in the request's transaction. Only prepareArtifactCollectionTx makes one,
// and the write pass applies it.
type preparedCollection struct {
	kind       preparedCollectionKind
	fieldKey   string
	references *links.PreparedReferenceCollection
	tags       []links.TagAction
	riskRefs   riskRefActionPayload
}

type preparedCollectionKind int

const (
	preparedReferences preparedCollectionKind = iota + 1
	preparedTags
	preparedRiskRefs
)

var errCollectionNotPrepared = errors.New("artifacts: collection change was not prepared")

// prepareArtifactReferencesTx checks a create's member references and
// prepares its collections, one field at a time in field-key order, as a
// patch does. The collections name no source, because the record does not
// exist yet.
func prepareArtifactReferencesTx(ctx context.Context, tx pgx.Tx, members MemberReferenceCapability, linkStore LinkCapability, incidentID uuid.UUID, viewSchemaID string, values map[string]fieldValue, collections map[string]collectionActionPayload) (map[string]preparedCollection, error) {
	fieldKeys := make([]string, 0, len(values)+len(collections))
	for fieldKey := range values {
		fieldKeys = append(fieldKeys, fieldKey)
	}
	for fieldKey := range collections {
		fieldKeys = append(fieldKeys, fieldKey)
	}
	slices.Sort(fieldKeys)
	prepared := make(map[string]preparedCollection, len(collections))
	for _, fieldKey := range slices.Compact(fieldKeys) {
		if value, ok := values[fieldKey]; ok && value.UUID != nil && strings.HasSuffix(fieldKey, "_user_id") {
			if err := members.ValidateIncidentMemberUserTx(ctx, tx, incidentID, *value.UUID, fieldKey); err != nil {
				return nil, err
			}
		}
		if payload, ok := collections[fieldKey]; ok {
			collection, err := prepareArtifactCollectionTx(ctx, tx, linkStore, incidentID, uuid.Nil, viewSchemaID, fieldKey, payload)
			if err != nil {
				return nil, err
			}
			prepared[fieldKey] = collection
		}
	}
	return prepared, nil
}

// prepareArtifactPatchReferencesTx checks a patch's member references and
// prepares its collections for the record, in the field-key order that
// admission gives the changes.
func prepareArtifactPatchReferencesTx(ctx context.Context, tx pgx.Tx, members MemberReferenceCapability, linkStore LinkCapability, incidentID uuid.UUID, recordID uuid.UUID, request patchRequest) (map[string]preparedCollection, error) {
	prepared := make(map[string]preparedCollection)
	for _, change := range request.Changes {
		if change.Value != nil && change.Value.UUID != nil && strings.HasSuffix(change.FieldKey, "_user_id") {
			if err := members.ValidateIncidentMemberUserTx(ctx, tx, incidentID, *change.Value.UUID, change.FieldKey); err != nil {
				return nil, err
			}
		}
		if change.Collection != nil {
			collection, err := prepareArtifactCollectionTx(ctx, tx, linkStore, incidentID, recordID, request.ViewSchemaID, change.FieldKey, *change.Collection)
			if err != nil {
				return nil, err
			}
			prepared[change.FieldKey] = collection
		}
	}
	return prepared, nil
}

// prepareArtifactCollectionTx parses one collection payload under the field's
// policy and, for a reference field, has Links admit it. sourceRecordID is the
// record being patched, or uuid.Nil for a create.
func prepareArtifactCollectionTx(ctx context.Context, tx pgx.Tx, linkStore LinkCapability, incidentID uuid.UUID, sourceRecordID uuid.UUID, viewSchemaID string, fieldKey string, payload collectionActionPayload) (preparedCollection, error) {
	sourcePolicy, ok := lookupArtifactSourceField(fieldKey)
	if !ok || sourcePolicy.ViewSchemaID != viewSchemaID ||
		sourcePolicy.Kind != sourcecatalog.FieldKindCollection || (!sourcePolicy.View.Writable && !sourcePolicy.View.CreateWritable) {
		return preparedCollection{}, collectionValidationError(fieldKey)
	}
	policy := collectionPolicyFromCatalogField(sourcePolicy)
	if policy.allowsRiskRefs() {
		riskRefs := riskRefPayloadFromWorkbook(payload)
		if err := validateHandoffRiskRefPayload(riskRefs); err != nil {
			return preparedCollection{}, err
		}
		return preparedCollection{kind: preparedRiskRefs, fieldKey: fieldKey, riskRefs: riskRefs}, nil
	}
	switch {
	case policy.allowsRecordRefs() || policy.allowsPartyRefs():
		actions, err := artifactReferenceActions(policy, payload)
		if err != nil {
			return preparedCollection{}, err
		}
		linkType, err := vocabulary.ParseLinkType(policy.LinkType)
		if err != nil {
			return preparedCollection{}, err
		}
		references, err := linkStore.PrepareReferenceCollectionTx(ctx, tx, links.ReferenceCollection{
			IncidentID: incidentID, SourceRecordID: sourceRecordID, FieldKey: policy.FieldKey,
			LinkType: linkType, ExpectedTargetType: policy.ExpectedTargetType, Actions: actions,
		})
		if err != nil {
			return preparedCollection{}, err
		}
		return preparedCollection{kind: preparedReferences, fieldKey: policy.FieldKey, references: references}, nil
	case policy.allowsTags():
		actions, err := artifactTagActions(policy, payload)
		if err != nil {
			return preparedCollection{}, err
		}
		if err := links.ValidateTagCollection(policy.FieldKey, actions); err != nil {
			return preparedCollection{}, err
		}
		return preparedCollection{kind: preparedTags, fieldKey: policy.FieldKey, tags: actions}, nil
	default:
		return preparedCollection{}, collectionValidationError(fieldKey)
	}
}

// applyCollectionsTx writes a create's prepared collections in field-key
// order.
func (f *MutationFacade) applyCollectionsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordID uuid.UUID, actorID uuid.UUID, collections map[string]preparedCollection, now time.Time) ([]links.Mutation, error) {
	fieldKeys := make([]string, 0, len(collections))
	for fieldKey := range collections {
		fieldKeys = append(fieldKeys, fieldKey)
	}
	slices.Sort(fieldKeys)
	mutations := make([]links.Mutation, 0)
	for _, fieldKey := range fieldKeys {
		_, collectionResult, err := f.applyCollectionTx(ctx, tx, incidentID, recordID, actorID, collections[fieldKey], now)
		if err != nil {
			return nil, err
		}
		mutations = append(mutations, collectionResult...)
	}
	return mutations, nil
}

// applyCollectionTx writes one prepared collection to the record and reports
// whether it changed anything.
func (f *MutationFacade) applyCollectionTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordID uuid.UUID, actorID uuid.UUID, collection preparedCollection, now time.Time) (bool, []links.Mutation, error) {
	switch collection.kind {
	case preparedRiskRefs:
		changed, err := f.source.rows.applyHandoffRiskRefPayloadTx(ctx, tx, f.recordEnvelopes, incidentID, recordID, actorID, collection.riskRefs, now)
		return changed, nil, err
	case preparedReferences:
		result, err := collection.references.ApplyTx(ctx, links.ReferenceCollectionWrite{SourceRecordID: recordID, ActorUserID: actorID, Now: now})
		return len(result.Mutations()) > 0, result.Mutations(), err
	case preparedTags:
		result, err := f.linkStore.ApplyTagCollectionTx(ctx, tx, links.TagCollectionCommand{
			IncidentID: incidentID, RecordID: recordID, ActorUserID: actorID,
			FieldKey: collection.fieldKey, Actions: collection.tags, Now: now,
		})
		return len(result.Mutations()) > 0, result.Mutations(), err
	default:
		return false, nil, errCollectionNotPrepared
	}
}

func (f *MutationFacade) appendCollectionMutationsTx(ctx context.Context, tx pgx.Tx, changeSetID uuid.UUID, startSequence int, mutations []links.Mutation) (int, error) {
	sequence := startSequence
	for _, mutation := range mutations {
		if err := f.revisions.AppendNonRowMutationTx(ctx, tx, revisions.AppendNonRowMutationParams{
			ChangeSetID: changeSetID, SequenceNo: sequence, TargetKind: mutation.TargetKind(),
			TargetID: mutation.TargetID(), OperationKind: mutation.OperationKind(),
			BeforeValue: mutation.BeforeValue(), AfterValue: mutation.AfterValue(),
		}); err != nil {
			return sequence, err
		}
		sequence++
	}
	return sequence, nil
}

// artifactReferenceActions parses a record- or party-reference payload into
// Links actions in request order (Core 01 REQ-01-069).
func artifactReferenceActions(policy collectionPolicy, payload collectionActionPayload) ([]links.ReferenceAction, error) {
	addOp, removeOp, parseItemRef := "add_record_ref", "remove_record_ref", links.ParseRecordRefItemRef
	if policy.allowsPartyRefs() {
		addOp, removeOp, parseItemRef = "add_party_ref", "remove_party_ref", links.ParsePartyRefItemRef
	}
	actions := make([]links.ReferenceAction, 0, len(payload.Actions))
	for _, action := range payload.Actions {
		if !policy.allowsOp(action.Op) {
			return nil, collectionValidationError(policy.FieldKey)
		}
		switch action.Op {
		case addOp:
			target := action.LinkedRecordID
			if policy.allowsPartyRefs() {
				target = action.PartyID
			}
			if target == nil {
				return nil, collectionValidationError(policy.FieldKey)
			}
			actions = append(actions, links.AddReference(*target))
		case removeOp:
			recordID, err := parseItemRef(action.ItemRef)
			if err != nil {
				return nil, collectionValidationError(policy.FieldKey)
			}
			actions = append(actions, links.RemoveReference(recordID))
		default:
			return nil, collectionValidationError(policy.FieldKey)
		}
	}
	return actions, nil
}

// artifactTagActions parses a tag payload into Links actions in request order.
func artifactTagActions(policy collectionPolicy, payload collectionActionPayload) ([]links.TagAction, error) {
	actions := make([]links.TagAction, 0, len(payload.Actions))
	for _, action := range payload.Actions {
		if !policy.allowsOp(action.Op) {
			return nil, collectionValidationError(policy.FieldKey)
		}
		switch action.Op {
		case "add_tag":
			actions = append(actions, links.AddTag(links.TagText{RawText: action.RawText, NormalizedText: action.NormalizedText}))
		case "remove_tag":
			recordID, tagID, err := links.ParseRecordTagItemRef(action.ItemRef)
			if err != nil {
				return nil, collectionValidationError(policy.FieldKey)
			}
			actions = append(actions, links.RemoveTag(links.RecordTagRef{RecordID: recordID, RecordTagID: tagID}))
		default:
			return nil, collectionValidationError(policy.FieldKey)
		}
	}
	return actions, nil
}

func riskRefPayloadFromWorkbook(payload collectionActionPayload) riskRefActionPayload {
	actions := make([]riskRefAction, 0, len(payload.Actions))
	for _, action := range payload.Actions {
		actions = append(actions, riskRefAction{
			Op:          action.Op,
			ItemRef:     action.ItemRef,
			RiskRefText: action.RiskRefText,
		})
	}
	return riskRefActionPayload{Actions: actions}
}

// collectionValidationError reports a collection payload that Artifacts
// itself refuses: an unknown field or an action it cannot parse.
func collectionValidationError(fieldKey string) *ValidationError {
	return &ValidationError{Field: fieldKey, ReasonCode: mutationreason.InvalidValue}
}
