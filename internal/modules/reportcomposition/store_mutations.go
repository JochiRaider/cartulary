package reportcomposition

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
)

func (s *compositionStore) createDraft(ctx context.Context, incidentID uuid.UUID, actorUserID uuid.UUID, request createDraftRequest, now time.Time) (mutationResult, error) {
	requestHash := hashRequest(request.Normalized)
	key := authn.RouteIdempotencyKey{
		RouteKey:    routeKeyCreate,
		ActorUserID: actorUserID,
		ScopeKey:    incidentID.String(),
		ClientTxnID: request.ClientTxnID,
	}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return mutationResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if replay, ok, err := openCreateMutation(ctx, tx, key, requestHash); ok || err != nil {
		return replay, err
	}
	// Table 6-A2: an exact replay precedes fresh validation.
	draft, err := admitDraft(request.Arrays.DeckOps, request.Arrays.DiagramDecls, request.Arrays.AuthoredTexts)
	if err != nil {
		return mutationResult{}, err
	}
	row := tx.QueryRow(ctx, `
INSERT INTO report_compositions (
    incident_id, created_by_user_id, template_id, template_version,
    draft_version, authored_against_snapshot_id, canonical_draft_bytes, created_at, updated_at
)
VALUES ($1, $2, $3, $4, 1, $5, $6, $7, $7)
RETURNING `+resourceColumns, incidentID, actorUserID, request.TemplateID, request.TemplateVersion, request.AuthoredAgainstSnapshotID, []byte(draft), now.UTC())
	record, err := scanResource(row)
	if err != nil {
		return mutationResult{}, err
	}
	payload, err := newResourceView(record, nil)
	if err != nil {
		return mutationResult{}, err
	}
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, key, nil, requestHash, http.StatusCreated, payload); err != nil {
		return mutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return mutationResult{}, err
	}
	return mutationResult{payload: payload, status: http.StatusCreated}, nil
}

func (s *compositionStore) updateDraft(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID, actorUserID uuid.UUID, request updateDraftRequest, now time.Time) (mutationResult, error) {
	requestHash := hashRequest(request.Normalized)
	key := authn.RouteIdempotencyKey{
		RouteKey:    routeKeyUpdate,
		ActorUserID: actorUserID,
		ScopeKey:    compositionID.String(),
		ClientTxnID: request.ClientTxnID,
	}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return mutationResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	record, replay, ok, err := openResourceMutation(ctx, tx, incidentID, compositionID, lockForUpdate, key, requestHash)
	if ok || err != nil {
		return replay, err
	}
	if record.RetiredAt != nil {
		return mutationResult{}, errResourceRetired
	}
	if record.DraftVersion != request.BaseDraftVersion {
		return mutationResult{}, errDraftVersionConflict
	}
	authoredAgainst := record.AuthoredAgainstSnapshotID
	if request.AuthoredAgainstPresent {
		authoredAgainst = request.AuthoredAgainstSnapshotID
	}
	// The updated draft is validated whole: a supplied array replaces the
	// stored one, and the rest stay.
	var arrays [3]any
	arrays[0], arrays[1], arrays[2] = storedDraftArrays(record.Draft)
	for i, supplied := range [3][]any{request.Arrays.DeckOps, request.Arrays.DiagramDecls, request.Arrays.AuthoredTexts} {
		if supplied != nil {
			arrays[i] = supplied
		}
	}
	draft, err := admitDraft(arrays[0], arrays[1], arrays[2])
	if err != nil {
		return mutationResult{}, err
	}
	row := tx.QueryRow(ctx, `
UPDATE report_compositions
   SET draft_version = draft_version + 1,
       authored_against_snapshot_id = $3,
       canonical_draft_bytes = $4,
       updated_at = $5
 WHERE incident_id = $1
   AND composition_id = $2
RETURNING `+resourceColumns, incidentID, compositionID, authoredAgainst, []byte(draft), now.UTC())
	updated, err := scanResource(row)
	if err != nil {
		return mutationResult{}, err
	}
	bound, err := releaseBoundVersions(ctx, tx, compositionID)
	if err != nil {
		return mutationResult{}, err
	}
	payload, err := newResourceView(updated, bound)
	if err != nil {
		return mutationResult{}, err
	}
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, key, nil, requestHash, http.StatusOK, payload); err != nil {
		return mutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return mutationResult{}, err
	}
	return mutationResult{payload: payload, status: http.StatusOK}, nil
}

func (s *compositionStore) retireResource(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID, actorUserID uuid.UUID, request draftVersionRequest, now time.Time) (mutationResult, error) {
	requestHash := hashRequest(request.Normalized)
	key := authn.RouteIdempotencyKey{
		RouteKey:    routeKeyRetire,
		ActorUserID: actorUserID,
		ScopeKey:    compositionID.String(),
		ClientTxnID: request.ClientTxnID,
	}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return mutationResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	record, replay, ok, err := openResourceMutation(ctx, tx, incidentID, compositionID, lockForUpdate, key, requestHash)
	if ok || err != nil {
		return replay, err
	}
	if record.RetiredAt != nil {
		return mutationResult{}, errResourceRetired
	}
	if record.DraftVersion != request.BaseDraftVersion {
		return mutationResult{}, errDraftVersionConflict
	}
	bound, err := releaseBoundVersions(ctx, tx, compositionID)
	if err != nil {
		return mutationResult{}, err
	}
	if len(bound) > 0 {
		return mutationResult{}, errVersionBound
	}
	row := tx.QueryRow(ctx, `
UPDATE report_compositions
   SET retired_at = $3,
       updated_at = $3
 WHERE incident_id = $1
   AND composition_id = $2
RETURNING `+resourceColumns, incidentID, compositionID, now.UTC())
	retired, err := scanResource(row)
	if err != nil {
		return mutationResult{}, err
	}
	payload, err := newResourceView(retired, nil)
	if err != nil {
		return mutationResult{}, err
	}
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, key, nil, requestHash, http.StatusOK, payload); err != nil {
		return mutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return mutationResult{}, err
	}
	return mutationResult{payload: payload, status: http.StatusOK}, nil
}

func (s *compositionStore) freezeVersion(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID, actorUserID uuid.UUID, request draftVersionRequest, now time.Time) (mutationResult, error) {
	requestHash := hashRequest(request.Normalized)
	key := authn.RouteIdempotencyKey{
		RouteKey:    routeKeyFreeze,
		ActorUserID: actorUserID,
		ScopeKey:    compositionID.String(),
		ClientTxnID: request.ClientTxnID,
	}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return mutationResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	record, replay, ok, err := openResourceMutation(ctx, tx, incidentID, compositionID, lockForUpdate, key, requestHash)
	if ok || err != nil {
		return replay, err
	}
	if record.RetiredAt != nil {
		return mutationResult{}, errResourceRetired
	}
	if record.DraftVersion != request.BaseDraftVersion {
		return mutationResult{}, errDraftVersionConflict
	}
	versionNumber := int64(1)
	if record.LatestCompositionVersion != nil {
		versionNumber = *record.LatestCompositionVersion + 1
	}
	// The draft is read by the document reader every version reader uses,
	// and the version is encoded from what it read.
	canonicalBytes, digest, err := canonicalComposition(record, versionNumber)
	if err != nil {
		return mutationResult{}, unreadableSource(err)
	}
	row := tx.QueryRow(ctx, `
INSERT INTO report_composition_versions (
    composition_id, composition_version, composition_sha256, canonical_composition_bytes,
    created_by_user_id, created_at
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING `+versionColumns, compositionID, versionNumber, digest, []byte(canonicalBytes), actorUserID, now.UTC())
	version, err := scanVersion(row)
	if err != nil {
		return mutationResult{}, err
	}
	if err := verifyPersistedVersion(version, canonicalBytes, digest); err != nil {
		return mutationResult{}, err
	}
	if _, err := tx.Exec(ctx, `
UPDATE report_compositions
   SET latest_composition_version = $3,
       updated_at = $4
 WHERE incident_id = $1
   AND composition_id = $2
`, incidentID, compositionID, versionNumber, now.UTC()); err != nil {
		return mutationResult{}, err
	}
	// No release can bind a version before it exists.
	payload := newVersionView(version, false)
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, key, nil, requestHash, http.StatusCreated, payload); err != nil {
		return mutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return mutationResult{}, err
	}
	return mutationResult{payload: payload, status: http.StatusCreated}, nil
}

// admitDraft encodes a draft's arrays as the draft a create or update would
// store and admits it. REQ-RC-034b bounds that document before any other
// validation of it, so the bound is measured first, on the arrays as the
// request left them after their Table 6-G1 bounds and §9's NFC rewrite. Items
// have no defaults to materialize (REQ-RC-019b), so the bytes measured are
// the bytes stored. A draft with findings is then refused with its summary.
func admitDraft(deckOps, diagramDecls, authoredTexts any) (json.RawMessage, error) {
	draft, err := canonicalJSON(map[string]any{"deck_ops": deckOps, "diagram_decls": diagramDecls, "authored_texts": authoredTexts})
	if err != nil {
		return nil, err
	}
	if len(draft) > maxDraftBytes {
		return nil, limitRejection("draft", maxDraftBytes)
	}
	if _, findings := decodeDocument(deckOps, diagramDecls, authoredTexts); len(findings) > 0 {
		return nil, refusedDraft(findings)
	}
	return draft, nil
}

// verifyPersistedVersion is REQ-RC-042's check of a version inside the
// transaction that creates it. The version is acknowledged only when storage
// returned exactly the bytes and digest freeze computed, and REQ-RC-041
// recomputed from the persisted bytes reproduces that digest. A mismatch
// rolls back the version, the resource's latest version and the receipt.
func verifyPersistedVersion(persisted versionRecord, computed json.RawMessage, digest string) error {
	recomputed, err := compositionDigest(persisted.CanonicalComposition)
	if err != nil || recomputed != digest || persisted.CompositionSHA256 != digest || !bytes.Equal(persisted.CanonicalComposition, computed) {
		return reject(classConflict, CodeDigestMismatch)
	}
	return nil
}
