// Package deleterestore implements the Artifacts-owned Revisions source adapter.
package deleterestore

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/artifacts/internal/sourcecatalog"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/deleterestorecontract"
)

type Source struct {
	catalog *sourcecatalog.Catalog
}

var _ deleterestorecontract.DeleteRestoreSource = Source{}

func NewSource(catalog *sourcecatalog.Catalog) Source {
	return Source{catalog: catalog}
}

func (s Source) SnapshotTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (map[string]any, error) {
	snapshots, err := s.SnapshotsTx(ctx, tx, []uuid.UUID{recordID})
	return deleterestorecontract.SnapshotOf(snapshots, recordID, err)
}

func (Source) SnapshotsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]map[string]any, error) {
	return deleterestorecontract.CollectSnapshots(tx.Query(ctx, `
SELECT r.record_id, jsonb_build_object(
           'record', to_jsonb(r),
           'source', to_jsonb(a) || jsonb_build_object(
               'finding', to_jsonb(f),
               'investigative_query', to_jsonb(iq),
               'forensic_keyword', to_jsonb(fk)
           )
       )
  FROM records r
  JOIN artifacts a
    ON a.record_id = r.record_id
  LEFT JOIN artifact_findings f
    ON f.incident_id = a.incident_id
   AND f.record_id = a.record_id
  LEFT JOIN artifact_investigative_queries iq
    ON iq.incident_id = a.incident_id
   AND iq.record_id = a.record_id
  LEFT JOIN artifact_forensic_keywords fk
    ON fk.incident_id = a.incident_id
   AND fk.record_id = a.record_id
 WHERE r.record_id = ANY($1)
`, recordIDs))
}

func (Source) UpdateSourceDeleteStateTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, time.Time, bool) error {
	return nil
}

func (s Source) ViewSchemaIDsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := tx.Query(ctx, `SELECT record_id, artifact_type FROM artifacts WHERE record_id = ANY($1::uuid[]) ORDER BY record_id`, recordIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	views := make(map[uuid.UUID]string, len(recordIDs))
	for rows.Next() {
		var recordID uuid.UUID
		var artifactType string
		if err := rows.Scan(&recordID, &artifactType); err != nil {
			return nil, err
		}
		surface, ok := s.catalog.SurfaceByArtifactType(artifactType)
		if !ok {
			return nil, fmt.Errorf("unsupported artifact type %q", artifactType)
		}
		views[recordID] = surface.ViewSchemaID
	}
	return views, rows.Err()
}

func (Source) PrepareStateTransitionTx(context.Context, pgx.Tx, deleterestorecontract.StateTransitionRequest) (deleterestorecontract.StateTransitionPreparation, error) {
	return deleterestorecontract.StateTransitionPreparation{}, nil
}

func (Source) ValidateStateTransitionTx(context.Context, pgx.Tx, deleterestorecontract.StateTransitionRequest) (deleterestorecontract.StateTransitionPreparation, error) {
	return deleterestorecontract.StateTransitionPreparation{}, nil
}
