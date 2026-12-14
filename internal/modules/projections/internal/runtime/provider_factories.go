package runtime

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	artifactprojection "github.com/JochiRaider/cartulary/internal/modules/artifacts/workbookprojection"
	assessmentprojection "github.com/JochiRaider/cartulary/internal/modules/assessments/workbookprojection"
	entitycontract "github.com/JochiRaider/cartulary/internal/modules/entities/projectioncontract"
	evidenceprojection "github.com/JochiRaider/cartulary/internal/modules/evidence/projectioncontract"
	indicatorprojection "github.com/JochiRaider/cartulary/internal/modules/indicators/workbookprojection"
	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/projections/internal/queryengine"
	"github.com/JochiRaider/cartulary/internal/modules/projections/providercontract"
)

func newTimelineProvider(descriptor providercontract.ProviderDescriptor, source TimelineSource) Provider {
	return Provider{
		descriptor:                      descriptor,
		queryStrategy:                   queryStrategyCompiledPlan,
		queryPlans:                      queryengine.TimelinePlans(),
		evidenceAssociationEffectFields: []string{"timeline.attached_evidence_ids", "timeline.evidence_count", "timeline.has_evidence"},
		loadEvidenceAssociationStateTx: func(ctx context.Context, store *Store, tx pgx.Tx, recordID uuid.UUID) (map[string]any, error) {
			return store.LoadRowTx(ctx, tx, descriptor.ViewSchemaIDs[0], recordID)
		},
		refreshRowsTx: func(ctx context.Context, store *Store, tx pgx.Tx, recordIDs []uuid.UUID) error {
			return store.refreshTimelineRowsTx(ctx, tx, recordIDs, source)
		},
		rebuildIncidentTx: func(ctx context.Context, store *Store, tx pgx.Tx, incidentID uuid.UUID) error {
			return store.rebuildIncidentTimelineTxCore(ctx, tx, incidentID, source)
		},
	}
}

func newHostProvider(descriptor providercontract.ProviderDescriptor, source entitycontract.SourceReader) Provider {
	return Provider{
		descriptor:                      descriptor,
		queryStrategy:                   queryStrategySourceOwnerHydration,
		evidenceAssociationEffectFields: []string{"host.evidence_count"},
		loadEvidenceAssociationStateTx: func(ctx context.Context, store *Store, tx pgx.Tx, recordID uuid.UUID) (map[string]any, error) {
			return loadHostEvidenceAssociationStateTx(ctx, store, tx, recordID)
		},
		refreshRowsTx: func(ctx context.Context, store *Store, tx pgx.Tx, recordIDs []uuid.UUID) error {
			return store.refreshHostRowsTx(ctx, tx, recordIDs, source)
		},
		rebuildIncidentTx: func(ctx context.Context, store *Store, tx pgx.Tx, incidentID uuid.UUID) error {
			return store.rebuildIncidentHostsTxCore(ctx, tx, incidentID, source)
		},
	}
}

func newIdentityProvider(descriptor providercontract.ProviderDescriptor, source entitycontract.SourceReader) Provider {
	return Provider{
		descriptor:                      descriptor,
		queryStrategy:                   queryStrategySourceOwnerHydration,
		evidenceAssociationEffectFields: []string{"identity.evidence_count"},
		loadEvidenceAssociationStateTx: func(ctx context.Context, store *Store, tx pgx.Tx, recordID uuid.UUID) (map[string]any, error) {
			return loadIdentityEvidenceAssociationStateTx(ctx, store, tx, recordID)
		},
		refreshRowsTx: func(ctx context.Context, store *Store, tx pgx.Tx, recordIDs []uuid.UUID) error {
			return store.refreshIdentityRowsTx(ctx, tx, recordIDs, source)
		},
		rebuildIncidentTx: func(ctx context.Context, store *Store, tx pgx.Tx, incidentID uuid.UUID) error {
			return store.rebuildIncidentIdentitiesTxCore(ctx, tx, incidentID, source)
		},
	}
}

func newIndicatorProvider(descriptor providercontract.ProviderDescriptor, source indicatorprojection.SourceReader) Provider {
	return Provider{
		descriptor:    descriptor,
		queryStrategy: queryStrategyCompiledPlan,
		queryPlans:    queryengine.IndicatorPlans(),
		refreshRowsTx: func(ctx context.Context, store *Store, tx pgx.Tx, recordIDs []uuid.UUID) error {
			return store.refreshIndicatorRowsTx(ctx, tx, recordIDs, source)
		},
		rebuildIncidentTx: func(ctx context.Context, store *Store, tx pgx.Tx, incidentID uuid.UUID) error {
			return store.rebuildIncidentIndicatorsTxCore(ctx, tx, incidentID, source)
		},
	}
}

func newAssessmentProvider(descriptor providercontract.ProviderDescriptor, source assessmentprojection.SourceReader) Provider {
	return Provider{
		descriptor:    descriptor,
		queryStrategy: queryStrategyCompiledPlan,
		queryPlans:    queryengine.AssessmentPlans(),
		refreshRowsTx: func(ctx context.Context, store *Store, tx pgx.Tx, recordIDs []uuid.UUID) error {
			return store.refreshAssessmentRowsTx(ctx, tx, recordIDs, source)
		},
		rebuildIncidentTx: func(ctx context.Context, store *Store, tx pgx.Tx, incidentID uuid.UUID) error {
			return store.rebuildIncidentAssessmentsTxCore(ctx, tx, incidentID, source)
		},
	}
}

func newArtifactProvider(descriptor providercontract.ProviderDescriptor, source artifactprojection.SourceReader) Provider {
	return Provider{
		descriptor:    descriptor,
		queryStrategy: queryStrategyCompiledPlan,
		queryPlans:    queryengine.ArtifactPlans(),
		refreshRowsTx: func(ctx context.Context, store *Store, tx pgx.Tx, recordIDs []uuid.UUID) error {
			return store.refreshArtifactRowsTx(ctx, tx, recordIDs, source)
		},
		rebuildIncidentTx: func(ctx context.Context, store *Store, tx pgx.Tx, incidentID uuid.UUID) error {
			return store.rebuildIncidentArtifactsTxCore(ctx, tx, incidentID, source)
		},
	}
}

func newEvidenceProvider(descriptor providercontract.ProviderDescriptor, source evidenceprojection.SourceReader) Provider {
	return Provider{
		descriptor:    descriptor,
		queryStrategy: queryStrategyCompiledPlan,
		queryPlans:    queryengine.EvidencePlans(),
		refreshRowsTx: func(ctx context.Context, store *Store, tx pgx.Tx, recordIDs []uuid.UUID) error {
			return store.refreshEvidenceRowsTx(ctx, tx, recordIDs, source)
		},
		rebuildIncidentTx: func(ctx context.Context, store *Store, tx pgx.Tx, incidentID uuid.UUID) error {
			return store.rebuildIncidentEvidenceTxCore(ctx, tx, incidentID, source)
		},
	}
}

func newPartyProvider(descriptor providercontract.ProviderDescriptor, source partyprojection.SourceReader) Provider {
	return Provider{
		descriptor:    descriptor,
		queryStrategy: queryStrategyCompiledPlan,
		queryPlans:    queryengine.PartyPlans(),
		refreshRowsTx: func(ctx context.Context, store *Store, tx pgx.Tx, recordIDs []uuid.UUID) error {
			return store.refreshPartyRowsTx(ctx, tx, recordIDs, source)
		},
		rebuildIncidentTx: func(ctx context.Context, store *Store, tx pgx.Tx, incidentID uuid.UUID) error {
			return store.rebuildIncidentPartiesTxCore(ctx, tx, incidentID, source)
		},
	}
}

func newTaskRequestProvider(descriptor providercontract.ProviderDescriptor, source TaskRequestSource) Provider {
	return Provider{
		descriptor:    descriptor,
		queryStrategy: queryStrategyCompiledPlan,
		queryPlans:    queryengine.TaskRequestPlans(),
		refreshRowsTx: func(ctx context.Context, store *Store, tx pgx.Tx, recordIDs []uuid.UUID) error {
			return store.refreshTaskRequestRowsTx(ctx, tx, recordIDs, source)
		},
		rebuildIncidentTx: func(ctx context.Context, store *Store, tx pgx.Tx, incidentID uuid.UUID) error {
			return store.rebuildIncidentTaskRequestsTxCore(ctx, tx, incidentID, source)
		},
	}
}

func newDecisionProvider(descriptor providercontract.ProviderDescriptor, source DecisionSource) Provider {
	return Provider{
		descriptor:    descriptor,
		queryStrategy: queryStrategyCompiledPlan,
		queryPlans:    queryengine.DecisionPlans(),
		refreshRowsTx: func(ctx context.Context, store *Store, tx pgx.Tx, recordIDs []uuid.UUID) error {
			return store.refreshDecisionRowsTx(ctx, tx, recordIDs, source)
		},
		rebuildIncidentTx: func(ctx context.Context, store *Store, tx pgx.Tx, incidentID uuid.UUID) error {
			return store.rebuildIncidentDecisionsTxCore(ctx, tx, incidentID, source)
		},
	}
}
