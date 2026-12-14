package rollback

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/indicators/internal/identity"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

type Provider struct {
	assignments reference_data.RegistryAssignments
}

var _ rollbackcontract.RowSourceProvider = Provider{}

func NewProvider(assignments reference_data.RegistryAssignments) Provider {
	return Provider{assignments: assignments}
}

func (Provider) ValidateRollbackValue(value map[string]any) error {
	_, err := parseCompleteIndicatorSource(value)
	return err
}

type rowState struct {
	recordID      uuid.UUID
	incidentID    uuid.UUID
	indicatorType string
	valueKind     string
	displayValue  string
	normalized    *string
	dedupeKey     string
	defanged      *string
	hashAlgorithm *string
	hashValue     *string
	stixPattern   *string
}

// RestoreRowsTx reads and checks every requested Indicator together but
// writes them one at a time in request order: each write moves the record's
// row in indicator_active_identities, whose key is unique, so a set of value
// changes that is valid in order can collide inside one statement.
func (p Provider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	states := make([]rowState, len(requests))
	recordIDs := make([]uuid.UUID, len(requests))
	for index, request := range requests {
		state, err := parseCompleteIndicatorSource(request.RetainedValue)
		if err != nil {
			return err
		}
		if state.recordID != request.RecordID {
			return rollbackcontract.ErrTargetNotReversible
		}
		states[index] = state
		recordIDs[index] = request.RecordID
	}
	assignment, err := p.assignments.BeginTx(ctx, tx)
	if err != nil {
		return err
	}
	evaluate, err := identity.FromConsumer(ctx, assignment)
	if err != nil {
		return err
	}
	current, err := lockIndicatorTypesTx(ctx, tx, recordIDs)
	if err != nil {
		return err
	}
	typeChanged := false
	for index, request := range requests {
		state := states[index]
		row, found := current[request.RecordID]
		if !found {
			return rollbackcontract.ErrTargetNotFound
		}
		if state.incidentID != row.incidentID {
			return rollbackcontract.ErrTargetNotReversible
		}
		canonical, err := identity.Canonicalize(evaluate, identity.Input{
			IndicatorType:   state.indicatorType,
			ValueKind:       state.valueKind,
			DisplayValue:    state.displayValue,
			NormalizedValue: state.normalized,
			DefangedValue:   state.defanged,
			HashAlgorithm:   state.hashAlgorithm,
			HashValue:       state.hashValue,
			STIXPattern:     state.stixPattern,
		})
		if err != nil || !identityMatchesCanonical(state, canonical) {
			return rollbackcontract.ErrTargetNotReversible
		}
		if state.dedupeKey != canonical.DedupeKey {
			return rollbackcontract.ErrTargetNotReversible
		}
		typeChanged = typeChanged || row.indicatorType != state.indicatorType
	}
	for _, state := range states {
		tag, err := tx.Exec(ctx, `
UPDATE indicators
   SET indicator_type = $2,
       value_kind = $3,
       display_value = $4,
       normalized_value = $5,
       dedupe_key = $6,
       defanged_value = $7,
       hash_algorithm = $8,
       hash_value = $9,
       stix_pattern = $10
 WHERE record_id = $1
`, state.recordID, state.indicatorType, state.valueKind, state.displayValue, state.normalized, state.dedupeKey, state.defanged, state.hashAlgorithm, state.hashValue, state.stixPattern)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return rollbackcontract.ErrStaleTarget
		}
	}
	if typeChanged {
		return assignment.RecordUsage(ctx, reference_data.IndicatorRegistryKey)
	}
	return nil
}

// indicatorRow is the live incident and type an Indicator restore checks its
// retained source against.
type indicatorRow struct {
	incidentID    uuid.UUID
	indicatorType string
}

// lockIndicatorTypesTx locks every requested Indicator source row in record
// order with one statement and returns its incident and type; a record without
// a source row is absent.
func lockIndicatorTypesTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]indicatorRow, error) {
	rows, err := tx.Query(ctx, `
SELECT record_id, incident_id, indicator_type
  FROM indicators
 WHERE record_id = ANY($1::uuid[])
 ORDER BY record_id
 FOR UPDATE
`, recordIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	current := make(map[uuid.UUID]indicatorRow, len(recordIDs))
	for rows.Next() {
		var recordID uuid.UUID
		var row indicatorRow
		if err := rows.Scan(&recordID, &row.incidentID, &row.indicatorType); err != nil {
			return nil, err
		}
		current[recordID] = row
	}
	return current, rows.Err()
}

func identityMatchesCanonical(state rowState, canonical identity.Canonical) bool {
	// Retained presentation fields preserve explicit nulls. Creation may derive
	// a defanged suggestion, but rollback must not require or materialize it.
	return state.indicatorType == canonical.IndicatorType &&
		state.valueKind == canonical.ValueKind &&
		state.displayValue == canonical.DisplayValue &&
		equalStringPointers(state.normalized, canonical.NormalizedValue) &&
		equalStringPointers(state.hashAlgorithm, canonical.HashAlgorithm) &&
		equalStringPointers(state.hashValue, canonical.HashValue) &&
		equalStringPointers(state.stixPattern, canonical.STIXPattern)
}
