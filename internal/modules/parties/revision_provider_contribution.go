package parties

import (
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/providers/deleterestore"
	partyrollback "github.com/JochiRaider/cartulary/internal/modules/parties/internal/providers/rollback"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
)

// partySnapshotSchemaID versions the retained Party source snapshot.
const partySnapshotSchemaID = "cartulary.revisions.snapshot.party.v2"

// NewRevisionContribution registers the Party history projector, snapshot
// schema, row rollback and delete/restore source with Revisions.
func NewRevisionContribution() revisions.ProviderContribution {
	return revisions.ProviderContribution{
		SourceOwnerModule: revisions.SourceOwnerParties,
		Records: []revisions.RecordProviderContribution{{
			SourceOwnerModule:      revisions.SourceOwnerParties,
			RecordType:             RecordType,
			HistoryProjector:       projectRecordHistory,
			SnapshotSchemaID:       partySnapshotSchemaID,
			ValidateSnapshotSource: deleterestore.ValidateSnapshotSource,
			DeleteRestoreSource:    deleterestore.NewSource(),
			RowRollbackProvider:    partyrollback.NewProvider(deleterestore.ValidateSnapshotSource),
			RecordViewRoutes: []revisions.RecordViewRouteContribution{{
				ContributionID: "parties.parties",
				ViewSchemaIDs:  []string{ViewSchemaID},
			}},
		}},
	}
}
