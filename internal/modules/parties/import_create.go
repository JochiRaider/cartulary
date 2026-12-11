package parties

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/imports/ownerfacade"
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

// ImportDependencies are the peer capabilities NewImportContribution
// requires. Every field must be set.
type ImportDependencies struct {
	RecordEnvelopes RecordInserter
	Projections     partyprojection.Rows
	Revisions       MutationRevisionRecorder
	Collaboration   collaboration.RecordChangedAppender
	ConflictFields  conflicttokens.FieldResolver
}

func (d ImportDependencies) validate() error {
	return requireDependencies("parties import dependencies", []namedDependency{
		{name: "Records insert", value: d.RecordEnvelopes},
		{name: "Projection refresh/load", value: d.Projections},
		{name: "Revision finalization", value: d.Revisions},
		{name: "Collaboration publication", value: d.Collaboration},
		{name: "Conflict fields", value: d.ConflictFields},
	})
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
		recorder:     mutationRecorder{revisions: dependencies.Revisions, publications: dependencies.Collaboration, conflictFields: dependencies.ConflictFields},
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
	indexed, err := ownerfacade.IndexImportFieldValues(request.FieldValues)
	if err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, fmt.Errorf("index party import values: %w", err)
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
		o.dependencies.Projections,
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
	// The row is one member of the import's change set, which Imports owns.
	sequenceNo, err := command.AllocateMutationSequence(1)
	if err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, fmt.Errorf("allocate party import mutation sequence: %w", err)
	}
	if _, err := o.recorder.recordTx(ctx, tx, partyMutation{
		operation:    created.operation,
		incidentID:   request.IncidentID,
		actorUserID:  request.ActorUserID,
		clientTxnID:  request.ClientTxnID,
		recordID:     created.recordID,
		changeSetID:  command.ChangeSetID,
		sequenceNo:   sequenceNo,
		afterVersion: created.rowVersion,
		afterRow:     created.row,
		createdAt:    command.Now,
	}); err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	outcome := string(created.operation.outcome())
	return ownerfacade.ImportOwnerCreateResponse{
		RecordID:             created.recordID,
		RowVersion:           created.rowVersion,
		ChangeSetMutationRef: fmt.Sprintf("change_set_mutation:%s:%d", command.ChangeSetID, sequenceNo),
		CreatedOrReused:      outcome,
		OwnerResultCode:      outcome,
		RowRefresh:           created.row,
	}, nil
}

func valuesFromImport(values map[string]ownerfacade.ImportScalarValue) (map[string]policy.Value, error) {
	inputs := make(map[string]*string, len(values))
	for _, fieldKey := range slices.Sorted(maps.Keys(values)) {
		value := values[fieldKey]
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
