package rollbackprovider

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

// IdentityProvider restores retained Identity source rows. A retained value
// is restored whole or refused.
type IdentityProvider struct {
	admit rollbackcontract.SnapshotAdmission
}

var _ rollbackcontract.RowSourceProvider = IdentityProvider{}
var _ rollbackcontract.IdentifierClaimRestoreProvider = IdentityProvider{}
var _ rollbackcontract.ReferenceClosureProvider = IdentityProvider{}

func NewIdentityProvider(admit rollbackcontract.SnapshotAdmission) IdentityProvider {
	return IdentityProvider{admit: admit}
}

func (p IdentityProvider) PrepareIdentifierClaimRestoreTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.IdentifierClaimRestoreRequest) error {
	return prepareIdentifierClaimRestoreTx(ctx, tx, "identity", p.admit, request)
}

func (IdentityProvider) FinalizeIdentifierClaimRestoreTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	return finalizeIdentifierClaimRestoreTx(ctx, tx, recordIDs)
}

// ClosedToLiveReferencesTx returns the Identities that are merged once their
// retained values, if any, are restored, as HostProvider does for Hosts.
func (p IdentityProvider) ClosedToLiveReferencesTx(ctx context.Context, tx pgx.Tx, records []rollbackcontract.ReferenceClosureRecord) ([]uuid.UUID, error) {
	return mergedOnceRestoredTx(ctx, tx, sqlshape.Literal(identityStatesSQL), p.admit, "identity_state", records)
}

func (p IdentityProvider) ValidateRollbackValue(value map[string]any) error {
	_, err := p.admit.RetainedSource(value)
	return err
}

func (p IdentityProvider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	rows := make([][]any, 0, len(requests))
	for _, request := range requests {
		row, err := restoreRow(p.admit, request, "display_name", "upn", "email", "sam_account_name", "aad_object_id", "sid",
			"privilege_level", "mfa_state", "reset_status", "identity_state")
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
UPDATE identities i
   SET display_name = v.display_name,
       upn = v.upn,
       email = v.email,
       sam_account_name = v.sam_account_name,
       aad_object_id = v.aad_object_id,
       sid = v.sid,
       privilege_level = v.privilege_level,
       mfa_state = v.mfa_state,
       reset_status = v.reset_status,
       identity_state = v.identity_state,
       merged_into_record_id = v.merged_into_record_id,
       row_version = v.row_version,
       updated_at = v.updated_at,
       updated_by_user_id = v.updated_by_user_id
  FROM unnest($1::uuid[], $2::text[], $3::text[], $4::text[], $5::text[], $6::text[], $7::text[], $8::text[], $9::text[], $10::text[], $11::text[],
              $12::uuid[], $13::bigint[], $14::timestamptz[], $15::uuid[])
       AS v(record_id, display_name, upn, email, sam_account_name, aad_object_id, sid, privilege_level, mfa_state, reset_status, identity_state,
            merged_into_record_id, row_version, updated_at, updated_by_user_id)
 WHERE i.record_id = v.record_id
`, columns...)
	if err != nil {
		return err
	}
	return everyRowRestored(tag.RowsAffected(), requests)
}

const identityStatesSQL = `SELECT record_id, identity_state FROM identities WHERE record_id = ANY($1::uuid[])`
