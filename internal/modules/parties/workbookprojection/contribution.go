// Package workbookprojection is the Party contract with Projections. Parties
// owns the Party source and its view schema; Projections owns the
// party_grid_projection table, refresh and rebuild coordination, and query
// execution. This package names what crosses that boundary: the source input
// Parties reads for Projections, the row reader Parties calls inside its own
// mutations, and the provider facts Projections registers.
package workbookprojection

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/projections/providercontract"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

const partyViewSchemaID = "cartulary.view.parties.v1"

// Rows refreshes and loads one projected Party row inside the caller's
// transaction. Projections implements it; the Party mutation and import
// paths call it after they write the source.
type Rows interface {
	RefreshPartyTx(context.Context, pgx.Tx, uuid.UUID) error
	LoadPartyTx(context.Context, pgx.Tx, uuid.UUID) (map[string]any, error)
}

// ProjectionInput is one live Party as Projections reads it: the record and
// incident IDs, the Records row version and update time, and the registry
// fields, with a nil pointer for an absent value.
type ProjectionInput struct {
	RecordID         uuid.UUID
	IncidentID       uuid.UUID
	RowVersion       int64
	DisplayName      *string
	PartyKind        *string
	OrganizationName *string
	RoleTitle        *string
	PrimaryEmail     *string
	TimezoneName     *string
	ExternalRef      *string
	Notes            *string
	UpdatedAt        time.Time
}

// ProjectionInputPage is one page of an incident's Party inputs in record ID
// order. NextRecordID is the cursor for the next page, or nil after the last.
type ProjectionInputPage struct {
	Inputs       []ProjectionInput
	NextRecordID *uuid.UUID
}

// SourceReader reads Party source rows for Projections. Parties implements it.
// LoadProjectionInputTx reports false for a record that is not a live Party.
// ListProjectionInputsTx pages an incident's Parties after an optional record
// ID cursor, at most limit rows at a time.
type SourceReader interface {
	LoadProjectionInputTx(context.Context, pgx.Tx, uuid.UUID) (ProjectionInput, bool, error)
	ListProjectionInputsTx(context.Context, pgx.Tx, uuid.UUID, *uuid.UUID, int) (ProjectionInputPage, error)
}

// Ports holds the Party-facing runtime services Projections builds for the
// application assembly.
type Ports struct {
	Rows Rows
}

// Contribution is the Party projection provider: its provider descriptor and
// surface intent, and the source reader Projections calls.
type Contribution struct {
	contract providercontract.Contribution
	source   SourceReader
}

// NewContribution builds the Party provider around a source reader. It fails
// when the reader is nil or the Party view schema is missing.
func NewContribution(source SourceReader) (Contribution, error) {
	if source == nil {
		return Contribution{}, fmt.Errorf("parties projection source is required")
	}
	intent, err := surfaceIntent(partyViewSchemaID)
	if err != nil {
		return Contribution{}, err
	}
	contract, err := providercontract.NewContribution(
		"parties",
		[]providercontract.ProviderDescriptor{descriptor()},
		[]providercontract.SurfaceIntent{intent},
	)
	if err != nil {
		return Contribution{}, err
	}
	return Contribution{contract: contract, source: source}, nil
}

// ProjectionContribution returns the provider descriptor and surface intent
// Projections registers.
func (contribution Contribution) ProjectionContribution() providercontract.Contribution {
	return contribution.contract
}

// Source returns the reader Projections uses to load Party source rows.
func (contribution Contribution) Source() SourceReader {
	return contribution.source
}

func descriptor() providercontract.ProviderDescriptor {
	return providercontract.ProviderDescriptor{
		SchemaVersion:                providercontract.DescriptorSchemaVersion,
		Status:                       providercontract.ProviderStatusActive,
		ProviderID:                   "party",
		SourceOwnerModule:            "parties",
		ViewSchemaIDs:                []string{partyViewSchemaID},
		SourceRecordTypes:            []string{"party"},
		SourceAuthorityModules:       []string{"parties", "records"},
		ProjectionTableIDs:           []string{"party_grid_projection"},
		ProjectionStorageOwnerModule: "projections",
		Capabilities: providercontract.ProviderCapabilities{
			Query:           true,
			RefreshRow:      true,
			RestoreRebuild:  true,
			IncidentRebuild: true,
		},
		RestoreRebuild: providercontract.RestoreRebuildRequired,
		FacadePackages: []string{"internal/modules/parties/workbookprojection"},
		RebuildAfter:   []string{"evidence"},
		CharacterizationRefs: []string{
			"internal/modules/workbook/parties_integration_test.go",
			"internal/modules/projections/internal/runtime/query_test.go",
		},
	}
}

// surfaceIntent lists the view schema's field keys in sorted order.
func surfaceIntent(viewSchemaID string) (providercontract.SurfaceIntent, error) {
	schema, ok := viewschema.Lookup(viewSchemaID)
	if !ok {
		return providercontract.SurfaceIntent{}, fmt.Errorf("parties projection surface %q has no view-schema contract", viewSchemaID)
	}
	fields := schema.Fields()
	fieldKeys := make([]string, 0, len(fields))
	for fieldKey := range fields {
		fieldKeys = append(fieldKeys, fieldKey)
	}
	slices.Sort(fieldKeys)
	return providercontract.SurfaceIntent{
		ViewSchemaID: viewSchemaID,
		FieldKeys:    fieldKeys,
	}, nil
}
