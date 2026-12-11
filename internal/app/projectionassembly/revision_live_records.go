package projectionassembly

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
)

// revisionLiveRecords is the one reader that serves Revisions the current row
// of a record in its record view. Projections serves its query surfaces;
// Entities serves Hosts and Identities, whose rows it hydrates over Projections'
// entity query reader. Each view has exactly one reader.
type revisionLiveRecords struct {
	surfaces revisions.LiveRecordReader
	entities *hostidentity.LiveRowReader
}

func newRevisionLiveRecords(surfaces revisions.LiveRecordReader, entities *hostidentity.LiveRowReader) (revisionLiveRecords, error) {
	if isNilDependency(surfaces) || entities == nil {
		return revisionLiveRecords{}, fmt.Errorf("projection query surfaces and Host/Identity live rows are required")
	}
	for _, viewSchemaID := range entities.ViewSchemaIDs() {
		if surfaces.Supports(viewSchemaID) {
			return revisionLiveRecords{}, fmt.Errorf("view %q is served by both Projections and Entities", viewSchemaID)
		}
	}
	return revisionLiveRecords{surfaces: surfaces, entities: entities}, nil
}

func (r revisionLiveRecords) Supports(viewSchemaID string) bool {
	return r.entities.Supports(viewSchemaID) || r.surfaces.Supports(viewSchemaID)
}

func (r revisionLiveRecords) LoadRowTx(ctx context.Context, tx pgx.Tx, viewSchemaID string, recordID uuid.UUID) (map[string]any, error) {
	if r.entities.Supports(viewSchemaID) {
		return r.entities.LoadRowTx(ctx, tx, viewSchemaID, recordID)
	}
	return r.surfaces.LoadRowTx(ctx, tx, viewSchemaID, recordID)
}
