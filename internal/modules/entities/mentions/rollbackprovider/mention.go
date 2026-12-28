package rollbackprovider

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JochiRaider/cartulary/internal/modules/entities/mentions/historyvalue"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

type MentionProvider struct{}

var _ rollbackcontract.NonRowTargetProvider = MentionProvider{}

func NewMentionProvider() MentionProvider { return MentionProvider{} }

type mentionIdentity struct {
	mentionID      uuid.UUID
	sourceRecordID uuid.UUID
	sourceFieldKey string
	entityType     string
	status         string
	rowVersion     int64
	// creation marks the inverse of the Mention's create mutation, which
	// deletes the Mention.
	creation bool
	// restoredResolution is the record the inverse leaves the Mention
	// resolved to: the one its retained before value names when that value
	// is resolved. The inverse of a creation leaves none.
	restoredResolution *uuid.UUID
}

// mentionTarget is one target with what its checks found.
type mentionTarget struct {
	target     rollbackcontract.NonRowTarget
	identity   mentionIdentity
	descriptor rollbackcontract.TargetDescriptor
	// err is the precondition the target meets; once set, later checks skip
	// the target.
	err     error
	current map[string]any
}

// storedMention is a stored mention with its source record's incident, or
// the precondition its stored form meets.
type storedMention struct {
	value          map[string]any
	sourceRecordID uuid.UUID
	incidentID     uuid.UUID
	sourceFound    bool
	err            error
}

// prepareMentionTargetsTx runs each target's description checks in order,
// reading the stored mentions and their source records with one statement.
func prepareMentionTargetsTx(ctx context.Context, tx pgx.Tx, targets []rollbackcontract.NonRowTarget, changeSet []rollbackcontract.SiblingTarget) ([]mentionTarget, error) {
	prepared := make([]mentionTarget, len(targets))
	// A Mention target's single-entry companions are the change set's
	// record_link entries, which never include the Mention target itself, so
	// every target shares one read-only list.
	var companions []rollbackcontract.TargetReference
	for _, sibling := range changeSet {
		if sibling.TargetKind == "record_link" {
			companions = append(companions, sibling.TargetReference)
		}
	}
	companions = companions[:len(companions):len(companions)]
	var mentionIDs []uuid.UUID
	for index, target := range targets {
		prepared[index].target = target
		identity, err := parseMentionTarget(target)
		if err != nil {
			prepared[index].err = err
			continue
		}
		prepared[index].identity = identity
		prepared[index].descriptor = rollbackcontract.TargetDescriptor{
			AffectedRecordIDs:     []uuid.UUID{identity.sourceRecordID},
			SingleEntryCompanions: companions,
		}
		if identity.restoredResolution != nil {
			prepared[index].descriptor.LiveReferenceRecordIDs = []uuid.UUID{*identity.restoredResolution}
		}
		mentionIDs = append(mentionIDs, identity.mentionID)
	}
	stored, err := loadMentionsTx(ctx, tx, mentionIDs)
	if err != nil {
		return nil, err
	}
	for index := range prepared {
		target := &prepared[index]
		if target.err != nil {
			continue
		}
		mention, ok := stored[target.identity.mentionID]
		switch {
		case !ok || !mention.sourceFound:
			target.err = rollbackcontract.ErrTargetNotFound
		case mention.incidentID != target.target.IncidentID || mention.sourceRecordID != target.identity.sourceRecordID:
			target.err = rollbackcontract.ErrTargetNotFound
		case mention.err != nil:
			target.err = mention.err
		default:
			currentValue, currentErr := historyvalue.Decode(mention.value)
			expectedValue, expectedErr := historyvalue.Decode(target.target.AfterValue)
			switch {
			case currentErr != nil || expectedErr != nil:
				target.err = rollbackcontract.ErrTargetNotReversible
			case !reflect.DeepEqual(currentValue, expectedValue):
				target.err = rollbackcontract.ErrStaleTarget
			default:
				target.current = mention.value
			}
		}
	}
	if err := markSeededCreationsTx(ctx, tx, prepared); err != nil {
		return nil, err
	}
	return prepared, nil
}

// markSeededCreationsTx fails each creation target whose Mention a Host or
// Identity names as its seed (Core 02 Mention inverse admission), with one
// read.
func markSeededCreationsTx(ctx context.Context, tx pgx.Tx, prepared []mentionTarget) error {
	var mentionIDs []uuid.UUID
	for _, target := range prepared {
		if target.err == nil && target.identity.creation {
			mentionIDs = append(mentionIDs, target.identity.mentionID)
		}
	}
	if len(mentionIDs) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `
SELECT seed_entity_mention_id FROM hosts WHERE seed_entity_mention_id = ANY($1::uuid[])
UNION
SELECT seed_entity_mention_id FROM identities WHERE seed_entity_mention_id = ANY($1::uuid[])
`, mentionIDs)
	if err != nil {
		return err
	}
	seeds, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	seeded := make(map[uuid.UUID]struct{}, len(seeds))
	for _, seed := range seeds {
		seeded[seed] = struct{}{}
	}
	for index := range prepared {
		target := &prepared[index]
		if _, ok := seeded[target.identity.mentionID]; ok && target.err == nil && target.identity.creation {
			target.err = rollbackcontract.ErrDependentLaterChanges
		}
	}
	return nil
}

func (MentionProvider) DescribeTargetsTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.DescribeTargetsRequest) ([]rollbackcontract.DescribeResult, error) {
	prepared, err := prepareMentionTargetsTx(ctx, tx, request.Targets, request.ChangeSet)
	if err != nil {
		return nil, err
	}
	results := make([]rollbackcontract.DescribeResult, len(prepared))
	for index, target := range prepared {
		results[index] = rollbackcontract.DescribeResult{Descriptor: target.descriptor, Err: target.err}
	}
	return results, nil
}

// ApplyInversesTx deletes each Mention whose creation it reverses and restores
// each other Mention's retained before value, with one statement for each.
// Mentions hold no unique entry but their own key, and the targets of one
// call are distinct, so the two statements do not interact.
func (MentionProvider) ApplyInversesTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.ApplyInversesRequest) ([]rollbackcontract.ApplyInverseResult, error) {
	prepared, err := prepareMentionTargetsTx(ctx, tx, request.Targets, nil)
	if err != nil {
		return nil, err
	}
	for _, target := range prepared {
		if target.err != nil {
			return nil, target.err
		}
	}
	var restored, created []int
	for index, target := range prepared {
		if target.identity.creation {
			created = append(created, index)
		} else {
			restored = append(restored, index)
		}
	}
	results := make([]rollbackcontract.ApplyInverseResult, len(prepared))
	if err := restoreMentionsTx(ctx, tx, prepared, restored, results); err != nil {
		return nil, err
	}
	if err := deleteCreatedMentionsTx(ctx, tx, prepared, created, results); err != nil {
		return nil, err
	}
	return results, nil
}

// deleteCreatedMentionsTx deletes the Mentions of the indexed creation
// targets. A Host or Identity that names one as its seed after the check
// fails the statement on its foreign key, which is the same precondition.
func deleteCreatedMentionsTx(ctx context.Context, tx pgx.Tx, prepared []mentionTarget, indexes []int, results []rollbackcontract.ApplyInverseResult) error {
	if len(indexes) == 0 {
		return nil
	}
	mentionIDs := make([]uuid.UUID, len(indexes))
	for position, index := range indexes {
		mentionIDs[position] = prepared[index].identity.mentionID
	}
	tag, err := tx.Exec(ctx, `DELETE FROM entity_mentions WHERE entity_mention_id = ANY($1::uuid[])`, mentionIDs)
	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &pgErr) && pgErr.Code == "23503":
		return rollbackcontract.ErrDependentLaterChanges
	case err != nil:
		return err
	case tag.RowsAffected() != int64(len(indexes)):
		return rollbackcontract.ErrTargetNotFound
	}
	for _, index := range indexes {
		results[index] = rollbackcontract.ApplyInverseResult{
			AffectedRecordIDs: prepared[index].descriptor.AffectedRecordIDs,
			BeforeValue:       prepared[index].current,
		}
	}
	return nil
}

// restoreMentionsTx restores the retained before values of the indexed
// targets with one statement.
func restoreMentionsTx(ctx context.Context, tx pgx.Tx, all []mentionTarget, indexes []int, results []rollbackcontract.ApplyInverseResult) error {
	if len(indexes) == 0 {
		return nil
	}
	prepared := make([]mentionTarget, len(indexes))
	for position, index := range indexes {
		prepared[position] = all[index]
	}
	if err := validateResolvedTargetsTx(ctx, tx, prepared); err != nil {
		return err
	}
	rows := make([][]any, len(prepared))
	for index, target := range prepared {
		retained := target.target.BeforeValue
		resolvedRecordID, _, err := mentionNullableUUID(retained, "resolved_record_id")
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		resolvedByUserID, _, err := mentionNullableUUID(retained, "resolved_by_user_id")
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		resolvedAt, _, err := mentionNullableTime(retained, "resolved_at")
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		identity := target.identity
		rows[index] = []any{identity.mentionID, identity.sourceRecordID, identity.entityType, identity.sourceFieldKey,
			requiredMentionText(retained, "origin_kind"), requiredMentionText(retained, "origin_locator"),
			requiredMentionText(retained, "raw_text"), requiredMentionText(retained, "normalized_text"), identity.status,
			resolvedRecordID, resolvedByUserID, resolvedAt, nullableMentionText(retained, "resolution_method")}
	}
	columns, err := rollbackcontract.RestoreColumns(rows)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
UPDATE entity_mentions m
   SET source_record_id = v.source_record_id,
       entity_type = v.entity_type,
       source_field_key = v.source_field_key,
       origin_kind = v.origin_kind,
       origin_locator = v.origin_locator,
       raw_text = v.raw_text,
       normalized_text = v.normalized_text,
       resolution_status = v.resolution_status,
       row_version = m.row_version + 1,
       resolved_record_id = v.resolved_record_id,
       resolved_by_user_id = v.resolved_by_user_id,
       resolved_at = v.resolved_at,
       resolution_method = v.resolution_method
  FROM unnest($1::uuid[], $2::uuid[], $3::text[], $4::text[], $5::text[], $6::text[], $7::text[], $8::text[], $9::text[],
              $10::uuid[], $11::uuid[], $12::timestamptz[], $13::text[])
       AS v(entity_mention_id, source_record_id, entity_type, source_field_key, origin_kind, origin_locator, raw_text,
            normalized_text, resolution_status, resolved_record_id, resolved_by_user_id, resolved_at, resolution_method)
 WHERE m.entity_mention_id = v.entity_mention_id
`, columns...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != int64(len(prepared)) {
		return rollbackcontract.ErrTargetNotFound
	}
	mentionIDs := make([]uuid.UUID, len(prepared))
	for index, target := range prepared {
		mentionIDs[index] = target.identity.mentionID
	}
	after, err := loadMentionsTx(ctx, tx, mentionIDs)
	if err != nil {
		return err
	}
	for position, target := range prepared {
		mention, ok := after[target.identity.mentionID]
		if !ok {
			return rollbackcontract.ErrTargetNotFound
		}
		if mention.err != nil {
			return mention.err
		}
		results[indexes[position]] = rollbackcontract.ApplyInverseResult{
			AffectedRecordIDs: target.descriptor.AffectedRecordIDs,
			BeforeValue:       target.current,
			AfterValue:        mention.value,
		}
	}
	return nil
}

// parseMentionTarget admits the targets whose inverse the provider applies: a
// patch, whose inverse restores its before value, and a creation, whose
// inverse deletes the Mention. The identity comes from the retained side the
// inverse reads: the before value of a patch, the after value of a creation.
func parseMentionTarget(target rollbackcontract.NonRowTarget) (mentionIdentity, error) {
	creation := target.OperationKind == "create"
	if target.TargetKind != "entity_mention" || target.OperationKind != "patch" && !creation ||
		historyvalue.ValidateMutation(target.TargetID, target.OperationKind, target.BeforeValue, target.AfterValue) != nil {
		return mentionIdentity{}, rollbackcontract.ErrTargetNotReversible
	}
	retained := target.BeforeValue
	if creation {
		retained = target.AfterValue
	}
	value, err := historyvalue.Decode(retained)
	if err != nil {
		return mentionIdentity{}, rollbackcontract.ErrTargetNotReversible
	}
	identity := mentionIdentity{mentionID: value.MentionID, sourceRecordID: value.SourceRecordID,
		sourceFieldKey: value.SourceFieldKey, entityType: value.EntityType,
		status: value.ResolutionStatus, rowVersion: value.RowVersion, creation: creation}
	if !creation && value.ResolutionStatus == "resolved" {
		identity.restoredResolution = value.ResolvedRecordID
	}
	return identity, nil
}

// validateResolvedTargetsTx checks that each retained resolution is complete
// and, for a resolved mention, names a record of the mention's entity type in
// its incident, with one read for every resolved target.
func validateResolvedTargetsTx(ctx context.Context, tx pgx.Tx, prepared []mentionTarget) error {
	var incidentIDs, recordIDs []uuid.UUID
	var entityTypes []string
	for _, target := range prepared {
		value := target.target.BeforeValue
		resolvedID, _, err := mentionNullableUUID(value, "resolved_record_id")
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		resolvedBy, _, err := mentionNullableUUID(value, "resolved_by_user_id")
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		resolvedAt, _, err := mentionNullableTime(value, "resolved_at")
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		if target.identity.status == "resolved" {
			if resolvedID == nil || resolvedBy == nil || resolvedAt == nil || nullableMentionText(value, "resolution_method") == nil {
				return rollbackcontract.ErrTargetNotReversible
			}
			incidentIDs = append(incidentIDs, target.target.IncidentID)
			recordIDs = append(recordIDs, *resolvedID)
			entityTypes = append(entityTypes, target.identity.entityType)
		} else if resolvedID != nil || resolvedBy != nil || resolvedAt != nil || nullableMentionText(value, "resolution_method") != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
	}
	if len(recordIDs) == 0 {
		return nil
	}
	var missing int
	if err := tx.QueryRow(ctx, `
SELECT count(*)
  FROM unnest($1::uuid[], $2::uuid[], $3::text[]) AS t(incident_id, record_id, record_type)
 WHERE NOT EXISTS (
       SELECT 1 FROM records r
        WHERE r.incident_id = t.incident_id AND r.record_id = t.record_id AND r.record_type = t.record_type)
`, incidentIDs, recordIDs, entityTypes).Scan(&missing); err != nil {
		return err
	}
	if missing > 0 {
		return rollbackcontract.ErrTargetNotReversible
	}
	return nil
}

// loadMentionsTx reads the named mentions and their source records'
// incidents with one statement; a mention that does not exist is absent
// from the result.
func loadMentionsTx(ctx context.Context, tx pgx.Tx, mentionIDs []uuid.UUID) (map[uuid.UUID]storedMention, error) {
	result := make(map[uuid.UUID]storedMention, len(mentionIDs))
	if len(mentionIDs) == 0 {
		return result, nil
	}
	rows, err := tx.Query(ctx, `
SELECT em.entity_mention_id, em.source_record_id, em.entity_type, em.source_field_key,
       em.origin_kind, em.origin_locator, em.raw_text, em.normalized_text, em.resolution_status,
       em.row_version, em.ordinal, em.created_by_user_id, em.created_at,
       em.resolved_record_id, em.resolved_by_user_id, em.resolved_at, em.resolution_method,
       r.incident_id
  FROM entity_mentions em
  LEFT JOIN records r ON r.record_id = em.source_record_id
 WHERE em.entity_mention_id = ANY($1::uuid[])
`, mentionIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var value historyvalue.Value
		var incidentID pgtype.UUID
		if err := rows.Scan(&value.MentionID, &value.SourceRecordID, &value.EntityType, &value.SourceFieldKey,
			&value.OriginKind, &value.OriginLocator, &value.RawText, &value.NormalizedText, &value.ResolutionStatus,
			&value.RowVersion, &value.Ordinal, &value.CreatedByUserID, &value.CreatedAt,
			&value.ResolvedRecordID, &value.ResolvedByUserID, &value.ResolvedAt, &value.ResolutionMethod, &incidentID); err != nil {
			return nil, err
		}
		mention := storedMention{sourceRecordID: value.SourceRecordID, incidentID: incidentID.Bytes, sourceFound: incidentID.Valid}
		mention.value = value.Map()
		if _, err := historyvalue.Decode(mention.value); err != nil {
			mention.err = rollbackcontract.ErrTargetNotReversible
		}
		result[value.MentionID] = mention
	}
	return result, rows.Err()
}

func mentionNullableUUID(value map[string]any, key string) (*uuid.UUID, bool, error) {
	raw, present := value[key]
	if !present || raw == nil || raw == "" {
		return nil, present, nil
	}
	text, valid := raw.(string)
	if !valid {
		return nil, true, errors.New("invalid uuid")
	}
	parsed, err := uuid.Parse(text)
	return &parsed, true, err
}

func mentionNullableTime(value map[string]any, key string) (*time.Time, bool, error) {
	raw, present := value[key]
	if !present || raw == nil || raw == "" {
		return nil, present, nil
	}
	text, valid := raw.(string)
	if !valid {
		return nil, true, errors.New("invalid timestamp")
	}
	parsed, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return nil, true, err
	}
	utc := parsed.UTC()
	return &utc, true, nil
}

func requiredMentionText(value map[string]any, key string) string {
	text, _ := value[key].(string)
	return text
}

func nullableMentionText(value map[string]any, key string) *string {
	text, valid := value[key].(string)
	if !valid || strings.TrimSpace(text) == "" {
		return nil
	}
	return &text
}
