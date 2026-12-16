package reportcomposition

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type compositionStore struct {
	db dbport.DB
}

func newCompositionStore(db dbport.DB) *compositionStore {
	return &compositionStore{db: db}
}

// queryer is the read surface a pool and a transaction share.
type queryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

// metadataColumns are the report_compositions columns of a resource without
// its draft, in scanMetadata's order; resourceColumns add the draft, in
// scanResource's order.
const (
	metadataColumns = `composition_id, incident_id, template_id, template_version, draft_version,
       authored_against_snapshot_id, latest_composition_version, retired_at`
	resourceColumns = metadataColumns + `, canonical_draft_bytes`
)

// versionColumns are the report_composition_versions columns a versionRecord
// holds, in scanVersion's order.
const versionColumns = `composition_id, composition_version, composition_sha256, canonical_composition_bytes, created_at`

const resourceQuery = `SELECT ` + resourceColumns + `
  FROM report_compositions
 WHERE incident_id = $1
   AND composition_id = $2`

func selectResource(ctx context.Context, q queryer, incidentID uuid.UUID, compositionID uuid.UUID) (resourceRecord, error) {
	return scanResource(q.QueryRow(ctx, resourceQuery, incidentID, compositionID))
}

// rowLock is the lock a mutation takes on its composition row (G-32). Update,
// retire and freeze change the row and take FOR UPDATE. Preview needs only
// the draft unchanged and a retirement kept out, so it takes FOR SHARE, and
// previews of one composition proceed together. A preview never asks for a
// stronger lock on the row later: its only other use of the row is the
// preview attempt's foreign key check, whose KEY SHARE the share lock covers.
type rowLock uint8

const (
	lockForUpdate rowLock = iota
	lockForShare
)

func lockResourceTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, compositionID uuid.UUID, lock rowLock) (resourceRecord, error) {
	if lock == lockForShare {
		return scanResource(tx.QueryRow(ctx, resourceQuery+`
 FOR SHARE`, incidentID, compositionID))
	}
	return scanResource(tx.QueryRow(ctx, resourceQuery+`
 FOR UPDATE`, incidentID, compositionID))
}

func releaseBoundVersions(ctx context.Context, q queryer, compositionID uuid.UUID) ([]int64, error) {
	rows, err := q.Query(ctx, `
SELECT DISTINCT composition_version
  FROM report_composition_release_bindings
 WHERE composition_id = $1
 ORDER BY composition_version ASC
`, compositionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanInt64Rows(rows)
}

// openCreateMutation starts a create. Its receipt is scoped by the route
// incident, whose visibility the route has already decided.
func openCreateMutation(ctx context.Context, tx pgx.Tx, key authn.RouteIdempotencyKey, requestHash []byte) (mutationResult, bool, error) {
	if err := authn.LockRouteIdempotencyTx(ctx, tx, key); err != nil {
		return mutationResult{}, false, err
	}
	return committedResult(ctx, tx, key, requestHash)
}

// openResourceMutation starts every mutation that addresses an existing
// composition: update, retire, freeze and preview. Their receipts are scoped
// by the composition, so the route incident must own it (REQ-RC-033) before
// any receipt is read; a committed result is then replayed only through the
// incident that owns its resource. Locks follow the order every mutation
// takes: the receipt key, then the resource row, in the mode lock names.
func openResourceMutation(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, compositionID uuid.UUID, lock rowLock, key authn.RouteIdempotencyKey, requestHash []byte) (resourceRecord, mutationResult, bool, error) {
	if err := authn.LockRouteIdempotencyTx(ctx, tx, key); err != nil {
		return resourceRecord{}, mutationResult{}, false, err
	}
	record, err := lockResourceTx(ctx, tx, incidentID, compositionID, lock)
	if err != nil {
		return resourceRecord{}, mutationResult{}, false, err
	}
	replay, ok, err := committedResult(ctx, tx, key, requestHash)
	return record, replay, ok, err
}

// committedResult returns the result a committed request under key recorded:
// an exact replay when the normalized request matches, and
// client_txn_conflict when it differs.
func committedResult(ctx context.Context, tx pgx.Tx, key authn.RouteIdempotencyKey, requestHash []byte) (mutationResult, bool, error) {
	existing, err := authn.GetRouteIdempotencyTx(ctx, tx, key)
	if errors.Is(err, authn.ErrNotFound) {
		return mutationResult{}, false, nil
	}
	if err != nil {
		return mutationResult{}, false, err
	}
	if !bytes.Equal(existing.RequestHash, requestHash) {
		return mutationResult{}, true, authn.ErrClientTxnConflict
	}
	// The receipt column is jsonb, which keeps neither member order nor
	// spacing. Decoding it and writing it through the route encoder gives the
	// bytes of the original response: views declare members in byte order.
	decoder := json.NewDecoder(bytes.NewReader(existing.ResponseJSON))
	decoder.UseNumber()
	var payload any
	if err := decoder.Decode(&payload); err != nil {
		return mutationResult{}, true, err
	}
	return mutationResult{payload: payload, status: existing.StatusCode}, true, nil
}

type scanner interface {
	Scan(dest ...any) error
}

// scanResource scans a resource row; columns after the resource's own go to
// trailing, in order.
// scanResource scans resourceColumns, then any trailing columns.
func scanResource(row scanner, trailing ...any) (resourceRecord, error) {
	return scanRecord(row, true, trailing)
}

// scanMetadata scans metadataColumns, then any trailing columns; the record
// holds no draft.
func scanMetadata(row scanner, trailing ...any) (resourceRecord, error) {
	return scanRecord(row, false, trailing)
}

func scanRecord(row scanner, draft bool, trailing []any) (resourceRecord, error) {
	var record resourceRecord
	var authored pgtype.Text
	var latest pgtype.Int8
	var retired pgtype.Timestamptz
	destinations := []any{
		&record.CompositionID,
		&record.IncidentID,
		&record.TemplateID,
		&record.TemplateVersion,
		&record.DraftVersion,
		&authored,
		&latest,
		&retired,
	}
	if draft {
		destinations = append(destinations, &record.Draft)
	}
	if err := row.Scan(append(destinations, trailing...)...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return resourceRecord{}, ErrNotFound
		}
		return resourceRecord{}, err
	}
	if authored.Valid {
		value := authored.String
		record.AuthoredAgainstSnapshotID = &value
	}
	if latest.Valid {
		value := latest.Int64
		record.LatestCompositionVersion = &value
	}
	if retired.Valid {
		value := retired.Time.UTC()
		record.RetiredAt = &value
	}
	return record, nil
}

func scanVersion(row scanner) (versionRecord, error) {
	var version versionRecord
	if err := row.Scan(
		&version.CompositionID,
		&version.CompositionVersion,
		&version.CompositionSHA256,
		&version.CanonicalComposition,
		&version.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return versionRecord{}, ErrNotFound
		}
		return versionRecord{}, err
	}
	version.CreatedAt = version.CreatedAt.UTC()
	return version, nil
}

func scanInt64Rows(rows pgx.Rows) ([]int64, error) {
	out := []int64{}
	for rows.Next() {
		var value int64
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, rows.Err()
}

func hashRequest(data []byte) []byte {
	sum := sha256.Sum256(data)
	out := make([]byte, len(sum))
	copy(out, sum[:])
	return out
}
