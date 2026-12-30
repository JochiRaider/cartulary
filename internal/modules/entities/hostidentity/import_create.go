package hostidentity

import (
	"context"
	"fmt"
	"reflect"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/entities/projectionports"
	"github.com/JochiRaider/cartulary/internal/modules/imports/ownerfacade"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

type ImportDependencies struct {
	Revisions              *revisions.Appender
	ProjectionMutationRows projectionports.MutationRows
	Collaboration          collaboration.RecordChangedAppender
	ConflictFields         conflicts.FieldResolver
}

type importOwner struct {
	*mutationCore
}

func NewImportCreateFacade(
	targetViewSchemaID string,
	facadeID string,
	dependencies ImportDependencies,
) (ownerfacade.ImportOwnerCreateFacade, error) {
	if targetViewSchemaID != entitycontract.HostsViewSchemaID && targetViewSchemaID != entitycontract.IdentitiesViewSchemaID {
		return nil, fmt.Errorf("entity import surface %q not mapped", targetViewSchemaID)
	}
	for _, dependency := range []struct {
		name  string
		value any
	}{
		{name: "Revisions", value: dependencies.Revisions},
		{name: "ProjectionMutationRows", value: dependencies.ProjectionMutationRows},
		{name: "Collaboration", value: dependencies.Collaboration},
		{name: "ConflictFields", value: dependencies.ConflictFields},
	} {
		if isNilStoreDependency(dependency.value) {
			return nil, fmt.Errorf("compose Host/Identity import create facade: %s is required", dependency.name)
		}
	}
	core, err := newMutationCore(dependencies.Revisions, dependencies.ProjectionMutationRows, dependencies.Collaboration, dependencies.ConflictFields)
	if err != nil {
		return nil, fmt.Errorf("compose Host/Identity import create facade: %w", err)
	}
	owner := &importOwner{mutationCore: core}
	return ownerfacade.NewImportOwnerCreateFacade(
		ownerfacade.ImportOwnerCreateBinding{
			TargetViewSchemaID: targetViewSchemaID,
			FacadeID:           facadeID,
		},
		owner.createImportRowTx,
	)
}

func (s *importOwner) createImportRowTx(ctx context.Context, tx pgx.Tx, command ownerfacade.ImportOwnerCreateCommand) (ownerfacade.ImportOwnerCreateResponse, error) {
	request := command.Request
	createRequest, err := entityCreateRequestFromImport(request.TargetViewSchemaID, request.ClientTxnID, request.FieldValues)
	if err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	now := command.Now.UTC()
	actor := authn.UserRecord{ID: request.ActorUserID}

	switch request.TargetViewSchemaID {
	case entitycontract.HostsViewSchemaID:
		record, before, operation, _, snapshot, err := s.upsertHostTx(ctx, tx, actor, request.IncidentID, createRequest, now)
		if err != nil {
			return ownerfacade.ImportOwnerCreateResponse{}, importAdmissionError(request.TargetViewSchemaID, err)
		}
		if err := s.ports.projections.RefreshHostTx(ctx, tx, record.RecordID); err != nil {
			return ownerfacade.ImportOwnerCreateResponse{}, err
		}
		return s.finalizeHostImportRowTx(
			ctx, tx, command, record.RecordID, record.RowVersion,
			before, snapshot, buildHostRow(record), operation,
		)
	case entitycontract.IdentitiesViewSchemaID:
		record, before, operation, _, snapshot, err := s.upsertIdentityTx(ctx, tx, actor, request.IncidentID, createRequest, now)
		if err != nil {
			return ownerfacade.ImportOwnerCreateResponse{}, importAdmissionError(request.TargetViewSchemaID, err)
		}
		if err := s.ports.projections.RefreshIdentityTx(ctx, tx, record.RecordID); err != nil {
			return ownerfacade.ImportOwnerCreateResponse{}, err
		}
		return s.finalizeIdentityImportRowTx(
			ctx, tx, command, record.RecordID, record.RowVersion,
			before, snapshot, buildIdentityRow(record), operation,
		)
	default:
		return ownerfacade.ImportOwnerCreateResponse{}, fmt.Errorf("entity import surface %q not mapped", request.TargetViewSchemaID)
	}
}

func (s *importOwner) finalizeHostImportRowTx(
	ctx context.Context,
	tx pgx.Tx,
	command ownerfacade.ImportOwnerCreateCommand,
	recordID uuid.UUID,
	rowVersion int64,
	beforeRow map[string]any,
	beforeSnapshot *revisions.RecordSnapshot,
	afterRow map[string]any,
	operationKind string,
) (ownerfacade.ImportOwnerCreateResponse, error) {
	afterSnapshot, err := s.revisionAppender.CaptureRecordSnapshotTx(ctx, tx, recordID)
	if err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	operation := operationKind
	createdOrReused := "created"
	resultCode := "created"
	var beforeVersionID *string
	if beforeRow != nil {
		createdOrReused = "reused"
		resultCode = "reused"
		beforeVersion := rowVersion
		if reflect.DeepEqual(beforeRow, afterRow) {
			operation = "reuse"
		} else {
			resultCode = "updated"
			if rowVersion > 1 {
				beforeVersion = rowVersion - 1
			}
		}
		value := entityVersionID("host", recordID, beforeVersion)
		beforeVersionID = &value
	}
	if operation == "" {
		operation = "host_import_create"
	}
	afterVersionID := entityVersionID("host", recordID, rowVersion)
	if err := s.revisionAppender.AppendRecordMutationTx(ctx, tx, revisions.AppendRecordMutationParams{
		ChangeSetID:     command.ChangeSetID,
		SequenceNo:      command.SequenceNo,
		TargetKind:      "host",
		RecordID:        recordID,
		OperationKind:   operation,
		BeforeVersionID: beforeVersionID,
		AfterVersionID:  &afterVersionID,
		BeforeSnapshot:  beforeSnapshot,
		AfterSnapshot:   &afterSnapshot,
	}); err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	if beforeRow == nil || !reflect.DeepEqual(beforeRow, afterRow) {
		changedFields := entityChangedFieldKeys(beforeRow, afterRow)
		facts, err := s.revisionFacts(entitycontract.HostsViewSchemaID, beforeRow, afterRow)
		if err != nil {
			return ownerfacade.ImportOwnerCreateResponse{}, err
		}
		if err := s.revisionAppender.AppendLiveRevisionTx(ctx, tx, revisions.LiveRevisionInput{
			ChangeSetID:    command.ChangeSetID,
			RecordID:       recordID,
			RowVersion:     rowVersion,
			BeforeSnapshot: beforeSnapshot,
			AfterSnapshot:  &afterSnapshot,
			ConflictFacts:  facts,
		}); err != nil {
			return ownerfacade.ImportOwnerCreateResponse{}, err
		}
		request := command.Request
		if err := s.appendRecordChangedTx(
			ctx, tx, request.IncidentID, request.ActorUserID,
			request.ClientTxnID, command.ChangeSetID, recordID, rowVersion,
			max(command.SequenceNo-1, 0), command.Now,
			entitycontract.HostsViewSchemaID, afterRow, changedFields,
		); err != nil {
			return ownerfacade.ImportOwnerCreateResponse{}, err
		}
	}
	return ownerfacade.ImportOwnerCreateResponse{
		RecordID:             recordID,
		RowVersion:           rowVersion,
		ChangeSetMutationRef: fmt.Sprintf("change_set_mutation:%s:%d", command.ChangeSetID, command.SequenceNo),
		CreatedOrReused:      createdOrReused,
		OwnerResultCode:      resultCode,
		RowRefresh:           afterRow,
	}, nil
}

func (s *importOwner) finalizeIdentityImportRowTx(
	ctx context.Context,
	tx pgx.Tx,
	command ownerfacade.ImportOwnerCreateCommand,
	recordID uuid.UUID,
	rowVersion int64,
	beforeRow map[string]any,
	beforeSnapshot *revisions.RecordSnapshot,
	afterRow map[string]any,
	operationKind string,
) (ownerfacade.ImportOwnerCreateResponse, error) {
	afterSnapshot, err := s.revisionAppender.CaptureRecordSnapshotTx(ctx, tx, recordID)
	if err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	operation := operationKind
	createdOrReused := "created"
	resultCode := "created"
	var beforeVersionID *string
	if beforeRow != nil {
		createdOrReused = "reused"
		resultCode = "reused"
		beforeVersion := rowVersion
		if reflect.DeepEqual(beforeRow, afterRow) {
			operation = "reuse"
		} else {
			resultCode = "updated"
			if rowVersion > 1 {
				beforeVersion = rowVersion - 1
			}
		}
		value := entityVersionID("identity", recordID, beforeVersion)
		beforeVersionID = &value
	}
	if operation == "" {
		operation = "identity_import_create"
	}
	afterVersionID := entityVersionID("identity", recordID, rowVersion)
	if err := s.revisionAppender.AppendRecordMutationTx(ctx, tx, revisions.AppendRecordMutationParams{
		ChangeSetID:     command.ChangeSetID,
		SequenceNo:      command.SequenceNo,
		TargetKind:      "identity",
		RecordID:        recordID,
		OperationKind:   operation,
		BeforeVersionID: beforeVersionID,
		AfterVersionID:  &afterVersionID,
		BeforeSnapshot:  beforeSnapshot,
		AfterSnapshot:   &afterSnapshot,
	}); err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	if beforeRow == nil || !reflect.DeepEqual(beforeRow, afterRow) {
		changedFields := entityChangedFieldKeys(beforeRow, afterRow)
		facts, err := s.revisionFacts(entitycontract.IdentitiesViewSchemaID, beforeRow, afterRow)
		if err != nil {
			return ownerfacade.ImportOwnerCreateResponse{}, err
		}
		if err := s.revisionAppender.AppendLiveRevisionTx(ctx, tx, revisions.LiveRevisionInput{
			ChangeSetID:    command.ChangeSetID,
			RecordID:       recordID,
			RowVersion:     rowVersion,
			BeforeSnapshot: beforeSnapshot,
			AfterSnapshot:  &afterSnapshot,
			ConflictFacts:  facts,
		}); err != nil {
			return ownerfacade.ImportOwnerCreateResponse{}, err
		}
		request := command.Request
		if err := s.appendRecordChangedTx(
			ctx, tx, request.IncidentID, request.ActorUserID,
			request.ClientTxnID, command.ChangeSetID, recordID, rowVersion,
			max(command.SequenceNo-1, 0), command.Now,
			entitycontract.IdentitiesViewSchemaID, afterRow, changedFields,
		); err != nil {
			return ownerfacade.ImportOwnerCreateResponse{}, err
		}
	}
	return ownerfacade.ImportOwnerCreateResponse{
		RecordID:             recordID,
		RowVersion:           rowVersion,
		ChangeSetMutationRef: fmt.Sprintf("change_set_mutation:%s:%d", command.ChangeSetID, command.SequenceNo),
		CreatedOrReused:      createdOrReused,
		OwnerResultCode:      resultCode,
		RowRefresh:           afterRow,
	}, nil
}

// entityCreateRequestFromImport admits each imported scalar under the rule of
// an interactive create, so an imported value meets its field's string
// contract or the row is refused.
func entityCreateRequestFromImport(viewSchemaID string, clientTxnID string, fields []ownerfacade.ImportFieldValue) (CreateRequest, error) {
	request := CreateRequest{
		ClientTxnID: clientTxnID,
		Values:      make(map[string]string, len(fields)),
		AliasAdds:   make(map[string][]CollectionAction),
	}
	for _, field := range fields {
		value, ok := field.NormalizedValue.Text()
		if !ok {
			continue
		}
		switch field.FieldKey {
		case "host.aliases", "identity.aliases":
			request.AliasAdds[field.FieldKey] = append(request.AliasAdds[field.FieldKey], CollectionAction{
				Op:             "add_alias",
				RawText:        value,
				NormalizedText: value,
			})
		default:
			descriptor, known := entityFields.lookup(viewSchemaID, field.FieldKey)
			if !known || descriptor.patch == entityFieldPatchCollection || !descriptor.participatesInCreate() {
				// The upsert input reads no such key; the import facade
				// decides which fields an import may write.
				request.Values[field.FieldKey] = value
				continue
			}
			normalized, reason := admitEntityScalarText(descriptor.owner, &value)
			if !reason.IsZero() {
				return CreateRequest{}, importTextError(descriptor.owner, fmt.Errorf("entity field admission failed: %s", reason))
			}
			if normalized != nil {
				request.Values[field.FieldKey] = *normalized
			}
		}
	}
	return request, nil
}

func importTextError(field viewschema.Field, cause error) error {
	contract, _ := viewschema.StringContract(field)
	return ownerfacade.NewImportOwnerCreateValidationError("invalid_text", field.FieldKey, contract.ID(), cause)
}

// importAdmissionError reports an admission failure the upsert raises, such
// as a derived display name that breaks its contract, as a refusal of the
// imported row.
func importAdmissionError(viewSchemaID string, err error) error {
	fieldKey, named := admissionFailureField(err)
	if !named {
		return err
	}
	descriptor, known := entityFields.lookup(viewSchemaID, fieldKey)
	if !known {
		return err
	}
	return importTextError(descriptor.owner, err)
}
