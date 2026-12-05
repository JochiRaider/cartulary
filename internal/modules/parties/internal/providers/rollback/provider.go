package rollback

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	partysource "github.com/JochiRaider/cartulary/internal/modules/parties/internal/source"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

type Provider struct{}

// restorePartySQL writes each retained field that is present and keeps each
// absent one, in registry order: field i binds its presence flag to $(2i+2)
// and its value to $(2i+3). TestRestoreStatementFollowsRegistry pins it.
const restorePartySQL = `
UPDATE parties
   SET display_name = CASE WHEN $2 THEN $3::text ELSE display_name END,
       party_kind = CASE WHEN $4 THEN $5::text ELSE party_kind END,
       organization_name = CASE WHEN $6 THEN $7::text ELSE organization_name END,
       role_title = CASE WHEN $8 THEN $9::text ELSE role_title END,
       primary_email = CASE WHEN $10 THEN $11::text ELSE primary_email END,
       timezone_name = CASE WHEN $12 THEN $13::text ELSE timezone_name END,
       external_ref = CASE WHEN $14 THEN $15::text ELSE external_ref END,
       notes = CASE WHEN $16 THEN $17::text ELSE notes END
 WHERE record_id = $1`

var _ rollbackcontract.RowSourceProvider = Provider{}
var _ rollbackcontract.IdentifierClaimRestoreProvider = Provider{}

func NewProvider() Provider { return Provider{} }

func (Provider) ValidateRollbackValue(value map[string]any) error {
	_, err := admitRollbackValue(value)
	return err
}

func (Provider) RestoreTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.RestoreRequest) error {
	admitted, err := admitRollbackValue(request.RetainedValue)
	if err != nil {
		return err
	}
	fields := policy.Fields()
	args := make([]any, 0, 1+2*len(fields))
	args = append(args, request.RecordID)
	for _, field := range fields {
		value, present := admitted[field.FieldKey]
		args = append(args, present, rollbackDBValue(value))
	}
	tag, err := tx.Exec(ctx, restorePartySQL, args...)
	if err != nil {
		return fmt.Errorf("restore Party source row: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("restore Party source row: record %s has no Party source row", request.RecordID)
	}
	return nil
}

func (Provider) PrepareIdentifierClaimRestoreTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.IdentifierClaimRestoreRequest) error {
	// Lock the Party rows in record ID order, as every Party path does.
	restored := slices.Clone(request.Records)
	slices.SortFunc(restored, func(left, right rollbackcontract.IdentifierClaimRestoreRecord) int {
		return partysource.CompareRecordIDs(left.RecordID, right.RecordID)
	})
	recordIDs := make([]uuid.UUID, 0, len(restored))
	proposedValueSets := make([]map[string]policy.Value, 0, len(restored))
	for _, record := range restored {
		if record.RecordID == uuid.Nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		recordIDs = append(recordIDs, record.RecordID)
		values, err := partyRollbackValuesTx(ctx, tx, request.IncidentID, record.RecordID, record.RetainedValue)
		if err != nil {
			return err
		}
		proposedValueSets = append(proposedValueSets, values)
	}
	affected := make(map[uuid.UUID]struct{}, len(request.AffectedRecordIDs))
	for _, recordID := range request.AffectedRecordIDs {
		affected[recordID] = struct{}{}
	}
	if err := partysource.ValidateActiveKeyClaimsTx(ctx, tx, request.IncidentID, proposedValueSets, affected); err != nil {
		var matchConflict *partysource.MatchConflictError
		if errors.As(err, &matchConflict) {
			return rollbackcontract.ErrPartyExactMatchKeyClaimed
		}
		return fmt.Errorf("validate restored Party claims: %w", err)
	}
	if err := partysource.SetActiveKeyClaimsDeferredTx(ctx, tx, true); err != nil {
		return err
	}
	return partysource.ReleaseActiveKeyClaimsTx(ctx, tx, recordIDs)
}

func (Provider) FinalizeIdentifierClaimRestoreTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	if err := partysource.SetActiveKeyClaimsDeferredTx(ctx, tx, false); err != nil {
		return err
	}
	if err := partysource.RefreshActiveKeyClaimsTx(ctx, tx, recordIDs); err != nil {
		var matchConflict *partysource.MatchConflictError
		if errors.As(err, &matchConflict) {
			return rollbackcontract.ErrPartyExactMatchKeyClaimed
		}
		return fmt.Errorf("refresh restored Party claims: %w", err)
	}
	return nil
}

func partyRollbackValuesTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	recordID uuid.UUID,
	retained map[string]any,
) (map[string]policy.Value, error) {
	source, ok := partySourceForRollbackValue(retained)
	if !ok {
		return nil, rollbackcontract.ErrTargetNotReversible
	}
	loadedIncidentID, current, err := partysource.LoadPartyValuesForUpdateTx(ctx, tx, recordID)
	if err != nil {
		return nil, err
	}
	if loadedIncidentID != incidentID {
		return nil, rollbackcontract.ErrTargetNotReversible
	}
	admitted, err := admitRollbackSourceValues(source)
	if err != nil {
		return nil, err
	}
	for fieldKey, value := range admitted {
		current[fieldKey] = value
	}
	return current, nil
}

// admitRollbackValue admits the retained Party source once. Absent fields stay
// absent; present fields must already be in canonical stored form.
func admitRollbackValue(value map[string]any) (map[string]policy.Value, error) {
	source, ok := partySourceForRollbackValue(value)
	if !ok {
		return nil, rollbackcontract.ErrTargetNotReversible
	}
	return admitRollbackSourceValues(source)
}

func partySourceForRollbackValue(value map[string]any) (map[string]any, bool) {
	if source, ok := objectMap(value, "source"); ok {
		return source, len(source) > 0
	}
	return nil, false
}

func objectMap(value map[string]any, key string) (map[string]any, bool) {
	raw, ok := value[key]
	if !ok || raw == nil {
		return nil, false
	}
	typed, ok := raw.(map[string]any)
	return typed, ok
}

func admitRollbackSourceValues(source map[string]any) (map[string]policy.Value, error) {
	fields, err := policy.ReadStoredSource(source)
	if err != nil {
		return nil, rollbackcontract.ErrTargetNotReversible
	}
	admitted := make(map[string]policy.Value)
	for _, field := range fields {
		if !field.Present {
			continue
		}
		value, exact := field.AdmitExact()
		if !exact {
			return nil, rollbackcontract.ErrTargetNotReversible
		}
		admitted[field.Field.FieldKey] = value
	}
	return admitted, nil
}

func rollbackDBValue(value policy.Value) any {
	if stored, present := value.StoredValue(); present {
		return stored
	}
	return nil
}
