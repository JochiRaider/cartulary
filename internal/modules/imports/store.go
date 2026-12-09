package imports

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

var errNotFound = errors.New("imports: not found")

// errSessionNotFound reports a missing import session. It wraps errNotFound,
// but a route never reports it as a missing unit.
var errSessionNotFound = fmt.Errorf("%w: import session", errNotFound)

var errStateConflict = errors.New("imports: state conflict")
var errApplyBlocked = errors.New("imports: apply blocked")

type stateConflictError struct {
	ReasonCode string
}

func (e *stateConflictError) Error() string {
	return errStateConflict.Error()
}

func (e *stateConflictError) Unwrap() error {
	return errStateConflict
}

type applyBlockedError struct {
	ReasonCode string
	Field      string
}

func (e *applyBlockedError) Error() string {
	return errApplyBlocked.Error()
}

func (e *applyBlockedError) Unwrap() error {
	return errApplyBlocked
}

type store struct {
	db               dbport.DB
	incidentAccess   *admission.Checker
	revisionAppender *revisions.Appender
	jobTransactions  importJobTransactions
}

type discoveredUnit struct {
	LocatorKind         string
	Locator             string
	SourceRectA1        string
	HeaderRowRef        int
	DataStartRowRef     int
	InferredRowCount    int
	InferredColumnCount int
	WarningCodes        []string
	BlockingColumns     []int
	Columns             []map[string]any
	SourceRows          []map[string]any
	PreviewRows         []map[string]any
}

type createAcceptedSessionParams struct {
	ActorUserID         uuid.UUID
	Request             createSessionRequest
	SourceFileKind      string
	OriginalFilename    string
	SourceContentSHA256 string
	SourceMediaType     string
	SourceByteSize      int64
	Source              io.Reader
	NormalizedRequest   []byte
	Now                 time.Time
}

type createAcceptedSessionResult struct {
	Job             jobs.Resource
	ImportSessionID uuid.UUID
	Replayed        bool
}

type mappingParams struct {
	Projection        *discoveredUnit
	SourceCapability  *ImportSourceCapability
	ActorUserID       uuid.UUID
	SessionID         uuid.UUID
	UnitID            uuid.UUID
	Request           mappingRequest
	NormalizedRequest []byte
	Now               time.Time
}

type unitActionParams struct {
	ActorUserID       uuid.UUID
	SessionID         uuid.UUID
	UnitID            uuid.UUID
	RouteKey          string
	Request           actionRequest
	NormalizedRequest []byte
	Now               time.Time
}

type unitActionResult struct {
	Payload    map[string]any
	IncidentID uuid.UUID
	Replayed   bool
}

type applyStartParams struct {
	ActorUserID       uuid.UUID
	SessionID         uuid.UUID
	Request           applyRequest
	NormalizedRequest []byte
	Now               time.Time
}

type applyStartResult struct {
	Job             jobs.Resource
	IncidentID      uuid.UUID
	ImportSessionID uuid.UUID
	ClientTxnID     string
	SelectedUnitIDs []uuid.UUID
	Replayed        bool
}

type discoveryJobHandlerPayload struct {
	ImportSessionID string `json:"import_session_id"`
}

type applyJobHandlerPayload struct {
	IncidentID      string   `json:"incident_id"`
	ImportSessionID string   `json:"import_session_id"`
	ActorUserID     string   `json:"actor_user_id"`
	ClientTxnID     string   `json:"client_txn_id"`
	SelectedUnitIDs []string `json:"selected_unit_ids"`
}

type applyUnitData struct {
	SourceProjectionDigest string
	SourceProjectionCount  int
	SourceCapability       ImportSourceCapability
	UnitID                 uuid.UUID
	DiscoverySequence      int
	SourceRows             []map[string]any
	approvedMapping        approvedMapping
	MappingFingerprint     string
	SourceFileKind         string
	SourceContentSHA256    string
	SourceStreamRef        string
	ParserProfileID        string
	ParserVersion          string
	LocatorKind            string
	Locator                string
	SourceRectA1           string
}

type applyJournalParams struct {
	ImportSessionID      uuid.UUID
	ImportUnitID         uuid.UUID
	MappingFingerprint   string
	SourceRowRef         int
	TargetViewSchemaID   string
	OwnerCreateFacade    string
	RecordID             uuid.UUID
	RowVersion           int64
	ChangeSetID          uuid.UUID
	ChangeSetMutationRef string
	OwnerResultCode      string
	CreatedOrReused      string
	OwnerResponse        map[string]any
	RowRefresh           map[string]any
	CreatedAt            time.Time
}

func newStore(
	db dbport.DB,
	appender *revisions.Appender,
	jobTransactions importJobTransactions,
) *store {
	return &store{
		db:               db,
		incidentAccess:   admission.NewChecker(db),
		revisionAppender: appender,
		jobTransactions:  jobTransactions,
	}
}

func nullableString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func (s *store) createAcceptedSession(ctx context.Context, params createAcceptedSessionParams) (createAcceptedSessionResult, error) {
	sum := sha256.Sum256(params.NormalizedRequest)
	requestHash := sum[:]
	key := authn.RouteIdempotencyKey{
		RouteKey:    "imports.sessions.create",
		ActorUserID: params.ActorUserID,
		ScopeKey:    params.Request.IncidentID.String(),
		ClientTxnID: params.Request.ClientTxnID,
	}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return createAcceptedSessionResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	existing, err := lookupRouteIdempotency(ctx, tx, key)
	if err == nil {
		if !bytes.Equal(existing.RequestHash, requestHash) {
			return createAcceptedSessionResult{}, authn.ErrClientTxnConflict
		}
		var resource jobs.Resource
		if err := json.Unmarshal(existing.ResponseJSON, &resource); err != nil {
			return createAcceptedSessionResult{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return createAcceptedSessionResult{}, err
		}
		return createAcceptedSessionResult{Job: resource, Replayed: true}, nil
	}
	if !errors.Is(err, authn.ErrNotFound) {
		return createAcceptedSessionResult{}, err
	}

	sessionID := uuid.New()
	handlerPayload, err := json.Marshal(discoveryJobHandlerPayload{ImportSessionID: sessionID.String()})
	if err != nil {
		return createAcceptedSessionResult{}, err
	}
	scope := jobs.Scope{Kind: jobs.ScopeKindIncident, IncidentID: &params.Request.IncidentID}
	admission, err := jobs.NewExtensionJobAdmission(
		ProfileID,
		jobs.NewRouteIdempotencyKey(key.RouteKey, key.ActorUserID, key.ScopeKey, key.ClientTxnID),
		scope,
		params.NormalizedRequest,
	)
	if err != nil {
		return createAcceptedSessionResult{}, err
	}
	job, err := s.jobTransactions.CreateQueuedTx(ctx, tx, jobs.EnqueueParams{
		JobKind:           DiscoveryJobKind,
		Scope:             scope,
		SubmittedByUserID: params.ActorUserID,
		Cancelable:        true,
		Progress:          jobs.Progress{Completed: 0},
		HandlerPayload:    handlerPayload,
		Extension:         admission,
	}, params.Now.UTC())
	if err != nil {
		return createAcceptedSessionResult{}, err
	}
	jobID := uuid.MustParse(job.JobID)
	if _, err := tx.Exec(ctx, `
INSERT INTO import_sessions (
    import_session_id, incident_id, created_by_user_id, client_txn_id, assistant_profile,
    source_file_kind, original_filename, source_content_sha256, source_media_type, source_byte_size,
    parser_profile_id, parser_version,
    session_status, discovery_job_id, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, 'created', $13, $14, $14)
`, sessionID, params.Request.IncidentID, params.ActorUserID, params.Request.ClientTxnID, params.Request.AssistantProfile, params.SourceFileKind, params.OriginalFilename, params.SourceContentSHA256, params.SourceMediaType, params.SourceByteSize, parserProfileWorkbookImport, parserVersionWorkbookImport, jobID, params.Now.UTC()); err != nil {
		return createAcceptedSessionResult{}, err
	}
	// The session keeps one copy of its source. Discovery reads it in the
	// background job and writes each unit's capability over it.
	if _, err := tx.Exec(ctx, `
INSERT INTO import_session_sources (
    import_session_id, source_content_sha256, source_byte_size, created_at
)
VALUES ($1, $2, $3, $4)
`, sessionID, params.SourceContentSHA256, params.SourceByteSize, params.Now.UTC()); err != nil {
		return createAcceptedSessionResult{}, err
	}
	if err := insertSessionSourceChunks(ctx, tx, sessionID, params.Source, params.SourceByteSize); err != nil {
		return createAcceptedSessionResult{}, err
	}
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, key, nil, requestHash, http.StatusAccepted, job); err != nil {
		return createAcceptedSessionResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return createAcceptedSessionResult{}, err
	}
	return createAcceptedSessionResult{Job: job, ImportSessionID: sessionID}, nil
}

// insertSessionSourceChunks copies a staged source into its session in 64 KiB
// chunks with one COPY, holding one chunk at a time. The staged bytes are the
// ones the receiver hashed; readers verify that digest again.
func insertSessionSourceChunks(ctx context.Context, tx pgx.Tx, sessionID uuid.UUID, source io.Reader, size int64) error {
	if source == nil {
		return fmt.Errorf("imports: session source is not staged")
	}
	chunks := newSourceChunkRows(source, sessionID)
	_, copyErr := tx.CopyFrom(ctx, pgx.Identifier{"import_session_source_chunks"}, []string{"import_session_id", "chunk_ordinal", "source_bytes"}, chunks)
	if err := errors.Join(copyErr, chunks.err); err != nil {
		return fmt.Errorf("store session source: %w", err)
	}
	if chunks.bytes != size {
		return fmt.Errorf("store session source: staged %d bytes, want %d", chunks.bytes, size)
	}
	return nil
}

// lockDiscoverySourceTx locks a session that awaits discovery and returns its
// source kind and, for a workbook, its bytes, read through the digest check.
// CSV discovery yields the whole file as one unit without reading it.
// Cancellation and a second attempt wait for this transaction.
func (s *store) lockDiscoverySourceTx(ctx context.Context, tx pgx.Tx, sessionID uuid.UUID) (string, []byte, error) {
	var kind, digest string
	var size int64
	err := tx.QueryRow(ctx, `
SELECT sessions.source_file_kind, sources.source_content_sha256, sources.source_byte_size
  FROM import_sessions sessions
  JOIN import_session_sources sources
    ON sources.import_session_id = sessions.import_session_id
 WHERE sessions.import_session_id = $1
   AND sessions.session_status = 'created'
 FOR UPDATE OF sessions
`, sessionID).Scan(&kind, &digest, &size)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, errNotFound
	}
	if err != nil || kind != sourceFileKindXLSX {
		return kind, nil, err
	}
	reader := newSessionSourceReader(ctx, tx, sessionID, digest, size)
	defer reader.Close()
	source := make([]byte, size)
	if _, err := io.ReadFull(reader, source); err != nil {
		return "", nil, err
	}
	// The read past the last byte is the one that checks the digest.
	if n, err := reader.Read(make([]byte, 1)); n != 0 || !errors.Is(err, io.EOF) {
		if err == nil {
			err = importApplyBlockedError("source_changed")
		}
		return "", nil, err
	}
	return kind, source, nil
}

// insertDiscoveredUnitTx writes one discovered unit and the capability that
// binds its stream reference to the session source.
func (s *store) insertDiscoveredUnitTx(ctx context.Context, tx pgx.Tx, sessionID uuid.UUID, unit discoveredUnit, sequence int, now time.Time) error {
	unitID := uuid.New()
	sourceStreamRef := newImportSourceStreamRef()
	var columns, sourceRows, previewRows []byte
	if unit.SourceRectA1 != "" {
		var err error
		if columns, err = json.Marshal(unit.Columns); err != nil {
			return err
		}
		if sourceRows, err = json.Marshal(unit.SourceRows); err != nil {
			return err
		}
		if previewRows, err = json.Marshal(unit.PreviewRows); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `
INSERT INTO import_units (
    import_unit_id, import_session_id, unit_status, locator_kind, locator, source_rect_a1,
    header_row_ref, data_start_row_ref, inferred_row_count, inferred_column_count,
    warning_codes, blocking_source_column_ordinals, columns_json, source_rows_json,
    preview_rows_json, source_stream_ref, discovery_sequence, created_at, updated_at
)
VALUES ($1, $2, 'discovered', $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $17)
`, unitID, sessionID, unit.LocatorKind, unit.Locator, nullableString(unit.SourceRectA1),
		projectionMetadata(unit, unit.HeaderRowRef), projectionMetadata(unit, unit.DataStartRowRef), projectionMetadata(unit, unit.InferredRowCount), projectionMetadata(unit, unit.InferredColumnCount),
		unit.WarningCodes, unit.BlockingColumns, columns, sourceRows, previewRows, sourceStreamRef, sequence, now.UTC()); err != nil {
		return err
	}
	return insertUnitSourceStreamTx(ctx, tx, sourceStreamRef, sessionID, unitID, now)
}

func insertUnitSourceStreamTx(ctx context.Context, tx pgx.Tx, sourceStreamRef string, sessionID uuid.UUID, unitID uuid.UUID, now time.Time) error {
	_, err := tx.Exec(ctx, `
INSERT INTO import_source_streams (source_stream_ref, import_session_id, import_unit_id, created_at)
VALUES ($1, $2, $3, $4)
`, sourceStreamRef, sessionID, unitID, now.UTC())
	return err
}

// failDiscoveryTx records why the source could not be discovered. The session
// keeps no units.
func (s *store) failDiscoveryTx(ctx context.Context, tx pgx.Tx, sessionID uuid.UUID, diagnostic map[string]any, now time.Time) error {
	diagnostics, err := json.Marshal([]map[string]any{diagnostic})
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
UPDATE import_sessions
   SET session_status = 'failed',
       blocking_diagnostics_json = $2,
       updated_at = $3
 WHERE import_session_id = $1
   AND session_status = 'created'
`, sessionID, diagnostics, now.UTC())
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errNotFound
	}
	return nil
}

func (s *store) markDiscoveredTx(ctx context.Context, tx pgx.Tx, sessionID uuid.UUID, now time.Time) error {
	tag, err := tx.Exec(ctx, `
UPDATE import_sessions
   SET session_status = 'discovered',
       updated_at = $2
 WHERE import_session_id = $1
   AND session_status = 'created'
`, sessionID, now.UTC())
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errNotFound
	}
	return nil
}

// getSessionIncident returns the incident that owns an import session, so a
// route can decide visibility before it classifies session or unit state.
func (s *store) getSessionIncident(ctx context.Context, sessionID uuid.UUID) (uuid.UUID, error) {
	var incidentID uuid.UUID
	err := s.db.QueryRow(ctx, `
SELECT incident_id
  FROM import_sessions
 WHERE import_session_id = $1
`, sessionID).Scan(&incidentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.UUID{}, errSessionNotFound
	}
	return incidentID, err
}

func (s *store) getSession(ctx context.Context, sessionID uuid.UUID) (map[string]any, uuid.UUID, error) {
	row := s.db.QueryRow(ctx, `
SELECT import_session_id, incident_id, created_by_user_id, client_txn_id, assistant_profile,
       source_file_kind, original_filename, source_content_sha256, parser_profile_id, parser_version,
       session_status, discovery_job_id, apply_job_id, to_jsonb(selected_unit_ids),
       blocking_diagnostics_json, to_jsonb(nonblocking_warning_codes), created_at, updated_at
  FROM import_sessions
 WHERE import_session_id = $1
`, sessionID)
	resource, incidentID, err := scanSessionResource(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, uuid.UUID{}, errSessionNotFound
	}
	return resource, incidentID, err
}

func (s *store) listUnits(ctx context.Context, sessionID uuid.UUID) ([]map[string]any, uuid.UUID, error) {
	session, incidentID, err := s.getSession(ctx, sessionID)
	if err != nil {
		return nil, uuid.UUID{}, err
	}
	_ = session
	rows, err := s.db.Query(ctx, `
SELECT import_unit_id, import_session_id, unit_status, locator_kind, locator, source_rect_a1,
       header_row_ref, data_start_row_ref, inferred_row_count, inferred_column_count,
       to_jsonb(warning_codes), mapping_fingerprint, approved_mapping_json, created_at, updated_at
 FROM import_units
 WHERE import_session_id = $1
 ORDER BY discovery_sequence ASC
`, sessionID)
	if err != nil {
		return nil, uuid.UUID{}, err
	}
	defer rows.Close()
	units := make([]map[string]any, 0)
	for rows.Next() {
		unit, err := scanUnitResource(rows)
		if err != nil {
			return nil, uuid.UUID{}, err
		}
		units = append(units, unit)
	}
	if err := rows.Err(); err != nil {
		return nil, uuid.UUID{}, err
	}
	return units, incidentID, nil
}

func (s *store) getUnit(ctx context.Context, sessionID uuid.UUID, unitID uuid.UUID) (map[string]any, uuid.UUID, error) {
	_, incidentID, err := s.getSession(ctx, sessionID)
	if err != nil {
		return nil, uuid.UUID{}, err
	}
	row := s.db.QueryRow(ctx, `
SELECT import_unit_id, import_session_id, unit_status, locator_kind, locator, source_rect_a1,
       header_row_ref, data_start_row_ref, inferred_row_count, inferred_column_count,
       to_jsonb(warning_codes), mapping_fingerprint, approved_mapping_json, created_at, updated_at
  FROM import_units
 WHERE import_session_id = $1
   AND import_unit_id = $2
`, sessionID, unitID)
	unit, err := scanUnitResource(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, uuid.UUID{}, errNotFound
	}
	return unit, incidentID, err
}

func (s *store) getPreview(ctx context.Context, sessionID uuid.UUID, unitID uuid.UUID) (map[string]any, uuid.UUID, error) {
	unit, incidentID, err := s.getUnit(ctx, sessionID, unitID)
	if err != nil {
		return nil, uuid.UUID{}, err
	}
	row := s.db.QueryRow(ctx, `
SELECT columns_json, preview_rows_json
  FROM import_units
 WHERE import_session_id = $1
   AND import_unit_id = $2
`, sessionID, unitID)
	var columnsJSON []byte
	var previewJSON []byte
	if err := row.Scan(&columnsJSON, &previewJSON); err != nil {
		return nil, uuid.UUID{}, err
	}
	var columns any
	if err := json.Unmarshal(columnsJSON, &columns); err != nil {
		return nil, uuid.UUID{}, err
	}
	var previewRows any
	if err := json.Unmarshal(previewJSON, &previewRows); err != nil {
		return nil, uuid.UUID{}, err
	}
	preview := map[string]any{
		"import_session_id":     sessionID.String(),
		"import_unit_id":        unitID.String(),
		"locator_kind":          unit["locator_kind"],
		"locator":               unit["locator"],
		"source_rect_a1":        unit["source_rect_a1"],
		"header_row_ref":        unit["header_row_ref"],
		"data_start_row_ref":    unit["data_start_row_ref"],
		"inferred_row_count":    unit["inferred_row_count"],
		"inferred_column_count": unit["inferred_column_count"],
		"warning_codes":         unit["warning_codes"],
		"unit_status":           unit["unit_status"],
		"columns":               columns,
		"preview_rows":          previewRows,
		"truncated":             previewTruncated(unit, previewRows),
	}
	if unit["mapping_fingerprint"] != nil {
		preview["mapping_fingerprint"] = unit["mapping_fingerprint"]
	}
	return preview, incidentID, nil
}

func (s *store) saveMapping(ctx context.Context, params mappingParams) (map[string]any, uuid.UUID, error) {
	key := authn.RouteIdempotencyKey{
		RouteKey:    "imports.units.mapping",
		ActorUserID: params.ActorUserID,
		ScopeKey:    params.SessionID.String() + ":" + params.UnitID.String(),
		ClientTxnID: params.Request.ClientTxnID,
	}
	return s.withUnitMutation(ctx, key, params.NormalizedRequest, params.SessionID, params.UnitID, params.Now, func(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) (map[string]any, error) {
		status, err := unitStatusTx(ctx, tx, params.SessionID, params.UnitID)
		if err != nil {
			return nil, err
		}
		switch status {
		case "applying":
			return nil, importConflictError("unit_applying")
		case "applied", "skipped", "rejected", "failed":
			return nil, importConflictError("unit_terminal")
		}
		if params.SourceCapability != nil {
			if err := protectMappingSourceTx(ctx, tx, params.SessionID, params.UnitID, *params.SourceCapability); err != nil {
				return nil, err
			}
		}
		if params.Projection != nil {
			if err := s.saveGenericProjectionTx(ctx, tx, params.SessionID, params.UnitID, *params.Projection); err != nil {
				return nil, err
			}
		}
		nextStatus := "mapped"
		var blockingColumns []int32
		if err := tx.QueryRow(ctx, `
SELECT blocking_source_column_ordinals
  FROM import_units
 WHERE import_session_id = $1
   AND import_unit_id = $2
`, params.SessionID, params.UnitID).Scan(&blockingColumns); err != nil {
			return nil, err
		}
		if (status == "selected" || status == "ready") &&
			(params.Request.approvedMapping.targetKindOrDefault() != ImportTargetKindViewSchema || !mappingUsesBlockingColumn(mappingJSONForReadiness(params.Request.approvedMapping), blockingColumns)) {
			nextStatus = "ready"
		}
		mappingJSON, err := json.Marshal(params.Request.approvedMapping)
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
	UPDATE import_units
	   SET unit_status = $4,
	       header_row_ref = CASE WHEN $9 = 'view_schema' THEN $5 ELSE header_row_ref END,
	       data_start_row_ref = CASE WHEN $9 = 'view_schema' THEN $6 ELSE data_start_row_ref END,
	       approved_header_row_ref = $5,
	       approved_data_start_row_ref = $6,
	       mapping_fingerprint = $7,
	       approved_mapping_json = $8,
	       approved_target_kind = $9,
	       approved_extension_profile_id = $10,
	       approved_target_view_schema_id = $11,
	       updated_at = $12
	 WHERE import_session_id = $1
	   AND import_unit_id = $2
	   AND unit_status = $3
	`, params.SessionID, params.UnitID, status, nextStatus, params.Request.HeaderRowRef, params.Request.DataStartRowRef, params.Request.Fingerprint, mappingJSON, params.Request.approvedMapping.targetKindOrDefault(), nullableString(params.Request.approvedMapping.ExtensionProfileID), nullableString(params.Request.approvedMapping.TargetViewSchemaID), params.Now.UTC()); err != nil {
			return nil, err
		}
		if err := refreshSessionStatusTx(ctx, tx, params.SessionID, params.Now); err != nil {
			return nil, err
		}
		unit, err := scanUnitResource(tx.QueryRow(ctx, unitResourceSQL()+` WHERE import_session_id = $1 AND import_unit_id = $2`, params.SessionID, params.UnitID))
		if err != nil {
			return nil, err
		}
		return unit, nil
	})
}

func mappingJSONForReadiness(mapping approvedMapping) []byte {
	data, _ := json.Marshal(mapping)
	return data
}

func (s *store) selectUnit(ctx context.Context, params unitActionParams) (unitActionResult, error) {
	key := authn.RouteIdempotencyKey{
		RouteKey:    params.RouteKey,
		ActorUserID: params.ActorUserID,
		ScopeKey:    params.SessionID.String() + ":" + params.UnitID.String(),
		ClientTxnID: params.Request.ClientTxnID,
	}
	payload, incidentID, err := s.withUnitMutation(ctx, key, params.NormalizedRequest, params.SessionID, params.UnitID, params.Now, func(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) (map[string]any, error) {
		state, err := unitSelectionStateTx(ctx, tx, params.SessionID, params.UnitID)
		if err != nil {
			return nil, err
		}
		switch state.status {
		case "applying":
			return nil, importConflictError("unit_applying")
		case "applied", "rejected", "failed":
			return nil, importConflictError("unit_terminal")
		}
		if err := validateProposedSelectionDoesNotOverlapTx(ctx, tx, params.SessionID, params.UnitID, state); err != nil {
			return nil, err
		}
		nextStatus := state.statusAfterSelection()
		if _, err := tx.Exec(ctx, `
UPDATE import_units
   SET unit_status = $4,
       updated_at = $5
 WHERE import_session_id = $1
   AND import_unit_id = $2
   AND unit_status = $3
`, params.SessionID, params.UnitID, state.status, nextStatus, params.Now.UTC()); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
UPDATE import_sessions
   SET selected_unit_ids = (
       SELECT ARRAY(
           SELECT DISTINCT unit_id
             FROM unnest(selected_unit_ids || ARRAY[$2]::uuid[]) AS unit_id
            ORDER BY unit_id
       )
   ),
       updated_at = $3
 WHERE import_session_id = $1
`, params.SessionID, params.UnitID, params.Now.UTC()); err != nil {
			return nil, err
		}
		if err := refreshSessionStatusTx(ctx, tx, params.SessionID, params.Now); err != nil {
			return nil, err
		}
		return unitActionPayloadTx(ctx, tx, params.SessionID, params.UnitID)
	})
	return unitActionResult{Payload: payload, IncidentID: incidentID}, err
}

func (s *store) skipUnit(ctx context.Context, params unitActionParams) (unitActionResult, error) {
	key := authn.RouteIdempotencyKey{
		RouteKey:    params.RouteKey,
		ActorUserID: params.ActorUserID,
		ScopeKey:    params.SessionID.String() + ":" + params.UnitID.String(),
		ClientTxnID: params.Request.ClientTxnID,
	}
	payload, incidentID, err := s.withUnitMutation(ctx, key, params.NormalizedRequest, params.SessionID, params.UnitID, params.Now, func(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) (map[string]any, error) {
		status, err := unitStatusTx(ctx, tx, params.SessionID, params.UnitID)
		if err != nil {
			return nil, err
		}
		switch status {
		case "applying":
			return nil, importConflictError("unit_applying")
		case "applied", "rejected", "failed":
			return nil, importConflictError("unit_terminal")
		}
		if status != "skipped" {
			if _, err := tx.Exec(ctx, `
UPDATE import_units
   SET unit_status = 'skipped',
       updated_at = $3
 WHERE import_session_id = $1
   AND import_unit_id = $2
`, params.SessionID, params.UnitID, params.Now.UTC()); err != nil {
				return nil, err
			}
		}
		if _, err := tx.Exec(ctx, `
UPDATE import_sessions
   SET selected_unit_ids = array_remove(selected_unit_ids, $2),
       updated_at = $3
 WHERE import_session_id = $1
`, params.SessionID, params.UnitID, params.Now.UTC()); err != nil {
			return nil, err
		}
		if err := refreshSessionStatusTx(ctx, tx, params.SessionID, params.Now); err != nil {
			return nil, err
		}
		return unitActionPayloadTx(ctx, tx, params.SessionID, params.UnitID)
	})
	return unitActionResult{Payload: payload, IncidentID: incidentID}, err
}

func (s *store) startApply(ctx context.Context, params applyStartParams) (applyStartResult, error) {
	key := authn.RouteIdempotencyKey{
		RouteKey:    "imports.sessions.apply",
		ActorUserID: params.ActorUserID,
		ScopeKey:    params.SessionID.String(),
		ClientTxnID: params.Request.ClientTxnID,
	}
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return applyStartResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	existing, err := lookupRouteIdempotency(ctx, tx, key)
	if err == nil {
		incidentID, selected, err := sessionApplySelectionTx(ctx, tx, params.SessionID, params.Request.SelectedUnitIDs)
		if err != nil {
			return applyStartResult{}, err
		}
		requestHash, err := applyRequestHash(params.Request, selected)
		if err != nil {
			return applyStartResult{}, err
		}
		if !bytes.Equal(existing.RequestHash, requestHash) {
			return applyStartResult{}, authn.ErrClientTxnConflict
		}
		var resource jobs.Resource
		if err := json.Unmarshal(existing.ResponseJSON, &resource); err != nil {
			return applyStartResult{}, err
		}
		return applyStartResult{Job: resource, IncidentID: incidentID, ImportSessionID: params.SessionID, ClientTxnID: params.Request.ClientTxnID, SelectedUnitIDs: selected, Replayed: true}, tx.Commit(ctx)
	}
	if !errors.Is(err, authn.ErrNotFound) {
		return applyStartResult{}, err
	}

	status, incidentID, selected, err := sessionStatusAndSelectionTx(ctx, tx, params.SessionID, params.Request.SelectedUnitIDs)
	if err != nil {
		return applyStartResult{}, err
	}
	if err := s.incidentAccess.RequireOpenTx(ctx, tx, incidentID); err != nil {
		return applyStartResult{}, err
	}
	switch status {
	case "applying":
		return applyStartResult{}, importConflictError("session_applying")
	case "applied", "partially_applied", "failed", "canceled":
		return applyStartResult{}, importApplyBlockedError("duplicate_apply_blocked")
	}
	if len(selected) == 0 {
		return applyStartResult{}, importApplyBlockedError("unit_not_ready")
	}
	if err := requireSelectedUnitsReadyTx(ctx, tx, params.SessionID, selected); err != nil {
		return applyStartResult{}, err
	}
	requestHash, err := applyRequestHash(params.Request, selected)
	if err != nil {
		return applyStartResult{}, err
	}
	normalizedRequest, err := normalizedApplyRequest(params.Request, selected)
	if err != nil {
		return applyStartResult{}, err
	}
	handlerPayload, err := json.Marshal(applyJobHandlerPayload{
		IncidentID:      incidentID.String(),
		ImportSessionID: params.SessionID.String(),
		ActorUserID:     params.ActorUserID.String(),
		ClientTxnID:     params.Request.ClientTxnID,
		SelectedUnitIDs: uuidStrings(selected),
	})
	if err != nil {
		return applyStartResult{}, err
	}
	scope := jobs.Scope{Kind: jobs.ScopeKindIncident, IncidentID: &incidentID}
	admission, err := jobs.NewExtensionJobAdmission(
		ProfileID,
		jobs.NewRouteIdempotencyKey(key.RouteKey, key.ActorUserID, key.ScopeKey, key.ClientTxnID),
		scope,
		normalizedRequest,
	)
	if err != nil {
		return applyStartResult{}, err
	}
	job, err := s.jobTransactions.CreateQueuedTx(ctx, tx, jobs.EnqueueParams{
		JobKind:           ApplyJobKind,
		Scope:             scope,
		SubmittedByUserID: params.ActorUserID,
		Cancelable:        true,
		Progress:          jobs.Progress{Completed: 0, Total: intPtr(len(selected))},
		HandlerPayload:    handlerPayload,
		Extension:         admission,
	}, params.Now.UTC())
	if err != nil {
		return applyStartResult{}, err
	}
	jobID := uuid.MustParse(job.JobID)
	if err := s.insertApplyUnitPlansTx(
		ctx,
		tx,
		params.SessionID,
		jobID,
		selected,
		params.Now.UTC(),
	); err != nil {
		return applyStartResult{}, err
	}
	if _, err := tx.Exec(ctx, `
UPDATE import_sessions
   SET session_status = 'applying',
       apply_job_id = $2,
       selected_unit_ids = $3,
       updated_at = $4
 WHERE import_session_id = $1
`, params.SessionID, jobID, selected, params.Now.UTC()); err != nil {
		return applyStartResult{}, err
	}
	if _, err := tx.Exec(ctx, `
UPDATE import_units
   SET unit_status = 'applying',
       updated_at = $3
 WHERE import_session_id = $1
   AND import_unit_id = ANY($2)
`, params.SessionID, selected, params.Now.UTC()); err != nil {
		return applyStartResult{}, err
	}
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, key, nil, requestHash, http.StatusAccepted, job); err != nil {
		return applyStartResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return applyStartResult{}, err
	}
	return applyStartResult{Job: job, IncidentID: incidentID, ImportSessionID: params.SessionID, ClientTxnID: params.Request.ClientTxnID, SelectedUnitIDs: selected}, nil
}

func applyRequestHash(request applyRequest, resolvedSelected []uuid.UUID) ([]byte, error) {
	normalized, err := normalizedApplyRequest(request, resolvedSelected)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(normalized)
	return sum[:], nil
}

func normalizedApplyRequest(request applyRequest, resolvedSelected []uuid.UUID) ([]byte, error) {
	normalized := request.Normalized
	if request.SelectedUnitIDs == nil {
		var err error
		normalized, err = json.Marshal(map[string]any{
			"client_txn_id":     request.ClientTxnID,
			"selected_unit_ids": uuidStrings(resolvedSelected),
		})
		if err != nil {
			return nil, err
		}
	}
	return normalized, nil
}

func (s *store) getApplyUnitIDs(ctx context.Context, sessionID uuid.UUID, unitIDs []uuid.UUID) ([]uuid.UUID, error) {
	rows, err := s.db.Query(ctx, `SELECT import_unit_id FROM import_units
WHERE import_session_id=$1 AND import_unit_id=ANY($2)
ORDER BY discovery_sequence ASC, import_unit_id ASC`, sessionID, unitIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	units := make([]uuid.UUID, 0, len(unitIDs))
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		units = append(units, id)
	}
	return units, rows.Err()
}

func (s *store) cancelDiscovery(ctx context.Context, sessionID uuid.UUID, now time.Time) error {
	_, err := s.db.Exec(ctx, `
UPDATE import_sessions
   SET session_status = 'canceled',
       updated_at = $2
 WHERE import_session_id = $1
   AND session_status = 'created'
`, sessionID, now.UTC())
	return err
}

func (s *store) insertApplyJournalTx(ctx context.Context, tx pgx.Tx, params applyJournalParams) error {
	ownerResponse, err := json.Marshal(params.OwnerResponse)
	if err != nil {
		return fmt.Errorf("encode import owner response: %w", err)
	}
	rowRefresh, err := json.Marshal(params.RowRefresh)
	if err != nil {
		return fmt.Errorf("encode import row refresh: %w", err)
	}
	if _, err := tx.Exec(ctx, `
INSERT INTO import_apply_journal (
    import_session_id,
    import_unit_id,
    mapping_fingerprint,
    source_row_ref,
    target_view_schema_id,
    owner_create_facade,
    record_id,
    row_version,
    change_set_id,
    change_set_mutation_ref,
    owner_result_code,
    created_or_reused,
    owner_response_json,
    row_refresh_json,
    created_at
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15
)
`, params.ImportSessionID, params.ImportUnitID, params.MappingFingerprint, params.SourceRowRef, params.TargetViewSchemaID,
		params.OwnerCreateFacade, params.RecordID, params.RowVersion, params.ChangeSetID, params.ChangeSetMutationRef,
		params.OwnerResultCode, params.CreatedOrReused, ownerResponse, rowRefresh, params.CreatedAt.UTC()); err != nil {
		return fmt.Errorf("insert import apply journal: %w", err)
	}
	return nil
}

func lookupRouteIdempotency(ctx context.Context, tx sourceStreamQuerier, key authn.RouteIdempotencyKey) (authn.RouteIdempotencyRecord, error) {
	row := tx.QueryRow(ctx, `
SELECT route_key, scope_key, client_txn_id, actor_user_id, request_hash, status_code, response_json
  FROM route_idempotency
 WHERE route_key = $1
   AND actor_user_id = $2
   AND scope_key = $3
   AND client_txn_id = $4
`, key.RouteKey, key.ActorUserID, key.ScopeKey, key.ClientTxnID)
	var record authn.RouteIdempotencyRecord
	if err := row.Scan(&record.RouteKey, &record.ScopeKey, &record.ClientTxnID, &record.ActorUserID, &record.RequestHash, &record.StatusCode, &record.ResponseJSON); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return authn.RouteIdempotencyRecord{}, authn.ErrNotFound
		}
		return authn.RouteIdempotencyRecord{}, err
	}
	return record, nil
}

func (s *store) withUnitMutation(
	ctx context.Context,
	key authn.RouteIdempotencyKey,
	normalizedRequest []byte,
	sessionID uuid.UUID,
	unitID uuid.UUID,
	now time.Time,
	mutate func(context.Context, pgx.Tx, uuid.UUID) (map[string]any, error),
) (map[string]any, uuid.UUID, error) {
	sum := sha256.Sum256(normalizedRequest)
	requestHash := sum[:]
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, uuid.UUID{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	existing, err := lookupRouteIdempotency(ctx, tx, key)
	if err == nil {
		if !bytes.Equal(existing.RequestHash, requestHash) {
			return nil, uuid.UUID{}, authn.ErrClientTxnConflict
		}
		var payload map[string]any
		if err := json.Unmarshal(existing.ResponseJSON, &payload); err != nil {
			return nil, uuid.UUID{}, err
		}
		_, incidentID, err := sessionStatusTx(ctx, tx, sessionID)
		if err != nil {
			return nil, uuid.UUID{}, err
		}
		return payload, incidentID, tx.Commit(ctx)
	}
	if !errors.Is(err, authn.ErrNotFound) {
		return nil, uuid.UUID{}, err
	}
	_, incidentID, err := sessionStatusTx(ctx, tx, sessionID)
	if err != nil {
		return nil, uuid.UUID{}, err
	}
	payload, err := mutate(ctx, tx, incidentID)
	if err != nil {
		return nil, uuid.UUID{}, err
	}
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, key, nil, requestHash, http.StatusOK, payload); err != nil {
		return nil, uuid.UUID{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, uuid.UUID{}, err
	}
	_ = unitID
	_ = now
	return payload, incidentID, nil
}

func unitResourceSQL() string {
	return `
SELECT import_unit_id, import_session_id, unit_status, locator_kind, locator, source_rect_a1,
       header_row_ref, data_start_row_ref, inferred_row_count, inferred_column_count,
       to_jsonb(warning_codes), mapping_fingerprint, approved_mapping_json, created_at, updated_at
  FROM import_units`
}

func unitStatusTx(ctx context.Context, tx pgx.Tx, sessionID uuid.UUID, unitID uuid.UUID) (string, error) {
	var status string
	if err := tx.QueryRow(ctx, `
SELECT unit_status
  FROM import_units
 WHERE import_session_id = $1
   AND import_unit_id = $2
 FOR UPDATE
`, sessionID, unitID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errNotFound
		}
		return "", err
	}
	return status, nil
}

func sessionStatusTx(ctx context.Context, tx pgx.Tx, sessionID uuid.UUID) (string, uuid.UUID, error) {
	var status string
	var incidentID uuid.UUID
	if err := tx.QueryRow(ctx, `
SELECT session_status, incident_id
  FROM import_sessions
 WHERE import_session_id = $1
 FOR UPDATE
`, sessionID).Scan(&status, &incidentID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", uuid.UUID{}, errSessionNotFound
		}
		return "", uuid.UUID{}, err
	}
	return status, incidentID, nil
}

func unitActionPayloadTx(ctx context.Context, tx pgx.Tx, sessionID uuid.UUID, unitID uuid.UUID) (map[string]any, error) {
	session, _, err := scanSessionResource(tx.QueryRow(ctx, `
SELECT import_session_id, incident_id, created_by_user_id, client_txn_id, assistant_profile,
       source_file_kind, original_filename, source_content_sha256, parser_profile_id, parser_version,
       session_status, discovery_job_id, apply_job_id, to_jsonb(selected_unit_ids),
       blocking_diagnostics_json, to_jsonb(nonblocking_warning_codes), created_at, updated_at
  FROM import_sessions
 WHERE import_session_id = $1
`, sessionID))
	if err != nil {
		return nil, err
	}
	unit, err := scanUnitResource(tx.QueryRow(ctx, unitResourceSQL()+` WHERE import_session_id = $1 AND import_unit_id = $2`, sessionID, unitID))
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"import_session_id": sessionID.String(),
		"session_status":    session["session_status"],
		"selected_unit_ids": session["selected_unit_ids"],
		"unit":              unit,
	}, nil
}

func refreshSessionStatusTx(ctx context.Context, tx pgx.Tx, sessionID uuid.UUID, now time.Time) error {
	var readyCount int
	var mappedCount int
	if err := tx.QueryRow(ctx, `
SELECT COUNT(*) FILTER (WHERE unit_status = 'ready'),
       COUNT(*) FILTER (WHERE unit_status IN ('mapped', 'selected'))
  FROM import_units
 WHERE import_session_id = $1
`, sessionID).Scan(&readyCount, &mappedCount); err != nil {
		return err
	}
	status := "discovered"
	if mappedCount > 0 {
		status = "mapped"
	}
	if readyCount > 0 {
		status = "ready_to_apply"
	}
	_, err := tx.Exec(ctx, `
UPDATE import_sessions
   SET session_status = $2,
       updated_at = $3
 WHERE import_session_id = $1
   AND session_status NOT IN ('applying', 'applied', 'partially_applied', 'failed', 'canceled')
`, sessionID, status, now.UTC())
	return err
}

func sessionStatusAndSelectionTx(ctx context.Context, tx pgx.Tx, sessionID uuid.UUID, explicit *[]uuid.UUID) (string, uuid.UUID, []uuid.UUID, error) {
	status, incidentID, err := sessionStatusTx(ctx, tx, sessionID)
	if err != nil {
		return "", uuid.UUID{}, nil, err
	}
	_, selected, err := sessionApplySelectionTx(ctx, tx, sessionID, explicit)
	return status, incidentID, selected, err
}

func sessionApplySelectionTx(ctx context.Context, tx pgx.Tx, sessionID uuid.UUID, explicit *[]uuid.UUID) (uuid.UUID, []uuid.UUID, error) {
	var incidentID uuid.UUID
	var selectedJSON []byte
	if err := tx.QueryRow(ctx, `
SELECT incident_id, to_jsonb(selected_unit_ids)
  FROM import_sessions
 WHERE import_session_id = $1
`, sessionID).Scan(&incidentID, &selectedJSON); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.UUID{}, nil, errSessionNotFound
		}
		return uuid.UUID{}, nil, err
	}
	if explicit != nil {
		return incidentID, append([]uuid.UUID(nil), (*explicit)...), nil
	}
	var selectedText []string
	if err := json.Unmarshal(selectedJSON, &selectedText); err != nil {
		return uuid.UUID{}, nil, err
	}
	selected := make([]uuid.UUID, 0, len(selectedText))
	for _, value := range selectedText {
		parsed, err := uuid.Parse(value)
		if err != nil {
			return uuid.UUID{}, nil, err
		}
		selected = append(selected, parsed)
	}
	return incidentID, selected, nil
}

func requireSelectedUnitsReadyTx(ctx context.Context, tx pgx.Tx, sessionID uuid.UUID, selected []uuid.UUID) error {
	rows, err := tx.Query(ctx, `
SELECT import_unit_id, unit_status, approved_mapping_json, locator_kind, locator, COALESCE(source_rect_a1, '')
  FROM import_units
 WHERE import_session_id = $1
   AND import_unit_id = ANY($2)
 ORDER BY discovery_sequence, import_unit_id
 FOR UPDATE
`, sessionID, selected)
	if err != nil {
		return err
	}
	defer rows.Close()
	seen := map[uuid.UUID]struct{}{}
	regions := make([]*selectedSourceRegion, 0, len(selected))
	for rows.Next() {
		var id uuid.UUID
		var status string
		var mapping []byte
		var locatorKind string
		var locator string
		var sourceRectA1 string
		if err := rows.Scan(&id, &status, &mapping, &locatorKind, &locator, &sourceRectA1); err != nil {
			return err
		}
		seen[id] = struct{}{}
		if status != "ready" || len(mapping) == 0 {
			return importApplyBlockedError("unit_not_ready")
		}
		var approved approvedMapping
		if err := json.Unmarshal(mapping, &approved); err != nil {
			return err
		}
		target, ok := lookupApprovedImportTarget(approved)
		if !ok || !target.readyCheckImportable() {
			if approved.targetKindOrDefault() == ImportTargetKindViewSchema {
				return importApplyBlockedError("target_view_schema_not_importable")
			}
			return importApplyBlockedError("target_kind_not_importable")
		}
		if approved.targetKindOrDefault() == ImportTargetKindViewSchema && !target.ownerCreateFacadeAvailable() {
			return importApplyBlockedError("owner_create_contract_unavailable")
		}
		if approved.targetKindOrDefault() != ImportTargetKindViewSchema && !target.ownerApplyFacadeAvailable() {
			return importApplyBlockedError("owner_apply_contract_unavailable")
		}
		region, err := sourceRegion(id, locatorKind, locator, sourceRectA1)
		if err != nil {
			return err
		}
		regions = append(regions, region)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(seen) != len(selected) {
		return importApplyBlockedError("unit_not_ready")
	}
	return validateSelectedUnitsDoNotOverlap(regions)
}

func importConflictError(reason string) error {
	return &stateConflictError{ReasonCode: reason}
}

func importApplyBlockedError(reason string) error {
	return &applyBlockedError{ReasonCode: reason}
}

func intPtr(value int) *int {
	return &value
}

func scanSessionResource(row pgx.Row) (map[string]any, uuid.UUID, error) {
	var sessionID uuid.UUID
	var incidentID uuid.UUID
	var createdBy uuid.UUID
	var clientTxnID string
	var assistantProfile string
	var sourceFileKind string
	var originalFilename string
	var sourceSHA string
	var parserProfileID string
	var parserVersion string
	var status string
	var discoveryJobID *uuid.UUID
	var applyJobID *uuid.UUID
	var selectedJSON []byte
	var blockingDiagnosticsJSON []byte
	var warningJSON []byte
	var createdAt time.Time
	var updatedAt time.Time
	if err := row.Scan(&sessionID, &incidentID, &createdBy, &clientTxnID, &assistantProfile, &sourceFileKind, &originalFilename, &sourceSHA, &parserProfileID, &parserVersion, &status, &discoveryJobID, &applyJobID, &selectedJSON, &blockingDiagnosticsJSON, &warningJSON, &createdAt, &updatedAt); err != nil {
		return nil, uuid.UUID{}, err
	}
	var selected []string
	if len(selectedJSON) > 0 {
		_ = json.Unmarshal(selectedJSON, &selected)
	}
	if selected == nil {
		selected = []string{}
	}
	var blockingDiagnostics []map[string]any
	if len(blockingDiagnosticsJSON) > 0 {
		_ = json.Unmarshal(blockingDiagnosticsJSON, &blockingDiagnostics)
	}
	if blockingDiagnostics == nil {
		blockingDiagnostics = []map[string]any{}
	}
	var warnings []string
	if len(warningJSON) > 0 {
		_ = json.Unmarshal(warningJSON, &warnings)
	}
	if warnings == nil {
		warnings = []string{}
	}
	resource := map[string]any{
		"import_session_id":         sessionID.String(),
		"incident_id":               incidentID.String(),
		"created_by_user_id":        createdBy.String(),
		"created_at":                createdAt,
		"source_file_kind":          sourceFileKind,
		"original_filename":         originalFilename,
		"source_content_sha256":     sourceSHA,
		"parser_profile_id":         parserProfileID,
		"parser_version":            parserVersion,
		"assistant_profile":         assistantProfile,
		"session_status":            status,
		"selected_unit_ids":         selected,
		"blocking_diagnostics":      blockingDiagnostics,
		"nonblocking_warning_codes": warnings,
	}
	_ = clientTxnID
	_ = discoveryJobID
	_ = applyJobID
	return resource, incidentID, nil
}

func scanUnitResource(row pgx.Row) (map[string]any, error) {
	var unitID uuid.UUID
	var sessionID uuid.UUID
	var status string
	var locatorKind string
	var locator string
	var sourceRect *string
	var headerRow *int
	var dataStart *int
	var rowCount *int
	var columnCount *int
	var warningJSON []byte
	var mappingFingerprint *string
	var approvedMapping []byte
	var createdAt time.Time
	var updatedAt time.Time
	if err := row.Scan(&unitID, &sessionID, &status, &locatorKind, &locator, &sourceRect, &headerRow, &dataStart, &rowCount, &columnCount, &warningJSON, &mappingFingerprint, &approvedMapping, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	// Retained outcomes written before the public-state correction remain readable
	// without rewriting their immutable cancellation journal or committed effects.
	if status == "canceled" {
		status = "failed"
	}
	var warnings []string
	if len(warningJSON) > 0 {
		_ = json.Unmarshal(warningJSON, &warnings)
	}
	if warnings == nil {
		warnings = []string{}
	}
	var locatorResource any = locator
	if locatorKind == "csv_file" {
		locatorResource = map[string]any{"file": "source"}
	} else if strings.HasPrefix(locator, "{") {
		var decoded map[string]any
		if err := json.Unmarshal([]byte(locator), &decoded); err == nil {
			locatorResource = decoded
		}
	}
	resource := map[string]any{
		"import_unit_id":        unitID.String(),
		"import_session_id":     sessionID.String(),
		"unit_status":           status,
		"locator_kind":          locatorKind,
		"locator":               locatorResource,
		"source_rect_a1":        optionalMetadata(sourceRect),
		"header_row_ref":        optionalMetadata(headerRow),
		"data_start_row_ref":    optionalMetadata(dataStart),
		"inferred_row_count":    optionalMetadata(rowCount),
		"inferred_column_count": optionalMetadata(columnCount),
		"warning_codes":         warnings,
	}
	_ = createdAt
	_ = updatedAt
	if mappingFingerprint != nil {
		resource["mapping_fingerprint"] = *mappingFingerprint
	}
	if len(approvedMapping) > 0 {
		resource["approved_mapping"] = json.RawMessage(approvedMapping)
	}
	return resource, nil
}

func previewTruncated(unit map[string]any, previewRows any) bool {
	rowCount, ok := intFromAny(unit["inferred_row_count"])
	if !ok {
		return false
	}
	switch rows := previewRows.(type) {
	case []any:
		return rowCount > len(rows)
	case []map[string]any:
		return rowCount > len(rows)
	default:
		return false
	}
}

func intFromAny(value any) (int, bool) {
	switch typed := value.(type) {
	case int:
		return typed, true
	case int32:
		return int(typed), true
	case int64:
		return int(typed), true
	case float64:
		if typed == float64(int(typed)) {
			return int(typed), true
		}
		return 0, false
	default:
		return 0, false
	}
}

func projectionMetadata(unit discoveredUnit, value int) any {
	if unit.SourceRectA1 == "" {
		return nil
	}
	return value
}

func optionalMetadata[T any](value *T) any {
	if value == nil {
		return nil
	}
	return *value
}
