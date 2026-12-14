package timeline

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
)

// ApplyTagBatchBeyondAdmissionForTest runs one owner batch whose rows each
// carry tagsPerRow add_tag actions in their tag cell. Admission lets a batch
// cell carry one collection action (Core 01 REQ-01-672), so no request reaches
// this; the Core 02 REQ-02-277 test uses it to put a real batch above the
// reversible change-set ceiling. It is a function, not a Facade method, so the
// facade's method inventory stays the product's own.
func ApplyTagBatchBeyondAdmissionForTest(f *Facade, ctx context.Context, actor authn.UserRecord, incidentID uuid.UUID, operation, clientTxnID string, targets []OwnerBatchTargetV1, tagsPerRow int, now time.Time) (BatchMutationResult, error) {
	actions := make([]CollectionAction, 0, tagsPerRow)
	for index := range tagsPerRow {
		label, normalized, ok := fieldnorm.NormalizeTagLabel(fmt.Sprintf("Ceiling tag %d", index))
		if !ok {
			return BatchMutationResult{}, fmt.Errorf("normalize tag %d", index)
		}
		actions = append(actions, CollectionAction{Op: "add_tag", RawText: label, NormalizedText: normalized})
	}
	payload := &CollectionActionPayload{Actions: actions}
	change := PatchChange{FieldKey: "timeline.tags", ActionPayload: payload, CanonicalAny: payload.CanonicalValue()}
	rows := make([]ownerBatchRowPlanV1, len(targets))
	for index := range targets {
		rows[index] = ownerBatchRowPlanV1{RowOrdinal: index + 1, Cells: []ownerBatchCellV1{{FieldKey: "timeline.tags", Change: change}}}
	}
	hash := sha256.Sum256([]byte(operation + "\x00" + clientTxnID))
	return f.store.applyOwnerBatchV1(ctx, actor, incidentID, ownerBatchApplyV1{
		ClientTxnID: clientTxnID, Operation: operation, Targets: targets, Rows: rows,
		RequestHash: hash[:], RequestID: "req-" + clientTxnID, Now: now,
	})
}
