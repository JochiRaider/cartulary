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
	db         dbport.DB
	intents    ResourceIntentAppender
	exportJobs exportJobAdmission
}

func newCompositionStore(db dbport.DB, intents ResourceIntentAppender, exportJobs exportJobAdmission) *compositionStore {
	return &compositionStore{db: db, intents: intents, exportJobs: exportJobs}
}

// metadataColumns are the report_compositions columns of a resource without
// its document bytes, in scanMetadata's order; resourceColumns add the
// bytes, in scanResource's order.
const (
	metadataColumns = `composition_id, incident_id, title, draft_version, updated_by_user_id,
       created_at, updated_at, retired_at, document_sha256`
	resourceColumns = metadataColumns + `, document_bytes`
)

// lockResourceTx locks the deck a save or retire addresses (G-32). Its
// incident must be the route incident (REQ-RC-033).
func lockResourceTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, compositionID uuid.UUID) (resourceRecord, error) {
	return scanResource(tx.QueryRow(ctx, `
SELECT `+resourceColumns+`
  FROM report_compositions
 WHERE incident_id = $1
   AND composition_id = $2
 FOR UPDATE`, incidentID, compositionID))
}

// mutation is one mutating request of Table 6-A2: the receipt it is keyed
// by, the deck it addresses, and the step that performs it.
type mutation struct {
	routeKey    string
	clientTxnID string
	normalized  []byte
	// addressed is the deck a mutation addresses; nil for a create, whose
	// receipt the route incident scopes.
	addressed *addressedResource
	// export, when set, is the export of the addressed deck the mutation
	// deletes. The receipt then names both, so a replay through another deck
	// finds nothing (REQ-RC-033).
	export *uuid.UUID
	step   mutationStep
}

// addressedResource is the deck a mutation addresses, which is locked. With
// a baseDraftVersion it must also be active and at that version; a mutation
// of the deck's exports alone gives none.
type addressedResource struct {
	compositionID    uuid.UUID
	baseDraftVersion *int64
}

// freshMutation is what a step is given: the runner's transaction and the
// locked record (the zero record for a create).
type freshMutation struct {
	tx     pgx.Tx
	record resourceRecord
}

// mutationStep performs a fresh mutation and returns its response, which
// the runner records as the receipt.
type mutationStep func(ctx context.Context, fresh freshMutation) (mutationResult, error)

// mutate runs a mutation in one transaction, in Table 6-A2's order. It locks
// the receipt key, then the addressed deck; a deck's receipts are scoped by
// the deck, so the route incident must own it (REQ-RC-033) before any
// receipt is read, and a committed result is replayed only through the
// incident that owns its deck. It answers a committed request with its
// replay, or client_txn_conflict when the request differs; refuses a retired
// deck and a stale base_draft_version; and only then runs the step, records
// its response as the receipt and commits. A step runs only for a fresh
// request, so a replay announces nothing.
func (s *compositionStore) mutate(ctx context.Context, incidentID uuid.UUID, actorUserID uuid.UUID, m mutation) (mutationResult, error) {
	requestHash := sha256Sum(m.normalized)
	scope := incidentID.String()
	if m.addressed != nil {
		scope = m.addressed.compositionID.String()
		if m.export != nil {
			scope += "/" + m.export.String()
		}
	}
	key := authn.RouteIdempotencyKey{
		RouteKey:    m.routeKey,
		ActorUserID: actorUserID,
		ScopeKey:    scope,
		ClientTxnID: m.clientTxnID,
	}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return mutationResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	fresh := freshMutation{tx: tx}
	if err := authn.LockRouteIdempotencyTx(ctx, tx, key); err != nil {
		return mutationResult{}, err
	}
	if m.addressed != nil {
		if fresh.record, err = lockResourceTx(ctx, tx, incidentID, m.addressed.compositionID); err != nil {
			return mutationResult{}, err
		}
	}
	if replay, ok, err := committedResult(ctx, tx, key, requestHash); ok || err != nil {
		return replay, err
	}
	if m.addressed != nil && m.addressed.baseDraftVersion != nil {
		if fresh.record.RetiredAt != nil {
			return mutationResult{}, errResourceRetired
		}
		if fresh.record.DraftVersion != *m.addressed.baseDraftVersion {
			return mutationResult{}, draftVersionConflict(fresh.record.DraftVersion)
		}
	}
	result, err := m.step(ctx, fresh)
	if err != nil {
		return mutationResult{}, err
	}
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, key, nil, requestHash, result.status, result.payload); err != nil {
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

// scanResource scans resourceColumns.
func scanResource(row scanner) (resourceRecord, error) {
	return scanRecord(row, true)
}

// scanMetadata scans metadataColumns; the record holds no document bytes.
func scanMetadata(row scanner) (resourceRecord, error) {
	return scanRecord(row, false)
}

func scanRecord(row scanner, document bool) (resourceRecord, error) {
	var record resourceRecord
	var retired pgtype.Timestamptz
	destinations := []any{
		&record.CompositionID,
		&record.IncidentID,
		&record.Title,
		&record.DraftVersion,
		&record.UpdatedByUserID,
		&record.CreatedAt,
		&record.UpdatedAt,
		&retired,
		&record.Document.sha256,
	}
	if document {
		destinations = append(destinations, &record.Document.canonical)
	}
	if err := row.Scan(destinations...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return resourceRecord{}, ErrNotFound
		}
		return resourceRecord{}, err
	}
	record.CreatedAt = record.CreatedAt.UTC()
	record.UpdatedAt = record.UpdatedAt.UTC()
	if retired.Valid {
		value := retired.Time.UTC()
		record.RetiredAt = &value
	}
	return record, nil
}
