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

// Provider restores retained Party source rows. A retained value is restored
// whole or refused.
type Provider struct {
	admit rollbackcontract.SnapshotAdmission
}

// restorePartySQL writes every registry field, null included, for every
// unnested record, in registry order: field i takes its value from array
// $(i+2). TestRestoreStatementFollowsRegistry pins it.
const restorePartySQL = `
UPDATE parties p
   SET display_name = v.display_name,
       party_kind = v.party_kind,
       organization_name = v.organization_name,
       role_title = v.role_title,
       primary_email = v.primary_email,
       timezone_name = v.timezone_name,
       external_ref = v.external_ref,
       notes = v.notes
  FROM unnest($1::uuid[], $2::text[], $3::text[], $4::text[], $5::text[], $6::text[], $7::text[], $8::text[], $9::text[])
       AS v(record_id, display_name, party_kind, organization_name, role_title, primary_email, timezone_name, external_ref, notes)
 WHERE p.record_id = v.record_id`

var _ rollbackcontract.RowSourceProvider = Provider{}
var _ rollbackcontract.IdentifierClaimRestoreProvider = Provider{}

// NewProvider restores what admit accepts, which is the admission that
// captures a Party snapshot.
func NewProvider(admit rollbackcontract.SnapshotAdmission) Provider { return Provider{admit: admit} }

func (p Provider) ValidateRollbackValue(value map[string]any) error {
	_, err := p.admit.RetainedSource(value)
	return err
}

// retainedValues returns the named Party's retained field values.
func (p Provider) retainedValues(recordID uuid.UUID, value map[string]any) (map[string]policy.Value, error) {
	source, err := p.admit.RetainedSourceOf(recordID, value)
	if err != nil {
		return nil, err
	}
	values, err := policy.AdmitStoredSource(source)
	if err != nil {
		return nil, rollbackcontract.ErrTargetNotReversible
	}
	return values, nil
}

func (p Provider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	fields := policy.Fields()
	rows := make([][]any, 0, len(requests))
	for _, request := range requests {
		values, err := p.retainedValues(request.RecordID, request.RetainedValue)
		if err != nil {
			return err
		}
		row := make([]any, 0, 1+len(fields))
		row = append(row, request.RecordID)
		for _, field := range fields {
			row = append(row, rollbackDBValue(values[field.FieldKey]))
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

func (p Provider) PrepareIdentifierClaimRestoreTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.IdentifierClaimRestoreRequest) error {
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
		values, err := p.retainedValues(record.RecordID, record.RetainedValue)
		if err != nil {
			return err
		}
		party, found := loaded[record.RecordID]
		if !found {
			return fmt.Errorf("load Party source row: %w", pgx.ErrNoRows)
		}
		if party.IncidentID != request.IncidentID {
			return rollbackcontract.ErrTargetNotReversible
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

func rollbackDBValue(value policy.Value) any {
	if stored, present := value.StoredValue(); present {
		return stored
	}
	return nil
}
