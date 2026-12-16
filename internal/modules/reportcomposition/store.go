package reportcomposition

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

var (
	ErrNotFound             = errors.New("reportcomposition: not found")
	errDraftVersionConflict = errors.New("reportcomposition: draft version conflict")
	errResourceRetired      = errors.New("reportcomposition: resource retired")
	errVersionBound         = errors.New("reportcomposition: version bound")
	errVersionNotFound      = errors.New("reportcomposition: version not found")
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

func selectResource(ctx context.Context, q queryer, incidentID uuid.UUID, compositionID uuid.UUID) (resourceRecord, error) {
	row := q.QueryRow(ctx, `
SELECT composition_id, incident_id, created_by_user_id, template_id, template_version,
       draft_version, authored_against_snapshot_id, deck_ops, diagram_decls, authored_texts,
       latest_composition_version, retired_at, created_at, updated_at
  FROM report_compositions
 WHERE incident_id = $1
   AND composition_id = $2
`, incidentID, compositionID)
	return scanResource(row)
}

func getResourceForUpdateTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, compositionID uuid.UUID) (resourceRecord, error) {
	row := tx.QueryRow(ctx, `
SELECT composition_id, incident_id, created_by_user_id, template_id, template_version,
       draft_version, authored_against_snapshot_id, deck_ops, diagram_decls, authored_texts,
       latest_composition_version, retired_at, created_at, updated_at
  FROM report_compositions
 WHERE incident_id = $1
   AND composition_id = $2
 FOR UPDATE
`, incidentID, compositionID)
	return scanResource(row)
}

func getVersionTx(ctx context.Context, tx pgx.Tx, compositionID uuid.UUID, compositionVersion int64) (versionRecord, error) {
	row := tx.QueryRow(ctx, versionSelectSQL()+`
 WHERE v.composition_id = $1
   AND v.composition_version = $2
`, compositionID, compositionVersion)
	return scanVersion(row)
}

func versionSelectSQL() string {
	return `
SELECT v.composition_id, v.composition_version, v.composition_sha256, v.canonical_composition_bytes,
       v.created_by_user_id, v.created_at,
       EXISTS (
           SELECT 1
             FROM report_composition_release_bindings b
            WHERE b.composition_id = v.composition_id
              AND b.composition_version = v.composition_version
              AND b.composition_sha256 = v.composition_sha256
       ) AS release_bound
  FROM report_composition_versions v`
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
// takes: the receipt key, then the resource row.
func openResourceMutation(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, compositionID uuid.UUID, key authn.RouteIdempotencyKey, requestHash []byte) (resourceRecord, mutationResult, bool, error) {
	if err := authn.LockRouteIdempotencyTx(ctx, tx, key); err != nil {
		return resourceRecord{}, mutationResult{}, false, err
	}
	record, err := getResourceForUpdateTx(ctx, tx, incidentID, compositionID)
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
	return mutationResult{payload: payload, status: existing.StatusCode, replayed: true}, true, nil
}

type validationStoreError struct {
	Status         int
	Code           string
	ValidationCode ValidationCode
	Summary        *validationSummary
}

// unreadableSourceError refuses a freeze or preview whose stored draft or
// version its readers would reject. The request is well formed; the state it
// selects is not, so the route answers 409 with the source's first
// validation code, as REQ-RC-042 does for a version storage altered, and
// commits nothing. The document builders are pure, so any other error they
// return comes from the stored content and is a schema defect.
func unreadableSourceError(err error) error {
	code := CodeSchemaInvalid
	var invalid *RenderSourceError
	if errors.As(err, &invalid) {
		code = invalid.Code
	}
	return &validationStoreError{Status: http.StatusConflict, Code: "conflict", ValidationCode: code}
}

func (e *validationStoreError) Error() string {
	if e.ValidationCode != codeNone {
		return e.ValidationCode.String()
	}
	return "composition validation failed"
}

type scanner interface {
	Scan(dest ...any) error
}

// scanResource scans a resource row; columns after the resource's own go to
// trailing, in order.
func scanResource(row scanner, trailing ...any) (resourceRecord, error) {
	var record resourceRecord
	var authored pgtype.Text
	var latest pgtype.Int8
	var retired pgtype.Timestamptz
	if err := row.Scan(append([]any{
		&record.CompositionID,
		&record.IncidentID,
		&record.CreatedByUserID,
		&record.TemplateID,
		&record.TemplateVersion,
		&record.DraftVersion,
		&authored,
		&record.DeckOps,
		&record.DiagramDecls,
		&record.AuthoredTexts,
		&latest,
		&retired,
		&record.CreatedAt,
		&record.UpdatedAt,
	}, trailing...)...); err != nil {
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
	record.CreatedAt = record.CreatedAt.UTC()
	record.UpdatedAt = record.UpdatedAt.UTC()
	return record, nil
}

func scanVersion(row scanner) (versionRecord, error) {
	var version versionRecord
	if err := row.Scan(
		&version.CompositionID,
		&version.CompositionVersion,
		&version.CompositionSHA256,
		&version.CanonicalComposition,
		&version.CreatedByUserID,
		&version.CreatedAt,
		&version.ReleaseBound,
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
