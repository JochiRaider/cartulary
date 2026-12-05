package parties

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	partysource "github.com/JochiRaider/cartulary/internal/modules/parties/internal/source"
	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// MutationFacade runs Workbook Party mutations. Each call writes and records
// one mutation in its own transaction, or replays the committed receipt of a
// repeated client transaction.
type MutationFacade struct {
	pool              dbport.DB
	idempotency       IdempotencyCapability
	incidentAccess    IncidentStateCapability
	recordStore       RecordEnvelopeCapability
	projectionRows    partyprojection.Rows
	revisions         RevisionCapability
	conflictTokens    conflicttokens.ConflictTokenCodec
	conflictFields    conflicttokens.FieldResolver
	conflictSnapshots conflicttokens.RevisionSnapshotProjector
	keepSaved         KeepSavedCapability
	recorder          mutationRecorder
}

// CreateCommand is one admitted Workbook Party create in an incident.
type CreateCommand struct {
	ActorUserID uuid.UUID
	IncidentID  uuid.UUID
	Admission   CreateAdmission
	RequestID   string
	Now         time.Time
}

// PatchCommand is one admitted Workbook Party patch of a record.
type PatchCommand struct {
	ActorUserID uuid.UUID
	RecordID    uuid.UUID
	Admission   PatchAdmission
	RequestID   string
	Now         time.Time
}

// MutationOutcome says what a mutation did.
type MutationOutcome string

// The mutation outcomes. A replay returns the committed result of an earlier
// request with MutationReplayed.
const (
	MutationCreated   MutationOutcome = "created"
	MutationReused    MutationOutcome = "reused"
	MutationUpdated   MutationOutcome = "updated"
	MutationKeptSaved MutationOutcome = "kept_saved"
	MutationReplayed  MutationOutcome = "replayed"
)

// MutationResult is the state a mutation committed or replayed. ChangeSetID is
// nil for keep_saved. ChangedFieldKeys lists the changed view cells; it is
// empty for a reuse, keep_saved or a replay.
type MutationResult struct {
	Outcome          MutationOutcome
	Row              map[string]any
	IncidentID       uuid.UUID
	RecordID         uuid.UUID
	ChangeSetID      *uuid.UUID
	RowVersion       int64
	ChangedFieldKeys []string
}

// RowVersionConflictError reports a patch whose base row version cannot be
// compared with the current one: a base ahead of the current version, or a
// revision window Revisions cannot supply.
type RowVersionConflictError struct {
	RecordID          uuid.UUID
	BaseRowVersion    int64
	CurrentRowVersion int64
}

// Error returns a fixed message; the fields carry the detail.
func (e *RowVersionConflictError) Error() string {
	return "parties: row version conflict"
}

// SameFieldConflictError reports a stale patch that changes a field changed
// since its base row version.
type SameFieldConflictError struct {
	Conflict SameFieldConflict
}

// Error returns a fixed message; Conflict carries the detail.
func (e *SameFieldConflictError) Error() string {
	return "parties: same field conflict"
}

// OptionalConflictValue is a conflict value that may be absent.
type OptionalConflictValue struct {
	Present bool
	Value   any
}

// SameFieldConflict describes one same-field conflict: the signed token, the
// field and its resolution class, the base and current row versions, the
// client, server and base values, who last saved the field and when, and an
// optional suggested merge.
type SameFieldConflict struct {
	ConflictToken           string
	RecordID                uuid.UUID
	FieldKey                string
	ConflictResolutionClass string
	BaseRowVersion          int64
	CurrentRowVersion       int64
	ClientValue             any
	ServerValue             any
	BaseValue               OptionalConflictValue
	ServerUpdatedBy         uuid.UUID
	ServerUpdatedAt         time.Time
	SuggestedMergedValue    OptionalConflictValue
}

// NewMutationContribution builds the facade. It fails when pool or any
// dependency is missing.
func NewMutationContribution(
	pool dbport.DB,
	conflictTokens conflicttokens.ConflictTokenCodec,
	dependencies MutationDependencies,
) (*MutationFacade, error) {
	if nilDependency(pool) {
		return nil, fmt.Errorf("parties mutation composition: Postgres is required")
	}
	if err := dependencies.validate(); err != nil {
		return nil, err
	}
	conflictSnapshots, err := newPartyConflictSnapshotProjector()
	if err != nil {
		return nil, fmt.Errorf("parties mutation composition: construct conflict snapshot projector: %w", err)
	}
	return &MutationFacade{
		pool:              pool,
		idempotency:       dependencies.Idempotency,
		incidentAccess:    dependencies.IncidentState,
		recordStore:       dependencies.RecordEnvelopes,
		projectionRows:    dependencies.Projections,
		revisions:         dependencies.Revisions,
		conflictTokens:    conflictTokens,
		conflictFields:    dependencies.ConflictFields,
		conflictSnapshots: conflictSnapshots,
		keepSaved:         dependencies.KeepSaved,
		recorder:          mutationRecorder{revisions: dependencies.Revisions, publications: dependencies.Collaboration},
	}, nil
}

// Create creates a Party in an open incident, or reuses the active Party its
// claims match.
func (f *MutationFacade) Create(ctx context.Context, command CreateCommand) (MutationResult, error) {
	request := command.Admission
	idempotencyKey := IdempotencyKey{
		RouteKey:    workbookCreateOperation,
		ActorUserID: command.ActorUserID,
		ScopeKey:    command.IncidentID.String() + ":" + ViewSchemaID,
		ClientTxnID: request.clientTxnID,
	}
	existing, found, err := f.idempotency.Get(ctx, idempotencyKey, request.requestHash[:])
	if err != nil {
		return MutationResult{}, fmt.Errorf("query party create idempotency: %w", err)
	}
	if found {
		if existing.Kind() != StoredMutationCreate {
			return MutationResult{}, ErrInvalidStoredReceipt
		}
		stored, ok := existing.RowMutationResult()
		if !ok || stored.ViewSchemaID != ViewSchemaID ||
			stored.RecordID == uuid.Nil || stored.ChangeSetID == uuid.Nil || stored.RowVersion < 1 ||
			(stored.Outcome != MutationCreated && stored.Outcome != MutationReused) {
			return MutationResult{}, ErrInvalidStoredReceipt
		}
		return f.replayedResult(ctx, stored, command.IncidentID)
	}
	tx, err := f.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return MutationResult{}, fmt.Errorf("begin party create transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := f.incidentAccess.RequireOpenTx(ctx, tx, command.IncidentID); err != nil {
		return MutationResult{}, err
	}
	now := command.Now.UTC()
	created, err := createOrReusePartyTx(
		ctx,
		tx,
		f.recordStore,
		command.IncidentID,
		command.ActorUserID,
		request.values,
		now,
	)
	if err != nil {
		return MutationResult{}, err
	}
	// Create and reuse report the Party row as it now stands, at its own row
	// version: 1 for a new Party, the current version for a reused one.
	if err := f.projectionRows.RefreshPartyTx(ctx, tx, created.recordID); err != nil {
		return MutationResult{}, err
	}
	row, err := f.projectionRows.LoadPartyTx(ctx, tx, created.recordID)
	if err != nil {
		return MutationResult{}, err
	}
	rowVersion, err := rowVersionFromGenericRow(row)
	if err != nil {
		return MutationResult{}, err
	}
	result, err := f.recordWorkbookMutationTx(ctx, tx, workbookRequest{
		key:         idempotencyKey,
		requestHash: request.requestHash[:],
		requestID:   command.RequestID,
	}, partyMutation{
		operation:    created.operation,
		incidentID:   command.IncidentID,
		actorUserID:  command.ActorUserID,
		clientTxnID:  request.clientTxnID,
		recordID:     created.recordID,
		afterVersion: rowVersion,
		afterRow:     row,
		createdAt:    now,
	})
	if err != nil {
		return MutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return MutationResult{}, fmt.Errorf("commit party create transaction: %w", err)
	}
	return result, nil
}

// Patch applies an admitted patch to a Party. A patch based on an older row
// version applies when no field it changes has changed since, and otherwise
// fails with SameFieldConflictError. A target that is not a Party returns
// ErrPartyNotFound, and a patch with no effective change returns a
// ValidationError.
func (f *MutationFacade) Patch(ctx context.Context, command PatchCommand) (MutationResult, error) {
	request := command.Admission
	if request.operationID != workbookPatchOperation && request.operationID != workbookConflictResolveOperation {
		return MutationResult{}, &ValidationError{Field: "operation_id", ReasonCode: "invalid_value"}
	}
	routeKey := request.operationID
	idempotencyKey := IdempotencyKey{
		RouteKey:    routeKey,
		ActorUserID: command.ActorUserID,
		ScopeKey:    command.RecordID.String(),
		ClientTxnID: request.clientTxnID,
	}
	existing, found, err := f.idempotency.Get(ctx, idempotencyKey, request.requestHash[:])
	if err != nil {
		return MutationResult{}, fmt.Errorf("query party patch idempotency: %w", err)
	}
	if found {
		if existing.Kind() != StoredMutationPatch {
			return MutationResult{}, ErrInvalidStoredReceipt
		}
		stored, ok := existing.RowMutationResult()
		if !ok || stored.ViewSchemaID != ViewSchemaID || stored.RecordID != command.RecordID ||
			stored.ChangeSetID == uuid.Nil || stored.RowVersion < 1 ||
			stored.Outcome != MutationUpdated {
			return MutationResult{}, ErrInvalidStoredReceipt
		}
		return f.replayedResult(ctx, stored, uuid.Nil)
	}

	tx, err := f.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return MutationResult{}, fmt.Errorf("begin party patch transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Records classifies the target under FOR UPDATE (REQ-01-705: missing,
	// then deleted); type, incident lifecycle and version follow in order.
	meta, err := f.recordStore.ClassifyTargetTx(ctx, tx, command.RecordID, records.TargetLockUpdate)
	if err != nil {
		return MutationResult{}, err
	}
	if meta.RecordType != "party" {
		return MutationResult{}, ErrPartyNotFound
	}
	if err := f.incidentAccess.RequireOpenTx(ctx, tx, meta.IncidentID); err != nil {
		return MutationResult{}, err
	}
	effectiveBeforeVersion := request.baseRowVersion
	if meta.RowVersion != request.baseRowVersion {
		if meta.RowVersion < request.baseRowVersion {
			return MutationResult{}, &RowVersionConflictError{RecordID: command.RecordID, BaseRowVersion: request.baseRowVersion, CurrentRowVersion: meta.RowVersion}
		}
		windowRows, err := f.revisions.LoadRevisionWindowTx(ctx, tx, command.RecordID, request.baseRowVersion, meta.RowVersion)
		if err != nil {
			return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.baseRowVersion, meta.RowVersion, err)
		}
		fieldDescriptors, err := f.conflictFields.ResolveViewSchema(ViewSchemaID)
		if err != nil {
			return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.baseRowVersion, meta.RowVersion, err)
		}
		window, err := conflicttokens.BuildCanonicalPatchConflictWindow(command.RecordID, request.baseRowVersion, meta.RowVersion, windowRows, fieldDescriptors, f.conflictSnapshots)
		if err != nil {
			return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.baseRowVersion, meta.RowVersion, err)
		}
		if change, changed, ok := overlappingPartyPatchChange(request.changes, window.ChangedFields); ok {
			current, err := f.projectionRows.LoadPartyTx(ctx, tx, command.RecordID)
			if err != nil {
				return MutationResult{}, err
			}
			conflictPayload, err := buildPartySameFieldConflict(partySameFieldConflictParams{
				RouteKey:          workbookConflictResolveOperation,
				RecordID:          command.RecordID,
				ViewSchemaID:      ViewSchemaID,
				BaseRowVersion:    request.baseRowVersion,
				CurrentRowVersion: meta.RowVersion,
				RequestHash:       request.requestHash[:],
				Window:            window,
				Change:            change,
				Changed:           changed,
				CurrentRow:        current,
				FieldDescriptors:  fieldDescriptors,
				Codec:             f.conflictTokens,
			})
			if err != nil {
				return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.baseRowVersion, meta.RowVersion, err)
			}
			return MutationResult{}, &SameFieldConflictError{Conflict: conflictPayload}
		}
		effectiveBeforeVersion = meta.RowVersion
	}
	beforeRow, err := f.projectionRows.LoadPartyTx(ctx, tx, command.RecordID)
	if err != nil {
		return MutationResult{}, err
	}
	beforeSnapshot, err := f.revisions.CaptureRecordSnapshotTx(ctx, tx, command.RecordID)
	if err != nil {
		return MutationResult{}, err
	}
	changedFields, err := partysource.ApplyPatchTx(
		ctx,
		tx,
		meta.IncidentID,
		command.RecordID,
		sourcePatchChanges(request.changes),
	)
	if err != nil {
		return MutationResult{}, err
	}
	if len(changedFields) == 0 {
		return MutationResult{}, &ValidationError{Field: "changes", ReasonCode: "no_effective_change"}
	}
	rowVersion, err := f.recordStore.AdvanceVersionTx(ctx, tx, command.RecordID, command.ActorUserID, command.Now.UTC())
	if err != nil {
		return MutationResult{}, err
	}
	if err := f.projectionRows.RefreshPartyTx(ctx, tx, command.RecordID); err != nil {
		return MutationResult{}, err
	}
	afterRow, err := f.projectionRows.LoadPartyTx(ctx, tx, command.RecordID)
	if err != nil {
		return MutationResult{}, err
	}
	result, err := f.recordWorkbookMutationTx(ctx, tx, workbookRequest{
		key:         idempotencyKey,
		requestHash: request.requestHash[:],
		requestID:   command.RequestID,
	}, partyMutation{
		operation:   partyOperationPatch,
		incidentID:  meta.IncidentID,
		actorUserID: command.ActorUserID,
		clientTxnID: request.clientTxnID,
		recordID:    command.RecordID,
		before: &partyMutationBefore{
			version:  effectiveBeforeVersion,
			snapshot: beforeSnapshot,
			row:      beforeRow,
		},
		changedFields: changedFields,
		afterVersion:  rowVersion,
		afterRow:      afterRow,
		createdAt:     command.Now.UTC(),
	})
	if err != nil {
		return MutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return MutationResult{}, fmt.Errorf("commit party patch transaction: %w", err)
	}
	return result, nil
}

// workbookRequest identifies the Workbook request a mutation answers. The
// route key in key is also the change-set source.
type workbookRequest struct {
	key         IdempotencyKey
	requestHash []byte
	requestID   string
}

// recordWorkbookMutationTx records one Workbook mutation. It opens the
// request's change set, whose only member is the mutation, records the
// mutation through the shared recorder, and stores the request's receipt.
func (f *MutationFacade) recordWorkbookMutationTx(ctx context.Context, tx pgx.Tx, request workbookRequest, mutation partyMutation) (MutationResult, error) {
	changeSetID, err := f.revisions.AppendChangeSetTx(ctx, tx, revisions.AppendChangeSetParams{
		IncidentID:  mutation.incidentID,
		ActorUserID: mutation.actorUserID,
		Source:      request.key.RouteKey,
		ClientTxnID: &mutation.clientTxnID,
		RequestID:   &request.requestID,
		CreatedAt:   mutation.createdAt,
	})
	if err != nil {
		return MutationResult{}, err
	}
	mutation.changeSetID = changeSetID
	mutation.sequenceNo = 1
	changedFields, err := f.recorder.recordTx(ctx, tx, mutation)
	if err != nil {
		return MutationResult{}, err
	}
	outcome := mutation.operation.outcome()
	if err := f.idempotency.PutTx(ctx, tx, request.key, request.requestHash, mutation.operation.storedResult(StoredRowMutationResult{
		Outcome: outcome, ViewSchemaID: ViewSchemaID,
		RecordID: mutation.recordID, ChangeSetID: changeSetID, RowVersion: mutation.afterVersion, Row: mutation.afterRow,
	})); err != nil {
		return MutationResult{}, err
	}
	return MutationResult{
		Outcome:          outcome,
		Row:              mutation.afterRow,
		IncidentID:       mutation.incidentID,
		RecordID:         mutation.recordID,
		ChangeSetID:      uuidPointer(changeSetID),
		RowVersion:       mutation.afterVersion,
		ChangedFieldKeys: changedFields,
	}, nil
}

// replayedResult returns a committed receipt as the replayed result. When
// expectedIncidentID is set, the receipt's scope bound it and the envelope
// must agree.
func (f *MutationFacade) replayedResult(ctx context.Context, stored StoredRowMutationResult, expectedIncidentID uuid.UUID) (MutationResult, error) {
	incidentID, err := f.replayIncident(ctx, stored.RecordID)
	if err != nil {
		return MutationResult{}, err
	}
	if expectedIncidentID != uuid.Nil && incidentID != expectedIncidentID {
		return MutationResult{}, ErrInvalidStoredReceipt
	}
	return MutationResult{
		Outcome: MutationReplayed, Row: stored.Row, IncidentID: incidentID,
		RecordID: stored.RecordID, ChangeSetID: uuidPointer(stored.ChangeSetID),
		RowVersion: stored.RowVersion, ChangedFieldKeys: []string{},
	}, nil
}

// replayIncident resolves a replayed Party's incident from the immutable
// Records envelope, which outlives soft deletion. Replay never reads revision
// storage.
func (f *MutationFacade) replayIncident(ctx context.Context, recordID uuid.UUID) (uuid.UUID, error) {
	envelope, err := f.recordStore.LoadEnvelope(ctx, recordID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("parties: load replayed record identity: %w", err)
	}
	if envelope.RecordType != "party" || envelope.IncidentID == uuid.Nil {
		return uuid.Nil, ErrInvalidStoredReceipt
	}
	return envelope.IncidentID, nil
}

func rowVersionFromGenericRow(row map[string]any) (int64, error) {
	raw, ok := row["row_version"]
	if !ok {
		return 0, fmt.Errorf("generic row missing row_version")
	}
	value, ok := raw.(int64)
	if !ok || value < 1 {
		return 0, fmt.Errorf("generic row has invalid row_version type/value %T", raw)
	}
	return value, nil
}

func uuidPointer(value uuid.UUID) *uuid.UUID { return &value }

func sourcePatchChanges(changes []patchChange) []partysource.PatchChange {
	result := make([]partysource.PatchChange, 0, len(changes))
	for _, change := range changes {
		result = append(result, partysource.PatchChange{FieldKey: change.fieldKey, Value: change.value})
	}
	return result
}

// adaptRevisionWindowError classifies only the typed unavailable-window
// condition, which fails closed as row_version_conflict. Every other failure,
// including a database, field-catalog or conflict-token error, stays
// unclassified and surfaces as internal_error (REQ-01-706).
func adaptRevisionWindowError(recordID uuid.UUID, baseRowVersion int64, currentRowVersion int64, err error) error {
	if err == nil {
		return nil
	}
	var windowErr *conflicttokens.RevisionWindowError
	if errors.As(err, &windowErr) {
		return &RowVersionConflictError{RecordID: windowErr.RecordID, BaseRowVersion: windowErr.BaseRowVersion, CurrentRowVersion: windowErr.CurrentRowVersion}
	}
	return fmt.Errorf("record %s revision window %d..%d: %w", recordID, baseRowVersion, currentRowVersion, err)
}

type partySameFieldConflictParams struct {
	RouteKey          string
	RecordID          uuid.UUID
	ViewSchemaID      string
	BaseRowVersion    int64
	CurrentRowVersion int64
	RequestHash       []byte
	Window            conflicttokens.PatchConflictWindow
	Change            patchChange
	Changed           conflicttokens.PatchChangedField
	CurrentRow        map[string]any
	FieldDescriptors  conflicttokens.FieldDescriptorSet
	Codec             conflicttokens.ConflictTokenCodec
}

func overlappingPartyPatchChange(changes []patchChange, changedFields map[string]conflicttokens.PatchChangedField) (patchChange, conflicttokens.PatchChangedField, bool) {
	for _, change := range changes {
		changed, ok := changedFields[change.fieldKey]
		if ok {
			return change, changed, true
		}
	}
	return patchChange{}, conflicttokens.PatchChangedField{}, false
}

func buildPartySameFieldConflict(params partySameFieldConflictParams) (SameFieldConflict, error) {
	baseValue, ok := rowCellValue(params.Window.BaseRow, params.Change.fieldKey)
	if !ok {
		return SameFieldConflict{}, &conflicttokens.RevisionWindowError{RecordID: params.RecordID, BaseRowVersion: params.BaseRowVersion, CurrentRowVersion: params.CurrentRowVersion}
	}
	serverValue, ok := rowCellValue(params.CurrentRow, params.Change.fieldKey)
	if !ok {
		return SameFieldConflict{}, &conflicttokens.RevisionWindowError{RecordID: params.RecordID, BaseRowVersion: params.BaseRowVersion, CurrentRowVersion: params.CurrentRowVersion}
	}
	clientValue, present := params.Change.value.StoredValue()
	var admittedClientValue any
	if present {
		admittedClientValue = clientValue
	}
	conflictClass := params.FieldDescriptors.ConflictResolutionClass(params.Change.fieldKey)
	if conflictClass == "" {
		conflictClass = "atomic_replace"
	}
	conflictToken, err := partyConflictToken(params.RouteKey, params.RecordID, params.ViewSchemaID, params.Change.fieldKey, conflictClass, params.BaseRowVersion, params.CurrentRowVersion, params.RequestHash, params.Codec)
	if err != nil {
		return SameFieldConflict{}, err
	}
	conflict := SameFieldConflict{
		ConflictToken:           conflictToken,
		RecordID:                params.RecordID,
		FieldKey:                params.Change.fieldKey,
		ConflictResolutionClass: conflictClass,
		BaseRowVersion:          params.BaseRowVersion,
		CurrentRowVersion:       params.CurrentRowVersion,
		ClientValue:             admittedClientValue,
		ServerValue:             serverValue,
		BaseValue:               OptionalConflictValue{Present: true, Value: baseValue},
		ServerUpdatedBy:         params.Changed.ServerUpdatedBy,
		ServerUpdatedAt:         params.Changed.ServerUpdatedAt.UTC(),
	}
	if conflictClass == "text_compare_merge" {
		if suggested, ok := conflicttokens.SuggestedTextMergeValue(baseValue, serverValue, admittedClientValue); ok {
			conflict.SuggestedMergedValue = OptionalConflictValue{Present: true, Value: suggested}
		}
	}
	return conflict, nil
}

func rowCellValue(row map[string]any, fieldKey string) (any, bool) {
	cells, _ := row["cells"].(map[string]any)
	cell, ok := cells[fieldKey].(map[string]any)
	if !ok {
		return nil, false
	}
	value, ok := cell["value"]
	return value, ok
}

func partyConflictToken(routeKey string, recordID uuid.UUID, viewSchemaID string, fieldKey string, conflictClass string, baseRowVersion int64, currentRowVersion int64, requestHash []byte, codec conflicttokens.ConflictTokenCodec) (string, error) {
	return codec.Issue(conflicttokens.ConflictTokenClaims{
		RouteKey:                routeKey,
		RecordID:                recordID.String(),
		ViewSchemaID:            viewSchemaID,
		FieldKey:                fieldKey,
		ConflictResolutionClass: conflictClass,
		BaseRowVersion:          baseRowVersion,
		CurrentRowVersion:       currentRowVersion,
		RequestHash:             conflicttokens.RequestHashTokenValue(requestHash),
	})
}
