package hostidentity

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/JochiRaider/cartulary/internal/gen/stringcontracts"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity/aliashistory"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/tabularingest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
)

const (
	hostClipboardPasteRouteKey     = "entities.hosts.clipboard_paste"
	identityClipboardPasteRouteKey = "entities.identities.clipboard_paste"
)

type ClipboardPasteResult struct {
	Payload     map[string]any
	StatusCode  int
	Replayed    bool
	IncidentID  uuid.UUID
	ChangeSetID uuid.UUID
	ClientTxnID string
	Rows        []ClipboardPasteRowResult
}

type ClipboardPasteRowResult struct {
	RecordID         uuid.UUID
	RowVersion       int64
	ChangedFieldKeys []string
	Row              map[string]any
}

func (s *Store) ApplyClipboardPastePlan(ctx context.Context, actor authn.UserRecord, incidentID uuid.UUID, surface Surface, plan tabularingest.TabularRowPlanV1, requestHash []byte, requestID string, now time.Time) (ClipboardPasteResult, error) {
	if err := plan.Validate(); err != nil {
		return ClipboardPasteResult{}, fmt.Errorf("validate entity clipboard paste plan: %w", err)
	}
	if plan.ViewSchemaID != surface.ViewSchemaID() {
		return ClipboardPasteResult{}, tabularingest.ErrInvalidClipboard
	}
	return s.applyClipboardPaste(ctx, actor, incidentID, plan.ViewSchemaID, plan.ClientTxnID, func() (tabularingest.TabularRowPlanV1, error) { return plan, nil }, requestHash, requestID, now)
}

func (s *Store) ApplyClipboardPasteRequest(ctx context.Context, actor authn.UserRecord, incidentID uuid.UUID, request ClipboardPasteRequest, requestID string, now time.Time) (ClipboardPasteResult, error) {
	if len(request.ClipboardText) > tabularingest.MaxClipboardBytes || request.CreateOnlyRows < 1 || request.CreateOnlyRows > tabularingest.MaxClipboardRows {
		return ClipboardPasteResult{}, tabularingest.ErrInvalidClipboard
	}
	result, err := s.applyClipboardPaste(ctx, actor, incidentID, request.ViewSchemaID, request.ClientTxnID, func() (tabularingest.TabularRowPlanV1, error) { return BuildClipboardPastePlan(request) }, request.RequestHash(), requestID, now)
	if err == nil && result.Replayed {
		// Historical Entity hashes omit targets. Validate their count against the
		// authoritative receipt, without reparsing old clipboard bytes.
		rows, ok := result.Payload["rows"].([]any)
		if !ok || len(rows) != request.CreateOnlyRows {
			return ClipboardPasteResult{}, tabularingest.ErrInvalidClipboard
		}
	}
	return result, err
}

func (s *Store) applyClipboardPaste(ctx context.Context, actor authn.UserRecord, incidentID uuid.UUID, viewSchemaID, clientTxnID string, buildPlan func() (tabularingest.TabularRowPlanV1, error), requestHash []byte, requestID string, now time.Time) (ClipboardPasteResult, error) {
	routeKey, targetKind, err := entityClipboardRoute(viewSchemaID)
	if err != nil {
		return ClipboardPasteResult{}, err
	}
	idempotencyKey := authn.RouteIdempotencyKey{
		RouteKey:    routeKey,
		ActorUserID: actor.ID,
		ScopeKey:    incidentID.String() + ":" + viewSchemaID,
		ClientTxnID: clientTxnID,
	}
	if existing, err := s.authStore.GetRouteIdempotency(ctx, idempotencyKey); err == nil {
		if !bytes.Equal(existing.RequestHash, requestHash) {
			return ClipboardPasteResult{}, authn.ErrClientTxnConflict
		}
		payload, err := decodeStoredResponse(existing.ResponseJSON)
		if err != nil {
			return ClipboardPasteResult{}, fmt.Errorf("decode replayed entity clipboard paste payload: %w", err)
		}
		if _, present := payload["conflicts"]; !present {
			payload["conflicts"] = []any{}
		}
		return ClipboardPasteResult{Payload: payload, StatusCode: http.StatusOK, Replayed: true, IncidentID: incidentID, ClientTxnID: clientTxnID}, nil
	} else if !errors.Is(err, authn.ErrNotFound) {
		return ClipboardPasteResult{}, fmt.Errorf("query entity clipboard paste idempotency: %w", err)
	}

	plan, err := buildPlan()
	if err != nil {
		return ClipboardPasteResult{}, fmt.Errorf("%w: %v", tabularingest.ErrInvalidClipboard, err)
	}
	if err := plan.Validate(); err != nil {
		return ClipboardPasteResult{}, fmt.Errorf("%w: %v", tabularingest.ErrInvalidClipboard, err)
	}
	if plan.ViewSchemaID != viewSchemaID {
		return ClipboardPasteResult{}, tabularingest.ErrInvalidClipboard
	}
	tx, err := revisions.BeginTx(ctx, s.pool, pgx.TxOptions{})
	if err != nil {
		return ClipboardPasteResult{}, fmt.Errorf("begin entity clipboard paste transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := s.incidentAccess.RequireOpenTx(ctx, tx, incidentID); err != nil {
		return ClipboardPasteResult{}, err
	}
	changeSetID, err := s.ports.revisions.AppendChangeSetTx(ctx, tx, entityChangeSetParams{
		IncidentID:  incidentID,
		ActorUserID: actor.ID,
		Source:      routeKey,
		ClientTxnID: &plan.ClientTxnID,
		RequestID:   &requestID,
		CreatedAt:   now.UTC(),
	})
	if err != nil {
		return ClipboardPasteResult{}, err
	}

	resultRows := make([]ClipboardPasteRowResult, 0, len(plan.Rows))
	payloadRows := make([]map[string]any, 0, len(plan.Rows))
	// Mutation entries retain source order. A record revision and collaboration
	// publication describe the complete committed effect on each reused entity.
	type revisionEffect struct {
		recordID            uuid.UUID
		rowVersion          int64
		beforeRow, afterRow map[string]any
		beforeSnapshot      *revisions.RecordSnapshot
		afterSnapshot       revisions.RecordSnapshot
		mutationOrdinal     int
	}
	effects := make(map[uuid.UUID]*revisionEffect)
	var effectOrder []uuid.UUID
	versions := make(map[uuid.UUID]int64)
	sequenceNo := 1
	for _, rowPlan := range plan.Rows {
		request, err := entityCreateRequestFromRowPlan(viewSchemaID, plan.ClientTxnID, rowPlan)
		if err != nil {
			return ClipboardPasteResult{}, err
		}
		var (
			recordID       uuid.UUID
			rowVersion     int64
			beforeRow      map[string]any
			afterRow       map[string]any
			operationKind  string
			aliasMutations []aliashistory.Value
			beforeSnapshot *revisions.RecordSnapshot
		)
		switch viewSchemaID {
		case entitycontract.HostsViewSchemaID:
			record, before, operation, _, snapshot, err := s.upsertHostBatchTx(ctx, tx, actor, incidentID, request, now.UTC(), versions)
			if err != nil {
				return ClipboardPasteResult{}, err
			}
			if err := s.ports.projections.RefreshHostTx(ctx, tx, record.RecordID); err != nil {
				return ClipboardPasteResult{}, err
			}
			recordID = record.RecordID
			rowVersion = record.RowVersion
			beforeRow = before
			beforeSnapshot = snapshot
			afterRow = buildHostRow(record)
			operationKind = operation
			aliasMutations = record.AliasMutations
		case entitycontract.IdentitiesViewSchemaID:
			record, before, operation, _, snapshot, err := s.upsertIdentityBatchTx(ctx, tx, actor, incidentID, request, now.UTC(), versions)
			if err != nil {
				return ClipboardPasteResult{}, err
			}
			if err := s.ports.projections.RefreshIdentityTx(ctx, tx, record.RecordID); err != nil {
				return ClipboardPasteResult{}, err
			}
			recordID = record.RecordID
			rowVersion = record.RowVersion
			beforeRow = before
			beforeSnapshot = snapshot
			afterRow = buildIdentityRow(record)
			operationKind = operation
			aliasMutations = record.AliasMutations
		}
		afterSnapshot, err := s.ports.revisions.CaptureRecordSnapshotTx(ctx, tx, recordID)
		if err != nil {
			return ClipboardPasteResult{}, err
		}
		var beforeVersionID *string
		if beforeRow != nil {
			beforeVersion := beforeRow["row_version"].(int64)
			value := entityVersionID(targetKind, recordID, beforeVersion)
			beforeVersionID = &value
		}
		afterVersionID := entityVersionID(targetKind, recordID, rowVersion)
		if err := s.ports.revisions.AppendRecordMutationTx(ctx, tx, revisions.AppendRecordMutationParams{
			ChangeSetID:     changeSetID,
			SequenceNo:      sequenceNo,
			TargetKind:      targetKind,
			RecordID:        recordID,
			OperationKind:   operationKind,
			BeforeVersionID: beforeVersionID,
			AfterVersionID:  &afterVersionID,
			BeforeSnapshot:  beforeSnapshot,
			AfterSnapshot:   &afterSnapshot,
		}); err != nil {
			return ClipboardPasteResult{}, err
		}
		sequenceNo++
		if err := s.appendAliasCreateMutationsTx(ctx, tx, changeSetID, sequenceNo, aliasMutations); err != nil {
			return ClipboardPasteResult{}, err
		}
		sequenceNo += len(aliasMutations)
		if beforeRow == nil || !reflect.DeepEqual(beforeRow, afterRow) {
			effect := effects[recordID]
			if effect == nil {
				effect = &revisionEffect{recordID: recordID, beforeRow: beforeRow, beforeSnapshot: beforeSnapshot, mutationOrdinal: sequenceNo - len(aliasMutations) - 2}
				effects[recordID] = effect
				effectOrder = append(effectOrder, recordID)
			}
			effect.rowVersion, effect.afterRow, effect.afterSnapshot = rowVersion, afterRow, afterSnapshot
		}
		changed := entityChangedFieldKeys(beforeRow, afterRow)
		resultRows = append(resultRows, ClipboardPasteRowResult{
			RecordID:         recordID,
			RowVersion:       rowVersion,
			ChangedFieldKeys: changed,
			Row:              afterRow,
		})
		payloadRows = append(payloadRows, afterRow)
	}

	for _, recordID := range effectOrder {
		effect := effects[recordID]
		changedFields := entityChangedFieldKeys(effect.beforeRow, effect.afterRow)
		facts, err := s.revisionFacts(viewSchemaID, effect.beforeRow, effect.afterRow)
		if err != nil {
			return ClipboardPasteResult{}, err
		}
		if err := s.ports.revisions.AppendLiveRevisionTx(ctx, tx, revisions.LiveRevisionInput{
			ChangeSetID: changeSetID, RecordID: recordID, RowVersion: effect.rowVersion,
			BeforeSnapshot: effect.beforeSnapshot, AfterSnapshot: &effect.afterSnapshot,
			ConflictFacts: facts,
		}); err != nil {
			return ClipboardPasteResult{}, err
		}
		if err := s.appendRecordChangedTx(ctx, tx, incidentID, actor.ID, plan.ClientTxnID, changeSetID, recordID, effect.rowVersion, effect.mutationOrdinal, now, viewSchemaID, effect.afterRow, changedFields); err != nil {
			return ClipboardPasteResult{}, err
		}
	}

	// Each source position returns the final committed row, including when
	// several positions resolve to the same entity at the same row version.
	for index := range resultRows {
		if effect := effects[resultRows[index].RecordID]; effect != nil {
			resultRows[index].Row = effect.afterRow
			resultRows[index].RowVersion = effect.rowVersion
			resultRows[index].ChangedFieldKeys = entityChangedFieldKeys(effect.beforeRow, effect.afterRow)
			payloadRows[index] = effect.afterRow
		}
	}

	payload := map[string]any{
		"view_schema_id": viewSchemaID,
		"change_set_id":  changeSetID.String(),
		"rows":           payloadRows,
		"conflicts":      []any{},
	}
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, idempotencyKey, nil, requestHash, http.StatusOK, payload); err != nil {
		if authn.IsUniqueViolation(err) {
			return ClipboardPasteResult{}, authn.ErrClientTxnConflict
		}
		return ClipboardPasteResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return ClipboardPasteResult{}, fmt.Errorf("commit entity clipboard paste transaction: %w", err)
	}
	return ClipboardPasteResult{
		Payload:     payload,
		StatusCode:  http.StatusOK,
		IncidentID:  incidentID,
		ChangeSetID: changeSetID,
		ClientTxnID: plan.ClientTxnID,
		Rows:        resultRows,
	}, nil
}

func entityClipboardRoute(viewSchemaID string) (string, string, error) {
	switch viewSchemaID {
	case entitycontract.HostsViewSchemaID:
		return hostClipboardPasteRouteKey, "host", nil
	case entitycontract.IdentitiesViewSchemaID:
		return identityClipboardPasteRouteKey, "identity", nil
	default:
		return "", "", fmt.Errorf("unsupported entity clipboard paste view %q", viewSchemaID)
	}
}

func entityCreateRequestFromRowPlan(viewSchemaID string, clientTxnID string, rowPlan tabularingest.RowPlanV1) (CreateRequest, error) {
	request := CreateRequest{
		ClientTxnID: clientTxnID,
		Values:      make(map[string]string),
		AliasAdds:   make(map[string][]CollectionAction),
	}
	// An explicit empty cell reaches the field's clear/required-value contract
	// (REQ-03-147). On create it leaves an optional field unset; exact-match
	// reuse fills only missing values, so it changes nothing there. A cell that
	// breaks its field's contract rejects the whole paste.
	for _, cell := range rowPlan.Cells {
		descriptor, ok := entityFields.lookup(viewSchemaID, cell.FieldKey)
		if !ok {
			return CreateRequest{}, invalidEntityClipboardCell(cell.FieldKey)
		}
		switch {
		case cell.FieldKey == "host.aliases" || cell.FieldKey == "identity.aliases":
			// Aliases are optional and have no clear command.
			if _, outcome := fieldnorm.NormalizeContractText(stringcontracts.AliasTextV1, cell.RawValue); outcome == fieldnorm.TextEmpty {
				continue
			}
			normalized, ok := fieldnorm.NormalizeEntityAliasText(cell.RawValue)
			if !ok {
				return CreateRequest{}, invalidEntityClipboardCell(cell.FieldKey)
			}
			request.AliasAdds[cell.FieldKey] = append(request.AliasAdds[cell.FieldKey], CollectionAction{
				Op:             "add_alias",
				RawText:        normalized,
				NormalizedText: normalized,
			})
		case descriptor.patch == entityFieldPatchCollection:
			// Other collections, such as the party assignments of REQ-01-327a,
			// take identifiers that clipboard text does not carry, so only an
			// empty cell is admitted.
			if strings.TrimSpace(cell.RawValue) != "" {
				return CreateRequest{}, invalidEntityClipboardCell(cell.FieldKey)
			}
		default:
			// Cell text follows the scalar rule of an interactive create
			// (REQ-03-150).
			normalized, reason := admitEntityScalarText(descriptor.owner, &cell.RawValue)
			if !reason.IsZero() {
				return CreateRequest{}, invalidEntityClipboardCell(cell.FieldKey)
			}
			if normalized != nil {
				request.Values[cell.FieldKey] = *normalized
			}
		}
	}
	if len(request.Values) == 0 && len(request.AliasAdds) == 0 {
		return CreateRequest{}, ErrInvalidCreateRequest
	}
	return request, nil
}

func invalidEntityClipboardCell(fieldKey string) error {
	return fmt.Errorf("%w: invalid %s cell", tabularingest.ErrInvalidClipboard, fieldKey)
}

func entityChangedFieldKeys(before map[string]any, after map[string]any) []string {
	beforeCells, _ := before["cells"].(map[string]any)
	afterCells, _ := after["cells"].(map[string]any)
	candidates := make(map[string]struct{}, len(beforeCells)+len(afterCells))
	for fieldKey := range beforeCells {
		candidates[fieldKey] = struct{}{}
	}
	for fieldKey := range afterCells {
		candidates[fieldKey] = struct{}{}
	}
	keys := make([]string, 0, len(candidates))
	for fieldKey := range candidates {
		beforeValue, beforePresent := beforeCells[fieldKey]
		afterValue, afterPresent := afterCells[fieldKey]
		if beforePresent != afterPresent || !reflect.DeepEqual(beforeValue, afterValue) {
			keys = append(keys, fieldKey)
		}
	}
	slices.Sort(keys)
	return keys
}

func entityClipboardPasteRequestHash(viewSchemaID string, clientTxnID string, clipboardText string, format string, startFieldKey string, columns []string, headerMode ...string) []byte {
	_ = clientTxnID
	payload := map[string]any{
		"view_schema_id":  viewSchemaID,
		"clipboard_text":  clipboardText,
		"format":          format,
		"start_field_key": startFieldKey,
		"columns":         append([]string(nil), columns...),
	}
	if len(headerMode) > 0 && headerMode[0] == "none" {
		payload["header_mode"] = "none"
	}
	data, _ := json.Marshal(payload)
	sum := sha256.Sum256(data)
	hash := make([]byte, len(sum))
	copy(hash, sum[:])
	return hash
}
