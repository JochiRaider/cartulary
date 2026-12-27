package assessments

import (
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/assessments/internal/providers/deleterestore"
	"github.com/JochiRaider/cartulary/internal/modules/assessments/internal/providers/rollback"
	"github.com/JochiRaider/cartulary/internal/modules/assessments/internal/sourcevalue"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
)

// RevisionProviderContribution builds the Assessments contribution to
// Revisions. Rollback admits a restored subject through scopes.
//
// An Assessment has no whole-row restore. Its semantic members are
// append-only, so a retained revision differs from the row only where a merge
// repointed the subject, and that repoint reverses with the merge's whole
// change set. The row provider applies inverses in the history-entry and
// change-set scopes only.
func RevisionProviderContribution(scopes RecordScopeReader) (revisions.ProviderContribution, error) {
	if isNilDependency(scopes) {
		return revisions.ProviderContribution{}, errors.New("construct assessment revision contribution: record-scope reader is required")
	}
	return revisions.ProviderContribution{
		SourceOwnerModule: revisions.SourceOwnerAssessments,
		Records: []revisions.RecordProviderContribution{{
			SourceOwnerModule:      revisions.SourceOwnerAssessments,
			RecordType:             "assessment",
			HistoryProjector:       projectRecordHistory,
			SnapshotSchemaID:       "cartulary.revisions.snapshot.assessment.v1",
			ValidateSnapshotSource: sourcevalue.ValidateSnapshotSource,
			HistoryTargetKinds:     []string{"assessment"},
			DeleteRestoreSource:    deleterestore.NewSource(),
			RowRollbackProvider:    rollback.NewProvider(scopes),
			WholeRowRestore:        revisions.WholeRowRestoreNotLegal,
			RecordViewRoutes: []revisions.RecordViewRouteContribution{{
				ContributionID: "assessments.assessments",
				ViewSchemaIDs:  []string{AssessmentsViewSchemaID},
			}},
		}},
	}, nil
}
