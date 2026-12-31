package reportcomposition

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// createDeck stores a new deck with its title and document (Table 6-A1).
func (s *compositionStore) createDeck(ctx context.Context, incidentID uuid.UUID, actorUserID uuid.UUID, request createRequest, now time.Time) (mutationResult, error) {
	return s.mutate(ctx, incidentID, actorUserID, mutation{
		routeKey: routeKeyCreate, clientTxnID: request.ClientTxnID, normalized: request.Normalized,
		step: func(ctx context.Context, fresh freshMutation) (mutationResult, error) {
			created, err := scanWritten(fresh.tx.QueryRow(ctx, `
INSERT INTO report_compositions (
    incident_id, created_by_user_id, updated_by_user_id, title, draft_version,
    document_bytes, document_sha256, created_at, updated_at
)
VALUES ($1, $2, $2, $3, 1, $4, $5, $6, $6)
RETURNING `+resourceColumns, incidentID, actorUserID, request.Title, request.Document.canonical, request.Document.sha256, now))
			if err != nil {
				return mutationResult{}, err
			}
			if err := verifyStoredDocument(created, request.Document); err != nil {
				return mutationResult{}, err
			}
			return s.announced(ctx, fresh, created, deckCreated, http.StatusCreated)
		},
	})
}

// saveDeck replaces the title, the document or both of an active deck at
// the request's base_draft_version, and adds one to its draft_version
// (Table 6-A1). A member the save leaves out keeps its stored value.
func (s *compositionStore) saveDeck(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID, actorUserID uuid.UUID, request saveRequest, now time.Time) (mutationResult, error) {
	return s.mutate(ctx, incidentID, actorUserID, mutation{
		routeKey: routeKeyUpdate, clientTxnID: request.ClientTxnID, normalized: request.Normalized,
		addressed: &addressedResource{compositionID: compositionID, baseDraftVersion: &request.BaseDraftVersion},
		step: func(ctx context.Context, fresh freshMutation) (mutationResult, error) {
			// A title-only save sends no document, so the stored bytes are
			// kept as they are rather than written again.
			document := fresh.record.Document
			var documentBytes []byte
			var documentSHA256 *string
			if request.Document != nil {
				document = *request.Document
				documentBytes, documentSHA256 = document.canonical, &document.sha256
			}
			saved, err := scanWritten(fresh.tx.QueryRow(ctx, `
UPDATE report_compositions
   SET draft_version = draft_version + 1,
       title = COALESCE($3, title),
       document_bytes = COALESCE($4, document_bytes),
       document_sha256 = COALESCE($5, document_sha256),
       updated_by_user_id = $6,
       updated_at = $7
 WHERE incident_id = $1
   AND composition_id = $2
RETURNING `+resourceColumns, incidentID, compositionID, request.Title, documentBytes, documentSHA256, actorUserID, now))
			if err != nil {
				return mutationResult{}, err
			}
			if err := verifyStoredDocument(saved, document); err != nil {
				return mutationResult{}, err
			}
			change := deckSaved
			if request.titleOnly() {
				change = deckRenamed
			}
			return s.announced(ctx, fresh, saved, change, http.StatusOK)
		},
	})
}

// retireDeck ends an active deck's editing (REQ-RC-027). Its retired_at is
// the route time and never changes afterwards (REQ-RC-027a).
func (s *compositionStore) retireDeck(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID, actorUserID uuid.UUID, request retireRequest, now time.Time) (mutationResult, error) {
	return s.mutate(ctx, incidentID, actorUserID, mutation{
		routeKey: routeKeyRetire, clientTxnID: request.ClientTxnID, normalized: request.Normalized,
		addressed: &addressedResource{compositionID: compositionID, baseDraftVersion: &request.BaseDraftVersion},
		step: func(ctx context.Context, fresh freshMutation) (mutationResult, error) {
			retired, err := scanResource(fresh.tx.QueryRow(ctx, `
UPDATE report_compositions
   SET retired_at = $3,
       updated_by_user_id = $4,
       updated_at = $3
 WHERE incident_id = $1
   AND composition_id = $2
RETURNING `+resourceColumns, incidentID, compositionID, now, actorUserID))
			if err != nil {
				return mutationResult{}, err
			}
			return s.announced(ctx, fresh, retired, deckRetired, http.StatusOK)
		},
	})
}

// announced appends the change's event in the mutation's transaction and
// returns the resource view as the mutation's response.
func (s *compositionStore) announced(ctx context.Context, fresh freshMutation, record resourceRecord, change deckChange, status int) (mutationResult, error) {
	if err := announceTx(ctx, fresh.tx, s.intents, record, change); err != nil {
		return mutationResult{}, err
	}
	view, err := newResourceView(record)
	if err != nil {
		return mutationResult{}, err
	}
	return mutationResult{payload: view, status: status}, nil
}

// documentDigestConstraint is storage's own check that a deck's digest is the
// digest of its stored bytes.
const documentDigestConstraint = "report_compositions_document_digest_ck"

// scanWritten scans the deck a create or a save wrote. Storage refuses a
// write whose bytes and digest disagree, which is REQ-RC-042's mismatch.
func scanWritten(row scanner) (resourceRecord, error) {
	written, err := scanResource(row)
	var refused *pgconn.PgError
	if errors.As(err, &refused) && refused.Code == "23514" && refused.ConstraintName == documentDigestConstraint {
		return resourceRecord{}, errDigestMismatch
	}
	return written, err
}

// verifyStoredDocument is REQ-RC-042's check inside the transaction that
// stores a document. The document is acknowledged only when storage returned
// exactly the canonical bytes and digest the request computed, and the
// digest recomputed from the returned bytes is that digest. A mismatch rolls
// back the change, its event and its receipt.
func verifyStoredDocument(stored resourceRecord, computed storedDocument) error {
	if !bytes.Equal(stored.Document.canonical, computed.canonical) || stored.Document.sha256 != computed.sha256 || documentDigest(stored.Document.canonical) != computed.sha256 {
		return errDigestMismatch
	}
	return nil
}
