package revisions

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ProjectionDependencyReader belongs to an authoritative relationship owner.
// It returns direct read-model dependents, including inactive endpoint records
// needed for restore. It must not traverse the graph transitively or mutate it.
type ProjectionDependencyReader interface {
	ProjectionDependentsTx(context.Context, pgx.Tx, uuid.UUID, []uuid.UUID) ([]uuid.UUID, error)
}

func (s *commandStore) projectionScopeTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, changed []uuid.UUID) ([]uuid.UUID, error) {
	changed = canonicalRecordIDs(changed)
	if len(changed) == 0 {
		return nil, fmt.Errorf("projection refresh requires an explicit mutation scope")
	}
	scope := append([]uuid.UUID(nil), changed...)
	for _, reader := range s.projectionDependencies {
		dependents, err := reader.ProjectionDependentsTx(ctx, tx, incidentID, changed)
		if err != nil {
			return nil, err
		}
		for _, id := range dependents {
			if id == uuid.Nil {
				return nil, fmt.Errorf("projection dependency has no record identity")
			}
		}
		scope = append(scope, dependents...)
	}
	scope = canonicalRecordIDs(scope)
	envelopes, err := s.loadEnvelopeMapTx(ctx, tx, scope)
	if err != nil {
		return nil, err
	}
	for _, id := range scope {
		envelope, err := envelopeIn(envelopes, id)
		if err != nil {
			return nil, err
		}
		if envelope.IncidentID != incidentID {
			return nil, fmt.Errorf("projection dependency crosses incident boundary")
		}
		if _, ok := s.deleteRestoreSources.Source(envelope.RecordType); !ok {
			return nil, fmt.Errorf("projection dependency has no source owner: %s", envelope.RecordType)
		}
	}
	return scope, nil
}

func (s *commandStore) refreshProjectionsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, scope []uuid.UUID) error {
	if len(scope) == 0 {
		return fmt.Errorf("projection refresh requires a protected scope")
	}
	scope = canonicalRecordIDs(scope)
	envelopes, err := s.loadEnvelopeMapTx(ctx, tx, scope)
	if err != nil {
		return err
	}
	records := make([]RecordEnvelope, 0, len(scope))
	for _, id := range scope {
		envelope, err := envelopeIn(envelopes, id)
		if err != nil {
			return err
		}
		if envelope.IncidentID != incidentID {
			return fmt.Errorf("projection refresh crosses incident boundary")
		}
		records = append(records, envelope)
	}
	views, err := s.viewSchemaIDsTx(ctx, tx, records)
	if err != nil {
		return err
	}
	viewRecords := make(map[string][]uuid.UUID)
	for _, id := range scope {
		viewRecords[views[id]] = append(viewRecords[views[id]], id)
	}
	for _, view := range slices.Sorted(maps.Keys(viewRecords)) {
		if err := s.projections.RefreshRowsTx(ctx, tx, view, viewRecords[view]); err != nil {
			return err
		}
	}
	return nil
}

// dependentRefresh holds the served rows of a refresh scope's live dependents,
// captured before a history operation mutates any source. Delete, restore,
// rollback and row restore refresh dependents in storage; publishing their
// changed chips, counts and summaries live as well keeps every mutation path
// equal to patch (REQ-01-081, REQ-01-351) without owner-specific code.
type dependentRefresh struct {
	rows []dependentRow
}

type dependentRow struct {
	recordID     uuid.UUID
	viewSchemaID string
	before       map[string]any
}

// captureDependentsTx reads the served row of every live scope member that is
// not a primary record of the operation. It must run before the operation's
// first source mutation: some served cells are computed live from links, so a
// later read would already show the new value.
func (s *commandStore) captureDependentsTx(ctx context.Context, tx pgx.Tx, scope []uuid.UUID, primary ...uuid.UUID) (dependentRefresh, error) {
	var refresh dependentRefresh
	primaries := make(map[uuid.UUID]struct{}, len(primary))
	for _, id := range primary {
		primaries[id] = struct{}{}
	}
	dependents := slices.DeleteFunc(canonicalRecordIDs(scope), func(id uuid.UUID) bool {
		_, isPrimary := primaries[id]
		return isPrimary
	})
	envelopes, err := s.loadEnvelopeMapTx(ctx, tx, dependents)
	if err != nil {
		return dependentRefresh{}, err
	}
	var liveRecords []RecordEnvelope
	for _, id := range dependents {
		envelope, err := envelopeIn(envelopes, id)
		if err != nil {
			return dependentRefresh{}, err
		}
		if envelope.DeletedAt != nil {
			continue
		}
		liveRecords = append(liveRecords, envelope)
	}
	views, err := s.viewSchemaIDsTx(ctx, tx, liveRecords)
	if err != nil {
		return dependentRefresh{}, err
	}
	live := make([]servedRowRequest, 0, len(liveRecords))
	for _, record := range liveRecords {
		live = append(live, servedRowRequest{recordID: record.RecordID, viewSchemaID: views[record.RecordID]})
	}
	served, err := s.loadServedRowsByViewTx(ctx, tx, live)
	if err != nil {
		return dependentRefresh{}, err
	}
	for _, dependent := range live {
		refresh.rows = append(refresh.rows, dependentRow{recordID: dependent.recordID, viewSchemaID: dependent.viewSchemaID, before: served[dependent.recordID]})
	}
	return refresh, nil
}

// publishDependentChangesTx publishes one invalidate per captured dependent
// whose served fields changed, at its unchanged row version. Ordinals follow
// every record mutation of the change set, so dependents publish after the
// operation's own records, as patch publishes its dependents.
func (s *commandStore) publishDependentChangesTx(ctx context.Context, tx pgx.Tx, changeSetID uuid.UUID, refresh dependentRefresh) error {
	if len(refresh.rows) == 0 {
		return nil
	}
	var ordinal int
	if err := tx.QueryRow(ctx, `
SELECT COALESCE(max(sequence_no), 0)
  FROM change_set_mutations
 WHERE change_set_id = $1
`, changeSetID).Scan(&ordinal); err != nil {
		return fmt.Errorf("load dependent publication ordinal: %w", err)
	}
	requests := make([]servedRowRequest, len(refresh.rows))
	for index, dependent := range refresh.rows {
		requests[index] = servedRowRequest{recordID: dependent.recordID, viewSchemaID: dependent.viewSchemaID}
	}
	served, err := s.loadServedRowsByViewTx(ctx, tx, requests)
	if err != nil {
		return err
	}
	var changed []recordPublicationRequest
	for _, dependent := range refresh.rows {
		changedFieldKeys := publicCellDeltaKeys(dependent.before, served[dependent.recordID])
		if len(changedFieldKeys) == 0 {
			continue
		}
		changed = append(changed, recordPublicationRequest{
			recordID: dependent.recordID, viewSchemaID: dependent.viewSchemaID, changeKind: "invalidate", publicFieldKeys: changedFieldKeys,
		})
	}
	if len(changed) == 0 {
		return nil
	}
	recordIDs := make([]uuid.UUID, len(changed))
	for index, request := range changed {
		recordIDs[index] = request.recordID
	}
	envelopes, err := s.loadEnvelopeMapTx(ctx, tx, recordIDs)
	if err != nil {
		return err
	}
	for index := range changed {
		envelope, err := envelopeIn(envelopes, changed[index].recordID)
		if err != nil {
			return err
		}
		changed[index].rowVersion = envelope.RowVersion
	}
	effects, err := s.recordPublicationEffectsTx(ctx, tx, changeSetID, changed)
	if err != nil {
		return err
	}
	for index := range effects {
		effects[index].MutationOrdinal = ordinal
		ordinal++
	}
	return s.recordPublications.AppendRecordChangesTx(ctx, tx, effects)
}
