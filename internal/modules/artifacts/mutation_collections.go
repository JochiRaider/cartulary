package artifacts

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/artifacts/internal/sourcecatalog"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
)

func validateArtifactReferencesTx(ctx context.Context, tx pgx.Tx, members MemberReferenceCapability, linkStore LinkCapability, incidentID uuid.UUID, viewSchemaID string, values map[string]fieldValue, collections map[string]collectionActionPayload) error {
	for fieldKey, value := range values {
		if value.UUID != nil && strings.HasSuffix(fieldKey, "_user_id") {
			if err := members.ValidateIncidentMemberUserTx(ctx, tx, incidentID, *value.UUID, fieldKey); err != nil {
				return err
			}
		}
	}
	for fieldKey, payload := range collections {
		if err := validateArtifactCollectionPayloadTx(ctx, tx, linkStore, incidentID, viewSchemaID, fieldKey, payload); err != nil {
			return err
		}
	}
	return nil
}

func validateArtifactPatchReferencesTx(ctx context.Context, tx pgx.Tx, members MemberReferenceCapability, linkStore LinkCapability, incidentID uuid.UUID, request patchRequest) error {
	for _, change := range request.Changes {
		if change.Value != nil && change.Value.UUID != nil && strings.HasSuffix(change.FieldKey, "_user_id") {
			if err := members.ValidateIncidentMemberUserTx(ctx, tx, incidentID, *change.Value.UUID, change.FieldKey); err != nil {
				return err
			}
		}
		if change.Collection != nil {
			if err := validateArtifactCollectionPayloadTx(ctx, tx, linkStore, incidentID, request.ViewSchemaID, change.FieldKey, *change.Collection); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateArtifactCollectionPayloadTx(ctx context.Context, tx pgx.Tx, linkStore LinkCapability, incidentID uuid.UUID, viewSchemaID string, fieldKey string, payload collectionActionPayload) error {
	sourcePolicy, ok := lookupArtifactSourceField(fieldKey)
	if !ok || sourcePolicy.ViewSchemaID != viewSchemaID ||
		sourcePolicy.Kind != sourcecatalog.FieldKindCollection || (!sourcePolicy.View.Writable && !sourcePolicy.View.CreateWritable) {
		return collectionValidationError(fieldKey)
	}
	policy := collectionPolicyFromCatalogField(sourcePolicy)
	if policy.allowsRiskRefs() {
		return validateHandoffRiskRefPayload(riskRefPayloadFromWorkbook(payload))
	}
	switch {
	case policy.allowsRecordRefs() || policy.allowsPartyRefs():
		_, additions, err := artifactReferenceActions(policy, payload)
		if err != nil {
			return err
		}
		linkType, err := vocabulary.ParseLinkType(policy.LinkType)
		if err != nil {
			return err
		}
		return linkStore.ValidateReferenceCollectionTx(ctx, tx, links.ReferenceCollectionValidation{
			IncidentID: incidentID, FieldKey: policy.FieldKey, LinkType: linkType,
			ExpectedTargetType: policy.ExpectedTargetType, AddRecordIDs: additions,
		})
	case policy.allowsTags():
		actions, err := artifactTagActions(policy, payload)
		if err != nil {
			return err
		}
		return links.ValidateTagCollection(policy.FieldKey, actions)
	default:
		return collectionValidationError(fieldKey)
	}
}

func (f *MutationFacade) applyCollectionsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordID uuid.UUID, actorID uuid.UUID, viewSchemaID string, collections map[string]collectionActionPayload, now time.Time) ([]links.Mutation, error) {
	fieldKeys := make([]string, 0, len(collections))
	for fieldKey := range collections {
		fieldKeys = append(fieldKeys, fieldKey)
	}
	slices.Sort(fieldKeys)
	mutations := make([]links.Mutation, 0)
	for _, fieldKey := range fieldKeys {
		_, collectionResult, err := f.applyCollectionTx(ctx, tx, incidentID, recordID, actorID, viewSchemaID, fieldKey, collections[fieldKey], now)
		if err != nil {
			return nil, err
		}
		mutations = append(mutations, collectionResult...)
	}
	return mutations, nil
}

func (f *MutationFacade) applyCollectionTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordID uuid.UUID, actorID uuid.UUID, viewSchemaID string, fieldKey string, payload collectionActionPayload, now time.Time) (bool, []links.Mutation, error) {
	sourcePolicy, ok := lookupArtifactSourceField(fieldKey)
	if !ok || sourcePolicy.ViewSchemaID != viewSchemaID ||
		sourcePolicy.Kind != sourcecatalog.FieldKindCollection || (!sourcePolicy.View.Writable && !sourcePolicy.View.CreateWritable) {
		return false, nil, collectionValidationError(fieldKey)
	}
	policy := collectionPolicyFromCatalogField(sourcePolicy)
	if policy.allowsRiskRefs() {
		changed, err := f.source.rows.applyHandoffRiskRefPayloadTx(ctx, tx, f.recordEnvelopes, incidentID, recordID, actorID, riskRefPayloadFromWorkbook(payload), now)
		return changed, nil, err
	}
	switch {
	case policy.allowsRecordRefs() || policy.allowsPartyRefs():
		actions, _, err := artifactReferenceActions(policy, payload)
		if err != nil {
			return false, nil, err
		}
		linkType, err := vocabulary.ParseLinkType(policy.LinkType)
		if err != nil {
			return false, nil, err
		}
		result, err := f.linkStore.ApplyReferenceCollectionTx(ctx, tx, links.ReferenceCollectionCommand{
			IncidentID: incidentID, SourceRecordID: recordID, ActorUserID: actorID,
			FieldKey: policy.FieldKey, LinkType: linkType, ExpectedTargetType: policy.ExpectedTargetType,
			Actions: actions, Now: now,
		})
		return len(result.Mutations()) > 0, result.Mutations(), err
	case policy.allowsTags():
		actions, err := artifactTagActions(policy, payload)
		if err != nil {
			return false, nil, err
		}
		result, err := f.linkStore.ApplyTagCollectionTx(ctx, tx, links.TagCollectionCommand{
			IncidentID: incidentID, RecordID: recordID, ActorUserID: actorID,
			FieldKey: policy.FieldKey, Actions: actions, Now: now,
		})
		return len(result.Mutations()) > 0, result.Mutations(), err
	default:
		return false, nil, collectionValidationError(fieldKey)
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
// Links actions in request order (Core 01 REQ-01-069) and lists the records
// the actions add.
func artifactReferenceActions(policy collectionPolicy, payload collectionActionPayload) ([]links.ReferenceAction, []uuid.UUID, error) {
	addOp, removeOp, parseItemRef := "add_record_ref", "remove_record_ref", links.ParseRecordRefItemRef
	if policy.allowsPartyRefs() {
		addOp, removeOp, parseItemRef = "add_party_ref", "remove_party_ref", links.ParsePartyRefItemRef
	}
	actions := make([]links.ReferenceAction, 0, len(payload.Actions))
	additions := make([]uuid.UUID, 0, len(payload.Actions))
	for _, action := range payload.Actions {
		if !policy.allowsOp(action.Op) {
			return nil, nil, collectionValidationError(policy.FieldKey)
		}
		switch action.Op {
		case addOp:
			target := action.LinkedRecordID
			if policy.allowsPartyRefs() {
				target = action.PartyID
			}
			if target == nil {
				return nil, nil, collectionValidationError(policy.FieldKey)
			}
			actions = append(actions, links.AddReference(*target))
			additions = append(additions, *target)
		case removeOp:
			recordID, err := parseItemRef(action.ItemRef)
			if err != nil {
				return nil, nil, collectionValidationError(policy.FieldKey)
			}
			actions = append(actions, links.RemoveReference(recordID))
		default:
			return nil, nil, collectionValidationError(policy.FieldKey)
		}
	}
	return actions, additions, nil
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
	return &ValidationError{Field: fieldKey, ReasonCode: "invalid_value"}
}
