package hostidentity

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	collabprotocol "github.com/JochiRaider/cartulary/internal/modules/collaboration/protocol"
	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

// HostRevisionConflictFacts derives the merge transaction's Revisions-private
// facts for one host from the Entities owner's canonical host rows.
func (c *MergeCapability) HostRevisionConflictFacts(before HostRecord, after HostRecord) ([]revisions.RevisionConflictFact, error) {
	return entityWritableValueFacts(c.conflictFields, entitycontract.HostsViewSchemaID, buildHostRow(before), buildHostRow(after))
}

// IdentityRevisionConflictFacts is the identity counterpart of
// HostRevisionConflictFacts.
func (c *MergeCapability) IdentityRevisionConflictFacts(before IdentityRecord, after IdentityRecord) ([]revisions.RevisionConflictFact, error) {
	return entityWritableValueFacts(c.conflictFields, entitycontract.IdentitiesViewSchemaID, buildIdentityRow(before), buildIdentityRow(after))
}

// entityWritableValueFacts derives the Revisions-private conflict facts of one Host
// or Identity write from the record's served rows (revisions.WritableValueFacts).
func entityWritableValueFacts(conflictFields conflicts.FieldResolver, viewSchemaID string, before, after map[string]any) ([]revisions.RevisionConflictFact, error) {
	fields, err := conflictFields.ResolveViewSchema(viewSchemaID)
	if err != nil {
		return nil, fmt.Errorf("resolve %s conflict fields: %w", viewSchemaID, err)
	}
	return revisions.WritableValueFacts(fields, before, after), nil
}

func (core *mutationCore) appendRecordChangedTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	actorUserID uuid.UUID,
	clientTxnID string,
	changeSetID uuid.UUID,
	recordID uuid.UUID,
	rowVersion int64,
	mutationOrdinal int,
	createdAt time.Time,
	viewSchemaID string,
	afterRow map[string]any,
	fieldKeys []string,
) error {
	patch := collabprotocol.BuildViewRowPatch(afterRow, fieldKeys)
	changeKind := "invalidate"
	if patch != nil {
		changeKind = "patch"
	}
	return core.publications.AppendRecordChangedTx(ctx, tx, collaboration.RecordChangeIntentInput{
		IncidentID:      incidentID,
		RecordID:        recordID,
		ChangeSetID:     changeSetID,
		ActorUserID:     actorUserID,
		RowVersion:      rowVersion,
		ClientTxnID:     clientTxnID,
		MutationOrdinal: mutationOrdinal,
		CreatedAt:       createdAt.UTC(),
		PublicFieldKeys: fieldKeys,
		AffectedViews: []collaboration.AffectedViewChange{{
			ViewSchemaID: viewSchemaID,
			RecordID:     recordID,
			RowVersion:   rowVersion,
			ChangeKind:   changeKind,
			PatchCells:   patch,
		}},
	})
}
