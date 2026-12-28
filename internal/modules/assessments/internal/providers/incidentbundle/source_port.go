package incidentbundle

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/assessments/internal/recordscope"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
)

const assessmentsBundlePath = "data/compromise_assessments.ndjson"

// NewSourcePort builds the Assessments source port. Apply admits each staged
// row's envelope and subject through scopes, and refuses a subject that merged
// reports as a merged entity, before it writes; Validate asks merged again.
func NewSourcePort(scopes recordscope.Reader, merged MergedSubjectReader) sourceport.Port {
	descriptor := sourceport.Descriptor{
		FamilyID: "assessments", ContractMajor: sourceport.ContractMajor,
		OwnerID: "module.assessments", OwnerRelationIDs: []string{"assessment-source"},
		Dependencies: []string{"evidence"},
		Paths: []sourceport.Path{{
			LogicalPath: assessmentsBundlePath, ContentRole: "source_rows",
			Versions: []int{8}, StableIdentity: []string{"record_id"},
			StableIdentityInvariantID: "assessments.source_identity_admitted",
		}},
		InvariantIDs: []string{
			"assessments.source_identity_admitted", "assessments.row_shape_exact",
			"assessments.subject_type_scope", "assessments.state_confidence_rationale_legal",
			"assessments.timestamps_lifecycle_legal", "assessments.attribution_exact",
			"assessments.source_state_exact",
		},
	}
	return sourceport.NewAdapter(sourceport.AdapterOptions{
		Descriptor: descriptor,
		Export:     exportIncidentBundleFiles,
		Prepare: func(ctx context.Context, bundle incidentportability.MemberReader, input sourceport.ImportContext) (any, error) {
			return prepare(ctx, bundle, input, descriptor)
		},
		Apply: func(ctx context.Context, tx pgx.Tx, value any, input sourceport.ImportContext) error {
			prepared, ok := value.(preparedImport)
			if !ok || !prepared.matches(input) || tx == nil {
				return sourceport.ErrPreparedBinding
			}
			return prepared.apply(ctx, tx, input, descriptor, scopes, merged)
		},
		Validate: func(ctx context.Context, tx pgx.Tx, value any, input sourceport.ImportContext) error {
			prepared, ok := value.(preparedImport)
			if !ok || !prepared.matches(input) || tx == nil {
				return sourceport.ErrPreparedBinding
			}
			return prepared.validate(ctx, tx, input, descriptor, merged)
		},
		// Attribution was staged while preparing; the core flushes it in step 9.
		Attributions: func(value any) []incidentportability.AttributionStream {
			prepared, ok := value.(preparedImport)
			if !ok {
				return nil
			}
			return []incidentportability.AttributionStream{prepared.attribution}
		},
	})
}
