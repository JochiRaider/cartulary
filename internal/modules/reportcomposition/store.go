package reportcomposition

import (
	"bytes"
	"context"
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

// mutation is one mutating request of Table 6-A2: the receipt it is keyed
// by, the composition it addresses, and the step that performs it.
type mutation struct {
	routeKey    string
	clientTxnID string
	normalized  []byte
	// addressed is the composition an update, retire, freeze or preview
	// addresses; nil for a create, whose receipt the route incident scopes.
	addressed *addressedResource
	step      mutationStep
}

// addressedResource is the composition a mutation addresses. It is locked
// in mode lock, must not be retired and, when baseDraftVersion is set, must
// be at that draft version.
type addressedResource struct {
	compositionID    uuid.UUID
	lock             rowLock
	baseDraftVersion *int64
}

// freshMutation is what a step is given: the runner's transaction, the
// locked record (the zero record for a create) and the receipt key.
type freshMutation struct {
	tx     pgx.Tx
	record resourceRecord
	key    authn.RouteIdempotencyKey
}

// mutationStep performs a fresh mutation and returns its response, which
// the runner records as the receipt.
type mutationStep func(ctx context.Context, fresh freshMutation) (mutationResult, error)

// mutate runs a mutation in one transaction, in Table 6-A2's order. It locks
// the receipt key, then the addressed resource; a composition's receipts are
// scoped by the composition, so the route incident must own it (REQ-RC-033)
// before any receipt is read, and a committed result is replayed only
// through the incident that owns its resource. It answers a committed
// request with its replay, or client_txn_conflict when the request differs;
// refuses a retired resource and a stale base_draft_version; and only then
// runs the step, records its response as the receipt and commits. A step runs
// only for a fresh request.
func (s *compositionStore) mutate(ctx context.Context, incidentID uuid.UUID, actorUserID uuid.UUID, m mutation) (mutationResult, error) {
	requestHash := sha256Sum(m.normalized)
	scope := incidentID
	if m.addressed != nil {
		scope = m.addressed.compositionID
	}
	fresh := freshMutation{key: authn.RouteIdempotencyKey{
		RouteKey:    m.routeKey,
		ActorUserID: actorUserID,
		ScopeKey:    scope.String(),
		ClientTxnID: m.clientTxnID,
	}}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return mutationResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	fresh.tx = tx
	if err := authn.LockRouteIdempotencyTx(ctx, tx, fresh.key); err != nil {
		return mutationResult{}, err
	}
	if m.addressed != nil {
		if fresh.record, err = lockResourceTx(ctx, tx, incidentID, m.addressed.compositionID, m.addressed.lock); err != nil {
			return mutationResult{}, err
		}
	}
	if replay, ok, err := committedResult(ctx, tx, fresh.key, requestHash); ok || err != nil {
		return replay, err
	}
	if m.addressed != nil {
		if fresh.record.RetiredAt != nil {
			return mutationResult{}, errResourceRetired
		}
		if base := m.addressed.baseDraftVersion; base != nil && fresh.record.DraftVersion != *base {
			return mutationResult{}, errDraftVersionConflict
		}
	}
	result, err := m.step(ctx, fresh)
	if err != nil {
		return mutationResult{}, err
	}
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, fresh.key, nil, requestHash, result.status, result.payload); err != nil {
		return mutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return mutationResult{}, err
	}
	return result, nil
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

// scanResource scans resourceColumns, then any trailing columns, in order.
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
