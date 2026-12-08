package recoveryassembly

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/maintenancequery"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

type SnapshotRepository struct {
	db dbport.DB
}

func NewSnapshotRepository(db dbport.DB) *SnapshotRepository {
	return &SnapshotRepository{db: db}
}

func (repository *SnapshotRepository) WithinRepeatableReadReadOnly(
	ctx context.Context,
	run func(recovery.Snapshot, recovery.TargetControl) error,
) error {
	if repository == nil || repository.db == nil || run == nil {
		return fmt.Errorf("%w: snapshot repository dependencies are required", recovery.ErrInvalidBackup)
	}
	lease, err := reference_data.AcquireBackupRetention(ctx, repository.db)
	if err != nil {
		return err
	}
	defer lease.Close()
	tx, err := repository.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return fmt.Errorf("begin repeatable-read snapshot: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	control, err := recovery.ReadTargetControl(ctx, tx)
	if err != nil {
		return err
	}
	if err := run(snapshot{tx: tx}, control); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit repeatable-read snapshot: %w", err)
	}
	return nil
}

type snapshot struct {
	tx pgx.Tx
}

func (snapshot snapshot) StreamCanonicalTableRows(
	ctx context.Context,
	tableName string,
	visit func(json.RawMessage) error,
) error {
	if visit == nil {
		return fmt.Errorf("%w: row visitor is required", recovery.ErrInvalidBackup)
	}
	from, err := maintenancequery.From(tableName)
	if err != nil {
		return err
	}
	query := sqlshape.Format("SELECT to_jsonb(snapshot_row) %s snapshot_row ORDER BY to_jsonb(snapshot_row)::text ASC", from)
	rows, err := snapshot.tx.Query(ctx, sqlshape.Text(query))
	if err != nil {
		return fmt.Errorf("query snapshot table %s: %w", tableName, err)
	}
	defer rows.Close()
	for rows.Next() {
		var row json.RawMessage
		if err := rows.Scan(&row); err != nil {
			return fmt.Errorf("scan snapshot table %s: %w", tableName, err)
		}
		if err := visit(row); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate snapshot table %s: %w", tableName, err)
	}
	return nil
}

func (snapshot snapshot) QueryRows(
	ctx context.Context,
	query sqlshape.Fragment,
	args ...any,
) (recovery.SnapshotRows, error) {
	return snapshot.tx.Query(ctx, sqlshape.Text(query), args...)
}

type ObjectSource struct {
	store objectstore.Store
}

func NewObjectSource(store objectstore.Store) *ObjectSource {
	return &ObjectSource{store: store}
}

func (source *ObjectSource) OpenRecoveryObject(
	ctx context.Context,
	storageKey string,
) (io.ReadCloser, error) {
	if source == nil || source.store == nil {
		return nil, fmt.Errorf("%w: recovery object source is unavailable", recovery.ErrInvalidBackup)
	}
	reader, _, err := source.store.ReadObject(ctx, storageKey, objectstore.ReadOptions{})
	if err != nil {
		return nil, err
	}
	return reader, nil
}

func (source *ObjectSource) StatRecoveryObject(
	ctx context.Context,
	storageKey string,
) (recovery.ObjectSourceInfo, error) {
	if source == nil || source.store == nil {
		return recovery.ObjectSourceInfo{}, fmt.Errorf(
			"%w: recovery object source is unavailable",
			recovery.ErrInvalidBackup,
		)
	}
	info, err := source.store.StatObject(ctx, storageKey)
	if err != nil {
		return recovery.ObjectSourceInfo{}, err
	}
	return recovery.ObjectSourceInfo{
		PlaintextBytes: info.Size,
		ContentType:    info.ContentType,
	}, nil
}
