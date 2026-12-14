package deleterestore

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/deleterestorecontract"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

type HostSource struct{}

var _ deleterestorecontract.DeleteRestoreSource = HostSource{}

func NewHostSource() HostSource {
	return HostSource{}
}

func (s HostSource) SnapshotTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (map[string]any, error) {
	snapshots, err := s.SnapshotsTx(ctx, tx, []uuid.UUID{recordID})
	return deleterestorecontract.SnapshotOf(snapshots, recordID, err)
}

func (HostSource) SnapshotsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]map[string]any, error) {
	return deleterestorecontract.CollectSnapshots(tx.Query(ctx, `
SELECT r.record_id, jsonb_build_object('record', to_jsonb(r), 'source', to_jsonb(h))
  FROM records r
  JOIN hosts h
    ON h.record_id = r.record_id
 WHERE r.record_id = ANY($1)
`, recordIDs))
}

func (HostSource) UpdateSourceDeleteStateTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID, _ uuid.UUID, _ time.Time, _ bool) error {
	return (HostSource{}).SyncEnvelopeMirrorsTx(ctx, tx, []uuid.UUID{recordID})
}

func (HostSource) SyncEnvelopeMirrorsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	return syncEnvelopeMirrorsTx(ctx, tx, "host", sqlshape.Command(`
UPDATE hosts h
   SET row_version = mirror.row_version,
       updated_at = mirror.updated_at,
       updated_by_user_id = mirror.updated_by_user_id
  FROM unnest($1::uuid[], $2::bigint[], $3::timestamptz[], $4::uuid[]) AS mirror(record_id, row_version, updated_at, updated_by_user_id)
 WHERE h.record_id = mirror.record_id
`), recordIDs)
}

func (HostSource) ViewSchemaIDsTx(_ context.Context, _ pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	return deleterestorecontract.SameViewSchema(recordIDs, "cartulary.view.hosts.v1"), nil
}

func (HostSource) PrepareStateTransitionTx(ctx context.Context, tx pgx.Tx, request deleterestorecontract.StateTransitionRequest) (deleterestorecontract.StateTransitionPreparation, error) {
	return prepareEntityStateTransitionTx(ctx, tx, request, "host")
}

type IdentitySource struct{}

var _ deleterestorecontract.DeleteRestoreSource = IdentitySource{}

func NewIdentitySource() IdentitySource {
	return IdentitySource{}
}

func (s IdentitySource) SnapshotTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (map[string]any, error) {
	snapshots, err := s.SnapshotsTx(ctx, tx, []uuid.UUID{recordID})
	return deleterestorecontract.SnapshotOf(snapshots, recordID, err)
}

func (IdentitySource) SnapshotsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]map[string]any, error) {
	return deleterestorecontract.CollectSnapshots(tx.Query(ctx, `
SELECT r.record_id, jsonb_build_object('record', to_jsonb(r), 'source', to_jsonb(i))
  FROM records r
  JOIN identities i
    ON i.record_id = r.record_id
 WHERE r.record_id = ANY($1)
`, recordIDs))
}

func (IdentitySource) UpdateSourceDeleteStateTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID, _ uuid.UUID, _ time.Time, _ bool) error {
	return (IdentitySource{}).SyncEnvelopeMirrorsTx(ctx, tx, []uuid.UUID{recordID})
}

func (IdentitySource) SyncEnvelopeMirrorsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	return syncEnvelopeMirrorsTx(ctx, tx, "identity", sqlshape.Command(`
UPDATE identities i
   SET row_version = mirror.row_version,
       updated_at = mirror.updated_at,
       updated_by_user_id = mirror.updated_by_user_id
  FROM unnest($1::uuid[], $2::bigint[], $3::timestamptz[], $4::uuid[]) AS mirror(record_id, row_version, updated_at, updated_by_user_id)
 WHERE i.record_id = mirror.record_id
`), recordIDs)
}

func (IdentitySource) ViewSchemaIDsTx(_ context.Context, _ pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	return deleterestorecontract.SameViewSchema(recordIDs, "cartulary.view.identities.v1"), nil
}

func (IdentitySource) PrepareStateTransitionTx(ctx context.Context, tx pgx.Tx, request deleterestorecontract.StateTransitionRequest) (deleterestorecontract.StateTransitionPreparation, error) {
	return prepareEntityStateTransitionTx(ctx, tx, request, "identity")
}

// syncEnvelopeMirrorsTx copies the envelope row version and update stamp of
// every requested record into its source row with one write; every record
// must have an envelope and a source row.
func syncEnvelopeMirrorsTx(ctx context.Context, tx pgx.Tx, label string, update sqlshape.Statement, recordIDs []uuid.UUID) error {
	if len(recordIDs) == 0 {
		return nil
	}
	envelopes, err := records.NewStore().LoadEnvelopesTx(ctx, tx, recordIDs, false)
	if err != nil {
		return fmt.Errorf("synchronize %s envelope mirrors: %w", label, err)
	}
	rowVersions := make([]int64, len(recordIDs))
	updatedAt := make([]time.Time, len(recordIDs))
	updatedBy := make([]uuid.UUID, len(recordIDs))
	for index, recordID := range recordIDs {
		envelope, found := envelopes[recordID]
		if !found {
			return fmt.Errorf("synchronize %s envelope mirrors: %w", label, enveloperead.ErrEnvelopeNotFound)
		}
		rowVersions[index] = envelope.RowVersion
		updatedAt[index] = envelope.UpdatedAt
		updatedBy[index] = envelope.UpdatedByUserID
	}
	tag, err := tx.Exec(ctx, sqlshape.CommandText(update), recordIDs, rowVersions, updatedAt, updatedBy)
	if err != nil {
		return fmt.Errorf("synchronize %s envelope mirrors: %w", label, err)
	}
	if tag.RowsAffected() != int64(len(recordIDs)) {
		return fmt.Errorf("synchronize %s envelope mirrors: updated %d rows, want %d", label, tag.RowsAffected(), len(recordIDs))
	}
	return nil
}

func prepareEntityStateTransitionTx(ctx context.Context, tx pgx.Tx, request deleterestorecontract.StateTransitionRequest, entityType string) (deleterestorecontract.StateTransitionPreparation, error) {
	releasing := false
	switch request.Kind {
	case deleterestorecontract.StateTransitionDelete:
		releasing = true
	case deleterestorecontract.StateTransitionRestore:
	default:
		return deleterestorecontract.StateTransitionPreparation{}, fmt.Errorf("unsupported Entities state transition %q", request.Kind)
	}
	conflict, err := hostidentity.PrepareActiveIdentifierStateTransitionTx(
		ctx,
		tx,
		request.IncidentID,
		entityType,
		request.RecordID,
		releasing,
	)
	if err != nil {
		return deleterestorecontract.StateTransitionPreparation{}, err
	}
	if conflict == nil {
		return deleterestorecontract.StateTransitionPreparation{}, nil
	}
	return deleterestorecontract.StateTransitionPreparation{Blocked: &deleterestorecontract.StateTransitionBlock{
		ReasonCode: "active_entity_identifier_conflict",
		ActiveIdentifierConflict: &deleterestorecontract.ActiveIdentifierConflict{
			EntityType:       entityType,
			IdentifierClass:  conflict.IdentifierClass,
			NormalizedValue:  conflict.NormalizedValue,
			BlockingRecordID: conflict.BlockingRecordID,
		},
	}}, nil
}

func (HostSource) ValidateStateTransitionTx(context.Context, pgx.Tx, deleterestorecontract.StateTransitionRequest) (deleterestorecontract.StateTransitionPreparation, error) {
	return deleterestorecontract.StateTransitionPreparation{}, nil
}

func (IdentitySource) ValidateStateTransitionTx(context.Context, pgx.Tx, deleterestorecontract.StateTransitionRequest) (deleterestorecontract.StateTransitionPreparation, error) {
	return deleterestorecontract.StateTransitionPreparation{}, nil
}
