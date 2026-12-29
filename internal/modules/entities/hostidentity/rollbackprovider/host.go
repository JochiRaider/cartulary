package rollbackprovider

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

// SourceAdmission is the snapshot admission of a Host or Identity row. It
// accepts the complete source row that Revisions retains, with its Records
// envelope, and nothing less (Core 02 REQ-02-265).
type SourceAdmission func(record, source map[string]any) error

// retainedSource returns the source of a retained value that admission
// accepts. Rollback restores that source whole or refuses the value, so it
// reads no member as absent.
func (admit SourceAdmission) retainedSource(value map[string]any) (map[string]any, error) {
	record, hasRecord := objectMap(value, "record")
	source, hasSource := objectMap(value, "source")
	if admit == nil || !hasRecord || !hasSource || admit(record, source) != nil {
		return nil, rollbackcontract.ErrTargetNotReversible
	}
	return source, nil
}

// restoreRow returns the parameters of one restored row: the record, the
// named text members of its retained source in the given order, its merge
// target, and the row's new version, clock and actor.
func (admit SourceAdmission) restoreRow(request rollbackcontract.RestoreRequest, textMembers ...string) ([]any, error) {
	source, err := admit.retainedSource(request.RetainedValue)
	if err != nil {
		return nil, err
	}
	if source["record_id"] != request.RecordID.String() {
		return nil, rollbackcontract.ErrTargetNotReversible
	}
	row := make([]any, 0, len(textMembers)+5)
	row = append(row, request.RecordID)
	for _, member := range textMembers {
		row = append(row, source[member])
	}
	var mergedInto *uuid.UUID
	if raw := source["merged_into_record_id"]; raw != nil {
		text, _ := raw.(string)
		parsed, err := uuid.Parse(text)
		if err != nil {
			return nil, rollbackcontract.ErrTargetNotReversible
		}
		mergedInto = &parsed
	}
	return append(row, mergedInto, request.NextRowVersion, request.Now.UTC(), request.ActorUserID), nil
}

// HostProvider restores retained Host source rows. A retained value is
// restored whole or refused.
type HostProvider struct{ admit SourceAdmission }

var _ rollbackcontract.RowSourceProvider = HostProvider{}
var _ rollbackcontract.IdentifierClaimRestoreProvider = HostProvider{}
var _ rollbackcontract.ReferenceClosureProvider = HostProvider{}

func NewHostProvider(admit SourceAdmission) HostProvider { return HostProvider{admit: admit} }

func (p HostProvider) PrepareIdentifierClaimRestoreTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.IdentifierClaimRestoreRequest) error {
	return prepareIdentifierClaimRestoreTx(ctx, tx, "host", p.admit, request)
}

func (HostProvider) FinalizeIdentifierClaimRestoreTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	return finalizeIdentifierClaimRestoreTx(ctx, tx, recordIDs)
}

// ClosedToLiveReferencesTx returns the Hosts that are merged once their
// retained values, if any, are restored. Links and mention resolutions leave
// a merged Host with its merge (Core 02 REQ-02-220).
func (p HostProvider) ClosedToLiveReferencesTx(ctx context.Context, tx pgx.Tx, records []rollbackcontract.ReferenceClosureRecord) ([]uuid.UUID, error) {
	return mergedOnceRestoredTx(ctx, tx, sqlshape.Literal(hostStatesSQL), p.admit, "host_state", records)
}

func (p HostProvider) ValidateRollbackValue(value map[string]any) error {
	_, err := p.admit.retainedSource(value)
	return err
}

func (p HostProvider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	rows := make([][]any, 0, len(requests))
	for _, request := range requests {
		row, err := p.admit.restoreRow(request, "display_name", "hostname", "aad_device_id", "fqdn", "host_state",
			"location", "os_platform", "business_owner", "criticality", "containment_status")
		if err != nil {
			return err
		}
		rows = append(rows, row)
	}
	columns, err := rollbackcontract.RestoreColumns(rows)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
UPDATE hosts h
   SET display_name = v.display_name,
       hostname = v.hostname,
       aad_device_id = v.aad_device_id,
       fqdn = v.fqdn,
       host_state = v.host_state,
       location = v.location,
       os_platform = v.os_platform,
       business_owner = v.business_owner,
       criticality = v.criticality,
       containment_status = v.containment_status,
       merged_into_record_id = v.merged_into_record_id,
       row_version = v.row_version,
       updated_at = v.updated_at,
       updated_by_user_id = v.updated_by_user_id
  FROM unnest($1::uuid[], $2::text[], $3::text[], $4::text[], $5::text[], $6::text[], $7::text[], $8::text[], $9::text[], $10::text[], $11::text[],
              $12::uuid[], $13::bigint[], $14::timestamptz[], $15::uuid[])
       AS v(record_id, display_name, hostname, aad_device_id, fqdn, host_state, location, os_platform, business_owner, criticality, containment_status,
            merged_into_record_id, row_version, updated_at, updated_by_user_id)
 WHERE h.record_id = v.record_id
`, columns...)
	if err != nil {
		return err
	}
	return everyRowRestored(tag.RowsAffected(), requests)
}

const hostStatesSQL = `SELECT record_id, host_state FROM hosts WHERE record_id = ANY($1::uuid[])`

// everyRowRestored fails as not found when the restore statement wrote fewer
// rows than it was given: a record without a source row has none to restore.
func everyRowRestored(written int64, requests []rollbackcontract.RestoreRequest) error {
	if written != int64(len(requests)) {
		return rollbackcontract.ErrTargetNotFound
	}
	return nil
}

// loadEntityStatesTx reads the stored state of every named record with one
// statement; a record without a source row is absent.
func loadEntityStatesTx(ctx context.Context, tx pgx.Tx, query sqlshape.Fragment, recordIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	rows, err := tx.Query(ctx, sqlshape.Text(query), recordIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	states := make(map[uuid.UUID]string, len(recordIDs))
	for rows.Next() {
		var recordID uuid.UUID
		var state string
		if err := rows.Scan(&recordID, &state); err != nil {
			return nil, err
		}
		states[recordID] = state
	}
	return states, rows.Err()
}

// mergedOnceRestoredTx returns which of the records are in state merged once
// a rollback is applied. A record whose row the rollback restores is judged
// by the state of its retained source, and any other by its stored state. A
// record without a source row is not judged.
func mergedOnceRestoredTx(
	ctx context.Context,
	tx pgx.Tx,
	query sqlshape.Fragment,
	admit SourceAdmission,
	stateKey string,
	records []rollbackcontract.ReferenceClosureRecord,
) ([]uuid.UUID, error) {
	recordIDs := make([]uuid.UUID, len(records))
	for index, record := range records {
		recordIDs[index] = record.RecordID
	}
	stored, err := loadEntityStatesTx(ctx, tx, query, recordIDs)
	if err != nil {
		return nil, err
	}
	var merged []uuid.UUID
	for _, record := range records {
		state, found := stored[record.RecordID]
		if !found {
			continue
		}
		if record.RetainedValue != nil {
			source, err := admit.retainedSource(record.RetainedValue)
			if err != nil {
				return nil, err
			}
			state, _ = source[stateKey].(string)
		}
		if state == "merged" {
			merged = append(merged, record.RecordID)
		}
	}
	return merged, nil
}

func objectMap(value map[string]any, key string) (map[string]any, bool) {
	raw, ok := value[key]
	if !ok || raw == nil {
		return nil, false
	}
	typed, ok := raw.(map[string]any)
	return typed, ok
}
