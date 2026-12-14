package mentions

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/entities/mentions/historyvalue"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/mentioneffects"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
)

var ErrEntityMentionNotFound = newInvalidMutationTargetError("entities: entity mention not found")
var ErrResolvedRecordNotFound = newInvalidMutationTargetError("entities: resolved record not found")
var ErrSourceRecordNotFound = errors.New("entities: source record not found")
var ErrRecordDeletedUseRestore = errors.New("entities: record deleted use restore")

type invalidMutationTargetError struct {
	message string
}

func newInvalidMutationTargetError(message string) *invalidMutationTargetError {
	return &invalidMutationTargetError{message: message}
}

func (e *invalidMutationTargetError) Error() string {
	return e.message
}

type MentionTransitionError struct {
	FromStatus     string
	ToStatus       string
	ReasonCode     string
	ViolatedGuards []string
}

func (e *MentionTransitionError) Error() string {
	return fmt.Sprintf("entities: illegal mention transition %s -> %s", e.FromStatus, e.ToStatus)
}

type MentionRowVersionConflictError struct {
	EntityMentionID          uuid.UUID
	BaseMentionRowVersion    int64
	CurrentMentionRowVersion int64
	SourceRecordID           uuid.UUID
}

func (e *MentionRowVersionConflictError) Error() string {
	return fmt.Sprintf("entities: mention row version conflict for %s", e.EntityMentionID)
}

type MentionTargetValidationError struct {
	Reason string
}

func (e *MentionTargetValidationError) Error() string {
	return fmt.Sprintf("entities: invalid resolved target: %s", e.Reason)
}

type mentionActionRecord struct {
	EntityMentionID  uuid.UUID
	IncidentID       uuid.UUID
	SourceRecordID   uuid.UUID
	SourceFieldKey   string
	EntityType       string
	OriginKind       string
	OriginLocator    string
	RawText          string
	NormalizedText   string
	ResolutionStatus string
	RowVersion       int64
	Ordinal          int32
	CreatedByUserID  uuid.UUID
	CreatedAt        time.Time
	ResolvedRecordID *uuid.UUID
	ResolvedByUserID *uuid.UUID
	ResolvedAt       *time.Time
	ResolutionMethod *string
	Role             string
}

type mentionTargetRecord struct {
	RecordID   uuid.UUID
	IncidentID uuid.UUID
	EntityType string
}

type mentionMutationResult struct {
	Before        mentionActionRecord
	After         mentionActionRecord
	ActiveLink    *LinkCommandResult
	LinkMutations []LinkMutation
}

type MentionActionAccess struct {
	Role string
}

func (s *Store) GetMentionActionAccess(ctx context.Context, mentionID uuid.UUID, userID uuid.UUID) (MentionActionAccess, error) {
	row := s.pool.QueryRow(ctx, `
SELECT
    m.entity_mention_id,
    r.incident_id,
    m.source_record_id,
    m.source_field_key,
    m.entity_type,
    m.origin_kind,
    m.origin_locator,
    m.raw_text,
    m.normalized_text,
    m.resolution_status,
    m.row_version,
    m.ordinal,
    m.created_by_user_id,
    m.created_at,
    m.resolved_record_id,
    m.resolved_by_user_id,
    m.resolved_at,
    m.resolution_method,
    im.role
  FROM entity_mentions m
  JOIN records r ON r.record_id = m.source_record_id
  LEFT JOIN incident_memberships im
    ON im.incident_id = r.incident_id
   AND im.user_id = $2
 WHERE m.entity_mention_id = $1
`, mentionID, userID)
	record, err := scanMentionActionRecord(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return MentionActionAccess{}, ErrEntityMentionNotFound
	}
	if err != nil {
		return MentionActionAccess{}, fmt.Errorf("load mention action access: %w", err)
	}
	if strings.TrimSpace(record.Role) == "" {
		return MentionActionAccess{}, ErrEntityMentionNotFound
	}
	return MentionActionAccess{Role: record.Role}, nil
}

var errMentionPreparationChanged = errors.New("entities: Mention reference preparation changed")

func (s *Store) ApplyMentionAction(ctx context.Context, actor authn.UserRecord, mentionID uuid.UUID, request MentionActionRequest, requestHash []byte, requestID string, now time.Time) (MentionActionResult, error) {
	for {
		result, err := s.applyMentionActionAttempt(ctx, actor, mentionID, request, requestHash, requestID, now)
		if !errors.Is(err, errMentionPreparationChanged) {
			return result, err
		}
		if err := ctx.Err(); err != nil {
			return MentionActionResult{}, err
		}
	}
}

func (s *Store) applyMentionActionAttempt(ctx context.Context, actor authn.UserRecord, mentionID uuid.UUID, request MentionActionRequest, requestHash []byte, requestID string, now time.Time) (MentionActionResult, error) {
	scopeKey := mentionIdempotencyScope(mentionID)
	idempotencyKey := authn.RouteIdempotencyKey{
		RouteKey:    mentionActionRouteKey,
		ActorUserID: actor.ID,
		ScopeKey:    scopeKey,
		ClientTxnID: request.ClientTxnID,
	}
	if existing, err := s.authStore.GetRouteIdempotency(ctx, idempotencyKey); err == nil {
		if !bytes.Equal(existing.RequestHash, requestHash) {
			return MentionActionResult{}, authn.ErrClientTxnConflict
		}
		payload, err := decodeStoredResponse(existing.ResponseJSON)
		if err != nil {
			return MentionActionResult{}, fmt.Errorf("decode replayed mention action payload: %w", err)
		}
		return MentionActionResult{
			Payload:    payload,
			StatusCode: http.StatusOK,
			Replayed:   true,
		}, nil
	} else if !errors.Is(err, authn.ErrNotFound) {
		return MentionActionResult{}, fmt.Errorf("query mention action idempotency: %w", err)
	}

	tx, err := revisions.BeginTx(ctx, s.pool, pgx.TxOptions{})
	if err != nil {
		return MentionActionResult{}, fmt.Errorf("begin mention action transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	mention, err := s.prepareMentionActionRecordTx(ctx, tx, mentionID, nil, "", request.ResolvedRecordID)
	if err != nil {
		return MentionActionResult{}, err
	}
	if err := s.incidentAccess.RequireOpenTx(ctx, tx, mention.IncidentID); err != nil {
		return MentionActionResult{}, err
	}
	if mention.RowVersion != request.BaseMentionRowVersion {
		return MentionActionResult{}, &MentionRowVersionConflictError{
			EntityMentionID:          mention.EntityMentionID,
			BaseMentionRowVersion:    request.BaseMentionRowVersion,
			CurrentMentionRowVersion: mention.RowVersion,
			SourceRecordID:           mention.SourceRecordID,
		}
	}

	timelineState, err := s.ports.timeline.PrepareMentionActionTx(ctx, tx, mention.SourceRecordID)
	if errors.Is(err, mentioneffects.ErrSourceRecordNotFound) {
		return MentionActionResult{}, ErrSourceRecordNotFound
	}
	if err != nil {
		return MentionActionResult{}, err
	}
	beforeSnapshot, err := s.ports.revisions.CaptureRecordSnapshotTx(ctx, tx, mention.SourceRecordID)
	if err != nil {
		return MentionActionResult{}, err
	}

	var validatedTarget *mentionTargetRecord
	if request.Action == "resolve_item" {
		validatedTarget, err = s.validateMentionResolvedTargetTx(ctx, tx, actor.ID, mention.IncidentID, mention.EntityType, *request.ResolvedRecordID, mention.ResolvedRecordID)
		if err != nil {
			return MentionActionResult{}, err
		}
	}

	outcome, err := s.applyMentionActionTx(ctx, tx, actor.ID, mention, request.Action, validatedTarget, resolutionMethodPointer("explicit_resolve_route"), now.UTC())
	if err != nil {
		return MentionActionResult{}, err
	}

	timelineResult, err := s.ports.timeline.ApplyMentionActionEffectsTx(ctx, tx, timelineState, mentioneffects.ActionCommand{
		IncidentID:  mention.IncidentID,
		ActorUserID: actor.ID,
		EffectiveAt: now.UTC(),
	})
	if errors.Is(err, mentioneffects.ErrSourceRecordNotFound) {
		return MentionActionResult{}, ErrSourceRecordNotFound
	}
	if err != nil {
		return MentionActionResult{}, err
	}
	afterSnapshot, err := s.ports.revisions.CaptureRecordSnapshotTx(ctx, tx, timelineResult.SourceRecordID)
	if err != nil {
		return MentionActionResult{}, err
	}

	changeSetID, err := s.ports.revisions.AppendChangeSetTx(ctx, tx, changeSetParams{
		IncidentID:  mention.IncidentID,
		ActorUserID: actor.ID,
		Source:      mentionActionRouteKey,
		Reason:      request.Reason,
		ClientTxnID: &request.ClientTxnID,
		RequestID:   &requestID,
		CreatedAt:   now.UTC(),
	})
	if err != nil {
		return MentionActionResult{}, err
	}

	sequenceNo := 1
	if err := s.ports.revisions.AppendRecordMutationTx(ctx, tx, revisions.AppendRecordMutationParams{
		ChangeSetID:     changeSetID,
		SequenceNo:      sequenceNo,
		TargetKind:      "timeline_record",
		RecordID:        timelineResult.SourceRecordID,
		OperationKind:   "patch",
		BeforeVersionID: &timelineResult.BeforeVersionID,
		AfterVersionID:  &timelineResult.AfterVersionID,
		BeforeSnapshot:  &beforeSnapshot,
		AfterSnapshot:   &afterSnapshot,
	}); err != nil {
		return MentionActionResult{}, err
	}
	sequenceNo++
	beforeMentionVersion := mentionVersionID(outcome.Before.EntityMentionID, outcome.Before.RowVersion)
	afterMentionVersion := mentionVersionID(outcome.After.EntityMentionID, outcome.After.RowVersion)
	if err := s.ports.revisions.AppendMutationTx(ctx, tx, mutationParams{
		ChangeSetID:     changeSetID,
		SequenceNo:      sequenceNo,
		TargetKind:      "entity_mention",
		TargetID:        outcome.After.EntityMentionID.String(),
		OperationKind:   "patch",
		BeforeVersionID: &beforeMentionVersion,
		AfterVersionID:  &afterMentionVersion,
		BeforeValue:     buildMentionMutationValue(outcome.Before),
		AfterValue:      buildMentionMutationValue(outcome.After),
	}); err != nil {
		return MentionActionResult{}, err
	}
	sequenceNo++
	for _, mutation := range outcome.LinkMutations {
		if err := s.ports.revisions.AppendMutationTx(ctx, tx, mutationParams{
			ChangeSetID:   changeSetID,
			SequenceNo:    sequenceNo,
			TargetKind:    "record_link",
			TargetID:      mutation.RecordLinkID.String(),
			OperationKind: mutation.Operation,
			BeforeValue:   mutation.BeforeValue,
			AfterValue:    mutation.AfterValue,
		}); err != nil {
			return MentionActionResult{}, err
		}
		sequenceNo++
	}
	timelineFields, err := s.conflictFields.ResolveViewSchema(timelineViewSchemaID)
	if err != nil {
		return MentionActionResult{}, fmt.Errorf("resolve timeline conflict fields: %w", err)
	}
	if err := s.ports.revisions.AppendLiveRevisionTx(ctx, tx, revisions.LiveRevisionInput{
		ChangeSetID:    changeSetID,
		RecordID:       timelineResult.SourceRecordID,
		RowVersion:     timelineResult.RowVersion,
		BeforeSnapshot: &beforeSnapshot,
		AfterSnapshot:  &afterSnapshot,
		ConflictFacts:  revisions.WritableValueFacts(timelineFields, timelineResult.BeforeRow, timelineResult.AfterRow),
	}); err != nil {
		return MentionActionResult{}, err
	}

	entityInvalidations, err := s.mentionEntityInvalidationsTx(ctx, tx, outcome)
	if err != nil {
		return MentionActionResult{}, err
	}
	if err := s.appendMentionActionIntentsTx(
		ctx,
		tx,
		mention.IncidentID,
		actor.ID,
		request.ClientTxnID,
		changeSetID,
		timelineResult,
		entityInvalidations,
		now.UTC(),
	); err != nil {
		return MentionActionResult{}, err
	}

	payload := buildMentionActionPayload(mention.IncidentID, outcome.After, timelineResult.SourceRecordID, timelineResult.RowVersion, changeSetID, outcome.ActiveLink)
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, idempotencyKey, nil, requestHash, http.StatusOK, payload); err != nil {
		if authn.IsUniqueViolation(err) {
			return MentionActionResult{}, authn.ErrClientTxnConflict
		}
		return MentionActionResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return MentionActionResult{}, fmt.Errorf("commit mention action transaction: %w", err)
	}

	return MentionActionResult{
		Payload:                payload,
		StatusCode:             http.StatusOK,
		IncidentID:             mention.IncidentID,
		SourceRecordID:         timelineResult.SourceRecordID,
		SourceRecordRowVersion: timelineResult.RowVersion,
		ChangeSetID:            changeSetID,
		ClientTxnID:            request.ClientTxnID,
		ChangedFieldKeys:       mentionChangedFieldKeys(mention.SourceFieldKey),
		EntityInvalidations:    entityInvalidations,
	}, nil
}

func (s *Store) ApplyMentionLifecycleTx(ctx context.Context, tx pgx.Tx, actor authn.UserRecord, sourceRecordID uuid.UUID, sourceFieldKey string, mentionID uuid.UUID, action string, resolvedRecordID *uuid.UUID, now time.Time) ([]LinkMutation, error) {
	mention, err := s.prepareMentionActionRecordTx(ctx, tx, mentionID, &sourceRecordID, sourceFieldKey, resolvedRecordID)
	if err != nil {
		return nil, err
	}
	if mention.SourceRecordID != sourceRecordID || mention.SourceFieldKey != sourceFieldKey {
		return nil, ErrInvalidMentionResolution
	}

	var validatedTarget *mentionTargetRecord
	if action == "resolve_item" {
		if resolvedRecordID == nil {
			return nil, ErrInvalidMentionResolution
		}
		validatedTarget, err = s.validateMentionResolvedTargetTx(ctx, tx, actor.ID, mention.IncidentID, mention.EntityType, *resolvedRecordID, mention.ResolvedRecordID)
		if err != nil {
			return nil, err
		}
	}
	result, err := s.applyMentionActionTx(ctx, tx, actor.ID, mention, action, validatedTarget, resolutionMethodPointer("explicit_resolve_route"), now.UTC())
	if err != nil {
		return nil, err
	}
	return append([]LinkMutation(nil), result.LinkMutations...), nil
}

func (s *Store) applyMentionActionTx(ctx context.Context, tx pgx.Tx, actorUserID uuid.UUID, mention mentionActionRecord, action string, target *mentionTargetRecord, resolutionMethod *string, now time.Time) (mentionMutationResult, error) {
	toStatus, err := s.TransitionStatus(mention.SourceFieldKey, mention.ResolutionStatus, action)
	if err != nil {
		return mentionMutationResult{}, err
	}
	linkType, _ := mentionLinkType(mention.SourceFieldKey)

	before := mention
	after := mention
	after.RowVersion++
	after.ResolutionStatus = toStatus

	switch action {
	case "resolve_item":
		if target == nil {
			return mentionMutationResult{}, &MentionTargetValidationError{Reason: "missing_target"}
		}
		targetID := target.RecordID
		after.ResolvedRecordID = &targetID
		resolvedBy := actorUserID
		after.ResolvedByUserID = &resolvedBy
		resolvedAt := now.UTC().Truncate(time.Microsecond)
		after.ResolvedAt = &resolvedAt
		after.ResolutionMethod = cloneStringPointer(resolutionMethod)
	case "dismiss_item", "revert_to_unresolved":
		after.ResolvedRecordID = nil
		after.ResolvedByUserID = nil
		after.ResolvedAt = nil
		after.ResolutionMethod = nil
	default:
		return mentionMutationResult{}, &MentionTargetValidationError{Reason: "unsupported_action"}
	}

	if _, err := tx.Exec(ctx, `
UPDATE entity_mentions
   SET resolution_status = $2,
       row_version = $3,
       resolved_record_id = $4,
       resolved_by_user_id = $5,
       resolved_at = $6,
       resolution_method = $7
 WHERE entity_mention_id = $1
`, mention.EntityMentionID, after.ResolutionStatus, after.RowVersion, after.ResolvedRecordID, after.ResolvedByUserID, after.ResolvedAt, after.ResolutionMethod); err != nil {
		return mentionMutationResult{}, fmt.Errorf("update entity mention lifecycle: %w", err)
	}

	var (
		activeLink    *LinkCommandResult
		linkMutations = make([]LinkMutation, 0, 2)
	)
	if before.ResolvedRecordID != nil && (after.ResolvedRecordID == nil || *after.ResolvedRecordID != *before.ResolvedRecordID) {
		removeOldLink, err := shouldTombstoneMentionLinkTx(ctx, tx, before, *before.ResolvedRecordID)
		if err != nil {
			return mentionMutationResult{}, err
		}
		if removeOldLink {
			tombstoned, found, err := s.ports.links.TombstoneActiveMentionLinkTx(ctx, tx, LinkCommand{
				IncidentID:  before.IncidentID,
				SrcRecordID: before.SourceRecordID,
				DstRecordID: *before.ResolvedRecordID,
				LinkType:    LinkType(linkType),
				ActorUserID: actorUserID,
				Now:         now.UTC(),
			})
			if err != nil {
				return mentionMutationResult{}, err
			}
			if found && tombstoned.Mutation != nil {
				linkMutations = append(linkMutations, *tombstoned.Mutation)
			}
		}
	}
	if after.ResolvedRecordID != nil {
		link, err := s.ports.links.UpsertMentionLinkTx(ctx, tx, LinkCommand{
			IncidentID:  after.IncidentID,
			SrcRecordID: after.SourceRecordID,
			DstRecordID: *after.ResolvedRecordID,
			LinkType:    LinkType(linkType),
			ActorUserID: actorUserID,
			Now:         now.UTC(),
		})
		if err != nil {
			return mentionMutationResult{}, err
		}
		activeLink = &link
		if link.Mutation != nil {
			linkMutations = append(linkMutations, *link.Mutation)
		}
	}
	if err := s.refreshMentionEntityRowsTx(ctx, tx, before, after); err != nil {
		return mentionMutationResult{}, err
	}

	return mentionMutationResult{
		Before:        before,
		After:         after,
		ActiveLink:    activeLink,
		LinkMutations: linkMutations,
	}, nil
}

func (s *Store) refreshMentionEntityRowsTx(ctx context.Context, tx pgx.Tx, before mentionActionRecord, after mentionActionRecord) error {
	seen := map[uuid.UUID]struct{}{}
	for _, recordID := range []*uuid.UUID{before.ResolvedRecordID, after.ResolvedRecordID} {
		if recordID == nil {
			continue
		}
		if _, ok := seen[*recordID]; ok {
			continue
		}
		seen[*recordID] = struct{}{}
		var refreshErr error
		switch after.EntityType {
		case "host":
			refreshErr = s.ports.projections.RefreshHostTx(ctx, tx, *recordID)
		case "identity":
			refreshErr = s.ports.projections.RefreshIdentityTx(ctx, tx, *recordID)
		default:
			return fmt.Errorf("refresh entity mention projection: unsupported entity type %q", after.EntityType)
		}
		if refreshErr != nil {
			return refreshErr
		}
	}
	return nil
}

func (s *Store) mentionEntityInvalidationsTx(ctx context.Context, tx pgx.Tx, outcome mentionMutationResult) ([]MentionEntityInvalidation, error) {
	viewSchemaID, changedFieldKey, ok := mentionEntityInvalidationSurface(outcome.After.EntityType)
	if !ok {
		return nil, nil
	}

	seen := make(map[uuid.UUID]struct{}, 2)
	recordIDs := make([]uuid.UUID, 0, 2)
	for _, recordID := range []*uuid.UUID{outcome.Before.ResolvedRecordID, outcome.After.ResolvedRecordID} {
		if recordID == nil {
			continue
		}
		if _, ok := seen[*recordID]; ok {
			continue
		}
		seen[*recordID] = struct{}{}
		recordIDs = append(recordIDs, *recordID)
	}
	slices.SortFunc(recordIDs, func(left uuid.UUID, right uuid.UUID) int {
		return strings.Compare(left.String(), right.String())
	})

	invalidations := make([]MentionEntityInvalidation, 0, len(recordIDs))
	for _, recordID := range recordIDs {
		rowVersion, err := s.ports.records.LoadRowVersionTx(ctx, tx, recordID)
		if err != nil {
			return nil, fmt.Errorf("load mention entity invalidation row version: %w", err)
		}
		invalidations = append(invalidations, MentionEntityInvalidation{
			RecordID:         recordID,
			RowVersion:       rowVersion,
			ViewSchemaID:     viewSchemaID,
			ChangedFieldKeys: []string{changedFieldKey},
		})
	}
	return invalidations, nil
}

func mentionEntityInvalidationSurface(entityType string) (string, string, bool) {
	switch entityType {
	case "host":
		return entitycontract.HostsViewSchemaID, "host.linked_event_count", true
	case "identity":
		return entitycontract.IdentitiesViewSchemaID, "identity.linked_event_count", true
	default:
		return "", "", false
	}
}

// Every caller protects the source and both ends of a resolution before taking
// the owned Mention lock. An enclosing Timeline transaction already owns the
// complete union, so these acquisitions retain its existing protection.
func (s *Store) prepareMentionActionRecordTx(ctx context.Context, tx pgx.Tx, mentionID uuid.UUID, expectedSource *uuid.UUID, expectedField string, target *uuid.UUID) (mentionActionRecord, error) {
	before, err := readMentionActionRecordTx(ctx, tx, mentionID, false)
	if err != nil {
		return mentionActionRecord{}, err
	}
	if expectedSource != nil && (before.SourceRecordID != *expectedSource || before.SourceFieldKey != expectedField) {
		return mentionActionRecord{}, ErrInvalidMentionResolution
	}
	ids := []uuid.UUID{before.SourceRecordID}
	if before.ResolvedRecordID != nil {
		ids = append(ids, *before.ResolvedRecordID)
	}
	if target != nil {
		ids = append(ids, *target)
	}
	envelopes, err := s.ports.records.LoadEnvelopesForNoKeyUpdateTx(ctx, tx, ids)
	if err != nil {
		return mentionActionRecord{}, err
	}
	// REQ-01-211, REQ-01-705: the locked source record is classified before the
	// incident-lifecycle and mention-version checks. A soft-deleted source must
	// be restored first; a mention never outlives its source envelope.
	source, found := envelopes[before.SourceRecordID]
	switch err := records.ClassifyTargetPresence(found, source.DeletedAt); {
	case errors.Is(err, records.ErrTargetNotFound):
		return mentionActionRecord{}, ErrEntityMentionNotFound
	case errors.Is(err, records.ErrTargetDeleted):
		return mentionActionRecord{}, ErrRecordDeletedUseRestore
	}
	current, err := readMentionActionRecordTx(ctx, tx, mentionID, true)
	if err != nil {
		return mentionActionRecord{}, err
	}
	if current.RowVersion != before.RowVersion || current.SourceRecordID != before.SourceRecordID {
		return mentionActionRecord{}, errMentionPreparationChanged
	}
	return current, nil
}

func readMentionActionRecordTx(ctx context.Context, tx pgx.Tx, mentionID uuid.UUID, lock bool) (mentionActionRecord, error) {
	query := `
SELECT
    m.entity_mention_id,
    r.incident_id,
    m.source_record_id,
    m.source_field_key,
    m.entity_type,
    m.origin_kind,
    m.origin_locator,
    m.raw_text,
    m.normalized_text,
    m.resolution_status,
    m.row_version,
    m.ordinal,
    m.created_by_user_id,
    m.created_at,
    m.resolved_record_id,
    m.resolved_by_user_id,
    m.resolved_at,
    m.resolution_method
    ,
    NULL::text AS role
  FROM entity_mentions m
  JOIN records r ON r.record_id = m.source_record_id
 WHERE m.entity_mention_id = $1
`
	if lock {
		query += " FOR UPDATE OF m"
	}
	row := tx.QueryRow(ctx, query, mentionID)
	record, err := scanMentionActionRecord(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return mentionActionRecord{}, ErrEntityMentionNotFound
	}
	if err != nil {
		return mentionActionRecord{}, fmt.Errorf("load mention action record: %w", err)
	}
	return record, nil
}

func (s *Store) validateMentionResolvedTargetTx(ctx context.Context, tx pgx.Tx, actorUserID uuid.UUID, incidentID uuid.UUID, entityType string, resolvedRecordID uuid.UUID, previousRecordID *uuid.UUID) (*mentionTargetRecord, error) {
	ids := []uuid.UUID{resolvedRecordID}
	if previousRecordID != nil {
		ids = append(ids, *previousRecordID)
	}
	envelopes, err := s.ports.records.LoadEnvelopesForNoKeyUpdateTx(ctx, tx, ids)
	if err != nil {
		return nil, fmt.Errorf("admit mention target envelopes: %w", err)
	}
	if _, ok := envelopes[resolvedRecordID]; !ok {
		return nil, ErrResolvedRecordNotFound
	}

	rows, err := tx.Query(ctx, `
SELECT entity_type, incident_id, record_id
  FROM (
        SELECT 'host'::text AS entity_type, h.incident_id, h.record_id
          FROM hosts h
          JOIN records r ON r.record_id = h.record_id AND r.deleted_at IS NULL
          JOIN incident_memberships im
            ON im.incident_id = h.incident_id
           AND im.user_id = $1
         WHERE h.record_id = $2
           AND h.host_state IN ('stub', 'canonical')
        UNION ALL
        SELECT 'identity'::text AS entity_type, i.incident_id, i.record_id
          FROM identities i
          JOIN records r ON r.record_id = i.record_id AND r.deleted_at IS NULL
          JOIN incident_memberships im
            ON im.incident_id = i.incident_id
           AND im.user_id = $1
         WHERE i.record_id = $2
           AND i.identity_state IN ('stub', 'canonical')
  ) visible_records
`, actorUserID, resolvedRecordID)
	if err != nil {
		return nil, fmt.Errorf("query mention resolved target: %w", err)
	}
	defer rows.Close()

	var target *mentionTargetRecord
	if rows.Next() {
		var record mentionTargetRecord
		if err := rows.Scan(&record.EntityType, &record.IncidentID, &record.RecordID); err != nil {
			return nil, fmt.Errorf("scan mention resolved target: %w", err)
		}
		target = &record
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate mention resolved target: %w", err)
	}
	if target == nil {
		return nil, ErrResolvedRecordNotFound
	}
	if target.EntityType != entityType || target.IncidentID != incidentID {
		return nil, &MentionTargetValidationError{Reason: "incompatible_target"}
	}
	return target, nil
}

func shouldTombstoneMentionLinkTx(ctx context.Context, tx pgx.Tx, mention mentionActionRecord, resolvedRecordID uuid.UUID) (bool, error) {
	var exists bool
	if err := tx.QueryRow(ctx, `
SELECT EXISTS (
    SELECT 1
      FROM entity_mentions
     WHERE source_record_id = $1
       AND source_field_key = $2
       AND entity_mention_id <> $3
       AND resolution_status = 'resolved'
       AND resolved_record_id = $4
)
`, mention.SourceRecordID, mention.SourceFieldKey, mention.EntityMentionID, resolvedRecordID).Scan(&exists); err != nil {
		return false, fmt.Errorf("query sibling resolved mentions: %w", err)
	}
	return !exists, nil
}

func mentionLinkType(sourceFieldKey string) (string, bool) {
	switch sourceFieldKey {
	case "timeline.host_refs":
		return "observed_on_host", true
	case "timeline.identity_refs":
		return "observed_as_identity", true
	default:
		return "", false
	}
}

// TransitionStatus applies the source-owned lifecycle matrix without reading or
// changing a Mention. Preview callers supply their simulated status.
func (*Store) TransitionStatus(field, from, action string) (string, error) {
	_, supported := mentionLinkType(field)
	to, legal := mentionActionState(action)
	if to == "" {
		return "", fmt.Errorf("entities: unsupported mention action %q", action)
	}
	// Core 01 §3.3.6.2: an unsupported source field fails a registered guard;
	// a status outside the action's matrix is a matrix rejection with no guard.
	if !supported {
		return "", &MentionTransitionError{FromStatus: from, ToStatus: to, ReasonCode: "guards_not_satisfied", ViolatedGuards: []string{"mention_source_field_supported"}}
	}
	if !slices.Contains(legal, from) {
		return "", &MentionTransitionError{FromStatus: from, ToStatus: to, ReasonCode: "transition_not_allowed", ViolatedGuards: []string{}}
	}
	return to, nil
}

func mentionActionState(action string) (string, []string) {
	switch action {
	case "resolve_item":
		return "resolved", []string{"unresolved", "resolved"}
	case "dismiss_item":
		return "dismissed", []string{"unresolved", "resolved"}
	case "revert_to_unresolved":
		return "unresolved", []string{"resolved", "dismissed"}
	default:
		return "", nil
	}
}

func buildMentionActionPayload(incidentID uuid.UUID, mention mentionActionRecord, sourceRecordID uuid.UUID, sourceRecordRowVersion int64, changeSetID uuid.UUID, activeLink *LinkCommandResult) map[string]any {
	data := map[string]any{
		"incident_id": incidentID.String(),
		"entity_mention": map[string]any{
			"entity_mention_id":   mention.EntityMentionID.String(),
			"source_record_id":    mention.SourceRecordID.String(),
			"source_field_key":    mention.SourceFieldKey,
			"entity_type":         mention.EntityType,
			"raw_text":            mention.RawText,
			"normalized_text":     mention.NormalizedText,
			"resolution_status":   mention.ResolutionStatus,
			"resolved_record_id":  formatUUIDPointer(mention.ResolvedRecordID),
			"row_version":         mention.RowVersion,
			"resolved_at":         formatTimestampPointer(mention.ResolvedAt),
			"resolved_by_user_id": formatUUIDPointer(mention.ResolvedByUserID),
			"resolution_method":   derefString(mention.ResolutionMethod),
		},
		"source_record": map[string]any{
			"record_id":   sourceRecordID.String(),
			"row_version": sourceRecordRowVersion,
		},
		"change_set_id": changeSetID.String(),
	}
	if activeLink != nil {
		data["active_link"] = map[string]any{
			"record_link_id": activeLink.RecordLinkID.String(),
			"src_record_id":  activeLink.SrcRecordID.String(),
			"dst_record_id":  activeLink.DstRecordID.String(),
			"link_type":      activeLink.LinkType,
		}
	}
	return data
}

func buildMentionMutationValue(mention mentionActionRecord) map[string]any {
	return (historyvalue.Value{
		MentionID: mention.EntityMentionID, SourceRecordID: mention.SourceRecordID,
		EntityType: mention.EntityType, SourceFieldKey: mention.SourceFieldKey,
		OriginKind: mention.OriginKind, OriginLocator: mention.OriginLocator,
		RawText: mention.RawText, NormalizedText: mention.NormalizedText,
		ResolutionStatus: mention.ResolutionStatus, RowVersion: mention.RowVersion,
		Ordinal: mention.Ordinal, CreatedByUserID: mention.CreatedByUserID, CreatedAt: mention.CreatedAt,
		ResolvedRecordID: mention.ResolvedRecordID, ResolvedByUserID: mention.ResolvedByUserID,
		ResolvedAt: mention.ResolvedAt, ResolutionMethod: mention.ResolutionMethod,
	}).Map()
}

func mentionVersionID(mentionID uuid.UUID, rowVersion int64) string {
	return fmt.Sprintf("entity_mention:%s:%d", mentionID.String(), rowVersion)
}

func mentionChangedFieldKeys(sourceFieldKey string) []string {
	keys := []string{sourceFieldKey, "timeline.has_unresolved_mentions"}
	slices.Sort(keys)
	return keys
}

func mentionIdempotencyScope(mentionID uuid.UUID) string {
	return mentionID.String()
}

func resolutionMethodPointer(value string) *string {
	return &value
}

func scanMentionActionRecord(row pgx.Row) (mentionActionRecord, error) {
	var (
		record           mentionActionRecord
		resolvedRecordID pgtype.UUID
		resolvedByUserID pgtype.UUID
		resolvedAt       pgtype.Timestamptz
		resolutionMethod pgtype.Text
		role             pgtype.Text
	)
	if err := row.Scan(
		&record.EntityMentionID,
		&record.IncidentID,
		&record.SourceRecordID,
		&record.SourceFieldKey,
		&record.EntityType,
		&record.OriginKind,
		&record.OriginLocator,
		&record.RawText,
		&record.NormalizedText,
		&record.ResolutionStatus,
		&record.RowVersion,
		&record.Ordinal,
		&record.CreatedByUserID,
		&record.CreatedAt,
		&resolvedRecordID,
		&resolvedByUserID,
		&resolvedAt,
		&resolutionMethod,
		&role,
	); err != nil {
		return mentionActionRecord{}, err
	}
	if resolvedRecordID.Valid {
		value := uuid.Must(uuid.FromBytes(resolvedRecordID.Bytes[:]))
		record.ResolvedRecordID = &value
	}
	if resolvedByUserID.Valid {
		value := uuid.Must(uuid.FromBytes(resolvedByUserID.Bytes[:]))
		record.ResolvedByUserID = &value
	}
	if resolvedAt.Valid {
		value := resolvedAt.Time.UTC()
		record.ResolvedAt = &value
	}
	if resolutionMethod.Valid {
		value := resolutionMethod.String
		record.ResolutionMethod = &value
	}
	if role.Valid {
		record.Role = role.String
	}
	return record, nil
}
