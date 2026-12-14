package rollbackprovider

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
)

type claimTuple struct {
	identifierType  string
	normalizedValue string
}

// identifierColumns lists each entity type's claim-bearing source columns in
// the order its identifier read returns them.
var identifierColumns = map[string][]string{
	"host":     {"aad_device_id", "fqdn", "hostname"},
	"identity": {"aad_object_id", "sid", "upn", "email", "sam_account_name"},
}

// prepareIdentifierClaimRestoreTx locks and checks the claims the restored
// records will hold, then releases their current claims until finalization.
// Each step is one statement for the whole set of records.
func prepareIdentifierClaimRestoreTx(ctx context.Context, tx pgx.Tx, entityType string, request rollbackcontract.IdentifierClaimRestoreRequest) error {
	recordIDs := make([]uuid.UUID, 0, len(request.Records))
	for _, record := range request.Records {
		if record.RecordID == uuid.Nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		recordIDs = append(recordIDs, record.RecordID)
	}
	slices.SortFunc(recordIDs, func(left uuid.UUID, right uuid.UUID) int {
		return strings.Compare(left.String(), right.String())
	})
	current, err := currentIdentifiersTx(ctx, tx, entityType, recordIDs)
	if err != nil {
		return err
	}
	preserved, err := preservedIdentifierTuplesTx(ctx, tx, entityType, recordIDs)
	if err != nil {
		return err
	}
	uniqueTuples := make(map[claimTuple]struct{})
	for _, record := range request.Records {
		if err := addRollbackIdentifierTuples(uniqueTuples, record.RecordID, record.RetainedValue, current, preserved); err != nil {
			return err
		}
	}
	tuples := slices.SortedFunc(maps.Keys(uniqueTuples), compareClaimTuples)
	if err := lockClaimTuplesTx(ctx, tx, request.IncidentID, entityType, tuples); err != nil {
		return err
	}
	owners, err := claimOwnersTx(ctx, tx, request.IncidentID, entityType, tuples)
	if err != nil {
		return fmt.Errorf("validate rollback entity identifier claim: %w", err)
	}
	affected := make(map[uuid.UUID]struct{}, len(request.AffectedRecordIDs))
	for _, recordID := range request.AffectedRecordIDs {
		affected[recordID] = struct{}{}
	}
	for _, owner := range owners {
		if _, ok := affected[owner]; !ok {
			return rollbackcontract.ErrEntityIdentifierConflict
		}
	}
	if _, err := tx.Exec(ctx, `SELECT pg_catalog.set_config('cartulary.entities_defer_active_identifier_claims', 'on', true)`); err != nil {
		return fmt.Errorf("defer rollback entity identifier claim refresh: %w", err)
	}
	if len(recordIDs) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `SELECT public.entities_release_active_identifier_claims_v2($1::uuid[])`, recordIDs); err != nil {
		return fmt.Errorf("release rollback entity identifier claims: %w", err)
	}
	return nil
}

// finalizeIdentifierClaimRestoreTx recomputes the restored records' claims
// with one statement.
func finalizeIdentifierClaimRestoreTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	if len(recordIDs) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `SELECT public.entities_refresh_active_identifier_claims_v2($1::uuid[])`, recordIDs); err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == "23505" {
			return rollbackcontract.ErrEntityIdentifierConflict
		}
		return fmt.Errorf("refresh rollback entity identifier claims: %w", err)
	}
	return nil
}

// currentIdentifiersTx reads the claim-bearing source columns of the given
// records with one read. A record without a source row is absent.
func currentIdentifiersTx(ctx context.Context, tx pgx.Tx, entityType string, recordIDs []uuid.UUID) (map[uuid.UUID]map[string]*string, error) {
	columns, ok := identifierColumns[entityType]
	if !ok {
		return nil, rollbackcontract.ErrTargetNotReversible
	}
	current := make(map[uuid.UUID]map[string]*string, len(recordIDs))
	if len(recordIDs) == 0 {
		return current, nil
	}
	var rows pgx.Rows
	var err error
	if entityType == "host" {
		rows, err = tx.Query(ctx, `
SELECT record_id, aad_device_id, fqdn, hostname
  FROM hosts
 WHERE record_id = ANY($1::uuid[])
`, recordIDs)
	} else {
		rows, err = tx.Query(ctx, `
SELECT record_id, aad_object_id, sid, upn, email::text, sam_account_name
  FROM identities
 WHERE record_id = ANY($1::uuid[])
`, recordIDs)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var recordID uuid.UUID
		texts := make([]pgtype.Text, len(columns))
		targets := make([]any, 0, len(columns)+1)
		targets = append(targets, &recordID)
		for index := range texts {
			targets = append(targets, &texts[index])
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, err
		}
		values := make(map[string]*string, len(columns))
		for index, column := range columns {
			values[column] = pgTextPointer(texts[index])
		}
		current[recordID] = values
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return current, nil
}

// preservedIdentifierTuplesTx reads the live exact-match preserved identifiers
// of the given records with one read.
func preservedIdentifierTuplesTx(ctx context.Context, tx pgx.Tx, entityType string, recordIDs []uuid.UUID) (map[uuid.UUID][]claimTuple, error) {
	preserved := make(map[uuid.UUID][]claimTuple)
	if len(recordIDs) == 0 {
		return preserved, nil
	}
	rows, err := tx.Query(ctx, `
SELECT record_id, identifier_type, normalized_value
  FROM entity_preserved_identifiers
 WHERE record_id = ANY($1::uuid[])
   AND entity_type = $2
   AND classification = 'exact_match_reuse'
   AND deleted_at IS NULL
`, recordIDs, entityType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var recordID uuid.UUID
		var tuple claimTuple
		if err := rows.Scan(&recordID, &tuple.identifierType, &tuple.normalizedValue); err != nil {
			return nil, err
		}
		preserved[recordID] = append(preserved[recordID], tuple)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return preserved, nil
}

// addRollbackIdentifierTuples adds the claims one restored record will hold:
// its current identifiers overlaid with the retained source's, and its
// preserved exact-match identifiers.
func addRollbackIdentifierTuples(
	tuples map[claimTuple]struct{},
	recordID uuid.UUID,
	retained map[string]any,
	current map[uuid.UUID]map[string]*string,
	preserved map[uuid.UUID][]claimTuple,
) error {
	source, hasRetainedSource := objectMap(retained, "source")
	if retained != nil && !hasRetainedSource {
		return rollbackcontract.ErrTargetNotReversible
	}
	stored, found := current[recordID]
	if !found {
		return pgx.ErrNoRows
	}
	values := maps.Clone(stored)
	for identifierType := range values {
		if raw, present := source[identifierType]; hasRetainedSource && present {
			if raw == nil {
				values[identifierType] = nil
				continue
			}
			text, valid := raw.(string)
			if !valid {
				return rollbackcontract.ErrTargetNotReversible
			}
			values[identifierType] = &text
		}
	}
	for identifierType, raw := range values {
		if raw == nil {
			continue
		}
		normalized, valid := fieldnorm.NormalizeIdentifier(identifierType, *raw)
		if !valid {
			return rollbackcontract.ErrTargetNotReversible
		}
		tuples[claimTuple{identifierType: identifierType, normalizedValue: normalized}] = struct{}{}
	}
	for _, tuple := range preserved[recordID] {
		tuples[tuple] = struct{}{}
	}
	return nil
}

// lockClaimTuplesTx takes each claim's transaction advisory lock in tuple
// order with one statement.
func lockClaimTuplesTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, entityType string, tuples []claimTuple) error {
	if len(tuples) == 0 {
		return nil
	}
	lockKeys := make([]string, 0, len(tuples))
	for _, tuple := range tuples {
		lockKeys = append(lockKeys, incidentID.String()+"\x1f"+entityType+"\x1f"+tuple.identifierType+"\x1f"+tuple.normalizedValue)
	}
	if _, err := tx.Exec(ctx, `
SELECT pg_catalog.pg_advisory_xact_lock(pg_catalog.hashtextextended(claim_lock.lock_key, 0))
  FROM unnest($1::text[]) WITH ORDINALITY AS claim_lock(lock_key, lock_order)
 ORDER BY claim_lock.lock_order
`, lockKeys); err != nil {
		return fmt.Errorf("lock rollback entity identifier claim: %w", err)
	}
	return nil
}

// claimOwnersTx returns the records that hold any of the claims, with one read.
func claimOwnersTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, entityType string, tuples []claimTuple) ([]uuid.UUID, error) {
	if len(tuples) == 0 {
		return nil, nil
	}
	identifierTypes := make([]string, 0, len(tuples))
	normalizedValues := make([]string, 0, len(tuples))
	for _, tuple := range tuples {
		identifierTypes = append(identifierTypes, tuple.identifierType)
		normalizedValues = append(normalizedValues, tuple.normalizedValue)
	}
	rows, err := tx.Query(ctx, `
SELECT claim.record_id
  FROM unnest($3::text[], $4::text[]) AS wanted(identifier_type, normalized_value)
  JOIN entity_active_identifier_claims claim
    ON claim.incident_id = $1
   AND claim.entity_type = $2
   AND claim.identifier_type = wanted.identifier_type
   AND claim.normalized_value = wanted.normalized_value
`, incidentID, entityType, identifierTypes, normalizedValues)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var owners []uuid.UUID
	for rows.Next() {
		var owner uuid.UUID
		if err := rows.Scan(&owner); err != nil {
			return nil, err
		}
		owners = append(owners, owner)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return owners, nil
}

func compareClaimTuples(left claimTuple, right claimTuple) int {
	if compared := strings.Compare(left.identifierType, right.identifierType); compared != 0 {
		return compared
	}
	return strings.Compare(left.normalizedValue, right.normalizedValue)
}

func pgTextPointer(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}
