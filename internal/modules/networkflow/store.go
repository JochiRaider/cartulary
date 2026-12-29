package networkflow

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type store struct {
	*graphSourceReadStore
	tableIDEntropy       io.Reader
	pool                 dbport.DB
	limits               EffectiveLimits
	incidentLocks        IncidentLockPort
	audit                auditAppender
	indicators           IndicatorParticipationPort
	safeDigester         safeDigester
	resourceIntents      ResourceIntentAppender
	importedAttributions sourceport.PortableAttributionResolver
}

type storeOption func(*store)

func withImportedAttributions(resolver sourceport.PortableAttributionResolver) storeOption {
	return func(s *store) { s.importedAttributions = resolver }
}

func withOwnerParticipants(incidentLocks IncidentLockPort, indicatorParticipant IndicatorParticipationPort) storeOption {
	return func(s *store) {
		s.incidentLocks = incidentLocks
		s.indicators = indicatorParticipant
	}
}

func withTableIDEntropy(reader io.Reader) storeOption {
	return func(s *store) { s.tableIDEntropy = newEntropyReader(reader) }
}

func withSafeDigester(digester safeDigester) storeOption {
	return func(s *store) { s.safeDigester = digester }
}

func withResourceIntentAppender(appender ResourceIntentAppender) storeOption {
	return func(s *store) { s.resourceIntents = appender }
}

type tableRecord struct {
	TableID                    string
	IncidentID                 uuid.UUID
	DisplayName                string
	TableVersion               int64
	TableStatus                string
	CommittedSourceID          uuid.UUID
	SourceInterpretationSHA256 string
	SourceRawCellScalarLimit   int64
	SourceContentSHA256        string
	SourceFilenameDisplay      string
	SourceFilenameDigest       string
	SourceFilenameDigestKeyID  string
	MappingFingerprint         string
	SourceProfileID            string
	ParserProfileID            string
	RowCountAccepted           int64
	RowCountRejected           int64
	DiagnosticsTruncated       bool
	CreatedByUserID            uuid.UUID
	CreatedAt                  time.Time
	UpdatedAt                  time.Time
	DeletedAt                  *time.Time
	// UnmappedColumns is the table's retained unmapped source columns, stored
	// once for all of its rows (unmapped_storage.go).
	UnmappedColumns unmappedColumns
	// DirectionEvidenceInputs is the table's direction-evidence inputs, stored
	// once for all of its rows (row_storage.go).
	DirectionEvidenceInputs directionEvidenceInputs
}

type flowRow struct {
	Direction flowDirection
	// DirectionEvidence is the public direction_evidence object. Readers that
	// present a row rebuild it from Evidence and the row's table; it is nil
	// until then.
	DirectionEvidence json.RawMessage
	// Evidence is the row's stored part of its direction evidence.
	Evidence                  storedDirectionEvidence
	RowID                     string
	NetworkFlowTableID        string
	IncidentID                uuid.UUID
	SourceRowNumber           int64
	SourceRowDigestSHA256     string
	NormalizedRowDigestSHA256 string
	MappingFingerprint        string
	FlowStartUTC              time.Time
	FlowEndUTC                time.Time
	EndpointAIP               string
	EndpointBIP               string
	EndpointAPort             *int32
	EndpointBPort             *int32
	IPProtocol                int32
	BytesCount                string
	PacketsCount              string
	ExporterID                *string
	InputInterface            *string
	OutputInterface           *string
	TCPFlags                  *int32
	ApplicationLabel          *string
	// UnmappedRaw is the public unmapped_raw object. Readers that present a
	// row rebuild it from UnmappedValues and the table's columns; it is nil
	// until then.
	UnmappedRaw json.RawMessage
	// UnmappedValues is the stored form: non-empty unmapped values by ordinal.
	UnmappedValues json.RawMessage
	// ObservationSourceRef is the public observation_source_ref object, rebuilt
	// with the other public objects from the row's table; rows store none.
	ObservationSourceRef json.RawMessage
	CreatedAt            time.Time
	CreatedByUserID      uuid.UUID
}

// flowFacts is what a filter, a sort, a graph and a row reference read of an
// accepted row. A graph query reads up to every accepted row of its tables, so
// its statement names these columns and no others (flowFactsColumnList), and
// what composes a graph takes this type: a member it lacks is one the
// statement did not load.
type flowFacts struct {
	Direction          flowDirection
	RowID              string
	NetworkFlowTableID string
	SourceRowNumber    int64
	MappingFingerprint string
	FlowStartUTC       time.Time
	FlowEndUTC         time.Time
	EndpointAIP        string
	EndpointBIP        string
	EndpointAPort      *int32
	EndpointBPort      *int32
	IPProtocol         int32
	BytesCount         string
	PacketsCount       string
	ExporterID         *string
	InputInterface     *string
	OutputInterface    *string
}

func (row flowRow) facts() flowFacts {
	return flowFacts{
		Direction: row.Direction, RowID: row.RowID, NetworkFlowTableID: row.NetworkFlowTableID,
		SourceRowNumber: row.SourceRowNumber, MappingFingerprint: row.MappingFingerprint,
		FlowStartUTC: row.FlowStartUTC, FlowEndUTC: row.FlowEndUTC,
		EndpointAIP: row.EndpointAIP, EndpointBIP: row.EndpointBIP,
		EndpointAPort: row.EndpointAPort, EndpointBPort: row.EndpointBPort, IPProtocol: row.IPProtocol,
		BytesCount: row.BytesCount, PacketsCount: row.PacketsCount,
		ExporterID: row.ExporterID, InputInterface: row.InputInterface, OutputInterface: row.OutputInterface,
	}
}

type rejectedRowDiagnostic struct {
	DiagnosticID        string          `json:"diagnostic_id"`
	SourceRowNumber     int64           `json:"source_row_number"`
	SourceColumnOrdinal *int64          `json:"source_column_ordinal"`
	RawHeaderSHA256     *string         `json:"raw_header_sha256"`
	FieldKey            *string         `json:"field_key"`
	ErrorCode           string          `json:"error_code"`
	ReasonCode          string          `json:"reason_code"`
	SafeSample          *string         `json:"safe_sample"`
	RawValueSHA256      *string         `json:"raw_value_sha256"`
	MessageKey          string          `json:"message_key"`
	MessageArgs         json.RawMessage `json:"message_args"`
	Message             string          `json:"message"`
	LimitName           *string         `json:"limit_name"`
	LimitValue          *int64          `json:"limit_value"`
	ActualValue         *int64          `json:"actual_value"`
}

type createTableParams struct {
	IncidentID                uuid.UUID
	ActorUserID               uuid.UUID
	ImportSessionID           uuid.UUID
	ImportUnitID              uuid.UUID
	CommittedSourceID         uuid.UUID
	SourceRawCellScalarLimit  int64
	ClientTxnID               string
	RequestID                 string
	SourceContentSHA256       string
	OriginalFilename          string
	SourceFilenameDigest      string
	SourceFilenameDigestKeyID string
	MappingFingerprint        string
	SourceProfileID           string
	ParserProfileID           string
	DisplayNameOverride       *string
	UnmappedColumns           unmappedColumns
	DirectionEvidenceInputs   directionEvidenceInputs
	// ImportRows runs the import's single validating pass (§9.2). It hands
	// each accepted row to visit in source order while COPY consumes earlier
	// ones, and returns the pass's summary. Any statement it needs runs
	// through gate, which hands it the borrowed connection between COPY
	// statements. Callers outside the import copy may pass a nil gate.
	ImportRows func(gate rowSourceGate, visit func(normalizedRow) error) (importSummary, error)
	Now        time.Time
}

// importSummary is what an import's single pass learns about its table:
// publication writes it, together with the final display name.
type importSummary struct {
	RowCountAccepted           int64
	RowCountRejected           int64
	SourceInterpretationSHA256 string
	Diagnostics                []rejectedRowDiagnostic
	DiagnosticsTruncated       bool
}

// unpublishedSummary stands in for the pass's summary while the table is
// unpublished. It satisfies the table's checks, and publication replaces it
// before the creating transaction can commit.
var unpublishedSummary = importSummary{RowCountAccepted: 1, SourceInterpretationSHA256: strings.Repeat("0", 64)}

type renameTableParams struct {
	IncidentID       uuid.UUID
	ActorUserID      uuid.UUID
	TableID          string
	BaseTableVersion int64
	DisplayName      string
	ClientTxnID      string
	RequestID        string
	SafeDigester     safeDigester
	Now              time.Time
}

type softDeleteTableParams struct {
	IncidentID       uuid.UUID
	ActorUserID      uuid.UUID
	TableID          string
	BaseTableVersion int64
	ClientTxnID      string
	RequestID        string
	Now              time.Time
}

type retainedCounts struct {
	Active   int64
	Retained int64
}

func newStore(pool dbport.DB, limits EffectiveLimits, options ...storeOption) *store {
	store := &store{
		graphSourceReadStore: &graphSourceReadStore{reader: pool},
		pool:                 pool,
		limits:               limits,
		audit:                administrativeAuditWriter{},
		tableIDEntropy:       newEntropyReader(nil),
	}
	for _, option := range options {
		option(store)
	}
	return store
}

// CreateTableTx runs an import's single pass (NF-REQ-062a) before it takes the
// incident lock (REQ-03-168). It inserts the table unpublished, copies the
// rows the pass accepts and inserts the retained diagnostics. Until commit,
// the new table and its rows are invisible to every other transaction, and
// the provisional display name equal to the table's own unique ID contends on
// no active name. Publication then takes the incident lock, which serializes
// it with every other incident-scoped Network Flow mutation, to recheck the
// retained-table limits against committed state, allocate the final display
// name, write the pass's summary, and append the audit event. The unlocked
// prechecks only fail fast; the locked checks are authoritative.
func (s *store) CreateTableTx(ctx context.Context, tx pgx.Tx, params createTableParams) (tableRecord, error) {
	rowContext, err := validatedRowImportContext(params)
	if err != nil {
		return tableRecord{}, err
	}
	now := rowContext.createdAt
	if _, err := s.publicationDisplayNameTx(ctx, tx, params, ""); err != nil {
		return tableRecord{}, err
	}
	parserProfileID := rowContext.parserProfile
	sourceFilenameDisplay := sanitizeSourceFilenameDisplay(params.OriginalFilename)
	tableID, err := s.insertUnpublishedTableTx(ctx, tx, insertTableParams{
		IncidentID:                 params.IncidentID,
		CommittedSourceID:          params.CommittedSourceID,
		SourceInterpretationSHA256: unpublishedSummary.SourceInterpretationSHA256,
		SourceRawCellScalarLimit:   params.SourceRawCellScalarLimit,
		SourceContentSHA256:        params.SourceContentSHA256,
		SourceFilenameDisplay:      sourceFilenameDisplay,
		SourceFilenameDigest:       params.SourceFilenameDigest,
		SourceFilenameDigestKeyID:  params.SourceFilenameDigestKeyID,
		MappingFingerprint:         params.MappingFingerprint,
		SourceProfileID:            params.SourceProfileID,
		ParserProfileID:            parserProfileID,
		RowCountAccepted:           unpublishedSummary.RowCountAccepted,
		RowCountRejected:           unpublishedSummary.RowCountRejected,
		DiagnosticsTruncated:       unpublishedSummary.DiagnosticsTruncated,
		CreatedByUserID:            params.ActorUserID,
		CreatedAt:                  now,
		UnmappedColumns:            params.UnmappedColumns,
		DirectionEvidenceInputs:    rowContext.evidenceInputs,
	})
	if err != nil {
		return tableRecord{}, err
	}
	summary, err := insertRowsTx(ctx, tx, tableID, params, rowContext)
	if err != nil {
		return tableRecord{}, err
	}
	if summary.RowCountAccepted <= 0 {
		return tableRecord{}, errNoAcceptedRows
	}
	if summary.RowCountRejected < 0 || !validLowerSHA256(summary.SourceInterpretationSHA256) {
		return tableRecord{}, errInvalidImportContext
	}
	if err := insertDiagnosticsTx(ctx, tx, tableID, params.IncidentID, summary.Diagnostics, now); err != nil {
		return tableRecord{}, err
	}
	if err := s.lockIncidentTx(ctx, tx, params.IncidentID); err != nil {
		return tableRecord{}, err
	}
	displayName, err := s.publicationDisplayNameTx(ctx, tx, params, tableID)
	if err != nil {
		return tableRecord{}, err
	}
	table, err := publishTableTx(ctx, tx, params.IncidentID, tableID, displayName, summary)
	if err != nil {
		return tableRecord{}, err
	}
	if params.ClientTxnID != "" && params.ActorUserID != uuid.Nil {
		if err := s.appendAuditEventTx(ctx, tx, networkFlowAuditEvent{
			ActorUserID: &params.ActorUserID,
			IncidentID:  &params.IncidentID,
			EventKind:   "network_flow_table_created",
			ClientTxnID: optionalStringPtr(params.ClientTxnID),
			RequestID:   optionalStringPtr(params.RequestID),
			AfterJSON: map[string]any{
				"incident_id":                    params.IncidentID.String(),
				"actor_user_id":                  params.ActorUserID.String(),
				"network_flow_table_id":          table.TableID,
				"source_filename_digest":         table.SourceFilenameDigest,
				"source_filename_digest_key_id":  table.SourceFilenameDigestKeyID,
				"source_content_sha256":          table.SourceContentSHA256,
				"source_profile_id":              table.SourceProfileID,
				"parser_profile_id":              table.ParserProfileID,
				"mapping_fingerprint":            table.MappingFingerprint,
				"row_count_accepted":             table.RowCountAccepted,
				"row_count_rejected":             table.RowCountRejected,
				"network_flow.audit_event_code":  "network_flow_table_created",
				"network_flow.audit_resource_id": table.TableID,
			},
		}); err != nil {
			return tableRecord{}, err
		}
	}
	return table, nil
}

func (s *store) renameTableTx(ctx context.Context, tx pgx.Tx, params renameTableParams) (tableRecord, error) {
	now := normalizedNow(params.Now)
	if err := s.lockIncidentTx(ctx, tx, params.IncidentID); err != nil {
		return tableRecord{}, err
	}
	table, err := getTable(ctx, tx, params.IncidentID, params.TableID, true)
	if err != nil {
		return tableRecord{}, err
	}
	if table.TableStatus != tableStatusActive {
		return tableRecord{}, errTableNotActive
	}
	if table.TableVersion != params.BaseTableVersion {
		return tableRecord{}, &tableVersionConflictError{TableID: params.TableID, BaseTableVersion: params.BaseTableVersion, CurrentTableVersion: table.TableVersion}
	}
	displayName, err := normalizeExplicitDisplayName(params.DisplayName)
	if err != nil {
		return tableRecord{}, err
	}
	if displayName == table.DisplayName {
		return s.resolveTableAuthor(ctx, tx, table)
	}
	existingNames, err := activeDisplayNamesTx(ctx, tx, params.IncidentID, params.TableID)
	if err != nil {
		return tableRecord{}, err
	}
	if _, exists := existingNames[displayName]; exists {
		return tableRecord{}, &invalidDisplayNameError{ReasonCode: "duplicate_display_name", NormalizedLength: len([]rune(displayName))}
	}
	updated, err := s.updateTableNameTx(ctx, tx, params.IncidentID, params.TableID, displayName, now)
	if err != nil {
		return tableRecord{}, err
	}
	if params.ClientTxnID != "" && params.ActorUserID != uuid.Nil {
		digester := params.SafeDigester
		if digester == nil {
			digester = s.safeDigester
		}
		if digester == nil {
			return tableRecord{}, fmt.Errorf("network flow safe digester unavailable")
		}
		oldDigest, keyID, err := digester.Digest("table_display_name", table.DisplayName)
		if err != nil {
			return tableRecord{}, err
		}
		newDigest, newKeyID, err := digester.Digest("table_display_name", updated.DisplayName)
		if err != nil {
			return tableRecord{}, err
		}
		if newKeyID != keyID {
			return tableRecord{}, fmt.Errorf("network flow safe-digest epoch changed during table rename")
		}
		if err := s.appendAuditEventTx(ctx, tx, networkFlowAuditEvent{
			ActorUserID: &params.ActorUserID,
			IncidentID:  &params.IncidentID,
			EventKind:   "network_flow_table_renamed",
			ClientTxnID: optionalStringPtr(params.ClientTxnID),
			RequestID:   optionalStringPtr(params.RequestID),
			BeforeJSON: map[string]any{
				"incident_id":                    params.IncidentID.String(),
				"actor_user_id":                  params.ActorUserID.String(),
				"network_flow_table_id":          table.TableID,
				"display_name_digest":            oldDigest,
				"display_name_digest_key_id":     keyID,
				"table_version":                  table.TableVersion,
				"network_flow.audit_event_code":  "network_flow_table_renamed",
				"network_flow.audit_resource_id": table.TableID,
			},
			AfterJSON: map[string]any{
				"incident_id":                    params.IncidentID.String(),
				"actor_user_id":                  params.ActorUserID.String(),
				"network_flow_table_id":          updated.TableID,
				"old_display_name_digest":        oldDigest,
				"new_display_name_digest":        newDigest,
				"display_name_digest_key_id":     keyID,
				"table_version":                  updated.TableVersion,
				"network_flow.audit_event_code":  "network_flow_table_renamed",
				"network_flow.audit_resource_id": updated.TableID,
			},
		}); err != nil {
			return tableRecord{}, err
		}
	}
	return updated, nil
}

func (s *store) softDeleteTableTx(ctx context.Context, tx pgx.Tx, params softDeleteTableParams) (tableRecord, error) {
	now := normalizedNow(params.Now)
	if err := s.lockIncidentTx(ctx, tx, params.IncidentID); err != nil {
		return tableRecord{}, err
	}
	table, err := getTable(ctx, tx, params.IncidentID, params.TableID, true)
	if err != nil {
		return tableRecord{}, err
	}
	if table.TableStatus != tableStatusActive {
		return tableRecord{}, errTableNotActive
	}
	if table.TableVersion != params.BaseTableVersion {
		return tableRecord{}, &tableVersionConflictError{TableID: params.TableID, BaseTableVersion: params.BaseTableVersion, CurrentTableVersion: table.TableVersion}
	}
	deleted, err := s.updateTableSoftDeletedTx(ctx, tx, params.IncidentID, params.TableID, now)
	if err != nil {
		return tableRecord{}, err
	}
	if params.ClientTxnID != "" && params.ActorUserID != uuid.Nil {
		if err := s.appendAuditEventTx(ctx, tx, networkFlowAuditEvent{
			ActorUserID: &params.ActorUserID,
			IncidentID:  &params.IncidentID,
			EventKind:   "network_flow_table_soft_deleted",
			ClientTxnID: optionalStringPtr(params.ClientTxnID),
			RequestID:   optionalStringPtr(params.RequestID),
			BeforeJSON: map[string]any{
				"incident_id":                    params.IncidentID.String(),
				"actor_user_id":                  params.ActorUserID.String(),
				"network_flow_table_id":          table.TableID,
				"table_version":                  table.TableVersion,
				"table_status":                   table.TableStatus,
				"network_flow.audit_event_code":  "network_flow_table_soft_deleted",
				"network_flow.audit_resource_id": table.TableID,
			},
			AfterJSON: map[string]any{
				"incident_id":                    params.IncidentID.String(),
				"actor_user_id":                  params.ActorUserID.String(),
				"network_flow_table_id":          deleted.TableID,
				"table_version":                  deleted.TableVersion,
				"row_count_accepted":             deleted.RowCountAccepted,
				"row_count_rejected":             deleted.RowCountRejected,
				"network_flow.audit_event_code":  "network_flow_table_soft_deleted",
				"network_flow.audit_resource_id": deleted.TableID,
			},
		}); err != nil {
			return tableRecord{}, err
		}
	}
	return deleted, nil
}

// GetAcceptedRow reads one immutable source row after active-table admission.
func (s *store) GetAcceptedRow(ctx context.Context, incidentID uuid.UUID, tableID, rowID string) (flowRow, error) {
	table, err := s.GetActiveTable(ctx, incidentID, tableID)
	if err != nil {
		return flowRow{}, err
	}
	row, err := scanFlowRow(s.pool.QueryRow(ctx, `
SELECT `+flowRowColumnList()+`
  FROM network_flow_rows
 WHERE incident_id = $1 AND network_flow_table_id = $2 AND network_flow_row_id = $3
   AND EXISTS (SELECT 1 FROM network_flow_tables
                WHERE incident_id = $1 AND network_flow_table_id = $2 AND table_status = 'active')
`, incidentID, tableID, rowID))
	if errors.Is(err, pgx.ErrNoRows) {
		// Distinguish a source deleted during lookup from a missing row.
		if _, stateErr := s.GetActiveTable(ctx, incidentID, tableID); stateErr != nil {
			return flowRow{}, stateErr
		}
	}
	if err != nil {
		return row, err
	}
	values := []flowRow{row}
	if err := table.presentRow(&values[0]); err != nil {
		return flowRow{}, fmt.Errorf("rebuild network flow row objects: %w", err)
	}
	err = s.resolveRowAuthors(ctx, incidentID, values)
	return values[0], err
}

type graphContributorPredicate struct {
	Semantics                edgeSemantics
	Kind                     string
	EndpointValue            string
	SourceEndpointValue      string
	DestinationEndpointValue string
	Protocol                 int32
	DestinationPort          *int32
	BucketStartUTC           *time.Time
	BucketEndUTC             *time.Time
}

type insertTableParams struct {
	IncidentID                 uuid.UUID
	DisplayName                string
	CommittedSourceID          uuid.UUID
	SourceInterpretationSHA256 string
	SourceRawCellScalarLimit   int64
	SourceContentSHA256        string
	SourceFilenameDisplay      string
	SourceFilenameDigest       string
	SourceFilenameDigestKeyID  string
	MappingFingerprint         string
	SourceProfileID            string
	ParserProfileID            string
	RowCountAccepted           int64
	RowCountRejected           int64
	DiagnosticsTruncated       bool
	CreatedByUserID            uuid.UUID
	CreatedAt                  time.Time
	UnmappedColumns            unmappedColumns
	DirectionEvidenceInputs    directionEvidenceInputs
}

// publicationDisplayNameTx checks the retained-table limits and allocates the
// display name against active tables other than excludedTableID. Only a caller
// holding the incident lock observes a result that publication may rely on.
func (s *store) publicationDisplayNameTx(ctx context.Context, tx pgx.Tx, params createTableParams, excludedTableID string) (string, error) {
	counts, err := retainedCountsTx(ctx, tx, params.IncidentID, excludedTableID)
	if err != nil {
		return "", err
	}
	if counts.Active >= s.limits.MaxActiveTablesPerIncident {
		return "", &tableLimitError{IncidentID: params.IncidentID, LimitName: "network_flow.max_active_tables_per_incident", Limit: s.limits.MaxActiveTablesPerIncident, Current: counts.Active}
	}
	if counts.Retained >= s.limits.MaxRetainedTablesPerIncident {
		return "", &tableLimitError{IncidentID: params.IncidentID, LimitName: "network_flow.max_retained_tables_per_incident", Limit: s.limits.MaxRetainedTablesPerIncident, Current: counts.Retained}
	}
	existingNames, err := activeDisplayNamesTx(ctx, tx, params.IncidentID, excludedTableID)
	if err != nil {
		return "", err
	}
	return finalDisplayName(params, existingNames)
}

// insertUnpublishedTableTx inserts a table whose provisional display name is
// its own generated ID, unique by construction among active names.
func (s *store) insertUnpublishedTableTx(ctx context.Context, tx pgx.Tx, params insertTableParams) (string, error) {
	for attempt := 0; attempt < 8; attempt++ {
		tableID, err := newTableID(s.tableIDEntropy)
		if err != nil {
			return "", err
		}
		params.DisplayName = tableID
		_, err = insertTableTx(ctx, tx, tableID, params)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return "", err
		}
		return tableID, nil
	}
	return "", errIDGenerationFailed
}

// publishTableTx assigns the final name and the pass's summary to a table
// created in this transaction. It is part of creation, so the version and
// timestamps stay.
func publishTableTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, tableID string, displayName string, summary importSummary) (tableRecord, error) {
	table, err := scanTable(tx.QueryRow(ctx, `
UPDATE network_flow_tables
   SET display_name = $3,
       row_count_accepted = $4,
       row_count_rejected = $5,
       diagnostics_truncated = $6,
       source_interpretation_sha256 = $7
 WHERE incident_id = $1
   AND network_flow_table_id = $2
   AND table_version = 1
   AND table_status = 'active'
RETURNING `+tableColumnList(), incidentID, tableID, displayName, summary.RowCountAccepted, summary.RowCountRejected, summary.DiagnosticsTruncated, summary.SourceInterpretationSHA256))
	if err != nil {
		return tableRecord{}, fmt.Errorf("publish network flow table: %w", err)
	}
	return table, nil
}

func insertTableTx(ctx context.Context, tx pgx.Tx, tableID string, params insertTableParams) (tableRecord, error) {
	unmappedColumns, err := params.UnmappedColumns.storedJSON()
	if err != nil {
		return tableRecord{}, fmt.Errorf("encode network flow unmapped columns: %w", err)
	}
	evidenceInputs, err := params.DirectionEvidenceInputs.storedJSON()
	if err != nil {
		return tableRecord{}, fmt.Errorf("encode network flow direction evidence inputs: %w", err)
	}
	row := tx.QueryRow(ctx, `
INSERT INTO network_flow_tables (
    network_flow_table_id, incident_id, display_name, table_version, table_status,
    committed_source_id, source_interpretation_sha256, source_content_sha256,
    source_filename_display, source_filename_digest, source_filename_digest_key_id,
    mapping_fingerprint, source_profile_id, parser_profile_id, row_count_accepted,
    row_count_rejected, diagnostics_truncated, created_by_user_id, created_at, updated_at, source_raw_cell_scalar_limit,
    unmapped_source_columns, direction_evidence_inputs
) VALUES (
    $1, $2, $3, 1, 'active', $4, $5, $6, $7, $8, $9, $10, $11, $12,
    $13, $14, $15, $16, $17, $17, $18, $19, $20
)
ON CONFLICT ON CONSTRAINT network_flow_tables_pkey DO NOTHING
RETURNING `+tableColumnList(), tableID, params.IncidentID, params.DisplayName, params.CommittedSourceID, params.SourceInterpretationSHA256, params.SourceContentSHA256, params.SourceFilenameDisplay, params.SourceFilenameDigest, params.SourceFilenameDigestKeyID, params.MappingFingerprint, params.SourceProfileID, params.ParserProfileID, params.RowCountAccepted, params.RowCountRejected, params.DiagnosticsTruncated, params.CreatedByUserID, params.CreatedAt, params.SourceRawCellScalarLimit, string(unmappedColumns), string(evidenceInputs))
	table, err := scanTable(row)
	if err != nil {
		return tableRecord{}, fmt.Errorf("insert network flow table: %w", err)
	}
	return table, nil
}

func (s *store) updateTableNameTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, tableID string, displayName string, now time.Time) (tableRecord, error) {
	row := tx.QueryRow(ctx, `
UPDATE network_flow_tables
   SET display_name = $3,
       table_version = table_version + 1,
       updated_at = $4
 WHERE incident_id = $1
   AND network_flow_table_id = $2
RETURNING `+tableColumnList(), incidentID, tableID, displayName, now)
	table, err := scanTable(row)
	if err != nil {
		return tableRecord{}, fmt.Errorf("rename network flow table: %w", err)
	}
	if err := s.appendTableResourceIntentTx(ctx, tx, table, "invalidate", "renamed"); err != nil {
		return tableRecord{}, err
	}
	return s.resolveTableAuthor(ctx, tx, table)
}

func (s *store) updateTableSoftDeletedTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, tableID string, now time.Time) (tableRecord, error) {
	row := tx.QueryRow(ctx, `
UPDATE network_flow_tables
   SET table_status = 'soft_deleted',
       table_version = table_version + 1,
       updated_at = $3,
       deleted_at = $3
 WHERE incident_id = $1
   AND network_flow_table_id = $2
RETURNING `+tableColumnList(), incidentID, tableID, now)
	table, err := scanTable(row)
	if err != nil {
		return tableRecord{}, fmt.Errorf("soft delete network flow table: %w", err)
	}
	if err := s.appendTableResourceIntentTx(ctx, tx, table, "remove", "soft_deleted"); err != nil {
		return tableRecord{}, err
	}
	return s.resolveTableAuthor(ctx, tx, table)
}

// insertRowsTx streams the accepted rows into COPY while the import's single
// pass is still producing them (rowCopyPipeline), so validation and
// PostgreSQL's insert work overlap instead of alternating per batch. It
// returns the pass's summary, whose accepted count must equal the rows copied.
func insertRowsTx(ctx context.Context, tx pgx.Tx, tableID string, params createTableParams, rowContext rowImportContext) (importSummary, error) {
	var count, lastRow int64
	var summary importSummary
	pipeline := newRowCopyPipeline()
	err := pipeline.run(ctx, tx, retainedFlowRowColumns, func(gate rowSourceGate) error {
		var err error
		summary, err = params.ImportRows(gate, func(normalized normalizedRow) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if normalized.SourceRowNumber <= lastRow {
				return errSourceChanged
			}
			lastRow = normalized.SourceRowNumber
			count++
			row, err := rowContext.persistedRow(tableID, normalized)
			if err != nil {
				return err
			}
			arguments := retainedFlowRowValues(row)
			return pipeline.push(arguments, retainedFlowRowSize(arguments))
		})
		return err
	})
	if err != nil {
		return importSummary{}, err
	}
	if count != summary.RowCountAccepted {
		return importSummary{}, errSourceChanged
	}
	return summary, nil
}

var retainedFlowRowColumns = []string{
	"network_flow_row_id", "network_flow_table_id", "incident_id", "source_row_number",
	"source_row_digest_sha256", "normalized_row_digest_sha256", "mapping_fingerprint",
	"flow_start_utc", "flow_end_utc", "endpoint_a_ip", "endpoint_b_ip", "endpoint_a_port", "endpoint_b_port", "ip_protocol",
	"bytes_count", "packets_count", "exporter_id", "input_interface", "output_interface",
	"tcp_flags", "application_label", "unmapped_values", "created_at", "created_by_user_id",
	"direction_kind", "from_endpoint", "direction_reason",
	"direction_first_endpoint", "direction_first_role", "direction_second_role", "direction_input_value_digests",
}

func retainedFlowRowValues(row flowRow) []any {
	return []any{row.RowID, row.NetworkFlowTableID, row.IncidentID, row.SourceRowNumber, row.SourceRowDigestSHA256, row.NormalizedRowDigestSHA256, row.MappingFingerprint, row.FlowStartUTC, row.FlowEndUTC, row.EndpointAIP, row.EndpointBIP, nullableInt32(row.EndpointAPort), nullableInt32(row.EndpointBPort), row.IPProtocol, row.BytesCount, row.PacketsCount, row.ExporterID, row.InputInterface, row.OutputInterface, nullableInt32(row.TCPFlags), row.ApplicationLabel, string(row.UnmappedValues), row.CreatedAt, row.CreatedByUserID, row.Direction.Kind, row.Direction.FromEndpoint, row.Direction.Reason, row.Evidence.FirstEndpoint, row.Evidence.FirstRole, row.Evidence.SecondRole, row.Evidence.InputValueDigests}
}

// retainedFlowRowSize estimates one row's encoded size for batch and queue bounds.
func retainedFlowRowSize(arguments []any) int {
	size := len(arguments) * 128
	for _, argument := range arguments {
		switch value := argument.(type) {
		case string:
			size += len(value)
		case *string:
			if value != nil {
				size += len(*value)
			}
		}
	}
	return size
}

func insertDiagnosticsTx(ctx context.Context, tx pgx.Tx, tableID string, incidentID uuid.UUID, diagnostics []rejectedRowDiagnostic, now time.Time) error {
	ordered := append([]rejectedRowDiagnostic(nil), diagnostics...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return compareDiagnostics(ordered[i], ordered[j]) < 0
	})
	for _, diagnostic := range ordered {
		messageArgs := diagnostic.MessageArgs
		if len(messageArgs) == 0 {
			messageArgs = json.RawMessage(`{}`)
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO network_flow_rejected_row_diagnostics (
    diagnostic_id, network_flow_table_id, incident_id, source_row_number,
    source_column_ordinal, raw_header_sha256, field_key, error_code, reason_code,
    safe_sample, raw_value_sha256, message_key, message_args, message,
    limit_name, limit_value, actual_value, created_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13::jsonb, $14, $15, $16, $17, $18
)
`, diagnostic.DiagnosticID, tableID, incidentID, diagnostic.SourceRowNumber, diagnostic.SourceColumnOrdinal, diagnostic.RawHeaderSHA256, diagnostic.FieldKey, diagnostic.ErrorCode, diagnostic.ReasonCode, diagnostic.SafeSample, diagnostic.RawValueSHA256, diagnostic.MessageKey, string(messageArgs), diagnostic.Message, diagnostic.LimitName, diagnostic.LimitValue, diagnostic.ActualValue, now); err != nil {
			return fmt.Errorf("insert network flow rejected-row diagnostic %s: %w", diagnostic.DiagnosticID, err)
		}
	}
	return nil
}

func finalDisplayName(params createTableParams, existingNames map[string]struct{}) (string, error) {
	if params.DisplayNameOverride == nil {
		return deriveTableDisplayName(params.OriginalFilename, existingNames)
	}
	displayName, err := normalizeExplicitDisplayName(*params.DisplayNameOverride)
	if err != nil {
		return "", err
	}
	if _, exists := existingNames[displayName]; exists {
		return "", &invalidDisplayNameError{ReasonCode: "duplicate_display_name", NormalizedLength: len([]rune(displayName))}
	}
	return displayName, nil
}

type tableQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

type retainedCountQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func getTable(ctx context.Context, querier tableQuerier, incidentID uuid.UUID, tableID string, forUpdate bool) (tableRecord, error) {
	query := tableSelectColumns() + `
  FROM network_flow_tables
 WHERE incident_id = $1
   AND network_flow_table_id = $2`
	if forUpdate {
		query += ` FOR UPDATE`
	}
	table, err := scanTable(querier.QueryRow(ctx, query, incidentID, tableID))
	if errors.Is(err, pgx.ErrNoRows) {
		return tableRecord{}, errTableNotFound
	}
	if err != nil {
		return tableRecord{}, fmt.Errorf("get network flow table: %w", err)
	}
	return table, nil
}

func (s *store) lockIncidentTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) error {
	if s.incidentLocks == nil {
		return fmt.Errorf("network flow incident lock participant unavailable")
	}
	found, err := s.incidentLocks.LockIncidentTx(ctx, tx, incidentID)
	if err != nil {
		return err
	}
	if !found {
		return errIncidentNotFound
	}
	return nil
}

func activeDisplayNamesTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, excludedTableID string) (map[string]struct{}, error) {
	rows, err := tx.Query(ctx, `
SELECT display_name
  FROM network_flow_tables
 WHERE incident_id = $1
   AND table_status = 'active'
   AND ($2 = '' OR network_flow_table_id <> $2)
 ORDER BY display_name ASC
`, incidentID, excludedTableID)
	if err != nil {
		return nil, fmt.Errorf("load active network flow display names: %w", err)
	}
	defer rows.Close()
	names := map[string]struct{}{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan active network flow display name: %w", err)
		}
		names[name] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("scan active network flow display names: %w", err)
	}
	return names, nil
}

func retainedCountsTx(ctx context.Context, querier retainedCountQuerier, incidentID uuid.UUID, excludedTableID string) (retainedCounts, error) {
	var counts retainedCounts
	err := querier.QueryRow(ctx, `
SELECT COUNT(*) FILTER (WHERE table_status = 'active') AS active_count,
       COUNT(*) FILTER (WHERE table_status IN ('active', 'soft_deleted')) AS retained_count
  FROM network_flow_tables
 WHERE incident_id = $1
   AND ($2 = '' OR network_flow_table_id <> $2)
`, incidentID, excludedTableID).Scan(&counts.Active, &counts.Retained)
	if err != nil {
		return retainedCounts{}, fmt.Errorf("count network flow retained tables: %w", err)
	}
	return counts, nil
}

func newTableID(entropy io.Reader) (string, error) {
	var bytes [16]byte
	if _, err := io.ReadFull(entropy, bytes[:]); err != nil {
		return "", fmt.Errorf("generate network flow table id: %w", err)
	}
	return "nft_" + hex.EncodeToString(bytes[:]), nil
}

func normalizedNow(value time.Time) time.Time {
	if value.IsZero() {
		return time.Now().UTC()
	}
	return value.UTC()
}

func tableSelectColumns() string {
	return `SELECT ` + tableColumnList()
}

func tableColumnList() string {
	return `network_flow_table_id, incident_id, display_name, table_version, table_status,
       committed_source_id, source_raw_cell_scalar_limit, source_interpretation_sha256, source_content_sha256,
       source_filename_display, source_filename_digest, source_filename_digest_key_id,
       mapping_fingerprint, source_profile_id, parser_profile_id, row_count_accepted,
       row_count_rejected, diagnostics_truncated, created_by_user_id, created_at, updated_at, deleted_at,
       unmapped_source_columns, direction_evidence_inputs`
}

func scanTable(row pgx.Row) (tableRecord, error) {
	var record tableRecord
	var deletedAt pgtype.Timestamptz
	var unmappedColumns, evidenceInputs []byte
	if err := row.Scan(
		&record.TableID,
		&record.IncidentID,
		&record.DisplayName,
		&record.TableVersion,
		&record.TableStatus,
		&record.CommittedSourceID,
		&record.SourceRawCellScalarLimit,
		&record.SourceInterpretationSHA256,
		&record.SourceContentSHA256,
		&record.SourceFilenameDisplay,
		&record.SourceFilenameDigest,
		&record.SourceFilenameDigestKeyID,
		&record.MappingFingerprint,
		&record.SourceProfileID,
		&record.ParserProfileID,
		&record.RowCountAccepted,
		&record.RowCountRejected,
		&record.DiagnosticsTruncated,
		&record.CreatedByUserID,
		&record.CreatedAt,
		&record.UpdatedAt,
		&deletedAt,
		&unmappedColumns,
		&evidenceInputs,
	); err != nil {
		return tableRecord{}, err
	}
	columns, err := decodeUnmappedColumns(unmappedColumns)
	if err != nil {
		return tableRecord{}, fmt.Errorf("decode network flow unmapped columns: %w", err)
	}
	record.UnmappedColumns = columns
	record.DirectionEvidenceInputs, err = decodeDirectionEvidenceInputs(evidenceInputs, record.SourceProfileID)
	if err != nil {
		return tableRecord{}, fmt.Errorf("decode network flow direction evidence inputs: %w", err)
	}
	record.CreatedAt = record.CreatedAt.UTC()
	record.UpdatedAt = record.UpdatedAt.UTC()
	if deletedAt.Valid {
		value := deletedAt.Time.UTC()
		record.DeletedAt = &value
	}
	return record, nil
}

type rowScanner interface {
	Scan(...any) error
}

func scanFlowRow(row rowScanner) (flowRow, error) {
	var record flowRow
	var srcPort *int32
	var dstPort *int32
	var tcpFlags *int32
	if err := row.Scan(
		&record.RowID,
		&record.NetworkFlowTableID,
		&record.IncidentID,
		&record.SourceRowNumber,
		&record.SourceRowDigestSHA256,
		&record.NormalizedRowDigestSHA256,
		&record.MappingFingerprint,
		&record.FlowStartUTC,
		&record.FlowEndUTC,
		&record.EndpointAIP,
		&record.EndpointBIP,
		&srcPort,
		&dstPort,
		&record.IPProtocol,
		&record.BytesCount,
		&record.PacketsCount,
		&record.ExporterID,
		&record.InputInterface,
		&record.OutputInterface,
		&tcpFlags,
		&record.ApplicationLabel,
		&record.UnmappedValues,
		&record.CreatedAt,
		&record.CreatedByUserID,
		&record.Direction.Kind, &record.Direction.FromEndpoint, &record.Direction.Reason,
		&record.Evidence.FirstEndpoint, &record.Evidence.FirstRole, &record.Evidence.SecondRole, &record.Evidence.InputValueDigests,
	); err != nil {
		return flowRow{}, err
	}
	record.EndpointAPort = srcPort
	record.EndpointBPort = dstPort
	record.TCPFlags = tcpFlags
	record.FlowStartUTC = record.FlowStartUTC.UTC()
	record.FlowEndUTC = record.FlowEndUTC.UTC()
	record.CreatedAt = record.CreatedAt.UTC()
	return record, nil
}

func scanFlowFacts(row rowScanner) (flowFacts, error) {
	var facts flowFacts
	if err := row.Scan(
		&facts.RowID, &facts.NetworkFlowTableID, &facts.SourceRowNumber, &facts.MappingFingerprint,
		&facts.FlowStartUTC, &facts.FlowEndUTC,
		&facts.EndpointAIP, &facts.EndpointBIP, &facts.EndpointAPort, &facts.EndpointBPort, &facts.IPProtocol,
		&facts.BytesCount, &facts.PacketsCount, &facts.ExporterID, &facts.InputInterface, &facts.OutputInterface,
		&facts.Direction.Kind, &facts.Direction.FromEndpoint, &facts.Direction.Reason,
	); err != nil {
		return flowFacts{}, err
	}
	facts.FlowStartUTC = facts.FlowStartUTC.UTC()
	facts.FlowEndUTC = facts.FlowEndUTC.UTC()
	return facts, nil
}

func scanTables(rows pgx.Rows) ([]tableRecord, error) {
	records := []tableRecord{}
	for rows.Next() {
		record, err := scanTable(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("scan network flow tables: %w", err)
	}
	return records, nil
}

func scanRejectedRowDiagnostic(row rowScanner) (rejectedRowDiagnostic, error) {
	var record rejectedRowDiagnostic
	if err := row.Scan(
		&record.DiagnosticID,
		&record.SourceRowNumber,
		&record.SourceColumnOrdinal,
		&record.RawHeaderSHA256,
		&record.FieldKey,
		&record.ErrorCode,
		&record.ReasonCode,
		&record.SafeSample,
		&record.RawValueSHA256,
		&record.MessageKey,
		&record.MessageArgs,
		&record.Message,
		&record.LimitName,
		&record.LimitValue,
		&record.ActualValue,
	); err != nil {
		return rejectedRowDiagnostic{}, err
	}
	if len(record.MessageArgs) == 0 {
		record.MessageArgs = json.RawMessage(`{}`)
	}
	return record, nil
}

func nullableInt32(value *int32) any {
	if value == nil {
		return nil
	}
	return *value
}

func (s *store) appendAuditEventTx(ctx context.Context, tx pgx.Tx, event networkFlowAuditEvent) error {
	if s.audit == nil {
		return fmt.Errorf("network flow administrative audit participant unavailable")
	}
	return s.audit.appendNetworkFlowAuditTx(ctx, tx, event)
}

func optionalStringPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func compareDiagnostics(a, b rejectedRowDiagnostic) int {
	if a.SourceRowNumber != b.SourceRowNumber {
		if a.SourceRowNumber < b.SourceRowNumber {
			return -1
		}
		return 1
	}
	if cmp := compareNullableInt64NullsLast(a.SourceColumnOrdinal, b.SourceColumnOrdinal); cmp != 0 {
		return cmp
	}
	if cmp := compareNullableStringNullsLast(a.FieldKey, b.FieldKey); cmp != 0 {
		return cmp
	}
	if a.ErrorCode != b.ErrorCode {
		if a.ErrorCode < b.ErrorCode {
			return -1
		}
		return 1
	}
	if a.ReasonCode != b.ReasonCode {
		if a.ReasonCode < b.ReasonCode {
			return -1
		}
		return 1
	}
	if a.DiagnosticID < b.DiagnosticID {
		return -1
	}
	if a.DiagnosticID > b.DiagnosticID {
		return 1
	}
	return 0
}

func compareNullableInt64NullsLast(a, b *int64) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	case *a < *b:
		return -1
	case *a > *b:
		return 1
	default:
		return 0
	}
}

func compareNullableStringNullsLast(a, b *string) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	case *a < *b:
		return -1
	case *a > *b:
		return 1
	default:
		return 0
	}
}

func (s *store) ensureActiveTables(ctx context.Context, incident uuid.UUID, tables []string) *semanticFailure {
	for _, table := range tables {
		if _, err := s.GetActiveTable(ctx, incident, table); err != nil {
			return tableReadFailure(err, table)
		}
	}
	return nil
}
