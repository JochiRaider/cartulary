package reference_data

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// indexCollectionBatch bounds the index rows one statement deletes. Their
// lookup keys go with them, so no statement grows with a generation.
const indexCollectionBatch = 1000

// collectableGenerationSQL is the proof, for generation g, that it is neither
// in preparation nor current: its operation is terminal and no candidate names
// it. Every deleting statement carries it. It cannot be outrun: a terminal
// operation stays terminal, and a generation becomes current only in the
// transaction that ends its operation or creates it. The candidate foreign key
// refuses the delete if that ever stopped being true.
const collectableGenerationSQL = `EXISTS(SELECT 1 FROM reference_pack_operations p WHERE p.operation_id=g.operation_id AND p.terminal_at IS NOT NULL)
 AND NOT EXISTS(SELECT 1 FROM reference_pack_candidates c WHERE c.current_index_id=g.index_id)`

// collectIndexGenerations deletes the index generations that nothing reads any
// more: superseded ones, those of removed versions, and those a terminal
// operation built and did not publish. It is derived data only; no version,
// envelope, attempt or retained byte changes.
//
// A spent budget ends the stage without an error, and the next sweep continues
// where this one stopped. Cancellation and database failures are returned.
func collectIndexGenerations(ctx context.Context, db dbport.DB) error {
	return collectIndexGenerationsInBatches(ctx, db, indexCollectionBatch)
}

func collectIndexGenerationsInBatches(ctx context.Context, db dbport.DB, batch int64) error {
	err := deleteCollectableGenerations(ctx, db, batch)
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil
	}
	return err
}

// deleteCollectableGenerations visits each collectable generation once, in
// identifier order. Each statement is its own transaction.
func deleteCollectableGenerations(ctx context.Context, db dbport.DB, batch int64) error {
	after := uuid.Nil
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		var id uuid.UUID
		err := db.QueryRow(ctx, `SELECT g.index_id FROM reference_pack_index_generations g
 WHERE g.index_id>$1 AND `+collectableGenerationSQL+` ORDER BY g.index_id LIMIT 1`, after).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := deleteGeneration(ctx, db, id, batch); err != nil {
			return err
		}
		after = id
	}
}

// deleteGeneration deletes the generation's rows in batches and the
// generation last. A generation that keeps rows, or stopped being collectable,
// is left for a later sweep.
func deleteGeneration(ctx context.Context, db dbport.DB, id uuid.UUID, batch int64) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		deleted, err := db.Exec(ctx, `DELETE FROM reference_pack_indexes i USING reference_pack_index_generations g
 WHERE g.index_id=$1 AND `+collectableGenerationSQL+` AND i.index_id=g.index_id
 AND (i.entry_kind,i.entry_id) IN (SELECT b.entry_kind,b.entry_id FROM reference_pack_indexes b WHERE b.index_id=$1 ORDER BY b.entry_kind,b.entry_id LIMIT $2)`, id, batch)
		if err != nil {
			return err
		}
		if deleted.RowsAffected() < batch {
			break
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `DELETE FROM reference_pack_index_generations g
 WHERE g.index_id=$1 AND `+collectableGenerationSQL+`
 AND NOT EXISTS(SELECT 1 FROM reference_pack_indexes i WHERE i.index_id=g.index_id)`, id)
	return err
}
