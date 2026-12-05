package source

import (
	"context"
	"errors"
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

	matches := make(map[uuid.UUID][]string)
	for _, tuple := range tuples {
		recordID, claimed, err := claimOwnerTx(ctx, tx, incidentID, tuple)
		if err != nil {
			return uuid.UUID{}, false, fmt.Errorf("resolve Party active-key claim: %w", err)
		}
		if claimed {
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
	var claimedFields []string
	for _, tuple := range uniqueActiveKeyTuples(tuples) {
		ownerID, claimed, err := claimOwnerTx(ctx, tx, incidentID, tuple)
		if err != nil {
			return fmt.Errorf("validate proposed Party active-key claim: %w", err)
		}
		if _, allowed := allowedOwnerIDs[ownerID]; claimed && !allowed {
			claimedFields = append(claimedFields, tuple.fieldKey)
		}
	}
	if len(claimedFields) > 0 {
		return newMatchConflict(MatchExactKeyClaimed, claimedFields)
	}
	return nil
}

// selectClaimOwnerSQL returns the Party that holds one active-key claim.
const selectClaimOwnerSQL = `
SELECT party_record_id
  FROM party_active_key_claims
 WHERE incident_id = $1
   AND key_kind = $2
   AND normalized_value = $3`

// claimOwnerTx returns the Party that holds tuple's claim, and false when no
// Party holds it.
func claimOwnerTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, tuple activeKeyTuple) (uuid.UUID, bool, error) {
	var ownerID uuid.UUID
	err := tx.QueryRow(ctx, selectClaimOwnerSQL, incidentID, tuple.keyKind, tuple.normalizedValue).Scan(&ownerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, err
	}
	return ownerID, true, nil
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
