package revisions

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// rollbackPublicationService is the single history/projection publication seam
// used by the transactional applier. Source owners still own the concrete
// projection and record-revision semantics supplied to commandStore.
type rollbackPublicationService struct {
	store *commandStore
}

func (p rollbackPublicationService) appendChangeSetTx(ctx context.Context, tx pgx.Tx, params AppendChangeSetParams) (uuid.UUID, error) {
	return p.store.appender.AppendChangeSetTx(ctx, tx, params)
}

func (p rollbackPublicationService) captureRecordSnapshotTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (RecordSnapshot, error) {
	return p.store.appender.CaptureRecordSnapshotTx(ctx, tx, recordID)
}

func (p rollbackPublicationService) captureRecordSnapshotsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]RecordSnapshot, error) {
	return p.store.appender.CaptureRecordSnapshotsTx(ctx, tx, recordIDs)
}

func (p rollbackPublicationService) appendNonRowMutationsTx(ctx context.Context, tx pgx.Tx, mutations []AppendNonRowMutationParams) error {
	return p.store.appender.appendNonRowMutationsTx(ctx, tx, mutations)
}

func (p rollbackPublicationService) appendRecordMutationTx(ctx context.Context, tx pgx.Tx, params AppendRecordMutationParams) error {
	return p.store.appender.AppendRecordMutationTx(ctx, tx, params)
}

func (p rollbackPublicationService) appendRecordMutationsTx(ctx context.Context, tx pgx.Tx, mutations []AppendRecordMutationParams) error {
	return p.store.appender.AppendRecordMutationsTx(ctx, tx, mutations)
}

func (p rollbackPublicationService) appendLiveRevisionTx(ctx context.Context, tx pgx.Tx, input LiveRevisionInput) error {
	return p.store.appender.AppendLiveRevisionTx(ctx, tx, input)
}

func (p rollbackPublicationService) appendLiveRevisionsTx(ctx context.Context, tx pgx.Tx, inputs []LiveRevisionInput) error {
	return p.store.appender.AppendLiveRevisionsTx(ctx, tx, inputs)
}

func (p rollbackPublicationService) recordPublicationEffectTx(ctx context.Context, tx pgx.Tx, changeSetID uuid.UUID, recordID uuid.UUID, rowVersion int64, viewSchemaID string, changeKind string, publicFieldKeys []string) (RecordPublicationEffect, error) {
	return p.store.recordPublicationEffectTx(ctx, tx, changeSetID, recordID, rowVersion, viewSchemaID, changeKind, publicFieldKeys)
}

func (p rollbackPublicationService) recordPublicationEffectsTx(ctx context.Context, tx pgx.Tx, changeSetID uuid.UUID, requests []recordPublicationRequest) ([]RecordPublicationEffect, error) {
	return p.store.recordPublicationEffectsTx(ctx, tx, changeSetID, requests)
}

func (p rollbackPublicationService) appendRecordChangedTx(ctx context.Context, tx pgx.Tx, effect RecordPublicationEffect) error {
	return p.appendRecordChangesTx(ctx, tx, []RecordPublicationEffect{effect})
}

func (p rollbackPublicationService) appendRecordChangesTx(ctx context.Context, tx pgx.Tx, effects []RecordPublicationEffect) error {
	return p.store.recordPublications.AppendRecordChangesTx(ctx, tx, effects)
}

func (p rollbackPublicationService) refreshProjectionsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, records []uuid.UUID) error {
	return p.store.refreshProjectionsTx(ctx, tx, incidentID, records)
}
