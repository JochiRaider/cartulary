package source

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func SetActiveKeyClaimsDeferredTx(ctx context.Context, tx pgx.Tx, deferred bool) error {
	value := "off"
	if deferred {
		value = "on"
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('cartulary.parties_defer_active_key_claims', $1, true)`, value); err != nil {
		return fmt.Errorf("set Party active-key refresh mode: %w", err)
	}
	return nil
}

func ReleaseActiveKeyClaimsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	for _, recordID := range sortedRecordIDs(recordIDs) {
		if _, err := tx.Exec(ctx, `SELECT public.parties_release_active_key_claims_v1($1)`, recordID); err != nil {
			return fmt.Errorf("release Party active-key claims: %w", err)
		}
	}
	return nil
}

func RefreshActiveKeyClaimsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	for _, recordID := range sortedRecordIDs(recordIDs) {
		if _, err := tx.Exec(ctx, `SELECT public.parties_refresh_active_key_claims_v1($1)`, recordID); err != nil {
			return fmt.Errorf("refresh Party active-key claims: %w", adaptActiveKeyClaimError(err, allClaimFieldKeys()))
		}
	}
	return nil
}
