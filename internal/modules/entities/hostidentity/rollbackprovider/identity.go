package rollbackprovider

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

type IdentityProvider struct{}

var _ rollbackcontract.RowSourceProvider = IdentityProvider{}
var _ rollbackcontract.IdentifierClaimRestoreProvider = IdentityProvider{}
var _ rollbackcontract.ReferenceClosureProvider = IdentityProvider{}

func NewIdentityProvider() IdentityProvider { return IdentityProvider{} }

func (IdentityProvider) PrepareIdentifierClaimRestoreTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.IdentifierClaimRestoreRequest) error {
	return prepareIdentifierClaimRestoreTx(ctx, tx, "identity", request)
}

func (IdentityProvider) FinalizeIdentifierClaimRestoreTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	return finalizeIdentifierClaimRestoreTx(ctx, tx, recordIDs)
}

// ClosedToLiveReferencesTx returns the Identities that are merged once their
// retained values, if any, are restored, as HostProvider does for Hosts.
func (IdentityProvider) ClosedToLiveReferencesTx(ctx context.Context, tx pgx.Tx, records []rollbackcontract.ReferenceClosureRecord) ([]uuid.UUID, error) {
	return mergedOnceRestoredTx(ctx, tx, sqlshape.Literal(identityMergeStatesSQL), identitySourceForRollbackValue, "identity_state", records)
}

func (IdentityProvider) ValidateRollbackValue(value map[string]any) error {
	source, ok := identitySourceForRollbackValue(value)
	if !ok {
		return rollbackcontract.ErrTargetNotReversible
	}
	if !retainedTextRestorable("identity", source, "upn", "email", "sam_account_name", "aad_object_id", "sid",
		"privilege_level", "mfa_state", "reset_status") {
		return rollbackcontract.ErrTargetNotReversible
	}
	if raw, present := source["identity_state"]; present {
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

func (IdentityProvider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	sources := make([]map[string]any, len(requests))
	for index, request := range requests {
		source, ok := identitySourceForRollbackValue(request.RetainedValue)
		if !ok {
			return rollbackcontract.ErrTargetNotReversible
		}
		if err := (IdentityProvider{}).ValidateRollbackValue(request.RetainedValue); err != nil {
			return err
		}
		sources[index] = source
	}
	current, err := loadEntityMergeStatesTx(ctx, tx, sqlshape.Literal(identityMergeStatesSQL), restoreRequestRecordIDs(requests))
	if err != nil {
		return err
	}
	rows := make([][]any, 0, len(requests))
	for index, request := range requests {
		source := sources[index]
		currentState, found := current[request.RecordID]
		if !found {
			return rollbackcontract.ErrTargetNotFound
		}
		state := currentState.state
		if raw, present := source["identity_state"]; present {
			state = raw.(string)
		}
		mergedInto := currentState.mergedInto
		parsedMergedInto, hasMergedInto, err := nullableUUID(source, "merged_into_record_id")
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		if hasMergedInto {
			mergedInto = nil
			if parsed, valid := parsedMergedInto.(uuid.UUID); valid {
				mergedInto = &parsed
			}
		}
		if (state == "merged") != (mergedInto != nil) {
			return rollbackcontract.ErrTargetNotReversible
		}
		row := make([]any, 0, 26)
		row = append(row, request.RecordID)
		for _, key := range []string{
			"display_name", "upn", "email", "sam_account_name", "aad_object_id", "sid",
			"privilege_level", "mfa_state", "reset_status",
		} {
			value, present := source[key]
			row = append(row, present, value)
		}
		rows = append(rows, append(row,
			mapHas(source, "identity_state"), state,
			hasMergedInto, mergedInto,
			request.NextRowVersion, request.Now.UTC(), request.ActorUserID,
		))
	}
	columns, err := rollbackcontract.RestoreColumns(rows)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
UPDATE identities i
   SET display_name = CASE WHEN v.has_display_name THEN v.display_name ELSE i.display_name END,
       upn = CASE WHEN v.has_upn THEN v.upn ELSE i.upn END,
       email = CASE WHEN v.has_email THEN v.email ELSE i.email END,
       sam_account_name = CASE WHEN v.has_sam_account_name THEN v.sam_account_name ELSE i.sam_account_name END,
       aad_object_id = CASE WHEN v.has_aad_object_id THEN v.aad_object_id ELSE i.aad_object_id END,
       sid = CASE WHEN v.has_sid THEN v.sid ELSE i.sid END,
       privilege_level = CASE WHEN v.has_privilege_level THEN v.privilege_level ELSE i.privilege_level END,
       mfa_state = CASE WHEN v.has_mfa_state THEN v.mfa_state ELSE i.mfa_state END,
       reset_status = CASE WHEN v.has_reset_status THEN v.reset_status ELSE i.reset_status END,
       identity_state = CASE WHEN v.has_identity_state THEN v.identity_state ELSE i.identity_state END,
       merged_into_record_id = CASE WHEN v.has_merged_into_record_id THEN v.merged_into_record_id ELSE i.merged_into_record_id END,
       row_version = v.row_version,
       updated_at = v.updated_at,
       updated_by_user_id = v.updated_by_user_id
  FROM unnest($1::uuid[], $2::boolean[], $3::text[], $4::boolean[], $5::text[], $6::boolean[], $7::text[], $8::boolean[], $9::text[],
              $10::boolean[], $11::text[], $12::boolean[], $13::text[], $14::boolean[], $15::text[], $16::boolean[], $17::text[],
              $18::boolean[], $19::text[], $20::boolean[], $21::text[], $22::boolean[], $23::uuid[], $24::bigint[], $25::timestamptz[], $26::uuid[])
       AS v(record_id, has_display_name, display_name, has_upn, upn, has_email, email, has_sam_account_name, sam_account_name,
            has_aad_object_id, aad_object_id, has_sid, sid, has_privilege_level, privilege_level, has_mfa_state, mfa_state,
            has_reset_status, reset_status, has_identity_state, identity_state, has_merged_into_record_id, merged_into_record_id, row_version, updated_at, updated_by_user_id)
 WHERE i.record_id = v.record_id
`, columns...)
	return err
}

const identityMergeStatesSQL = `SELECT record_id, identity_state, merged_into_record_id FROM identities WHERE record_id = ANY($1::uuid[])`

func identitySourceForRollbackValue(value map[string]any) (map[string]any, bool) {
	if source, ok := objectMap(value, "source"); ok {
		return source, len(source) > 0
	}
	return nil, false
}

func validEntityState(value string) bool {
	switch value {
	case "stub", "canonical", "merged":
		return true
	default:
		return false
	}
}

func mapHas(value map[string]any, key string) bool {
	_, present := value[key]
	return present
}
