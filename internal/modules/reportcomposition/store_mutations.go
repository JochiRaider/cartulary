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
		RouteKey:    "report_compositions.create",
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
	row := tx.QueryRow(ctx, `
INSERT INTO report_compositions (
    incident_id, created_by_user_id, template_id, template_version,
    draft_version, authored_against_snapshot_id, deck_ops, diagram_decls, authored_texts, created_at, updated_at
)
VALUES ($1, $2, $3, $4, 1, $5, $6, $7, $8, $9, $9)
RETURNING composition_id, incident_id, created_by_user_id, template_id, template_version,
          draft_version, authored_against_snapshot_id, deck_ops, diagram_decls, authored_texts,
          latest_composition_version, retired_at, created_at, updated_at
`, incidentID, actorUserID, request.TemplateID, request.TemplateVersion, request.AuthoredAgainstSnapshotID, []byte(request.DeckOps), []byte(request.DiagramDecls), []byte(request.AuthoredTexts), now.UTC())
	record, err := scanResource(row)
	if err != nil {
		return mutationResult{}, err
	}
	payload := newResourceView(record, nil)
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
		RouteKey:    "report_compositions.update",
		ActorUserID: actorUserID,
		ScopeKey:    compositionID.String(),
		ClientTxnID: request.ClientTxnID,
	}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return mutationResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	record, replay, ok, err := openResourceMutation(ctx, tx, incidentID, compositionID, key, requestHash)
	if ok || err != nil {
		return replay, err
	}
	if record.RetiredAt != nil {
		return mutationResult{}, errResourceRetired
	}
	if record.DraftVersion != request.BaseDraftVersion {
		return mutationResult{}, errDraftVersionConflict
	}
	next := record
	if request.AuthoredAgainstPresent {
		next.AuthoredAgainstSnapshotID = request.AuthoredAgainstSnapshotID
	}
	if request.DeckOps != nil {
		next.DeckOps = cloneRaw(*request.DeckOps)
	}
	if request.DiagramDecls != nil {
		next.DiagramDecls = cloneRaw(*request.DiagramDecls)
	}
	if request.AuthoredTexts != nil {
		next.AuthoredTexts = cloneRaw(*request.AuthoredTexts)
	}
	if summary := validateDraft(next.DeckOps, next.DiagramDecls, next.AuthoredTexts); !summary.Valid {
		return mutationResult{}, &validationStoreError{Status: http.StatusBadRequest, Code: "invalid_request", Summary: &summary}
	}
	row := tx.QueryRow(ctx, `
UPDATE report_compositions
   SET draft_version = draft_version + 1,
       authored_against_snapshot_id = $3,
       deck_ops = $4,
       diagram_decls = $5,
       authored_texts = $6,
       updated_at = $7
 WHERE incident_id = $1
   AND composition_id = $2
RETURNING composition_id, incident_id, created_by_user_id, template_id, template_version,
          draft_version, authored_against_snapshot_id, deck_ops, diagram_decls, authored_texts,
          latest_composition_version, retired_at, created_at, updated_at
`, incidentID, compositionID, next.AuthoredAgainstSnapshotID, []byte(next.DeckOps), []byte(next.DiagramDecls), []byte(next.AuthoredTexts), now.UTC())
	updated, err := scanResource(row)
	if err != nil {
		return mutationResult{}, err
	}
	bound, err := releaseBoundVersions(ctx, tx, compositionID)
	if err != nil {
		return mutationResult{}, err
	}
	payload := newResourceView(updated, bound)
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
		RouteKey:    "report_compositions.retire",
		ActorUserID: actorUserID,
		ScopeKey:    compositionID.String(),
		ClientTxnID: request.ClientTxnID,
	}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return mutationResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	record, replay, ok, err := openResourceMutation(ctx, tx, incidentID, compositionID, key, requestHash)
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
RETURNING composition_id, incident_id, created_by_user_id, template_id, template_version,
          draft_version, authored_against_snapshot_id, deck_ops, diagram_decls, authored_texts,
          latest_composition_version, retired_at, created_at, updated_at
`, incidentID, compositionID, now.UTC())
	retired, err := scanResource(row)
	if err != nil {
		return mutationResult{}, err
	}
	payload := newResourceView(retired, nil)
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
		RouteKey:    "report_compositions.freeze",
		ActorUserID: actorUserID,
		ScopeKey:    compositionID.String(),
		ClientTxnID: request.ClientTxnID,
	}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return mutationResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	record, replay, ok, err := openResourceMutation(ctx, tx, incidentID, compositionID, key, requestHash)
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
	// Acknowledge only bytes the version readers accept: the draft is
	// validated as the document it becomes, bound to this resource, version
	// and digest.
	canonicalBytes, digest, err := canonicalComposition(record, versionNumber)
	if err == nil {
		_, err = decodeBoundRenderSource(canonicalBytes, versionSourceBinding(record, versionNumber, digest))
	}
	if err != nil {
		return mutationResult{}, unreadableSourceError(err)
	}
	row := tx.QueryRow(ctx, `
INSERT INTO report_composition_versions (
    composition_id, composition_version, composition_sha256, canonical_composition_bytes,
    created_by_user_id, created_at
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING composition_id, composition_version, composition_sha256, canonical_composition_bytes, created_by_user_id, created_at,
          EXISTS (
              SELECT 1
                FROM report_composition_release_bindings b
               WHERE b.composition_id = report_composition_versions.composition_id
                 AND b.composition_version = report_composition_versions.composition_version
                 AND b.composition_sha256 = report_composition_versions.composition_sha256
          ) AS release_bound
`, compositionID, versionNumber, digest, []byte(canonicalBytes), actorUserID, now.UTC())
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
	payload := newVersionView(version)
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, key, nil, requestHash, http.StatusCreated, payload); err != nil {
		return mutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return mutationResult{}, err
	}
	return mutationResult{payload: payload, status: http.StatusCreated}, nil
}

// verifyPersistedVersion is REQ-RC-042's check of a version inside the
// transaction that creates it. The version is acknowledged only when storage
// returned exactly the bytes and digest freeze computed, and REQ-RC-041
// recomputed from the persisted bytes reproduces that digest. A mismatch
// rolls back the version, the resource's latest version and the receipt.
func verifyPersistedVersion(persisted versionRecord, computed json.RawMessage, digest string) error {
	recomputed, err := compositionDigest(persisted.CanonicalComposition)
	if err != nil || recomputed != digest || persisted.CompositionSHA256 != digest || !bytes.Equal(persisted.CanonicalComposition, computed) {
		return &validationStoreError{Status: http.StatusConflict, Code: "conflict", ValidationCode: CodeDigestMismatch}
	}
	return nil
}
