package parties

import (
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

// newPartyConflictSnapshotProjector maps each registry field to its retained
// snapshot column.
func newPartyConflictSnapshotProjector() (conflicttokens.RevisionSnapshotProjector, error) {
	columns := make(map[string]string)
	for _, field := range policy.Fields() {
		columns[field.FieldKey] = field.SourceColumn
	}
	return conflicttokens.NewRevisionSnapshotProjector(partySnapshotSchemaID, columns)
}
