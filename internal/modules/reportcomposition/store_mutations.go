package reportcomposition

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"

	reportingjson "github.com/JochiRaider/cartulary/internal/modules/reporting/canonicaljson"
)

func (s *compositionStore) createDraft(ctx context.Context, incidentID uuid.UUID, actorUserID uuid.UUID, request createDraftRequest, now time.Time) (mutationResult, error) {
	return s.mutate(ctx, incidentID, actorUserID, mutation{
		routeKey: routeKeyCreate, clientTxnID: request.ClientTxnID, normalized: request.Normalized,
		step: func(ctx context.Context, fresh freshMutation) (mutationResult, error) {
			draft, err := admitDraft(request.Arrays.DeckOps, request.Arrays.DiagramDecls, request.Arrays.AuthoredTexts)
			if err != nil {
				return mutationResult{}, err
			}
			created, err := scanResource(fresh.tx.QueryRow(ctx, `
INSERT INTO report_compositions (
    incident_id, created_by_user_id, template_id, template_version,
    draft_version, authored_against_snapshot_id, canonical_draft_bytes, created_at, updated_at
)
VALUES ($1, $2, $3, $4, 1, $5, $6, $7, $7)
RETURNING `+resourceColumns, incidentID, actorUserID, request.TemplateID, request.TemplateVersion, request.AuthoredAgainstSnapshotID, []byte(draft), now.UTC()))
			if err != nil {
				return mutationResult{}, err
			}
			return resourceResult(created, nil, http.StatusCreated)
		},
	})
}

func (s *compositionStore) updateDraft(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID, actorUserID uuid.UUID, request updateDraftRequest, now time.Time) (mutationResult, error) {
	return s.mutate(ctx, incidentID, actorUserID, mutation{
		routeKey: routeKeyUpdate, clientTxnID: request.ClientTxnID, normalized: request.Normalized,
		addressed: &addressedResource{compositionID: compositionID, lock: lockForUpdate, baseDraftVersion: &request.BaseDraftVersion},
		step: func(ctx context.Context, fresh freshMutation) (mutationResult, error) {
			authoredAgainst := fresh.record.AuthoredAgainstSnapshotID
			if request.AuthoredAgainstPresent {
				authoredAgainst = request.AuthoredAgainstSnapshotID
			}
			// The updated draft is validated whole: a supplied array replaces
			// the stored one, and the rest stay.
			var arrays [3]any
			arrays[0], arrays[1], arrays[2] = storedDraftArrays(fresh.record.Draft)
			for i, supplied := range [3][]any{request.Arrays.DeckOps, request.Arrays.DiagramDecls, request.Arrays.AuthoredTexts} {
				if supplied != nil {
					arrays[i] = supplied
				}
			}
			draft, err := admitDraft(arrays[0], arrays[1], arrays[2])
			if err != nil {
				return mutationResult{}, err
			}
			updated, err := scanResource(fresh.tx.QueryRow(ctx, `
UPDATE report_compositions
   SET draft_version = draft_version + 1,
       authored_against_snapshot_id = $3,
       canonical_draft_bytes = $4,
       updated_at = $5
 WHERE incident_id = $1
   AND composition_id = $2
RETURNING `+resourceColumns, incidentID, compositionID, authoredAgainst, []byte(draft), now.UTC()))
			if err != nil {
				return mutationResult{}, err
			}
			return boundResourceResult(ctx, fresh, updated)
		},
	})
}

// retireResource ends a composition's authoring and nothing else
// (REQ-RC-027): a release binding of one of its versions neither prevents
// retirement nor is changed by it.
func (s *compositionStore) retireResource(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID, actorUserID uuid.UUID, request draftVersionRequest, now time.Time) (mutationResult, error) {
	return s.mutate(ctx, incidentID, actorUserID, mutation{
		routeKey: routeKeyRetire, clientTxnID: request.ClientTxnID, normalized: request.Normalized,
		addressed: &addressedResource{compositionID: compositionID, lock: lockForUpdate, baseDraftVersion: &request.BaseDraftVersion},
		step: func(ctx context.Context, fresh freshMutation) (mutationResult, error) {
			retired, err := scanResource(fresh.tx.QueryRow(ctx, `
UPDATE report_compositions
   SET retired_at = $3,
       updated_at = $3
 WHERE incident_id = $1
   AND composition_id = $2
RETURNING `+resourceColumns, incidentID, compositionID, now.UTC()))
			if err != nil {
				return mutationResult{}, err
			}
			return boundResourceResult(ctx, fresh, retired)
		},
	})
}

func (s *compositionStore) freezeVersion(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID, actorUserID uuid.UUID, request draftVersionRequest, now time.Time) (mutationResult, error) {
	return s.mutate(ctx, incidentID, actorUserID, mutation{
		routeKey: routeKeyFreeze, clientTxnID: request.ClientTxnID, normalized: request.Normalized,
		addressed: &addressedResource{compositionID: compositionID, lock: lockForUpdate, baseDraftVersion: &request.BaseDraftVersion},
		step: func(ctx context.Context, fresh freshMutation) (mutationResult, error) {
			versionNumber := int64(1)
			if fresh.record.LatestCompositionVersion != nil {
				versionNumber = *fresh.record.LatestCompositionVersion + 1
			}
			// The draft is read by the document reader every version reader
			// uses, and the version is encoded from what it read.
			canonicalBytes, digest, err := canonicalComposition(fresh.record, versionNumber)
			if err != nil {
				return mutationResult{}, unreadableSource(err)
			}
			version, err := scanVersion(fresh.tx.QueryRow(ctx, `
INSERT INTO report_composition_versions (
    composition_id, composition_version, composition_sha256, canonical_composition_bytes,
    created_by_user_id, created_at
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING `+versionColumns, compositionID, versionNumber, digest, []byte(canonicalBytes), actorUserID, now.UTC()))
			if err != nil {
				return mutationResult{}, err
			}
			if err := verifyPersistedVersion(version, canonicalBytes, digest); err != nil {
				return mutationResult{}, err
			}
			if _, err := fresh.tx.Exec(ctx, `
UPDATE report_compositions
   SET latest_composition_version = $3,
       updated_at = $4
 WHERE incident_id = $1
   AND composition_id = $2
`, incidentID, compositionID, versionNumber, now.UTC()); err != nil {
				return mutationResult{}, err
			}
			// No release can bind a version before it exists.
			return mutationResult{payload: newVersionView(version, false), status: http.StatusCreated}, nil
		},
	})
}

// boundResourceResult is the 200 response of an update or a retirement: the
// resource view with the versions releases bind at this point.
func boundResourceResult(ctx context.Context, fresh freshMutation, record resourceRecord) (mutationResult, error) {
	bound, err := releaseBoundVersions(ctx, fresh.tx, record.CompositionID)
	if err != nil {
		return mutationResult{}, err
	}
	return resourceResult(record, bound, http.StatusOK)
}

func resourceResult(record resourceRecord, bound []int64, status int) (mutationResult, error) {
	payload, err := newResourceView(record, bound)
	if err != nil {
		return mutationResult{}, err
	}
	return mutationResult{payload: payload, status: status}, nil
}

// admitDraft encodes a draft's arrays as the draft a create or update would
// store and admits it. REQ-RC-034b bounds that document before any other
// validation of it, so the bound is measured first, on the arrays as the
// request left them after their Table 6-G1 bounds and §9's NFC rewrite. Items
// have no defaults to materialize (REQ-RC-019b), so the bytes measured are
// the bytes stored. A draft with findings is then refused with its summary.
// The arrays are decoded values, a request's admitted ones or the stored
// draft's, which Reporting's encoder takes directly.
func admitDraft(deckOps, diagramDecls, authoredTexts any) (json.RawMessage, error) {
	draft, err := reportingjson.Encode(map[string]any{"deck_ops": deckOps, "diagram_decls": diagramDecls, "authored_texts": authoredTexts})
	if err != nil {
		return nil, err
	}
	// No single member holds the excess, so the refusal names no field.
	if len(draft) > maxDraftBytes {
		return nil, limitRejection("", maxDraftBytes)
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
