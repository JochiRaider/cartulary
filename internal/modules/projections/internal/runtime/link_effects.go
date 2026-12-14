package runtime

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// RefreshLinkedRecordsTx refreshes source-owner contributions for both sides
// of a relationship, including removed endpoints. Locking envelopes before
// reading source facts serializes simultaneous updates to shared counts. Each
// provider refreshes all of its endpoints with one set refresh.
func (s *Store) RefreshLinkedRecordsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, ids []uuid.UUID) error {
	registry, err := s.providerRegistry()
	if err != nil {
		return err
	}
	if s.lockEndpoints == nil {
		return fmt.Errorf("record endpoint locker is required")
	}
	endpoints, err := s.lockEndpoints(ctx, tx, incidentID, ids)
	if err != nil {
		return err
	}
	if len(endpoints) != len(ids) {
		return fmt.Errorf("link projections: missing incident endpoint")
	}
	for _, provider := range registry.providers {
		if !provider.descriptor.Capabilities.RefreshRow || provider.refreshRowsTx == nil {
			continue
		}
		recordIDs := make([]uuid.UUID, 0, len(endpoints))
		for _, endpoint := range endpoints {
			if slices.Contains(provider.descriptor.SourceRecordTypes, endpoint.RecordType) {
				recordIDs = append(recordIDs, endpoint.RecordID)
			}
		}
		if len(recordIDs) == 0 {
			continue
		}
		if err := provider.refreshRowsTx(ctx, s, tx, recordIDs); err != nil {
			return err
		}
	}
	return nil
}
