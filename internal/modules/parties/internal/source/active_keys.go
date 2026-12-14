package source

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

type activeKeyTuple struct {
	keyKind         string
	normalizedValue string
	fieldKey        string
}

func FindReusablePartyTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	values map[string]policy.Value,
) (uuid.UUID, bool, error) {
	tuples := activeKeyTuples(values)
	if err := lockActiveKeyTuplesTx(ctx, tx, incidentID, tuples); err != nil {
		return uuid.UUID{}, false, err
	}

	owners, err := claimOwnersTx(ctx, tx, incidentID, tuples)
	if err != nil {
		return uuid.UUID{}, false, fmt.Errorf("resolve Party active-key claim: %w", err)
	}
	matches := make(map[uuid.UUID][]string)
	for _, tuple := range tuples {
		if recordID, claimed := owners[tuple.claim()]; claimed {
			matches[recordID] = append(matches[recordID], tuple.fieldKey)
		}
	}

	if len(matches) == 0 {
		return uuid.UUID{}, false, nil
	}
	if len(matches) > 1 {
		return uuid.UUID{}, false, newMatchConflict(MatchCrossKeyExactMatch, matchFields(matches))
	}
	for recordID := range matches {
		return recordID, true, nil
	}
	return uuid.Nil, false, fmt.Errorf("resolve Party active-key claim: matched owner set was empty")
}

func validateActiveKeyTransitionTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	recordID uuid.UUID,
	current map[string]policy.Value,
	proposed map[string]policy.Value,
) error {
	allTuples := append(activeKeyTuples(current), activeKeyTuples(proposed)...)
	if err := lockActiveKeyTuplesTx(ctx, tx, incidentID, allTuples); err != nil {
		return err
	}
	return validateActiveKeyTupleOwnersTx(
		ctx,
		tx,
		incidentID,
		activeKeyTuples(proposed),
		map[uuid.UUID]struct{}{recordID: {}},
	)
}

// ValidateActiveKeyClaimsTx locks the union of every proposed claim set in
// UTF-8 tuple order and admits only owners in allowedOwnerIDs.
func ValidateActiveKeyClaimsTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	proposedValueSets []map[string]policy.Value,
	allowedOwnerIDs map[uuid.UUID]struct{},
) error {
	var tuples []activeKeyTuple
	for _, values := range proposedValueSets {
		tuples = append(tuples, activeKeyTuples(values)...)
	}
	if err := lockActiveKeyTuplesTx(ctx, tx, incidentID, tuples); err != nil {
		return err
	}
	return validateActiveKeyTupleOwnersTx(ctx, tx, incidentID, tuples, allowedOwnerIDs)
}

func validateActiveKeyTupleOwnersTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	tuples []activeKeyTuple,
	allowedOwnerIDs map[uuid.UUID]struct{},
) error {
	tuples = uniqueActiveKeyTuples(tuples)
	owners, err := claimOwnersTx(ctx, tx, incidentID, tuples)
	if err != nil {
		return fmt.Errorf("validate proposed Party active-key claim: %w", err)
	}
	var claimedFields []string
	for _, tuple := range tuples {
		ownerID, claimed := owners[tuple.claim()]
		if _, allowed := allowedOwnerIDs[ownerID]; claimed && !allowed {
			claimedFields = append(claimedFields, tuple.fieldKey)
		}
	}
	if len(claimedFields) > 0 {
		return newMatchConflict(MatchExactKeyClaimed, claimedFields)
	}
	return nil
}

// activeKeyClaim names one active-key claim within an incident.
type activeKeyClaim struct {
	keyKind         string
	normalizedValue string
}

func (tuple activeKeyTuple) claim() activeKeyClaim {
	return activeKeyClaim{keyKind: tuple.keyKind, normalizedValue: tuple.normalizedValue}
}

// selectClaimOwnersSQL returns the Party that holds each listed active-key
// claim; a claim no Party holds has no row.
const selectClaimOwnersSQL = `
SELECT claim.key_kind, claim.normalized_value, claim.party_record_id
  FROM unnest($2::text[], $3::text[]) AS wanted(key_kind, normalized_value)
  JOIN party_active_key_claims claim
    ON claim.incident_id = $1
   AND claim.key_kind = wanted.key_kind
   AND claim.normalized_value = wanted.normalized_value`

// claimOwnersTx returns the Party that holds each of tuples' claims with one
// read; a claim no Party holds is absent.
func claimOwnersTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, tuples []activeKeyTuple) (map[activeKeyClaim]uuid.UUID, error) {
	owners := make(map[activeKeyClaim]uuid.UUID, len(tuples))
	if len(tuples) == 0 {
		return owners, nil
	}
	keyKinds := make([]string, 0, len(tuples))
	normalizedValues := make([]string, 0, len(tuples))
	for _, tuple := range tuples {
		keyKinds = append(keyKinds, tuple.keyKind)
		normalizedValues = append(normalizedValues, tuple.normalizedValue)
	}
	rows, err := tx.Query(ctx, selectClaimOwnersSQL, incidentID, keyKinds, normalizedValues)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var claim activeKeyClaim
		var ownerID uuid.UUID
		if err := rows.Scan(&claim.keyKind, &claim.normalizedValue, &ownerID); err != nil {
			return nil, err
		}
		owners[claim] = ownerID
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return owners, nil
}

func activeKeyTuples(values map[string]policy.Value) []activeKeyTuple {
	tuples := make([]activeKeyTuple, 0, 2)
	for _, claim := range policy.ClaimFields() {
		value, ok := values[claim.FieldKey]
		if !ok {
			continue
		}
		normalized, present := value.ExactMatchClaimValue()
		if !present {
			continue
		}
		tuples = append(tuples, activeKeyTuple{
			keyKind: claim.KeyKind, normalizedValue: normalized, fieldKey: claim.FieldKey,
		})
	}
	return uniqueActiveKeyTuples(tuples)
}

// claimFieldKeys lists the claim-bearing fields that hold a claim in values.
func claimFieldKeys(values map[string]policy.Value) []string {
	fields := make([]string, 0, 2)
	for _, tuple := range activeKeyTuples(values) {
		fields = append(fields, tuple.fieldKey)
	}
	return fields
}

func allClaimFieldKeys() []string {
	claims := policy.ClaimFields()
	fields := make([]string, 0, len(claims))
	for _, claim := range claims {
		fields = append(fields, claim.FieldKey)
	}
	return fields
}

func matchFields(matches map[uuid.UUID][]string) []string {
	fields := make([]string, 0, 2)
	for _, matchedFields := range matches {
		fields = append(fields, matchedFields...)
	}
	return fields
}
