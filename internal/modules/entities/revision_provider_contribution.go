package entities

import (
	entitiesdeleterestore "github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity/deleterestore"
	entityrollback "github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity/rollbackprovider"
	mentionrollback "github.com/JochiRaider/cartulary/internal/modules/entities/mentions/rollbackprovider"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
)

// mergeLineageMembers names the snapshot source member that holds a Host's or
// Identity's merge lineage. The pointer is named alone because it is set
// exactly when the state is merged (hosts_merge_lineage_ck and
// identities_merge_lineage_ck), so it decides both halves. It changes only
// with a merge or with that merge's rollback, each as a whole change set
// (Core 01 REQ-01-108).
func mergeLineageMembers() []string { return []string{"merged_into_record_id"} }

// An alias or a preserved identifier is written beside the row change of its
// Host or Identity, in one change set, and has no history entry of its own.
// Both target kinds therefore bind their change sets: such a change set
// reverses only as a whole, so its row entry is never reversed alone while
// the alias or identifier it came with stays.
func RevisionProviderContribution() revisions.ProviderContribution {
	collectionProvider := entityrollback.NewCollectionProvider()
	return revisions.ProviderContribution{
		SourceOwnerModule: revisions.SourceOwnerEntities,
		Records: []revisions.RecordProviderContribution{
			{
				SourceOwnerModule:      revisions.SourceOwnerEntities,
				RecordType:             "host",
				SnapshotSchemaID:       "cartulary.revisions.snapshot.host.v1",
				HistoryProjector:       projectHostHistory,
				HistoryTargetKinds:     []string{"host"},
				DeleteRestoreSource:    entitiesdeleterestore.NewHostSource(),
				ValidateSnapshotSource: validateHostSnapshotSource,
				RowRollbackProvider:    entityrollback.NewHostProvider(validateHostSnapshotSource),
				ChangeSetBoundMembers:  mergeLineageMembers(),
				RecordViewRoutes: []revisions.RecordViewRouteContribution{{
					ContributionID: "entities.hosts",
					ViewSchemaIDs:  []string{"cartulary.view.hosts.v1"},
				}},
			},
			{
				SourceOwnerModule:      revisions.SourceOwnerEntities,
				RecordType:             "identity",
				SnapshotSchemaID:       "cartulary.revisions.snapshot.identity.v1",
				HistoryProjector:       projectIdentityHistory,
				HistoryTargetKinds:     []string{"identity"},
				DeleteRestoreSource:    entitiesdeleterestore.NewIdentitySource(),
				ValidateSnapshotSource: validateIdentitySnapshotSource,
				RowRollbackProvider:    entityrollback.NewIdentityProvider(validateIdentitySnapshotSource),
				ChangeSetBoundMembers:  mergeLineageMembers(),
				RecordViewRoutes: []revisions.RecordViewRouteContribution{{
					ContributionID: "entities.identities",
					ViewSchemaIDs:  []string{"cartulary.view.identities.v1"},
				}},
			},
		},
		NonRowTargets: []revisions.NonRowProviderContribution{
			{
				SourceOwnerModule: revisions.SourceOwnerEntities,
				TargetKind:        "entity_mention",
				HistoryValidator:  mentionHistoryValidator{},
				HistoryProjector:  projectMentionHistory,
				HistoryReferences: entityHistoryReferences,
				HistoryFacet:      revisions.NewFieldAssociationHistoryFacet([]string{"source_record_id"}, revisions.HistorySingleEntry),
				RollbackProvider:  mentionrollback.NewMentionProvider(),
			},
			{
				SourceOwnerModule: revisions.SourceOwnerEntities,
				TargetKind:        "entity_alias",
				HistoryValidator:  aliasHistoryValidator{},
				HistoryProjector:  projectAliasHistory,
				HistoryReferences: entityHistoryReferences,
				HistoryFacet:      revisions.NewFieldAssociationHistoryFacet([]string{"record_id"}, revisions.HistoryNotIndividuallyAddressable),
				RollbackProvider:  collectionProvider,
				ChangeSetBound:    true,
			},
			{
				SourceOwnerModule: revisions.SourceOwnerEntities,
				TargetKind:        "entity_preserved_identifier",
				HistoryValidator:  preservedIdentifierHistoryValidator{},
				HistoryProjector:  projectPreservedIdentifierHistory,
				HistoryReferences: entityHistoryReferences,
				HistoryFacet:      revisions.NewFieldAssociationHistoryFacet([]string{"record_id"}, revisions.HistoryNotIndividuallyAddressable),
				RollbackProvider:  collectionProvider,
				ChangeSetBound:    true,
			},
		},
	}
}
