package parties

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/imports/ownerfacade"
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
)

// ImportDependencies are the peer capabilities NewImportContribution
// requires. Every field must be set.
type ImportDependencies struct {
	RecordEnvelopes RecordInserter
	Projections     partyprojection.Rows
	Revisions       MutationRevisionRecorder
	Collaboration   collaboration.RecordChangedAppender
}

func (d ImportDependencies) validate() error {
	if nilDependency(d.RecordEnvelopes) {
		return fmt.Errorf("parties import dependencies: Records insert is required")
	}
	if nilDependency(d.Projections) {
		return fmt.Errorf("parties import dependencies: Projection refresh/load is required")
	}
	if nilDependency(d.Revisions) {
		return fmt.Errorf("parties import dependencies: Revision finalization is required")
	}
	if nilDependency(d.Collaboration) {
		return fmt.Errorf("parties import dependencies: Collaboration publication is required")
	}
	return nil
}

type importOwner struct {
	dependencies ImportDependencies
	recorder     mutationRecorder
}

// NewImportContribution builds the Imports owner facade for the Parties view.
// Each import row creates a Party, or reuses the active Party its claims
// match, and records the mutation in the import's change set.
func NewImportContribution(
	targetViewSchemaID string,
	facadeID string,
	dependencies ImportDependencies,
) (ownerfacade.ImportOwnerCreateFacade, error) {
	if targetViewSchemaID != ViewSchemaID {
		return nil, fmt.Errorf("party import surface %q not mapped", targetViewSchemaID)
	}
	if err := dependencies.validate(); err != nil {
		return nil, err
	}
	owner := &importOwner{
		dependencies: dependencies,
		recorder:     mutationRecorder{revisions: dependencies.Revisions, publications: dependencies.Collaboration},
	}
	return ownerfacade.NewImportOwnerCreateFacade(
		ownerfacade.ImportOwnerCreateBinding{
			TargetViewSchemaID: targetViewSchemaID,
			FacadeID:           facadeID,
		},
		owner.CreateImportRowTx,
	)
}

func (o *importOwner) CreateImportRowTx(
	ctx context.Context,
	tx pgx.Tx,
	command ownerfacade.ImportOwnerCreateCommand,
) (ownerfacade.ImportOwnerCreateResponse, error) {
	request := command.Request
	if request.TargetViewSchemaID != ViewSchemaID {
		return ownerfacade.ImportOwnerCreateResponse{}, fmt.Errorf("party import surface %q not mapped", request.TargetViewSchemaID)
	}
	indexed, err := ownerfacade.IndexImportFieldValues(request.FieldValues)
	if err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	values, err := valuesFromImport(indexed)
	if err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	now := command.Now.UTC()
	created, err := createOrReusePartyTx(
		ctx,
		tx,
		o.dependencies.RecordEnvelopes,
		request.IncidentID,
		request.ActorUserID,
		values,
		now,
	)
	if err != nil {
		var matchConflict *PartyMatchConflictError
		if errors.As(err, &matchConflict) {
			return ownerfacade.ImportOwnerCreateResponse{}, ownerfacade.NewPartyMatchConflictError(
				matchConflict.ReasonCode,
				matchConflict.ConflictingFieldKeys,
				err,
			)
		}
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	if err := o.dependencies.Projections.RefreshPartyTx(ctx, tx, created.recordID); err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	row, err := o.dependencies.Projections.LoadPartyTx(ctx, tx, created.recordID)
	if err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	rowVersion, err := rowVersionFromGenericRow(row)
	if err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	// The row is one member of the import's change set, which Imports owns.
	sequenceNo, err := command.AllocateMutationSequence(1)
	if err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	if _, err := o.recorder.recordTx(ctx, tx, partyMutation{
		operation:    created.operation,
		incidentID:   request.IncidentID,
		actorUserID:  request.ActorUserID,
		clientTxnID:  request.ClientTxnID,
		recordID:     created.recordID,
		changeSetID:  command.ChangeSetID,
		sequenceNo:   sequenceNo,
		afterVersion: rowVersion,
		afterRow:     row,
		createdAt:    command.Now,
	}); err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	outcome := string(created.operation.outcome())
	return ownerfacade.ImportOwnerCreateResponse{
		RecordID:             created.recordID,
		RowVersion:           rowVersion,
		ChangeSetMutationRef: fmt.Sprintf("change_set_mutation:%s:%d", command.ChangeSetID, sequenceNo),
		CreatedOrReused:      outcome,
		OwnerResultCode:      outcome,
		RowRefresh:           row,
	}, nil
}

func valuesFromImport(values map[string]ownerfacade.ImportScalarValue) (map[string]policy.Value, error) {
	inputs := make(map[string]*string, len(values))
	for fieldKey, value := range values {
		field, known := policy.LookupField(fieldKey)
		if !known || !value.IsValid() ||
			(value.Kind() != ownerfacade.ImportScalarText && value.Kind() != ownerfacade.ImportScalarNull) {
			guard := "party_field_registry"
			if known {
				guard = field.StringContractID
			}
			return nil, ownerfacade.NewImportOwnerCreateValidationError(
				"invalid_text", fieldKey, guard,
				fmt.Errorf("party import scalar kind %q is not admitted", value.Kind()),
			)
		}
		var text *string
		if scalar, ok := value.Text(); ok {
			text = &scalar
		}
		inputs[fieldKey] = text
	}
	result, admissionErr := admitCreateValues(inputs)
	if admissionErr == nil {
		return result, nil
	}
	registryField, _ := policy.LookupField(admissionErr.field)
	return nil, ownerfacade.NewImportOwnerCreateValidationError(
		"invalid_text", admissionErr.field, registryField.StringContractID,
		fmt.Errorf("party field admission failed: %s", admissionErr.reasonCode),
	)
}
