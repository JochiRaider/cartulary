package recovery

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	graphrestore "github.com/JochiRaider/cartulary/internal/modules/graphprojection/restore"
	"github.com/JochiRaider/cartulary/internal/platform/recoverystate"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

// ErrUnsupportedPostgresRebuild rejects algorithms outside the existing
// transaction-local Recovery rebuild boundary before issuing database work.
var ErrUnsupportedPostgresRebuild = errors.New("unsupported PostgreSQL derived-state rebuild")

// laterRebuilds names the rebuilds that run after the restore transaction: the
// Graph results when the server activates their extension, and the workbook
// projections in the projection step of the restore.
var laterRebuilds = []string{graphrestore.RestoreAlgorithmID, "workbook.restore_projections.v1"}

// transactionRebuilds returns, in ASCII order, the catalog's rebuilds that the
// restore transaction runs itself. Every other algorithm of the catalog belongs
// to a step that covers it by kind: PreparePostgresTables empties each
// invalidated table, and RestoreObject writes the members of each object family.
// A rebuild that nobody runs would leave its table empty without a word, so a
// generation that names one does not load: no backup is taken, and no restore
// target is admitted, under a catalog that this release cannot restore.
func transactionRebuilds(catalog *recoverystate.Catalog) ([]string, error) {
	var result []string
	for _, id := range rebuildAlgorithmIDs(catalog) {
		if slices.Contains(laterRebuilds, id) {
			continue
		}
		if _, err := PostgresDerivedRebuild(id); err != nil {
			return nil, fmt.Errorf("%w: %s", err, id)
		}
		result = append(result, id)
	}
	return result, nil
}

// rebuildAlgorithmIDs returns, in ASCII order, the algorithms of the tables that
// a restore rebuilds.
func rebuildAlgorithmIDs(catalog *recoverystate.Catalog) []string {
	var result []string
	for _, table := range catalog.Document().Tables {
		if table.RestoreAction == recoverystate.RebuildState {
			result = append(result, *table.AlgorithmID)
		}
	}
	slices.Sort(result)
	return slices.Compact(result)
}

// RebuildPostgresDerivedState executes the catalog-owned algorithm using the
// caller's Recovery transaction. It neither commits nor acquires privileges.
func RebuildPostgresDerivedState(ctx context.Context, tx pgx.Tx, algorithmID string) error {
	rebuild, err := PostgresDerivedRebuild(algorithmID)
	if err != nil {
		return err
	}
	return rebuild(ctx, tx)
}

// PostgresDerivedRebuild resolves a supported algorithm before a caller mutates
// source rows. SQL and validation remain owned by this same Recovery boundary.
func PostgresDerivedRebuild(algorithmID string) (func(context.Context, pgx.Tx) error, error) {
	var rebuildSQL, validateSQL sqlshape.Fragment
	switch algorithmID {
	case "entities.restore_active_identifier_claims.v1":
		rebuildSQL = sqlshape.Literal(`SELECT public.entities_rebuild_active_identifier_claims_v1()`)
		validateSQL = sqlshape.Literal(`SELECT public.entities_active_identifier_claims_are_valid_v1()`)
	case "parties.restore_active_key_claims.v1":
		rebuildSQL = sqlshape.Literal(`SELECT public.parties_rebuild_active_key_claims_v1()`)
		validateSQL = sqlshape.Literal(`SELECT public.parties_active_key_claims_are_valid_v1()`)
	case "indicators.restore_active_identities.v1":
		rebuildSQL = sqlshape.Literal(`SELECT public.rebuild_indicator_active_identities()`)
		validateSQL = sqlshape.Literal(`SELECT public.indicator_active_identities_are_valid()`)
	default:
		return nil, ErrUnsupportedPostgresRebuild
	}
	return func(ctx context.Context, tx pgx.Tx) error {
		if tx == nil {
			return errors.New("recovery rebuild transaction is unavailable")
		}
		var rebuilt int64
		if err := tx.QueryRow(ctx, sqlshape.Text(rebuildSQL)).Scan(&rebuilt); err != nil {
			return fmt.Errorf("rebuild PostgreSQL derived state: %w", err)
		}
		var valid bool
		if err := tx.QueryRow(ctx, sqlshape.Text(validateSQL)).Scan(&valid); err != nil {
			return fmt.Errorf("validate PostgreSQL derived state: %w", err)
		}
		if !valid {
			return fmt.Errorf("%w: rebuilt PostgreSQL derived state is invalid", ErrInvalidBackup)
		}
		return nil
	}, nil
}
