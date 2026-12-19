package reportcomposition

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/chunkio"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

// The export Job's identity (Table 4-B, REQ-RC-131).
const (
	ExportJobKind         = "snapshot_reporting.composition_export_v1"
	ExportWorkerKind      = "snapshot_reporting.composition_export_worker_v1"
	exportResourceKind    = "composition_export"
	exportedCode          = "composition_exported"
	exportFailedCode      = "composition_export_failed"
	exportOperationKind   = "snapshot_reporting.composition_export"
	maxRunningExports     = 4
	maxKeptExportsPerDeck = 20
	// maxStoredExportBytes is the PDF an incident's stored exports may hold
	// before a new export is refused (REQ-RC-130, Table 13-A).
	maxStoredExportBytes = 5 << 30
)

// exportJobAdmission is the part of Jobs that starting an export uses, inside
// the route's transaction.
type exportJobAdmission interface {
	HoldIncidentJobCapacityTx(context.Context, pgx.Tx, uuid.UUID, string, int64) (int64, error)
	CreateQueuedTx(context.Context, pgx.Tx, jobs.EnqueueParams, time.Time) (jobs.Resource, error)
	ReadTerminalDispositionTx(context.Context, pgx.Tx, uuid.UUID) (jobs.TerminalDisposition, bool, error)
}

// exportRecord is a stored export without its document or PDF bytes.
type exportRecord struct {
	ExportID        uuid.UUID
	IncidentID      uuid.UUID
	CompositionID   uuid.UUID
	DraftVersion    int64
	Pages           string
	DocumentSHA256  string
	PageCount       int64
	ByteSize        int64
	PDFSHA256       string
	CreatedAt       time.Time
	CreatedByUserID uuid.UUID
}

const exportColumns = `export_id, incident_id, composition_id, draft_version, pages, document_sha256,
       page_count, byte_size, pdf_sha256, created_at, created_by_user_id`

func scanExport(row scanner) (exportRecord, error) {
	var record exportRecord
	err := row.Scan(&record.ExportID, &record.IncidentID, &record.CompositionID, &record.DraftVersion, &record.Pages,
		&record.DocumentSHA256, &record.PageCount, &record.ByteSize, &record.PDFSHA256, &record.CreatedAt, &record.CreatedByUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return exportRecord{}, errExportNotFound
	}
	record.CreatedAt = record.CreatedAt.UTC()
	return record, err
}

// exportInput is an export Job's frozen input (REQ-RC-130).
type exportInput struct {
	JobID         uuid.UUID
	IncidentID    uuid.UUID
	CompositionID uuid.UUID
	ExportID      uuid.UUID
	DraftVersion  int64
	Pages         string
	Document      storedDocument
}

// queryer reads inside a transaction or straight from the pool.
type queryer interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// requireDeck is REQ-RC-033's first half: the path's deck must be a deck of
// the route incident.
func requireDeck(ctx context.Context, q queryer, incidentID, compositionID uuid.UUID) (string, error) {
	var title string
	err := q.QueryRow(ctx, `SELECT title FROM report_compositions WHERE incident_id = $1 AND composition_id = $2`, incidentID, compositionID).Scan(&title)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return title, err
}

// startExport freezes an active deck's document into a new export Job
// (REQ-RC-130). The deck must have a slide, and the incident fewer than four
// running exports and less than 5 GiB of stored PDF; the incident's capacity
// lock serializes both counts with every other start. A running export adds
// its PDF only when it ends, so stored PDF can pass the bound by at most the
// four running exports.
func (s *compositionStore) startExport(ctx context.Context, incidentID, compositionID, actorUserID uuid.UUID, request exportRequest, now time.Time) (mutationResult, error) {
	return s.mutate(ctx, incidentID, actorUserID, mutation{
		routeKey: routeKeyExportStart, clientTxnID: request.ClientTxnID, normalized: request.Normalized,
		addressed: &addressedResource{compositionID: compositionID, baseDraftVersion: &request.BaseDraftVersion},
		step: func(ctx context.Context, fresh freshMutation) (mutationResult, error) {
			deck, err := decodeStoredDeck(fresh.record.Document)
			if err != nil {
				return mutationResult{}, err
			}
			if len(deck.Slides) == 0 {
				return mutationResult{}, errExportEmpty
			}
			running, err := s.exportJobs.HoldIncidentJobCapacityTx(ctx, fresh.tx, incidentID, ExportJobKind, maxRunningExports)
			if err != nil {
				return mutationResult{}, err
			}
			if running >= maxRunningExports {
				return mutationResult{}, errExportLimitExceeded
			}
			var storedBytes int64
			if err := fresh.tx.QueryRow(ctx, `
SELECT COALESCE(sum(byte_size), 0)::bigint
  FROM report_composition_exports
 WHERE incident_id = $1`, incidentID).Scan(&storedBytes); err != nil {
				return mutationResult{}, err
			}
			if storedBytes >= maxStoredExportBytes {
				return mutationResult{}, errExportStorageExceeded
			}
			if err := s.sweepEndedExportInputsTx(ctx, fresh.tx, incidentID); err != nil {
				return mutationResult{}, err
			}
			scope := jobs.Scope{Kind: jobs.ScopeKindIncident, IncidentID: &incidentID}
			admission, err := jobs.NewExtensionJobAdmission(ProfileID, jobs.NewRouteIdempotencyKey(routeKeyExportStart, actorUserID, compositionID.String(), request.ClientTxnID), scope, request.Normalized)
			if err != nil {
				return mutationResult{}, err
			}
			total := len(deck.Slides)
			job, err := s.exportJobs.CreateQueuedTx(ctx, fresh.tx, jobs.EnqueueParams{
				JobKind: ExportJobKind, Scope: scope, SubmittedByUserID: actorUserID,
				AuthPolicy: jobs.AuthPolicyIncidentMembership, Cancelable: true,
				Progress: jobs.Progress{Completed: 0, Total: &total}, Extension: admission,
			}, now)
			if err != nil {
				return mutationResult{}, err
			}
			jobID, err := uuid.Parse(job.JobID)
			if err != nil {
				return mutationResult{}, fmt.Errorf("reportcomposition: export Job id: %w", err)
			}
			if _, err := fresh.tx.Exec(ctx, `
INSERT INTO report_composition_export_jobs (
    job_id, incident_id, composition_id, export_id, draft_version, pages, document_bytes, document_sha256
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, jobID, incidentID, compositionID, uuid.New(), fresh.record.DraftVersion, request.Pages,
				fresh.record.Document.canonical, fresh.record.Document.sha256); err != nil {
				return mutationResult{}, err
			}
			return mutationResult{payload: job, status: http.StatusAccepted, jobID: jobID}, nil
		},
	})
}

// sweepEndedExportInputsTx removes the frozen inputs of the incident's
// export Jobs that ended without their worker: the worker removes its own
// input when it ends a Job, so only a Job that Jobs itself ended leaves one.
func (s *compositionStore) sweepEndedExportInputsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) error {
	rows, err := tx.Query(ctx, `SELECT job_id FROM report_composition_export_jobs WHERE incident_id = $1 ORDER BY job_id`, incidentID)
	if err != nil {
		return err
	}
	jobIDs, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, jobID := range jobIDs {
		_, ended, err := s.exportJobs.ReadTerminalDispositionTx(ctx, tx, jobID)
		if err != nil {
			return err
		}
		if ended {
			if err := deleteExportInputTx(ctx, tx, jobID); err != nil {
				return err
			}
		}
	}
	return nil
}

func deleteExportInputTx(ctx context.Context, tx pgx.Tx, jobID uuid.UUID) error {
	_, err := tx.Exec(ctx, `DELETE FROM report_composition_export_jobs WHERE job_id = $1`, jobID)
	return err
}

// readExportInput reads an export Job's frozen input. Its document must
// still be the bytes its digest names.
func readExportInput(ctx context.Context, q queryer, jobID uuid.UUID) (exportInput, error) {
	input := exportInput{JobID: jobID}
	err := q.QueryRow(ctx, `
SELECT incident_id, composition_id, export_id, draft_version, pages, document_bytes, document_sha256
  FROM report_composition_export_jobs
 WHERE job_id = $1`, jobID).Scan(&input.IncidentID, &input.CompositionID, &input.ExportID, &input.DraftVersion, &input.Pages,
		&input.Document.canonical, &input.Document.sha256)
	if err != nil {
		return exportInput{}, err
	}
	if documentDigest(input.Document.canonical) != input.Document.sha256 {
		return exportInput{}, errors.New("reportcomposition: frozen export document does not match its digest")
	}
	return input, nil
}

// storedExport is a finished render the worker stores.
type storedExport struct {
	PDF       []byte
	PDFSHA256 string
	PageCount int
}

// storeExportTx is REQ-RC-135's transaction step: the export takes its
// frozen document from the Job's input, its PDF is written as chunks, the
// input leaves, the deck keeps its newest 20 exports, and the change is
// announced.
func storeExportTx(ctx context.Context, tx pgx.Tx, intents ResourceIntentAppender, jobID, actorUserID uuid.UUID, rendered storedExport, now time.Time) (exportRecord, error) {
	record, err := scanExport(tx.QueryRow(ctx, `
INSERT INTO report_composition_exports (
    export_id, incident_id, composition_id, draft_version, pages, document_bytes, document_sha256,
    page_count, byte_size, pdf_sha256, created_at, created_by_user_id
)
SELECT export_id, incident_id, composition_id, draft_version, pages, document_bytes, document_sha256,
       $2, $3, $4, $5, $6
  FROM report_composition_export_jobs
 WHERE job_id = $1
RETURNING `+exportColumns, jobID, rendered.PageCount, int64(len(rendered.PDF)), rendered.PDFSHA256, now, actorUserID))
	if errors.Is(err, errExportNotFound) {
		return exportRecord{}, errors.New("reportcomposition: export Job has no frozen input")
	}
	if err != nil {
		return exportRecord{}, err
	}
	rows := chunkio.NewRows(bytes.NewReader(rendered.PDF), record.ExportID)
	written, err := tx.CopyFrom(ctx, pgx.Identifier{"report_composition_export_chunks"}, []string{"export_id", "chunk_ordinal", "content"}, rows)
	if err != nil {
		return exportRecord{}, err
	}
	if written != rows.Chunks() || rows.Size() != record.ByteSize || rows.SHA256() != record.PDFSHA256 {
		return exportRecord{}, errors.New("reportcomposition: stored PDF chunks do not match the PDF")
	}
	if err := deleteExportInputTx(ctx, tx, jobID); err != nil {
		return exportRecord{}, err
	}
	if _, err := tx.Exec(ctx, `
DELETE FROM report_composition_exports
 WHERE export_id IN (
       SELECT export_id
         FROM report_composition_exports
        WHERE incident_id = $1
          AND composition_id = $2
        ORDER BY created_at DESC, export_id
       OFFSET $3)`, record.IncidentID, record.CompositionID, maxKeptExportsPerDeck); err != nil {
		return exportRecord{}, err
	}
	return record, announceExportTx(ctx, tx, intents, record, exportStored, now)
}

// exportPosition is an export's place in REQ-RC-031a's order: created_at
// descending, then export_id.
type exportPosition struct {
	CreatedAt time.Time
	ExportID  uuid.UUID
}

// listExportPage reads at most limit exports of the deck after the
// position, or from the start when it is nil.
func (s *compositionStore) listExportPage(ctx context.Context, incidentID, compositionID uuid.UUID, after *exportPosition, limit int) ([]exportView, []exportPosition, error) {
	if _, err := requireDeck(ctx, s.db, incidentID, compositionID); err != nil {
		return nil, nil, err
	}
	query := `
SELECT ` + exportColumns + `
  FROM report_composition_exports
 WHERE incident_id = $1
   AND composition_id = $2`
	args := []any{incidentID, compositionID, limit}
	if after != nil {
		query += `
   AND (created_at < $4 OR (created_at = $4 AND export_id > $5))`
		args = append(args, after.CreatedAt, after.ExportID)
	}
	query += `
 ORDER BY created_at DESC, export_id
 LIMIT $3`
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	views := []exportView{}
	positions := []exportPosition{}
	for rows.Next() {
		record, err := scanExport(rows)
		if err != nil {
			return nil, nil, err
		}
		views = append(views, newExportView(record))
		positions = append(positions, exportPosition{CreatedAt: record.CreatedAt, ExportID: record.ExportID})
	}
	return views, positions, rows.Err()
}

// readExport reads one export of the deck (REQ-RC-033).
func readExport(ctx context.Context, q queryer, incidentID, compositionID, exportID uuid.UUID) (exportRecord, string, error) {
	title, err := requireDeck(ctx, q, incidentID, compositionID)
	if err != nil {
		return exportRecord{}, "", err
	}
	record, err := scanExport(q.QueryRow(ctx, `
SELECT `+exportColumns+`
  FROM report_composition_exports
 WHERE incident_id = $1
   AND composition_id = $2
   AND export_id = $3`, incidentID, compositionID, exportID))
	return record, title, err
}

// deleteExport removes one export with its document and PDF, and announces
// the change (Table 6-A1). A deck's exports may be deleted whether or not
// the deck is retired.
func (s *compositionStore) deleteExport(ctx context.Context, incidentID, compositionID, exportID, actorUserID uuid.UUID, request exportDeleteRequest, now time.Time) (mutationResult, error) {
	return s.mutate(ctx, incidentID, actorUserID, mutation{
		routeKey: routeKeyExportDelete, clientTxnID: request.ClientTxnID, normalized: request.Normalized,
		addressed: &addressedResource{compositionID: compositionID},
		export:    &exportID,
		step: func(ctx context.Context, fresh freshMutation) (mutationResult, error) {
			record, err := scanExport(fresh.tx.QueryRow(ctx, `
DELETE FROM report_composition_exports
 WHERE incident_id = $1
   AND composition_id = $2
   AND export_id = $3
RETURNING `+exportColumns, incidentID, compositionID, exportID))
			if err != nil {
				return mutationResult{}, err
			}
			if err := announceExportTx(ctx, fresh.tx, s.intents, record, exportDeleted, now); err != nil {
				return mutationResult{}, err
			}
			return mutationResult{payload: newExportView(record), status: http.StatusOK}, nil
		},
	})
}

// exportChunks is the chunk source of one stored export's PDF.
type exportChunks struct {
	query    queryer
	exportID uuid.UUID
}

func (c exportChunks) Chunk(ctx context.Context, ordinal int64) ([]byte, bool, error) {
	row := c.query.QueryRow(ctx, `SELECT chunk_ordinal, content FROM report_composition_export_chunks
 WHERE export_id=$1 AND chunk_ordinal >= $2
 ORDER BY chunk_ordinal LIMIT 1`, c.exportID, ordinal)
	return chunkio.ScanChunk(row, ordinal)
}

// openExportPDF streams an export's PDF a chunk at a time. Read returns
// io.EOF only after the size and SHA-256 match the export's record.
func openExportPDF(ctx context.Context, q queryer, record exportRecord) io.ReadCloser {
	return chunkio.Open(ctx, exportChunks{query: q, exportID: record.ExportID}, record.ByteSize, record.PDFSHA256)
}

// decodeStoredDeck reads a stored document back into its deck. Stored bytes
// were admitted when saved, so a failure here is a server fault.
func decodeStoredDeck(document storedDocument) (Deck, error) {
	value, err := canonicaljson.DecodeStrict(document.canonical)
	if err != nil {
		return Deck{}, fmt.Errorf("reportcomposition: stored document does not decode: %w", err)
	}
	deck, rejected := decodeDeck(value, "document")
	if rejected != nil {
		return Deck{}, fmt.Errorf("reportcomposition: stored document is not a deck: %w", rejected)
	}
	return deck, nil
}
