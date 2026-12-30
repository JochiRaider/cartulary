package workbookprojection

import (
	"context"
	"fmt"
	"reflect"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	assessmentpolicy "github.com/JochiRaider/cartulary/internal/modules/assessments/internal/policy"
	"github.com/JochiRaider/cartulary/internal/modules/projections/providercontract"
)

type SourceReader interface {
	// LoadProjectionInputsTx derives the rows of the live Assessments among a
	// set of records.
	LoadProjectionInputsTx(context.Context, pgx.Tx, []uuid.UUID) ([]ProjectionInput, error)
	ListProjectionInputsTx(context.Context, pgx.Tx, uuid.UUID, *uuid.UUID, int) (ProjectionInputPage, error)
}

// Rows is what the owner asks of the stored Assessment rows: derive one
// record's row from the source again, and read it back.
type Rows interface {
	RefreshAssessmentTx(context.Context, pgx.Tx, uuid.UUID) error
	LoadAssessmentTx(context.Context, pgx.Tx, uuid.UUID) (map[string]any, error)
}

type Ports struct {
	Rows Rows
}

type Contribution struct {
	contract providercontract.Contribution
	source   SourceReader
}

func NewContribution(source SourceReader) (Contribution, error) {
	if isNilSource(source) {
		return Contribution{}, fmt.Errorf("assessments projection source is required")
	}
	contract, err := providercontract.NewContribution(
		"assessments",
		[]providercontract.ProviderDescriptor{descriptor()},
		[]providercontract.SurfaceIntent{surfaceIntent()},
	)
	if err != nil {
		return Contribution{}, err
	}
	return Contribution{contract: contract, source: source}, nil
}

func isNilSource(source SourceReader) bool {
	if source == nil {
		return true
	}
	value := reflect.ValueOf(source)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func (contribution Contribution) ProjectionContribution() providercontract.Contribution {
	return contribution.contract
}

func (contribution Contribution) Source() SourceReader {
	return contribution.source
}

func descriptor() providercontract.ProviderDescriptor {
	return providercontract.ProviderDescriptor{
		SchemaVersion:                providercontract.DescriptorSchemaVersion,
		Status:                       providercontract.ProviderStatusActive,
		ProviderID:                   "assessment",
		SourceOwnerModule:            "assessments",
		ViewSchemaIDs:                []string{assessmentpolicy.ViewSchemaID},
		SourceRecordTypes:            []string{"assessment"},
		SourceAuthorityModules:       []string{"assessments", "auth", "links", "records"},
		ProjectionTableIDs:           []string{"assessment_grid_projection"},
		ProjectionStorageOwnerModule: "projections",
		Capabilities: providercontract.ProviderCapabilities{
			Query:           true,
			RefreshRow:      true,
			RestoreRebuild:  true,
			IncidentRebuild: true,
		},
		RestoreRebuild: providercontract.RestoreRebuildRequired,
		FacadePackages: []string{"internal/modules/assessments/workbookprojection"},
		RebuildAfter:   []string{"indicator"},
		CharacterizationRefs: []string{
			"internal/modules/assessments/assessment_contract_test.go",
			"internal/modules/projections/internal/runtime/query_test.go",
		},
	}
}

func surfaceIntent() providercontract.SurfaceIntent {
	return providercontract.SurfaceIntent{
		ViewSchemaID: assessmentpolicy.ViewSchemaID,
		FieldKeys: []string{
			"assessment.subject_ref",
			"assessment.subject_type",
			"assessment.assessment_state",
			"assessment.confidence_band",
			"assessment.confidence_score",
			"assessment.rationale",
			"assessment.assessor",
			"assessment.assessed_at",
			"assessment.support_refs",
			"assessment.supporting_link_count",
		},
	}
}
