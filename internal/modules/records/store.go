package records

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type Store struct {
	db dbport.DB
}

type InsertParams struct {
	RecordID        *uuid.UUID
	IncidentID      uuid.UUID
	RecordType      string
	CreatedByUserID uuid.UUID
	CreatedAt       time.Time
	UpdatedByUserID uuid.UUID
	UpdatedAt       time.Time
	RowVersion      int64
}

func NewStore(database ...dbport.DB) *Store {
	store := &Store{}
	if len(database) > 0 {
		store.db = database[0]
	}
	return store
}

func (s *Store) InsertTx(ctx context.Context, tx pgx.Tx, params InsertParams) (uuid.UUID, error) {
	rowVersion := params.RowVersion
	if rowVersion == 0 {
		rowVersion = 1
	}
	if params.RecordID != nil {
		if _, err := tx.Exec(ctx, `
INSERT INTO records (
    record_id,
    incident_id,
    record_type,
    created_by_user_id,
    created_at,
    updated_by_user_id,
    updated_at,
    row_version
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
`, *params.RecordID, params.IncidentID, params.RecordType, params.CreatedByUserID, params.CreatedAt.UTC(), params.UpdatedByUserID, params.UpdatedAt.UTC(), rowVersion); err != nil {
			return uuid.UUID{}, fmt.Errorf("insert record envelope: %w", err)
		}
		return *params.RecordID, nil
	}
	var recordIDArg any
	var recordID uuid.UUID
	if err := tx.QueryRow(ctx, `
INSERT INTO records (
    record_id,
    incident_id,
    record_type,
    created_by_user_id,
    created_at,
    updated_by_user_id,
    updated_at,
    row_version
)
VALUES (
    COALESCE($1::uuid, gen_random_uuid()),
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8
)
RETURNING record_id
`, recordIDArg, params.IncidentID, params.RecordType, params.CreatedByUserID, params.CreatedAt.UTC(), params.UpdatedByUserID, params.UpdatedAt.UTC(), rowVersion).Scan(&recordID); err != nil {
		return uuid.UUID{}, fmt.Errorf("insert record envelope: %w", err)
	}
	return recordID, nil
}

// InsertBatchTx persists a validated, caller-identified envelope set in one
// owner transaction. It is intended for owner-controlled construction paths;
// ordinary product mutations continue to use InsertTx.
func (s *Store) InsertBatchTx(ctx context.Context, tx pgx.Tx, params []InsertParams) error {
	if len(params) == 0 {
		return errors.New("records: batch insert requires at least one envelope")
	}
	rows := make([][]any, len(params))
	seen := make(map[uuid.UUID]struct{}, len(params))
	for index, item := range params {
		if item.RecordID == nil || *item.RecordID == uuid.Nil || item.IncidentID == uuid.Nil ||
			item.CreatedByUserID == uuid.Nil || item.UpdatedByUserID == uuid.Nil ||
			item.RecordType == "" || item.CreatedAt.IsZero() || item.UpdatedAt.IsZero() || item.RowVersion < 0 {
			return fmt.Errorf("records: invalid batch envelope at ordinal %d", index+1)
		}
		if _, duplicate := seen[*item.RecordID]; duplicate {
			return fmt.Errorf("records: duplicate batch record identity at ordinal %d", index+1)
		}
		seen[*item.RecordID] = struct{}{}
		rowVersion := item.RowVersion
		if rowVersion == 0 {
			rowVersion = 1
		}
		rows[index] = []any{
			*item.RecordID, item.IncidentID, item.RecordType, item.CreatedByUserID,
			item.CreatedAt.UTC(), item.UpdatedByUserID, item.UpdatedAt.UTC(), rowVersion,
		}
	}
	inserted, err := tx.CopyFrom(
		ctx,
		pgx.Identifier{"records"},
		[]string{"record_id", "incident_id", "record_type", "created_by_user_id", "created_at", "updated_by_user_id", "updated_at", "row_version"},
		pgx.CopyFromRows(rows),
	)
	if err != nil {
		return fmt.Errorf("insert record envelope batch: %w", err)
	}
	if inserted != int64(len(rows)) {
		return fmt.Errorf("insert record envelope batch: inserted %d rows, want %d", inserted, len(rows))
	}
	return nil
}

func (s *Store) AdvanceVersionTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID, actorUserID uuid.UUID, now time.Time) (int64, error) {
	var rowVersion int64
	if err := tx.QueryRow(ctx, `
UPDATE records
   SET row_version = row_version + 1,
       updated_at = $2,
       updated_by_user_id = $3
 WHERE record_id = $1
RETURNING row_version
`, recordID, now.UTC(), actorUserID).Scan(&rowVersion); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, enveloperead.ErrEnvelopeNotFound
		}
		return 0, fmt.Errorf("advance record envelope version: %w", err)
	}
	return rowVersion, nil
}

// AdvanceVersionsTx advances the envelope version of each of the given
// distinct records with one statement and returns every record's new version.
// A record without an envelope fails the call with ErrEnvelopeNotFound.
func (s *Store) AdvanceVersionsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID, actorUserID uuid.UUID, now time.Time) (map[uuid.UUID]int64, error) {
	versions := make(map[uuid.UUID]int64, len(recordIDs))
	if len(recordIDs) == 0 {
		return versions, nil
	}
	rows, err := tx.Query(ctx, `
UPDATE records
   SET row_version = row_version + 1,
       updated_at = $2,
       updated_by_user_id = $3
 WHERE record_id = ANY($1::uuid[])
RETURNING record_id, row_version
`, recordIDs, now.UTC(), actorUserID)
	if err != nil {
		return nil, fmt.Errorf("advance record envelope versions: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var recordID uuid.UUID
		var rowVersion int64
		if err := rows.Scan(&recordID, &rowVersion); err != nil {
			return nil, fmt.Errorf("advance record envelope versions: %w", err)
		}
		versions[recordID] = rowVersion
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("advance record envelope versions: %w", err)
	}
	for _, recordID := range recordIDs {
		if _, found := versions[recordID]; !found {
			return nil, enveloperead.ErrEnvelopeNotFound
		}
	}
	return versions, nil
}

func (s *Store) LoadRowVersionTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (int64, error) {
	var rowVersion int64
	if err := tx.QueryRow(ctx, `
SELECT row_version
  FROM records
 WHERE record_id = $1
`, recordID).Scan(&rowVersion); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, enveloperead.ErrEnvelopeNotFound
		}
		return 0, fmt.Errorf("load record envelope row version: %w", err)
	}
	return rowVersion, nil
}

func (s *Store) LoadEnvelope(ctx context.Context, recordID uuid.UUID) (enveloperead.Envelope, error) {
	if s == nil || s.db == nil {
		return enveloperead.Envelope{}, errors.New("records: envelope store database is required")
	}
	return enveloperead.ScanRow(s.db.QueryRow(ctx, envelopeSelectSQL(false), recordID))
}

func (s *Store) LoadEnvelopeTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID, lock bool) (enveloperead.Envelope, error) {
	return enveloperead.ScanRow(tx.QueryRow(ctx, envelopeSelectSQL(lock), recordID))
}

// LoadEnvelopeForShareTx keeps a collection read aligned with its record version
// while allowing concurrent readers. Records remains the envelope SQL owner.
func (s *Store) LoadEnvelopeForShareTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (enveloperead.Envelope, error) {
	return enveloperead.ScanRow(tx.QueryRow(ctx, envelopeSelectSQL(false)+" FOR SHARE", recordID))
}

// LoadEnvelopeForShareNowaitTx retains the same shared envelope lock without
// waiting; callers keep the PostgreSQL contention cause for their own mapping.
func (s *Store) LoadEnvelopeForShareNowaitTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (enveloperead.Envelope, error) {
	return enveloperead.ScanRow(tx.QueryRow(ctx, envelopeSelectSQL(false)+" FOR SHARE NOWAIT", recordID))
}

// LoadEnvelopeForNoKeyUpdateTx admits an envelope writer without changing keys
// or requiring a later shared-lock upgrade for relationship projection.
func (s *Store) LoadEnvelopeForNoKeyUpdateTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (enveloperead.Envelope, error) {
	return enveloperead.ScanRow(tx.QueryRow(ctx, envelopeSelectSQL(false)+" FOR NO KEY UPDATE", recordID))
}

// LoadEnvelopeForNoKeyUpdateNowaitTx preserves the contention cause for the
// caller's destructive-operation mapping and does not own its transaction.
func (s *Store) LoadEnvelopeForNoKeyUpdateNowaitTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (enveloperead.Envelope, error) {
	return enveloperead.ScanRow(tx.QueryRow(ctx, envelopeSelectSQL(false)+" FOR NO KEY UPDATE NOWAIT", recordID))
}

// LoadEnvelopesForNoKeyUpdateTx serializes endpoint writers in canonical record
// order without changing the supplied identity slice or transaction lifetime.
// The lock also permits later projection refresh without a shared-lock upgrade.
func (s *Store) LoadEnvelopesForNoKeyUpdateTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]enveloperead.Envelope, error) {
	if len(recordIDs) == 0 {
		return map[uuid.UUID]enveloperead.Envelope{}, nil
	}
	rows, err := tx.Query(ctx, enveloperead.SelectSQL+" WHERE record_id = ANY($1::uuid[]) ORDER BY record_id FOR NO KEY UPDATE", recordIDs)
	if err != nil {
		return nil, fmt.Errorf("lock record envelope writers: %w", err)
	}
	defer rows.Close()
	return enveloperead.Collect(rows, len(recordIDs))
}

func (s *Store) LoadEnvelopesTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID, lock bool) (map[uuid.UUID]enveloperead.Envelope, error) {
	if len(recordIDs) == 0 {
		return map[uuid.UUID]enveloperead.Envelope{}, nil
	}
	query := enveloperead.SelectSQL + " WHERE record_id = ANY($1::uuid[]) ORDER BY record_id"
	if lock {
		query += " FOR UPDATE"
	}
	rows, err := tx.Query(ctx, query, recordIDs)
	if err != nil {
		return nil, fmt.Errorf("load record envelopes: %w", err)
	}
	defer rows.Close()
	return enveloperead.Collect(rows, len(recordIDs))
}

func (s *Store) SetDeleteStateTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID, actorUserID uuid.UUID, now time.Time, deleting bool) (int64, error) {
	var rowVersion int64
	if err := tx.QueryRow(ctx, `
UPDATE records
   SET row_version = row_version + 1,
       deleted_at = CASE WHEN $4::boolean THEN $2::timestamptz ELSE NULL END,
       deleted_by_user_id = CASE WHEN $4::boolean THEN $3::uuid ELSE NULL END,
       updated_at = $2,
       updated_by_user_id = $3
 WHERE record_id = $1
RETURNING row_version
`, recordID, now.UTC(), actorUserID, deleting).Scan(&rowVersion); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, enveloperead.ErrEnvelopeNotFound
		}
		return 0, fmt.Errorf("set record envelope delete state: %w", err)
	}
	return rowVersion, nil
}

func envelopeSelectSQL(lock bool) string {
	query := enveloperead.SelectSQL + " WHERE record_id = $1"
	if lock {
		query += "\n FOR UPDATE"
	}
	return query
}
