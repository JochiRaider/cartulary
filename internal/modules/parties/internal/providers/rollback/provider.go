package rollback

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	partysource "github.com/JochiRaider/cartulary/internal/modules/parties/internal/source"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

type Provider struct{}

// restorePartySQL writes each retained field that is present and keeps each
// absent one, for every unnested record, in registry order: field i takes its
// presence flag from array $(2i+2) and its value from array $(2i+3).
// TestRestoreStatementFollowsRegistry pins it.
const restorePartySQL = `
UPDATE parties p
   SET display_name = CASE WHEN v.has_display_name THEN v.display_name ELSE p.display_name END,
       party_kind = CASE WHEN v.has_party_kind THEN v.party_kind ELSE p.party_kind END,
       organization_name = CASE WHEN v.has_organization_name THEN v.organization_name ELSE p.organization_name END,
       role_title = CASE WHEN v.has_role_title THEN v.role_title ELSE p.role_title END,
       primary_email = CASE WHEN v.has_primary_email THEN v.primary_email ELSE p.primary_email END,
       timezone_name = CASE WHEN v.has_timezone_name THEN v.timezone_name ELSE p.timezone_name END,
       external_ref = CASE WHEN v.has_external_ref THEN v.external_ref ELSE p.external_ref END,
       notes = CASE WHEN v.has_notes THEN v.notes ELSE p.notes END
  FROM unnest($1::uuid[], $2::boolean[], $3::text[], $4::boolean[], $5::text[], $6::boolean[], $7::text[], $8::boolean[], $9::text[], $10::boolean[], $11::text[], $12::boolean[], $13::text[], $14::boolean[], $15::text[], $16::boolean[], $17::text[])
       AS v(record_id, has_display_name, display_name, has_party_kind, party_kind, has_organization_name, organization_name, has_role_title, role_title, has_primary_email, primary_email, has_timezone_name, timezone_name, has_external_ref, external_ref, has_notes, notes)
 WHERE p.record_id = v.record_id`

var _ rollbackcontract.RowSourceProvider = Provider{}
var _ rollbackcontract.IdentifierClaimRestoreProvider = Provider{}

func NewProvider() Provider { return Provider{} }

func (Provider) ValidateRollbackValue(value map[string]any) error {
	_, err := admitRollbackValue(value)
	return err
}

func (Provider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	fields := policy.Fields()
	rows := make([][]any, 0, len(requests))
	for _, request := range requests {
		admitted, err := admitRollbackValue(request.RetainedValue)
		if err != nil {
			return err
		}
		row := make([]any, 0, 1+2*len(fields))
		row = append(row, request.RecordID)
		for _, field := range fields {
			value, present := admitted[field.FieldKey]
			row = append(row, present, rollbackDBValue(value))
		}
		rows = append(rows, row)
	}
	columns, err := rollbackcontract.RestoreColumns(rows)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, restorePartySQL, columns...)
	if err != nil {
		return fmt.Errorf("restore Party source row: %w", err)
	}
	if tag.RowsAffected() != int64(len(requests)) {
		return fmt.Errorf("restore Party source row: %d of %d records have a Party source row", tag.RowsAffected(), len(requests))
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
	for _, record := range restored {
		if record.RecordID == uuid.Nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		recordIDs = append(recordIDs, record.RecordID)
	}
	loaded, err := partysource.LoadPartiesForUpdateTx(ctx, tx, recordIDs)
	if err != nil {
		return err
	}
	proposedValueSets := make([]map[string]policy.Value, 0, len(restored))
	for _, record := range restored {
		values, err := partyRollbackValues(request.IncidentID, record.RecordID, record.RetainedValue, loaded)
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

// partyRollbackValues overlays one record's retained source on its loaded
// current values: the claims the restored Party will hold.
func partyRollbackValues(
	incidentID uuid.UUID,
	recordID uuid.UUID,
	retained map[string]any,
	loaded map[uuid.UUID]partysource.LoadedParty,
) (map[string]policy.Value, error) {
	source, ok := partySourceForRollbackValue(retained)
	if !ok {
		return nil, rollbackcontract.ErrTargetNotReversible
	}
	party, found := loaded[recordID]
	if !found {
		return nil, fmt.Errorf("load Party source row: %w", pgx.ErrNoRows)
	}
	if party.IncidentID != incidentID {
		return nil, rollbackcontract.ErrTargetNotReversible
	}
	admitted, err := admitRollbackSourceValues(source)
	if err != nil {
		return nil, err
	}
	current := maps.Clone(party.Values)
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
