// Package revisionprovider rolls back record_link and record_tag history
// entries for Revisions. It parses each target from the history value alone and
// checks it against current state before reversing it.
package revisionprovider

import (
	"context"
	"reflect"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/valuecodec"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
)

type Provider struct{}

var _ rollbackcontract.NonRowTargetProvider = Provider{}

func NewProvider() Provider {
	return Provider{}
}

// preparedTarget is one target with what its checks found.
type preparedTarget struct {
	target     rollbackcontract.NonRowTarget
	descriptor rollbackcontract.TargetDescriptor
	// err is the precondition the target meets; once set, later checks skip
	// the target.
	err error
	// id is the record link or record tag the target names.
	id uuid.UUID
	// tagRecordID and tag labels feed the Timeline canonical-label check.
	tagRecordID       uuid.UUID
	tagName           string
	normalizedTagName string
	// current is the target's stored value, read by prepareTx.
	current map[string]any
	// expectedLink is a record_link target's decoded after value, which its
	// stored value must equal.
	expectedLink valuecodec.RecordLinkMutationValue
}

// parseTarget runs a target's checks that read nothing, in the order a
// description runs them. changeSet lists the mutations of the target's
// change set; only an attached-evidence link reads it.
func parseTarget(target rollbackcontract.NonRowTarget, changeSet []rollbackcontract.SiblingTarget) preparedTarget {
	prepared := preparedTarget{target: target}
	if err := validateRetainedTarget(target); err != nil {
		prepared.err = err
		return prepared
	}
	value := target.BeforeValue
	if target.OperationKind == "create" || value == nil {
		value = target.AfterValue
	}
	if target.OperationKind != "create" && target.OperationKind != "patch" && target.OperationKind != "delete" {
		prepared.err = rollbackcontract.ErrTargetNotReversible
		return prepared
	}
	switch target.TargetKind {
	case "record_link":
		parsed, err := valuecodec.DecodeRecordLinkMutationValue(value)
		if err != nil {
			prepared.err = rollbackcontract.ErrTargetNotReversible
			return prepared
		}
		if parsed.IncidentID != target.IncidentID || parsed.RecordLinkID.String() != target.TargetID {
			prepared.err = rollbackcontract.ErrTargetNotFound
			return prepared
		}
		affected := []uuid.UUID{parsed.SrcRecordID, parsed.DstRecordID}
		if target.AfterValue != nil {
			after := parsed
			if target.OperationKind != "create" {
				if after, err = valuecodec.DecodeRecordLinkMutationValue(target.AfterValue); err != nil {
					prepared.err = rollbackcontract.ErrTargetNotReversible
					return prepared
				}
			}
			prepared.expectedLink = after
			affected = append(affected, after.SrcRecordID, after.DstRecordID)
		}
		prepared.id = parsed.RecordLinkID
		prepared.descriptor = rollbackcontract.TargetDescriptor{AffectedRecordIDs: canonicalIDs(affected...)}
		if parsed.LinkType == "attached_evidence" && target.ChangeSetID != uuid.Nil {
			for _, sibling := range changeSet {
				if sibling.SequenceNo != target.SequenceNo && sibling.DispatchClass == rollbackcontract.DispatchRow {
					prepared.descriptor.RequiresWholeChangeSetWith = append(prepared.descriptor.RequiresWholeChangeSetWith, sibling.TargetReference)
				}
			}
		}
	case "record_tag":
		parsed, err := valuecodec.DecodeRecordTagMutationValue(value)
		if err != nil {
			prepared.err = rollbackcontract.ErrTargetNotReversible
			return prepared
		}
		if parsed.IncidentID != target.IncidentID || target.TargetID != valuecodec.RecordTagTargetID(parsed.RecordID, parsed.RecordTagID) {
			prepared.err = rollbackcontract.ErrTargetNotFound
			return prepared
		}
		affected := []uuid.UUID{parsed.RecordID}
		if target.AfterValue != nil {
			after, err := valuecodec.DecodeRecordTagMutationValue(target.AfterValue)
			if err != nil {
				prepared.err = rollbackcontract.ErrTargetNotReversible
				return prepared
			}
			affected = append(affected, after.RecordID)
		}
		prepared.id = parsed.RecordTagID
		prepared.tagRecordID = parsed.RecordID
		prepared.tagName, prepared.normalizedTagName = parsed.TagName, parsed.NormalizedTagName
		prepared.descriptor = rollbackcontract.TargetDescriptor{AffectedRecordIDs: canonicalIDs(affected...)}
	default:
		prepared.err = rollbackcontract.ErrTargetNotReversible
	}
	return prepared
}

// prepareTx runs the checks that read current state for every target not
// already refused, with one read per kind of state: the affected records'
// envelopes, deleted ones included, since rollback may restore relationships
// whose endpoints are retained but deleted; then the current links and tags.
func prepareTx(ctx context.Context, tx pgx.Tx, prepared []preparedTarget) error {
	var recordIDs, linkIDs, tagIDs []uuid.UUID
	for _, target := range prepared {
		if target.err != nil {
			continue
		}
		recordIDs = append(recordIDs, target.descriptor.AffectedRecordIDs...)
		if target.target.TargetKind == "record_link" {
			linkIDs = append(linkIDs, target.id)
		} else {
			tagIDs = append(tagIDs, target.id)
		}
	}
	envelopes := map[uuid.UUID]enveloperead.Envelope{}
	if len(recordIDs) > 0 {
		var err error
		if envelopes, err = records.NewStore().LoadEnvelopesTx(ctx, tx, canonicalIDs(recordIDs...), false); err != nil {
			return err
		}
	}
	links, err := loadRecordLinkValuesTx(ctx, tx, linkIDs)
	if err != nil {
		return err
	}
	tags, err := loadRecordTagValuesTx(ctx, tx, tagIDs)
	if err != nil {
		return err
	}
	for index := range prepared {
		target := &prepared[index]
		if target.err != nil {
			continue
		}
		for _, recordID := range target.descriptor.AffectedRecordIDs {
			if envelope, ok := envelopes[recordID]; !ok || envelope.IncidentID != target.target.IncidentID {
				target.err = rollbackcontract.ErrTargetNotFound
				break
			}
		}
		if target.err != nil {
			continue
		}
		var ok bool
		if target.target.TargetKind == "record_link" {
			if target.current, ok = links[target.id]; !ok {
				target.err = rollbackcontract.ErrTargetNotFound
				continue
			}
			target.err = requireCompleteCurrentLink(target.current, target.target.AfterValue, target.expectedLink)
			continue
		}
		if target.current, ok = tags[target.id]; !ok {
			target.err = rollbackcontract.ErrTargetNotFound
			continue
		}
		if target.err = requireCompleteCurrentTag(target.current, target.target.AfterValue); target.err != nil {
			continue
		}
		if target.target.OperationKind != "create" && envelopes[target.tagRecordID].RecordType == "timeline_event" &&
			!fieldnorm.IsCanonicalTagLabel(target.tagName, target.normalizedTagName) {
			target.err = rollbackcontract.ErrTargetNotReversible
		}
	}
	return nil
}

func (p Provider) DescribeTargetsTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.DescribeTargetsRequest) ([]rollbackcontract.DescribeResult, error) {
	prepared := make([]preparedTarget, len(request.Targets))
	for index, target := range request.Targets {
		prepared[index] = parseTarget(target, request.ChangeSet)
	}
	if err := prepareTx(ctx, tx, prepared); err != nil {
		return nil, err
	}
	results := make([]rollbackcontract.DescribeResult, len(prepared))
	for index, target := range prepared {
		results[index] = rollbackcontract.DescribeResult{Descriptor: target.descriptor, Err: target.err}
	}
	return results, nil
}

func (p Provider) ApplyInversesTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.ApplyInversesRequest) ([]rollbackcontract.ApplyInverseResult, error) {
	prepared := make([]preparedTarget, len(request.Targets))
	for index, target := range request.Targets {
		prepared[index] = parseTarget(target, nil)
	}
	if err := prepareTx(ctx, tx, prepared); err != nil {
		return nil, err
	}
	var links, tags []preparedTarget
	for _, target := range prepared {
		if target.err != nil {
			return nil, target.err
		}
		if target.target.TargetKind == "record_link" {
			links = append(links, target)
		} else {
			tags = append(tags, target)
		}
	}
	// Links and tags live in separate tables that no write of the other
	// reads, so writing all links before all tags has the effect of the
	// interleaved order.
	if err := writeRecordLinksTx(ctx, tx, links, request.ActorUserID, request.Now); err != nil {
		return nil, err
	}
	if err := writeRecordTagsTx(ctx, tx, tags, request.ActorUserID, request.Now); err != nil {
		return nil, err
	}
	afterLinks, err := loadRecordLinkValuesTx(ctx, tx, preparedIDs(links))
	if err != nil {
		return nil, err
	}
	afterTags, err := loadRecordTagValuesTx(ctx, tx, preparedIDs(tags))
	if err != nil {
		return nil, err
	}
	results := make([]rollbackcontract.ApplyInverseResult, len(prepared))
	for index, target := range prepared {
		after, ok := afterLinks[target.id]
		if target.target.TargetKind == "record_tag" {
			after, ok = afterTags[target.id]
		}
		if !ok {
			return nil, rollbackcontract.ErrTargetNotFound
		}
		results[index] = rollbackcontract.ApplyInverseResult{
			AffectedRecordIDs: target.descriptor.AffectedRecordIDs,
			BeforeValue:       target.current,
			AfterValue:        after,
		}
	}
	return results, nil
}

func preparedIDs(prepared []preparedTarget) []uuid.UUID {
	ids := make([]uuid.UUID, len(prepared))
	for index, target := range prepared {
		ids[index] = target.id
	}
	return ids
}

// recordLinkKeys lists the active-link unique-index entries a link value
// holds: none when it is deleted. A NULL field key is one value, as the
// identity index treats NULLs as not distinct.
func recordLinkKeys(value valuecodec.RecordLinkMutationValue) []string {
	if value.DeletedAt != nil {
		return nil
	}
	fieldKey := "\x00null"
	if value.FieldKey != nil {
		fieldKey = "=" + *value.FieldKey
	}
	keys := []string{"identity\x00" + value.IncidentID.String() + "\x00" + value.SrcRecordID.String() + "\x00" + value.DstRecordID.String() + "\x00" + value.LinkType + "\x00" + fieldKey}
	if value.LinkType == "supersedes" {
		keys = append(keys, "supersedes\x00"+value.IncidentID.String()+"\x00"+value.DstRecordID.String())
	}
	return keys
}

// writeRecordLinksTx reverses link mutations: a create by a tombstone, a
// patch or delete by restoring the retained before value. Each run of
// targets whose active entries do not meet is written with one tombstone
// statement and one restore statement.
func writeRecordLinksTx(ctx context.Context, tx pgx.Tx, prepared []preparedTarget, actorUserID uuid.UUID, now time.Time) error {
	if len(prepared) == 0 {
		return nil
	}
	restored := make([]valuecodec.RecordLinkMutationValue, len(prepared))
	keys := make([][]string, len(prepared))
	for index, target := range prepared {
		current, err := valuecodec.DecodeRecordLinkMutationValue(target.current)
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		keys[index] = recordLinkKeys(current)
		if target.target.OperationKind == "create" {
			continue
		}
		restored[index], err = valuecodec.DecodeRecordLinkMutationValue(target.target.BeforeValue)
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		if restored[index].IncidentID != target.target.IncidentID || restored[index].RecordLinkID != target.id {
			return rollbackcontract.ErrTargetNotFound
		}
		keys[index] = append(keys[index], recordLinkKeys(restored[index])...)
	}
	for _, run := range rollbackcontract.KeyDisjointRuns(len(prepared), func(index int) []string { return keys[index] }) {
		var tombstoneIDs, tombstoneIncidents []uuid.UUID
		var restoreRows [][]any
		for index := run[0]; index < run[1]; index++ {
			target := prepared[index]
			if target.target.OperationKind == "create" {
				tombstoneIDs = append(tombstoneIDs, target.id)
				tombstoneIncidents = append(tombstoneIncidents, target.target.IncidentID)
				continue
			}
			value := restored[index]
			restoreRows = append(restoreRows, []any{value.RecordLinkID, value.IncidentID, value.SrcRecordID, value.DstRecordID, value.LinkType, value.FieldKey,
				value.Provenance, value.Confidence, value.OwnerUserID, value.CreatedByUserID, value.DecidedAt, value.CreatedAt, value.DeletedAt, value.DeletedByUserID})
		}
		if len(tombstoneIDs) > 0 {
			tag, err := tx.Exec(ctx, `
UPDATE record_links l
   SET deleted_at = $3,
       deleted_by_user_id = $4
  FROM unnest($1::uuid[], $2::uuid[]) AS t(record_link_id, incident_id)
 WHERE l.record_link_id = t.record_link_id
   AND l.incident_id = t.incident_id
   AND l.deleted_at IS NULL
`, tombstoneIDs, tombstoneIncidents, now.UTC(), actorUserID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != int64(len(tombstoneIDs)) {
				return rollbackcontract.ErrStaleTarget
			}
		}
		if len(restoreRows) == 0 {
			continue
		}
		columns, err := rollbackcontract.RestoreColumns(restoreRows)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
UPDATE record_links l
   SET src_record_id = v.src_record_id,
       dst_record_id = v.dst_record_id,
       link_type = v.link_type,
       field_key = v.field_key,
       provenance = v.provenance,
       confidence = v.confidence,
       owner_user_id = v.owner_user_id,
       created_by_user_id = v.created_by_user_id,
       decided_at = v.decided_at,
       created_at = v.created_at,
       deleted_at = v.deleted_at,
       deleted_by_user_id = v.deleted_by_user_id
  FROM unnest($1::uuid[], $2::uuid[], $3::uuid[], $4::uuid[], $5::text[], $6::text[], $7::text[], $8::integer[],
              $9::uuid[], $10::uuid[], $11::timestamptz[], $12::timestamptz[], $13::timestamptz[], $14::uuid[])
       AS v(record_link_id, incident_id, src_record_id, dst_record_id, link_type, field_key, provenance, confidence,
            owner_user_id, created_by_user_id, decided_at, created_at, deleted_at, deleted_by_user_id)
 WHERE l.record_link_id = v.record_link_id
   AND l.incident_id = v.incident_id
RETURNING l.record_link_id
`, columns...)
		if err != nil {
			return err
		}
		updated, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		// A retained link with no stored row is inserted again.
		stored := make(map[uuid.UUID]struct{}, len(updated))
		for _, id := range updated {
			stored[id] = struct{}{}
		}
		var missing [][]any
		for _, row := range restoreRows {
			if _, found := stored[row[0].(uuid.UUID)]; !found {
				missing = append(missing, row)
			}
		}
		if len(missing) == 0 {
			continue
		}
		if columns, err = rollbackcontract.RestoreColumns(missing); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO record_links (
    record_link_id, incident_id, src_record_id, dst_record_id, link_type, field_key,
    provenance, confidence, owner_user_id, created_by_user_id, decided_at, created_at,
    deleted_at, deleted_by_user_id
)
SELECT v.record_link_id, v.incident_id, v.src_record_id, v.dst_record_id, v.link_type, v.field_key,
       v.provenance, v.confidence, v.owner_user_id, v.created_by_user_id, v.decided_at, v.created_at,
       v.deleted_at, v.deleted_by_user_id
  FROM unnest($1::uuid[], $2::uuid[], $3::uuid[], $4::uuid[], $5::text[], $6::text[], $7::text[], $8::integer[],
              $9::uuid[], $10::uuid[], $11::timestamptz[], $12::timestamptz[], $13::timestamptz[], $14::uuid[])
       WITH ORDINALITY AS v(record_link_id, incident_id, src_record_id, dst_record_id, link_type, field_key, provenance, confidence,
            owner_user_id, created_by_user_id, decided_at, created_at, deleted_at, deleted_by_user_id, ordinal)
 ORDER BY v.ordinal
`, columns...); err != nil {
			return err
		}
	}
	return nil
}

// recordTagKeys lists the active-tag unique-index entries a tag value holds:
// none when it is deleted.
func recordTagKeys(value valuecodec.RecordTagMutationValue) []string {
	if value.DeletedAt != nil {
		return nil
	}
	return []string{value.IncidentID.String() + "\x00" + value.RecordID.String() + "\x00" + value.NormalizedTagName}
}

// writeRecordTagsTx reverses tag mutations as writeRecordLinksTx does links.
func writeRecordTagsTx(ctx context.Context, tx pgx.Tx, prepared []preparedTarget, actorUserID uuid.UUID, now time.Time) error {
	if len(prepared) == 0 {
		return nil
	}
	restored := make([]valuecodec.RecordTagMutationValue, len(prepared))
	keys := make([][]string, len(prepared))
	for index, target := range prepared {
		current, err := valuecodec.DecodeRecordTagMutationValue(target.current)
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		keys[index] = recordTagKeys(current)
		if target.target.OperationKind == "create" {
			continue
		}
		restored[index], err = valuecodec.DecodeRecordTagMutationValue(target.target.BeforeValue)
		if err != nil {
			return rollbackcontract.ErrTargetNotReversible
		}
		if restored[index].RecordTagID != target.id {
			return rollbackcontract.ErrTargetNotFound
		}
		keys[index] = append(keys[index], recordTagKeys(restored[index])...)
	}
	for _, run := range rollbackcontract.KeyDisjointRuns(len(prepared), func(index int) []string { return keys[index] }) {
		var tombstoneIDs []uuid.UUID
		var restoreRows [][]any
		for index := run[0]; index < run[1]; index++ {
			target := prepared[index]
			if target.target.OperationKind == "create" {
				tombstoneIDs = append(tombstoneIDs, target.id)
				continue
			}
			value := restored[index]
			restoreRows = append(restoreRows, []any{value.RecordTagID, value.IncidentID, value.RecordID, value.TagName, value.NormalizedTagName,
				value.CreatedByUserID, value.CreatedAt, value.UpdatedAt, value.DeletedAt, value.DeletedByUserID})
		}
		if len(tombstoneIDs) > 0 {
			tag, err := tx.Exec(ctx, `
UPDATE record_tags
   SET deleted_at = $2,
       deleted_by_user_id = $3,
       updated_at = $2
 WHERE record_tag_id = ANY($1::uuid[])
   AND deleted_at IS NULL
`, tombstoneIDs, now.UTC(), actorUserID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != int64(len(tombstoneIDs)) {
				return rollbackcontract.ErrStaleTarget
			}
		}
		if len(restoreRows) == 0 {
			continue
		}
		columns, err := rollbackcontract.RestoreColumns(restoreRows)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
UPDATE record_tags t
   SET record_id = v.record_id,
       tag_name = v.tag_name,
       normalized_tag_name = v.normalized_tag_name,
       created_by_user_id = v.created_by_user_id,
       created_at = v.created_at,
       updated_at = v.updated_at,
       deleted_at = v.deleted_at,
       deleted_by_user_id = v.deleted_by_user_id
  FROM unnest($1::uuid[], $2::uuid[], $3::uuid[], $4::text[], $5::text[], $6::uuid[], $7::timestamptz[], $8::timestamptz[],
              $9::timestamptz[], $10::uuid[])
       AS v(record_tag_id, incident_id, record_id, tag_name, normalized_tag_name, created_by_user_id, created_at, updated_at,
            deleted_at, deleted_by_user_id)
 WHERE t.record_tag_id = v.record_tag_id
   AND t.incident_id = v.incident_id
RETURNING t.record_tag_id
`, columns...)
		if err != nil {
			return err
		}
		updated, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		// A retained tag with no stored row is inserted again.
		stored := make(map[uuid.UUID]struct{}, len(updated))
		for _, id := range updated {
			stored[id] = struct{}{}
		}
		var missing [][]any
		for _, row := range restoreRows {
			if _, found := stored[row[0].(uuid.UUID)]; !found {
				missing = append(missing, row)
			}
		}
		if len(missing) == 0 {
			continue
		}
		if columns, err = rollbackcontract.RestoreColumns(missing); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO record_tags (
    record_tag_id, incident_id, record_id, tag_name, normalized_tag_name,
    created_by_user_id, created_at, updated_at, deleted_at, deleted_by_user_id
)
SELECT v.record_tag_id, v.incident_id, v.record_id, v.tag_name, v.normalized_tag_name,
       v.created_by_user_id, v.created_at, v.updated_at, v.deleted_at, v.deleted_by_user_id
  FROM unnest($1::uuid[], $2::uuid[], $3::uuid[], $4::text[], $5::text[], $6::uuid[], $7::timestamptz[], $8::timestamptz[],
              $9::timestamptz[], $10::uuid[])
       WITH ORDINALITY AS v(record_tag_id, incident_id, record_id, tag_name, normalized_tag_name, created_by_user_id, created_at,
            updated_at, deleted_at, deleted_by_user_id, ordinal)
 ORDER BY v.ordinal
`, columns...); err != nil {
			return err
		}
	}
	return nil
}

// requireCompleteCurrentLink compares a record link's stored value with the
// target's after value, which parseTarget decoded as afterValue; a target
// without an after value is not reversible here.
func requireCompleteCurrentLink(current, after map[string]any, afterValue valuecodec.RecordLinkMutationValue) error {
	currentValue, currentErr := valuecodec.DecodeRecordLinkMutationValue(current)
	if currentErr != nil || after == nil {
		return rollbackcontract.ErrTargetNotReversible
	}
	if !reflect.DeepEqual(currentValue, afterValue) {
		return rollbackcontract.ErrStaleTarget
	}
	return nil
}

func requireCompleteCurrentTag(current, after map[string]any) error {
	currentValue, currentErr := valuecodec.DecodeRecordTagMutationValue(current)
	afterValue, afterErr := valuecodec.DecodeRecordTagMutationValue(after)
	if currentErr != nil || afterErr != nil {
		return rollbackcontract.ErrTargetNotReversible
	}
	if !reflect.DeepEqual(currentValue, afterValue) {
		return rollbackcontract.ErrStaleTarget
	}
	return nil
}

func validateRetainedTarget(target rollbackcontract.NonRowTarget) error {
	if err := valuecodec.ValidateHistoryMutation(
		target.TargetKind,
		target.TargetID,
		target.OperationKind,
		target.BeforeValue,
		target.AfterValue,
	); err != nil {
		return rollbackcontract.ErrTargetNotReversible
	}
	return nil
}

func canonicalIDs(values ...uuid.UUID) []uuid.UUID {
	set := make(map[uuid.UUID]struct{}, len(values))
	for _, value := range values {
		if value != uuid.Nil {
			set[value] = struct{}{}
		}
	}
	result := make([]uuid.UUID, 0, len(set))
	for value := range set {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].String() < result[j].String() })
	return result
}
