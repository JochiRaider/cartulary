package incidentbundle

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
)

// The Party bundle invariants, in the order the descriptor declares them.
const (
	invariantSourceIdentity     = "parties.source_identity_admitted"
	invariantVersionShape       = "parties.version_shape_exact"
	invariantEnvelopeTypeScope  = "parties.envelope_type_scope"
	invariantIdentityLifecycle  = "parties.identity_lifecycle"
	invariantNormalizationExact = "parties.normalization_exact"
)

func NewContribution() sourceport.Port {
	descriptor := sourceport.Descriptor{
		FamilyID: "parties", ContractMajor: sourceport.ContractMajor,
		OwnerID: "module.parties", OwnerRelationIDs: []string{"parties"},
		Dependencies: []string{"timeline"},
		Paths: []sourceport.Path{{
			LogicalPath: partyIncidentBundlePath, ContentRole: "source_rows",
			SchemaID: "cartulary.incident_bundle.parties.row.v1",
			Versions: []int{8}, StableIdentity: []string{"record_id"},
			StableIdentityInvariantID: invariantSourceIdentity,
		}},
		InvariantIDs: []string{
			invariantSourceIdentity,
			invariantVersionShape,
			invariantEnvelopeTypeScope,
			invariantIdentityLifecycle,
			invariantNormalizationExact,
		},
	}
	return sourceport.NewAdapter(sourceport.AdapterOptions{
		Descriptor: descriptor,
		Export:     sourceport.QueryExport(exportIncidentBundleFiles),
		Prepare: func(ctx context.Context, bundle incidentportability.MemberReader, importContext sourceport.ImportContext) (any, error) {
			return preparePartyImport(ctx, bundle, importContext, descriptor)
		},
		Apply: func(ctx context.Context, tx pgx.Tx, value any, importContext sourceport.ImportContext) error {
			prepared, ok := value.(preparedPartyImport)
			if !ok {
				return sourceport.ErrPreparedBinding
			}
			return applyPreparedPartyImportTx(ctx, tx, prepared, importContext, descriptor)
		},
		Validate: func(ctx context.Context, tx pgx.Tx, value any, importContext sourceport.ImportContext) error {
			prepared, ok := value.(preparedPartyImport)
			if !ok {
				return sourceport.ErrPreparedBinding
			}
			return validatePreparedPartyImportTx(ctx, tx, prepared, importContext, descriptor)
		},
	})
}
