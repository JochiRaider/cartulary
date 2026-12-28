package indicators

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/indicators/internal/identity"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
)

func (s *Application) CreateIndicatorRow(ctx context.Context, actorUserID uuid.UUID, incidentID uuid.UUID, command CreateCommand, requestID string) (CreateResult, error) {
	if actorUserID == uuid.Nil {
		return CreateResult{}, &IndicatorCreateValidationError{Field: "actor_user_id", ReasonCode: mutationreason.MissingRequiredField}
	}
	if err := ValidateCreateCommand(command); err != nil {
		return CreateResult{}, err
	}
	scopeKey := incidentID.String() + ":" + ViewSchemaID
	idempotencyKey := authn.RouteIdempotencyKey{
		RouteKey:    indicatorCreateRouteKey,
		ActorUserID: actorUserID,
		ScopeKey:    scopeKey,
		ClientTxnID: command.ClientTxnID,
	}
	tx, err := revisions.BeginTx(ctx, s.pool, pgx.TxOptions{})
	if err != nil {
		return CreateResult{}, fmt.Errorf("begin indicator create transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// Serialize the scoped attempt before reading its receipt on this transaction.
	requestLock := indicatorCreateRouteKey + ":" + actorUserID.String() + ":" + scopeKey + ":" + command.ClientTxnID
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, requestLock); err != nil {
		return CreateResult{}, fmt.Errorf("lock indicator create request: %w", err)
	}
	assignment, err := s.registry.BeginTx(ctx, tx)
	if err != nil {
		return CreateResult{}, err
	}
	evaluate, err := identity.FromConsumer(ctx, assignment)
	if err != nil {
		return CreateResult{}, err
	}
	input, err := indicatorInputFromCreateCommand(evaluate, command)
	if err != nil {
		return CreateResult{}, err
	}
	requestHash := normalizedIndicatorCreateHash(input)
	if existing, err := s.idempotency.GetRouteIdempotencyTx(ctx, tx, idempotencyKey); err == nil {
		if !bytes.Equal(existing.RequestHash, requestHash) {
			return CreateResult{}, authn.ErrClientTxnConflict
		}
		payload, err := decodeStoredResponse(existing.ResponseJSON)
		if err != nil {
			return CreateResult{}, fmt.Errorf("decode replayed indicator create payload: %w", err)
		}
		recordID, err := extractUUIDFromPayload(payload, "row", "record_id")
		if err != nil {
			return CreateResult{}, err
		}
		changeSetID, err := extractUUIDFromPayload(payload, "change_set_id")
		if err != nil {
			return CreateResult{}, err
		}
		row, ok := payload["row"].(map[string]any)
		if !ok {
			return CreateResult{}, fmt.Errorf("decode replayed indicator create row")
		}
		rowVersion, err := extractInt64FromPayload(payload, "row", "row_version")
		if err != nil {
			return CreateResult{}, err
		}
		return CreateResult{
			Replayed: true, CanonicalRow: row,
			RecordID: recordID, ChangeSetID: changeSetID, RowVersion: rowVersion,
		}, nil
	} else if !errors.Is(err, authn.ErrNotFound) {
		return CreateResult{}, fmt.Errorf("query indicator create idempotency: %w", err)
	}
	now := s.now().UTC()

	if err := s.incidentState.RequireOpenTx(ctx, tx, incidentID); err != nil {
		return CreateResult{}, err
	}
	if err := lockIndicatorDedupeTx(ctx, tx, incidentID, input.IndicatorType, input.DedupeKey); err != nil {
		return CreateResult{}, err
	}
	beforeSnapshot, err := s.captureIndicatorSnapshotBeforeUpsertTx(ctx, tx, incidentID, input)
	if err != nil {
		return CreateResult{}, err
	}
	record, beforeRow, operationKind, _, err := s.upsertIndicatorTx(ctx, tx, actorUserID, incidentID, input, now)
	if err != nil {
		return CreateResult{}, err
	}
	if beforeRow == nil {
		if err := assignment.RecordUsage(ctx, reference_data.IndicatorRegistryKey); err != nil {
			return CreateResult{}, err
		}
	}
	afterSnapshot, err := s.revisions.CaptureRecordSnapshotTx(ctx, tx, record.RecordID)
	if err != nil {
		return CreateResult{}, err
	}
	afterRow, err := s.refreshAndLoadProjectionRowTx(ctx, tx, record.RecordID)
	if err != nil {
		return CreateResult{}, err
	}

	changeSetID, err := s.revisions.AppendChangeSetTx(ctx, tx, revisions.AppendChangeSetParams{
		IncidentID:  incidentID,
		ActorUserID: actorUserID,
		Source:      indicatorCreateRouteKey,
		ClientTxnID: &command.ClientTxnID,
		RequestID:   &requestID,
		CreatedAt:   now.UTC(),
	})
	if err != nil {
		return CreateResult{}, err
	}

	var beforeVersionID *string
	if beforeRow != nil {
		beforeVersion := record.RowVersion
		if !jsonEqual(beforeRow, afterRow) && record.RowVersion > 1 {
			beforeVersion = record.RowVersion - 1
		}
		value := entityVersionID("indicator", record.RecordID, beforeVersion)
		beforeVersionID = &value
	}
	afterVersionID := entityVersionID("indicator", record.RecordID, record.RowVersion)
	if err := s.revisions.AppendRecordMutationTx(ctx, tx, revisions.AppendRecordMutationParams{
		ChangeSetID:     changeSetID,
		SequenceNo:      1,
		TargetKind:      "indicator",
		RecordID:        record.RecordID,
		OperationKind:   operationKind,
		BeforeVersionID: beforeVersionID,
		AfterVersionID:  &afterVersionID,
		BeforeSnapshot:  beforeSnapshot,
		AfterSnapshot:   &afterSnapshot,
	}); err != nil {
		return CreateResult{}, err
	}
	if beforeRow == nil || !jsonEqual(beforeRow, afterRow) {
		changedFieldKeys := indicatorChangedFieldKeys(beforeRow, afterRow)
		fields, err := s.conflictFields.ResolveViewSchema(ViewSchemaID)
		if err != nil {
			return CreateResult{}, fmt.Errorf("resolve indicator conflict fields: %w", err)
		}
		if err := s.revisions.AppendLiveRevisionTx(ctx, tx, revisions.LiveRevisionInput{
			ChangeSetID:    changeSetID,
			RecordID:       record.RecordID,
			RowVersion:     record.RowVersion,
			BeforeSnapshot: beforeSnapshot,
			AfterSnapshot:  &afterSnapshot,
			ConflictFacts:  revisions.WritableValueFacts(fields, beforeRow, afterRow),
		}); err != nil {
			return CreateResult{}, err
		}
		if err := appendIndicatorPublicationTx(ctx, tx, s.publications, incidentID, actorUserID, command.ClientTxnID, changeSetID, record.RecordID, record.RowVersion, 0, now, afterRow, changedFieldKeys); err != nil {
			return CreateResult{}, err
		}
	}

	created := beforeRow == nil
	payload := buildStoredCreateResponse(changeSetID, afterRow)
	if err := s.idempotency.InsertRouteIdempotencyPayload(ctx, tx, idempotencyKey, requestHash, httpStatusCreated, payload); err != nil {
		if authn.IsUniqueViolation(err) {
			return CreateResult{}, authn.ErrClientTxnConflict
		}
		return CreateResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return CreateResult{}, fmt.Errorf("commit indicator create transaction: %w", err)
	}

	return CreateResult{
		Created: created, CanonicalRow: afterRow, RecordID: record.RecordID,
		ChangeSetID: changeSetID, RowVersion: record.RowVersion,
	}, nil
}

func (s *Application) captureIndicatorSnapshotBeforeUpsertTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, input indicatorUpsertInput) (*revisions.RecordSnapshot, error) {
	current, matched, err := loadIndicatorByDedupeTx(ctx, tx, incidentID, input.IndicatorType, input.DedupeKey)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if !matched {
		return nil, nil
	}
	snapshot, err := s.revisions.CaptureRecordSnapshotTx(ctx, tx, current.RecordID)
	if err != nil {
		return nil, err
	}
	return &snapshot, nil
}

func (s *Application) FindOrCreateIndicatorParticipantTx(ctx context.Context, tx pgx.Tx, command IndicatorFindOrCreateParticipantCommand) (IndicatorFindOrCreateParticipantResult, error) {
	if command.IncidentID == uuid.Nil {
		return IndicatorFindOrCreateParticipantResult{}, &IndicatorCreateValidationError{Field: "incident_id", ReasonCode: mutationreason.MissingRequiredField}
	}
	if command.ActorUserID == uuid.Nil {
		return IndicatorFindOrCreateParticipantResult{}, &IndicatorCreateValidationError{Field: "actor_user_id", ReasonCode: mutationreason.MissingRequiredField}
	}
	if strings.TrimSpace(command.OperationContext) == "" {
		return IndicatorFindOrCreateParticipantResult{}, &IndicatorCreateValidationError{Field: "operation_context", ReasonCode: mutationreason.MissingRequiredField}
	}
	if command.OperationOccurred.IsZero() {
		return IndicatorFindOrCreateParticipantResult{}, &IndicatorCreateValidationError{Field: "operation_occurred", ReasonCode: mutationreason.MissingRequiredField}
	}

	assignment, err := s.registry.BeginTx(ctx, tx)
	if err != nil {
		return IndicatorFindOrCreateParticipantResult{}, err
	}
	if err := s.incidentState.RequireOpenTx(ctx, tx, command.IncidentID); err != nil {
		return IndicatorFindOrCreateParticipantResult{}, err
	}

	evaluate, err := identity.FromConsumer(ctx, assignment)
	if err != nil {
		return IndicatorFindOrCreateParticipantResult{}, err
	}
	input, err := indicatorInputFromCreateCommand(evaluate, CreateCommand{
		IndicatorType:   command.IndicatorType,
		ValueKind:       command.ValueKind,
		DisplayValue:    command.DisplayValue,
		NormalizedValue: command.NormalizedValue,
	})
	if err != nil {
		return IndicatorFindOrCreateParticipantResult{}, err
	}
	record, _, operationKind, _, err := s.upsertIndicatorTx(ctx, tx, command.ActorUserID, command.IncidentID, input, command.OperationOccurred.UTC())
	if err != nil {
		return IndicatorFindOrCreateParticipantResult{}, err
	}
	if err := s.refreshProjectionRowTx(ctx, tx, record.RecordID); err != nil {
		return IndicatorFindOrCreateParticipantResult{}, err
	}
	status := "reused"
	if operationKind == "create" {
		if err := assignment.RecordUsage(ctx, reference_data.IndicatorRegistryKey); err != nil {
			return IndicatorFindOrCreateParticipantResult{}, err
		}
		status = "created"
	}
	return IndicatorFindOrCreateParticipantResult{
		SchemaID:  indicatorFindOrCreateParticipantV2,
		Status:    status,
		Indicator: referenceFromRecord(record),
	}, nil
}

func (s *Application) upsertIndicatorTx(ctx context.Context, tx pgx.Tx, actorUserID uuid.UUID, incidentID uuid.UUID, input indicatorUpsertInput, now time.Time) (indicatorRecord, map[string]any, string, int, error) {
	if err := lockIndicatorDedupeTx(ctx, tx, incidentID, input.IndicatorType, input.DedupeKey); err != nil {
		return indicatorRecord{}, nil, "", 0, err
	}
	current, matched, err := loadIndicatorByDedupeTx(ctx, tx, incidentID, input.IndicatorType, input.DedupeKey)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return indicatorRecord{}, nil, "", 0, err
	}
	if !matched {
		record := indicatorRecord{
			IncidentID:      incidentID,
			IndicatorType:   input.IndicatorType,
			ValueKind:       input.ValueKind,
			DisplayValue:    input.DisplayValue,
			NormalizedValue: cloneStringPointer(input.NormalizedValue),
			DedupeKey:       input.DedupeKey,
			DefangedValue:   cloneStringPointer(input.DefangedValue),
			HashAlgorithm:   cloneStringPointer(input.HashAlgorithm),
			HashValue:       cloneStringPointer(input.HashValue),
			STIXPattern:     cloneStringPointer(input.STIXPattern),
			RowVersion:      1,
			CreatedAt:       now.UTC(),
			UpdatedAt:       now.UTC(),
			CreatedByUser:   actorUserID,
			UpdatedByUser:   actorUserID,
		}
		recordID, err := s.recordEnvelopes.InsertTx(ctx, tx, records.InsertParams{
			IncidentID:      incidentID,
			RecordType:      "indicator",
			CreatedByUserID: actorUserID,
			CreatedAt:       record.CreatedAt,
			UpdatedByUserID: actorUserID,
			UpdatedAt:       record.UpdatedAt,
			RowVersion:      record.RowVersion,
		})
		if err != nil {
			return indicatorRecord{}, nil, "", 0, err
		}
		record.RecordID = recordID
		if err := insertIndicatorTx(ctx, tx, &record); err != nil {
			return indicatorRecord{}, nil, "", 0, err
		}
		return record, nil, "create", httpStatusCreated, nil
	}

	beforeRow, err := s.refreshAndLoadProjectionRowTx(ctx, tx, current.RecordID)
	if err != nil {
		return indicatorRecord{}, nil, "", 0, err
	}

	return current, beforeRow, "patch", httpStatusOK, nil
}
