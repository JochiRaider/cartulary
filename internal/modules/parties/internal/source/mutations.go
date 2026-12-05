package source

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

type PatchChange struct {
	FieldKey string
	Value    policy.Value
}

// The statements below name the Party source columns in registry order, and
// sourceArgs binds them in that order. TestSourceStatementsFollowRegistry
// pins each column list to policy.SourceColumns.
const (
	insertPartySQL = `
INSERT INTO parties (
    record_id, incident_id,
    display_name, party_kind, organization_name, role_title,
    primary_email, timezone_name, external_ref, notes
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	selectPartyForUpdateSQL = `
SELECT incident_id,
       display_name, party_kind, organization_name, role_title,
       primary_email, timezone_name, external_ref, notes
  FROM parties
 WHERE record_id = $1
 FOR UPDATE`

	updatePartySQL = `
UPDATE parties
   SET display_name = $3,
       party_kind = $4,
       organization_name = $5,
       role_title = $6,
       primary_email = $7,
       timezone_name = $8,
       external_ref = $9,
       notes = $10
 WHERE incident_id = $1
   AND record_id = $2`
)

func InsertPartyTx(
	ctx context.Context,
	tx pgx.Tx,
	recordID uuid.UUID,
	incidentID uuid.UUID,
	values map[string]policy.Value,
) error {
	_, err := tx.Exec(ctx, insertPartySQL, append([]any{recordID, incidentID}, sourceArgs(values)...)...)
	err = adaptActiveKeyClaimError(err, claimFieldKeys(values))
	if err != nil {
		return fmt.Errorf("insert party: %w", err)
	}
	return nil
}

// InsertSourceRowTx inserts one Party source row whose stored values, in
// registry order, the caller has already admitted. It returns the rows
// affected and the driver error unchanged, so the caller classifies a
// constraint violation itself. The incident bundle import inserts through it.
func InsertSourceRowTx(ctx context.Context, tx pgx.Tx, recordID, incidentID uuid.UUID, stored []*string) (int64, error) {
	if len(stored) != len(policy.Fields()) {
		return 0, fmt.Errorf("parties source: insert binds %d values for %d registry fields", len(stored), len(policy.Fields()))
	}
	args := make([]any, 0, len(stored)+2)
	args = append(args, recordID, incidentID)
	for _, value := range stored {
		args = append(args, value)
	}
	tag, err := tx.Exec(ctx, insertPartySQL, args...)
	return tag.RowsAffected(), err
}

// LoadPartyValuesForUpdateTx loads and admits the complete Party source row
// under the caller's transaction. Every writer uses this path before
// overlaying trusted or public changes.
func LoadPartyValuesForUpdateTx(
	ctx context.Context,
	tx pgx.Tx,
	recordID uuid.UUID,
) (uuid.UUID, map[string]policy.Value, error) {
	var incidentID uuid.UUID
	fields := policy.Fields()
	raw := make([]*string, len(fields))
	targets := make([]any, 0, len(fields)+1)
	targets = append(targets, &incidentID)
	for index := range raw {
		targets = append(targets, &raw[index])
	}
	if err := tx.QueryRow(ctx, selectPartyForUpdateSQL, recordID).Scan(targets...); err != nil {
		return uuid.Nil, nil, fmt.Errorf("load Party source row: %w", err)
	}
	// Stored values are admitted exactly: a value the current rules would
	// rewrite is an integrity failure, so a patch never rewrites a field it did
	// not name.
	values := make(map[string]policy.Value, len(fields))
	for index, field := range fields {
		value, exact := policy.AdmitStoredExact(field.FieldKey, raw[index])
		if !exact {
			return uuid.Nil, nil, fmt.Errorf("parties source: stored Party field %s is not canonical", field.FieldKey)
		}
		values[field.FieldKey] = value
	}
	return incidentID, values, nil
}

// ApplyPatchTx overlays admitted changes on one admitted source load, locks the
// complete current/proposed claim set, and performs exactly one fixed-column
// Party update when an effective value changes. Effectiveness is decided per
// field by the registry equality value (REQ-01-668): an equality-equivalent
// change keeps the current stored spelling even when another field changes.
// It returns the sorted keys of the fields whose value changed, and is the
// only authority for them; no keys means the patch changed nothing.
func ApplyPatchTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	recordID uuid.UUID,
	changes []PatchChange,
) ([]string, error) {
	loadedIncidentID, current, err := LoadPartyValuesForUpdateTx(ctx, tx, recordID)
	if err != nil {
		return nil, err
	}
	if loadedIncidentID != incidentID {
		return nil, fmt.Errorf("parties source: Party incident does not match record envelope")
	}
	proposed := cloneValues(current)
	var changed []string
	for _, change := range changes {
		if _, ok := policy.LookupField(change.FieldKey); !ok || change.Value.FieldKey() != change.FieldKey {
			return nil, fmt.Errorf("parties source: unsupported field key %q", change.FieldKey)
		}
		if sameOptionalString(current[change.FieldKey].EqualityValue, change.Value.EqualityValue) {
			continue
		}
		proposed[change.FieldKey] = change.Value
		changed = append(changed, change.FieldKey)
	}
	if len(changed) == 0 {
		return nil, nil
	}
	if err := validateActiveKeyTransitionTx(ctx, tx, incidentID, recordID, current, proposed); err != nil {
		return nil, err
	}
	tag, err := tx.Exec(ctx, updatePartySQL, append([]any{incidentID, recordID}, sourceArgs(proposed)...)...)
	err = adaptActiveKeyClaimError(err, claimFieldKeys(proposed))
	if err != nil {
		return nil, fmt.Errorf("apply Party patch: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return nil, fmt.Errorf("apply Party patch: source row disappeared")
	}
	slices.Sort(changed)
	return slices.Compact(changed), nil
}

func sameOptionalString(left func() (string, bool), right func() (string, bool)) bool {
	leftValue, leftPresent := left()
	rightValue, rightPresent := right()
	return leftPresent == rightPresent && (!leftPresent || leftValue == rightValue)
}

func cloneValues(values map[string]policy.Value) map[string]policy.Value {
	cloned := make(map[string]policy.Value, len(values))
	for fieldKey, value := range values {
		cloned[fieldKey] = value
	}
	return cloned
}

// sourceArgs returns one stored value per registry field, in registry order.
// An absent or null value binds SQL NULL.
func sourceArgs(values map[string]policy.Value) []any {
	fields := policy.Fields()
	args := make([]any, 0, len(fields))
	for _, field := range fields {
		var arg any
		if stored, present := values[field.FieldKey].StoredValue(); present {
			arg = stored
		}
		args = append(args, arg)
	}
	return args
}
