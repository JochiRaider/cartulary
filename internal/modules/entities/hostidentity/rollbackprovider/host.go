package rollbackprovider

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

type HostProvider struct{}

var _ rollbackcontract.RowSourceProvider = HostProvider{}
var _ rollbackcontract.IdentifierClaimRestoreProvider = HostProvider{}
var _ rollbackcontract.ReferenceClosureProvider = HostProvider{}

func NewHostProvider() HostProvider { return HostProvider{} }

func (HostProvider) PrepareIdentifierClaimRestoreTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.IdentifierClaimRestoreRequest) error {
	return prepareIdentifierClaimRestoreTx(ctx, tx, "host", request)
}

func (HostProvider) FinalizeIdentifierClaimRestoreTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	return finalizeIdentifierClaimRestoreTx(ctx, tx, recordIDs)
}

// ClosedToLiveReferencesTx returns the Hosts that are merged once their
// retained values, if any, are restored. Links and mention resolutions leave
// a merged Host with its merge (Core 02 REQ-02-220).
func (HostProvider) ClosedToLiveReferencesTx(ctx context.Context, tx pgx.Tx, records []rollbackcontract.ReferenceClosureRecord) ([]uuid.UUID, error) {
	return mergedOnceRestoredTx(ctx, tx, sqlshape.Literal(hostMergeStatesSQL), hostSourceForRollbackValue, "host_state", records)
}

func (HostProvider) ValidateRollbackValue(value map[string]any) error {
	source, ok := hostSourceForRollbackValue(value)
	if !ok {
		return rollbackcontract.ErrTargetNotReversible
	}
	if !retainedTextRestorable("host", source, "hostname", "aad_device_id", "fqdn",
		"location", "os_platform", "business_owner", "criticality", "containment_status") {
		return rollbackcontract.ErrTargetNotReversible
	}
	if raw, present := source["host_state"]; present {
		state, valid := raw.(string)
		if !valid || !validEntityState(state) {
			return rollbackcontract.ErrTargetNotReversible
		}
	}
	if _, _, err := nullableUUID(source, "merged_into_record_id"); err != nil {
		return rollbackcontract.ErrTargetNotReversible
	}
	return nil
}

func (HostProvider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	sources := make([]map[string]any, len(requests))
	for index, request := range requests {
		source, ok := hostSourceForRollbackValue(request.RetainedValue)
		if !ok {
			return rollbackcontract.ErrTargetNotReversible
		}
		if err := (HostProvider{}).ValidateRollbackValue(request.RetainedValue); err != nil {
			return err
		}
		sources[index] = source
	}
	current, err := loadEntityMergeStatesTx(ctx, tx, sqlshape.Literal(hostMergeStatesSQL), restoreRequestRecordIDs(requests))
	if err != nil {
		return err
	}
	rows := make([][]any, 0, len(requests))
	for index, request := range requests {
		source := sources[index]
		display, hasDisplay := source["display_name"]
		hostname, hasHostname := source["hostname"]
		aadDeviceID, hasAADDeviceID := source["aad_device_id"]
		fqdn, hasFQDN := source["fqdn"]
		location, hasLocation := source["location"]
		osPlatform, hasOSPlatform := source["os_platform"]
		businessOwner, hasBusinessOwner := source["business_owner"]
		criticality, hasCriticality := source["criticality"]
		containmentStatus, hasContainmentStatus := source["containment_status"]
		hostState, hasHostState := source["host_state"]
		mergedInto, hasMergedInto, err := nullableUUID(source, "merged_into_record_id")
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		currentState, found := current[request.RecordID]
		if !found {
			return rollbackcontract.ErrTargetNotFound
		}
		state := currentState.state
		if hasHostState {
			state = hostState.(string)
		}
		hasTarget := currentState.mergedInto != nil
		if hasMergedInto {
			hasTarget = mergedInto != nil
		}
		if (state == "merged") != hasTarget {
			return rollbackcontract.ErrTargetNotReversible
		}
		rows = append(rows, []any{request.RecordID, hasDisplay, display, hasHostname, hostname, hasAADDeviceID, aadDeviceID, hasFQDN, fqdn, hasHostState, hostState, hasMergedInto, mergedInto,
			hasLocation, location, hasOSPlatform, osPlatform, hasBusinessOwner, businessOwner, hasCriticality, criticality, hasContainmentStatus, containmentStatus,
			request.NextRowVersion, request.Now.UTC(), request.ActorUserID})
	}
	columns, err := rollbackcontract.RestoreColumns(rows)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
UPDATE hosts h
   SET display_name = CASE WHEN v.has_display_name THEN v.display_name ELSE h.display_name END,
       hostname = CASE WHEN v.has_hostname THEN v.hostname ELSE h.hostname END,
       aad_device_id = CASE WHEN v.has_aad_device_id THEN v.aad_device_id ELSE h.aad_device_id END,
       fqdn = CASE WHEN v.has_fqdn THEN v.fqdn ELSE h.fqdn END,
       host_state = CASE WHEN v.has_host_state THEN v.host_state ELSE h.host_state END,
       merged_into_record_id = CASE WHEN v.has_merged_into_record_id THEN v.merged_into_record_id ELSE h.merged_into_record_id END,
       location = CASE WHEN v.has_location THEN v.location ELSE h.location END,
       os_platform = CASE WHEN v.has_os_platform THEN v.os_platform ELSE h.os_platform END,
       business_owner = CASE WHEN v.has_business_owner THEN v.business_owner ELSE h.business_owner END,
       criticality = CASE WHEN v.has_criticality THEN v.criticality ELSE h.criticality END,
       containment_status = CASE WHEN v.has_containment_status THEN v.containment_status ELSE h.containment_status END,
       row_version = v.row_version,
       updated_at = v.updated_at,
       updated_by_user_id = v.updated_by_user_id
  FROM unnest($1::uuid[], $2::boolean[], $3::text[], $4::boolean[], $5::text[], $6::boolean[], $7::text[], $8::boolean[], $9::text[],
              $10::boolean[], $11::text[], $12::boolean[], $13::uuid[], $14::boolean[], $15::text[], $16::boolean[], $17::text[],
              $18::boolean[], $19::text[], $20::boolean[], $21::text[], $22::boolean[], $23::text[], $24::bigint[], $25::timestamptz[], $26::uuid[])
       AS v(record_id, has_display_name, display_name, has_hostname, hostname, has_aad_device_id, aad_device_id, has_fqdn, fqdn,
            has_host_state, host_state, has_merged_into_record_id, merged_into_record_id, has_location, location, has_os_platform, os_platform,
            has_business_owner, business_owner, has_criticality, criticality, has_containment_status, containment_status, row_version, updated_at, updated_by_user_id)
 WHERE h.record_id = v.record_id
`, columns...)
	return err
}

const hostMergeStatesSQL = `SELECT record_id, host_state, merged_into_record_id FROM hosts WHERE record_id = ANY($1::uuid[])`

// entityMergeState is the live state and merge target a Host or Identity
// restore checks its retained state against.
type entityMergeState struct {
	state      string
	mergedInto *uuid.UUID
}

func restoreRequestRecordIDs(requests []rollbackcontract.RestoreRequest) []uuid.UUID {
	recordIDs := make([]uuid.UUID, len(requests))
	for index, request := range requests {
		recordIDs[index] = request.RecordID
	}
	return recordIDs
}

// loadEntityMergeStatesTx reads the live state and merge target of every
// named record with one statement; a record without a source row is absent.
func loadEntityMergeStatesTx(ctx context.Context, tx pgx.Tx, query sqlshape.Fragment, recordIDs []uuid.UUID) (map[uuid.UUID]entityMergeState, error) {
	rows, err := tx.Query(ctx, sqlshape.Text(query), recordIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	states := make(map[uuid.UUID]entityMergeState, len(recordIDs))
	for rows.Next() {
		var recordID uuid.UUID
		var state entityMergeState
		if err := rows.Scan(&recordID, &state.state, &state.mergedInto); err != nil {
			return nil, err
		}
		states[recordID] = state
	}
	return states, rows.Err()
}

// mergedOnceRestoredTx returns which of the records are in state merged once
// a rollback is applied. A restore writes the retained state when the
// retained source holds one and keeps the stored state otherwise
// (RestoreRowsTx), so a record is judged by its retained state when it has
// one, and by its stored state when it does not or is not restored.
func mergedOnceRestoredTx(
	ctx context.Context,
	tx pgx.Tx,
	query sqlshape.Fragment,
	sourceOf func(map[string]any) (map[string]any, bool),
	stateKey string,
	records []rollbackcontract.ReferenceClosureRecord,
) ([]uuid.UUID, error) {
	recordIDs := make([]uuid.UUID, len(records))
	for index, record := range records {
		recordIDs[index] = record.RecordID
	}
	current, err := loadEntityMergeStatesTx(ctx, tx, query, recordIDs)
	if err != nil {
		return nil, err
	}
	var merged []uuid.UUID
	for _, record := range records {
		stored, found := current[record.RecordID]
		if !found {
			continue
		}
		state := stored.state
		if record.RetainedValue != nil {
			source, ok := sourceOf(record.RetainedValue)
			if !ok {
				return nil, rollbackcontract.ErrTargetNotReversible
			}
			if raw, present := source[stateKey]; present {
				retained, valid := raw.(string)
				if !valid || !validEntityState(retained) {
					return nil, rollbackcontract.ErrTargetNotReversible
				}
				state = retained
			}
		}
		if state == "merged" {
			merged = append(merged, record.RecordID)
		}
	}
	return merged, nil
}

func hostSourceForRollbackValue(value map[string]any) (map[string]any, bool) {
	if source, ok := objectMap(value, "source"); ok {
		return source, len(source) > 0
	}
	return nil, false
}

// retainedTextRestorable reports whether every text member a retained source
// carries may be restored: each is the text its field's string contract
// stores. The display name is never absent; the named nullable members may be
// null. A member the source omits is not restored.
func retainedTextRestorable(recordType string, source map[string]any, nullable ...string) bool {
	for index, member := range append([]string{"display_name"}, nullable...) {
		raw, present := source[member]
		if !present || (raw == nil && index > 0) {
			continue
		}
		text, isText := raw.(string)
		if !isText || !entitycontract.StoredText(recordType, member, text) {
			return false
		}
	}
	return true
}

func objectMap(value map[string]any, key string) (map[string]any, bool) {
	raw, ok := value[key]
	if !ok || raw == nil {
		return nil, false
	}
	typed, ok := raw.(map[string]any)
	return typed, ok
}

func nullableUUID(value map[string]any, key string) (any, bool, error) {
	raw, present := value[key]
	if !present || raw == nil {
		return nil, present, nil
	}
	text, ok := raw.(string)
	if !ok || strings.TrimSpace(text) == "" {
		return nil, true, rollbackcontract.ErrTargetNotReversible
	}
	parsed, err := uuid.Parse(text)
	if err != nil {
		return nil, true, err
	}
	if parsed == uuid.Nil {
		return nil, true, rollbackcontract.ErrTargetNotReversible
	}
	return parsed, true, nil
}
