package incidentbundle

import (
	"bytes"
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

func validatePreparedPartyImportTx(
	ctx context.Context,
	tx pgx.Tx,
	prepared preparedPartyImport,
	importContext sourceport.ImportContext,
	descriptor sourceport.Descriptor,
) error {
	if !prepared.matches(importContext) || tx == nil {
		return sourceport.ErrPreparedBinding
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	var envelopeInvalid bool
	if err := tx.QueryRow(ctx, `
SELECT EXISTS (
    SELECT 1
      FROM parties party
      LEFT JOIN records record
        ON record.record_id = party.record_id
       AND record.incident_id = party.incident_id
     WHERE party.incident_id = $1
       AND (record.record_id IS NULL OR record.record_type <> $2)
    UNION ALL
    SELECT 1
      FROM records record
      LEFT JOIN parties party
        ON party.record_id = record.record_id
       AND party.incident_id = record.incident_id
     WHERE record.incident_id = $1
       AND record.record_type = $2
       AND party.record_id IS NULL
)`, importContext.IncidentID, policy.RecordType).Scan(&envelopeInvalid); err != nil {
		return fmt.Errorf("validate Party bundle envelopes: %w", err)
	}
	if envelopeInvalid {
		return descriptor.DeclaredFailure(invariantEnvelopeTypeScope)
	}

	var lifecycleInvalid bool
	lifecycleArgs := []any{importContext.IncidentID}
	for _, field := range partyFields {
		if len(field.EnumValues) > 0 {
			lifecycleArgs = append(lifecycleArgs, field.EnumValues)
		}
	}
	if err := tx.QueryRow(ctx, partyPortableLifecycleSQL, lifecycleArgs...).Scan(&lifecycleInvalid); err != nil {
		return fmt.Errorf("validate Party bundle lifecycle: %w", err)
	}
	if lifecycleInvalid {
		return descriptor.DeclaredFailure(invariantIdentityLifecycle)
	}

	actualRows, err := tx.Query(ctx, partyPortableValidationSQL, importContext.IncidentID)
	if err != nil {
		return fmt.Errorf("query Party bundle source rows: %w", err)
	}
	defer actualRows.Close()
	expectedClaims := newPartyClaimInventory()
	err = prepared.walk(ctx, importContext, func(expected partyPortableRow) error {
		if !actualRows.Next() {
			if err := actualRows.Err(); err != nil {
				return fmt.Errorf("read Party bundle source rows: %w", err)
			}
			return descriptor.DeclaredFailure(invariantSourceIdentity)
		}
		actual := partyPortableRow{Values: make([]*string, len(partyFields))}
		var active bool
		targets := make([]any, 0, len(partyFields)+3)
		targets = append(targets, &actual.RecordID, &actual.IncidentID)
		for position := range actual.Values {
			targets = append(targets, &actual.Values[position])
		}
		targets = append(targets, &active)
		if err := actualRows.Scan(targets...); err != nil {
			return fmt.Errorf("scan Party bundle source row: %w", err)
		}
		if actual.RecordID != expected.RecordID || actual.IncidentID != expected.IncidentID {
			return descriptor.DeclaredFailure(invariantSourceIdentity)
		}
		if !partyPortableValuesEqual(actual.Values, expected.Values, true) {
			return descriptor.DeclaredFailure(invariantIdentityLifecycle)
		}
		if !partyPortableNormalizationExact(actual.Values) || !partyPortableValuesEqual(actual.Values, expected.Values, false) {
			return descriptor.DeclaredFailure(invariantNormalizationExact)
		}
		if active {
			for _, claim := range partyPortableClaims {
				admitted, err := policy.Admit(claim.fieldKey, actual.Values[claim.position])
				if err != nil {
					return descriptor.DeclaredFailure(invariantNormalizationExact)
				}
				if normalized, present := admitted.ExactMatchClaimValue(); present {
					expectedClaims.add(importContext.IncidentID, actual.RecordID, claim.keyKind, normalized)
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if actualRows.Next() {
		return descriptor.DeclaredFailure(invariantSourceIdentity)
	}
	if err := actualRows.Err(); err != nil {
		return fmt.Errorf("read Party bundle source rows: %w", err)
	}
	actualRows.Close()
	// key_kind sorts bytewise to match partyPortableClaimFields, whatever the
	// database collation.
	claimRows, err := tx.Query(ctx, `SELECT party_record_id,key_kind,normalized_value FROM party_active_key_claims WHERE incident_id=$1 ORDER BY party_record_id,key_kind COLLATE "C",normalized_value`, importContext.IncidentID)
	if err != nil {
		return fmt.Errorf("query Party bundle claims: %w", err)
	}
	defer claimRows.Close()
	actualClaims := newPartyClaimInventory()
	for claimRows.Next() {
		var recordID uuid.UUID
		var key, value string
		if err := claimRows.Scan(&recordID, &key, &value); err != nil {
			return fmt.Errorf("scan Party bundle claim: %w", err)
		}
		actualClaims.add(importContext.IncidentID, recordID, key, value)
	}
	if err := claimRows.Err(); err != nil {
		return fmt.Errorf("read Party bundle claims: %w", err)
	}
	if expectedClaims.count != actualClaims.count || !bytes.Equal(expectedClaims.digest.Sum(nil), actualClaims.digest.Sum(nil)) {
		return descriptor.DeclaredFailure(invariantIdentityLifecycle)
	}
	return nil
}

// partyPortableValuesEqual compares the enum fields when enumOnly is set, and
// every field otherwise.
func partyPortableValuesEqual(left, right []*string, enumOnly bool) bool {
	for position, field := range partyFields {
		if enumOnly && len(field.EnumValues) == 0 {
			continue
		}
		if !optionalPartyStringEqual(left[position], right[position]) {
			return false
		}
	}
	return true
}

func optionalPartyStringEqual(left, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}
