package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	sqlc "github.com/JochiRaider/cartulary/internal/gen/sql"
	"github.com/JochiRaider/cartulary/internal/modules/workbook/startup/bootstrapport"
)

// Writer implements Workbook's insert-only preference bootstrap capability.
type Writer struct{}

func NewWriter() *Writer {
	return &Writer{}
}

func (*Writer) InsertIncidentDefaultTx(
	ctx context.Context,
	tx pgx.Tx,
	input bootstrapport.IncidentDefaultInput,
) error {
	if err := sqlc.New(tx).InsertIncidentWorkbookPreferencesBootstrap(ctx, sqlc.InsertIncidentWorkbookPreferencesBootstrapParams{
		IncidentID:      pgUUID(input.IncidentID),
		CreatedAt:       pgTimestamptz(input.CommitTimestamp),
		UpdatedByUserID: pgUUID(input.UpdatedByUserID),
	}); err != nil {
		return fmt.Errorf("insert initial incident workbook preferences: %w", err)
	}
	return nil
}

func (*Writer) EnsureMemberTx(
	ctx context.Context,
	tx pgx.Tx,
	input bootstrapport.MemberInput,
) error {
	if err := sqlc.New(tx).EnsureUserWorkbookPreferences(ctx, sqlc.EnsureUserWorkbookPreferencesParams{
		IncidentID: pgUUID(input.IncidentID),
		UserID:     pgUUID(input.UserID),
		CreatedAt:  pgTimestamptz(input.CommitTimestamp),
	}); err != nil {
		return fmt.Errorf("ensure member workbook preferences: %w", err)
	}
	return nil
}
