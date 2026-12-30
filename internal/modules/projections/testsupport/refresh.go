package testsupport

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/fixturesql"
)

// RefreshRows brings the rows of one view in line with source rows that a test
// wrote without their command, through the refresh that commands use.
func RefreshRows(t testing.TB, db any, viewSchemaID string, recordIDs ...uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	if err := fixturesql.WithPort(db, func(port dbport.DB) error {
		rows := MustBuild(t, port).RevisionRows()
		tx, err := port.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if err := rows.RefreshRowsTx(ctx, tx, viewSchemaID, recordIDs); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}); err != nil {
		t.Fatalf("refresh %s fixture rows: %v", viewSchemaID, err)
	}
}
