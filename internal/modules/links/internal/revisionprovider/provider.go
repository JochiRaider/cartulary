// Package revisionprovider rolls back record_link and record_tag history
// entries for Revisions. It parses each target from the history value alone and
// checks it against current state before reversing it.
package revisionprovider

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/rowstore"
	"github.com/JochiRaider/cartulary/internal/modules/links/internal/valuecodec"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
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
	if target.OperationKind == valuecodec.OperationCreate || value == nil {
		value = target.AfterValue
	}
	if target.OperationKind != valuecodec.OperationCreate && target.OperationKind != valuecodec.OperationPatch && target.OperationKind != valuecodec.OperationDelete {
		prepared.err = rollbackcontract.ErrTargetNotReversible
		return prepared
	}
	switch target.TargetKind {
	case valuecodec.TargetRecordLink:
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
			if target.OperationKind != valuecodec.OperationCreate {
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
		if parsed.LinkType == vocabulary.LinkTypeAttachedEvidence && target.ChangeSetID != uuid.Nil {
			for _, sibling := range changeSet {
				if sibling.SequenceNo != target.SequenceNo && sibling.DispatchClass == rollbackcontract.DispatchRow {
					prepared.descriptor.RequiresWholeChangeSetWith = append(prepared.descriptor.RequiresWholeChangeSetWith, sibling.TargetReference)
				}
			}
		}
	case valuecodec.TargetRecordTag:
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
		if target.target.TargetKind == valuecodec.TargetRecordLink {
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
	links, err := loadLinkHistoryTx(ctx, tx, linkIDs)
	if err != nil {
		return err
	}
	tags, err := loadTagHistoryTx(ctx, tx, tagIDs)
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
		if target.target.TargetKind == valuecodec.TargetRecordLink {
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
		if target.target.OperationKind != valuecodec.OperationCreate && envelopes[target.tagRecordID].RecordType == "timeline_event" &&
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
		if target.target.TargetKind == valuecodec.TargetRecordLink {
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
	afterLinks, err := loadLinkHistoryTx(ctx, tx, preparedIDs(links))
	if err != nil {
		return nil, err
	}
	afterTags, err := loadTagHistoryTx(ctx, tx, preparedIDs(tags))
	if err != nil {
		return nil, err
	}
	results := make([]rollbackcontract.ApplyInverseResult, len(prepared))
	for index, target := range prepared {
		after, ok := afterLinks[target.id]
		if target.target.TargetKind == valuecodec.TargetRecordTag {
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

// loadLinkHistoryTx returns the canonical history form of each named link's
// stored row. A link with no row is absent.
func loadLinkHistoryTx(ctx context.Context, tx pgx.Tx, recordLinkIDs []uuid.UUID) (map[uuid.UUID]map[string]any, error) {
	links, err := rowstore.LoadLinksTx(ctx, tx, recordLinkIDs)
	return historyMaps(links), err
}

// loadTagHistoryTx returns the canonical history form of each named tag's
// stored row. A tag with no row is absent.
func loadTagHistoryTx(ctx context.Context, tx pgx.Tx, recordTagIDs []uuid.UUID) (map[uuid.UUID]map[string]any, error) {
	tags, err := rowstore.LoadTagsTx(ctx, tx, recordTagIDs)
	return historyMaps(tags), err
}

func historyMaps[T interface{ Map() map[string]any }](rows map[uuid.UUID]T) map[uuid.UUID]map[string]any {
	result := make(map[uuid.UUID]map[string]any, len(rows))
	for id, row := range rows {
		result[id] = row.Map()
	}
	return result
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
	keys := []string{"identity\x00" + value.IncidentID.String() + "\x00" + value.SrcRecordID.String() + "\x00" + value.DstRecordID.String() + "\x00" + value.LinkType.String() + "\x00" + fieldKey}
	if value.LinkType == vocabulary.LinkTypeSupersedes {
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
		if target.target.OperationKind == valuecodec.OperationCreate {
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
		var restore []valuecodec.RecordLinkMutationValue
		for index := run[0]; index < run[1]; index++ {
			target := prepared[index]
			if target.target.OperationKind == valuecodec.OperationCreate {
				tombstoneIDs = append(tombstoneIDs, target.id)
				tombstoneIncidents = append(tombstoneIncidents, target.target.IncidentID)
				continue
			}
			restore = append(restore, restored[index])
		}
		if len(tombstoneIDs) > 0 {
			deleted, err := rowstore.TombstoneLinksTx(ctx, tx, tombstoneIDs, tombstoneIncidents, actorUserID, now)
			if err != nil {
				return err
			}
			if deleted != int64(len(tombstoneIDs)) {
				return rollbackcontract.ErrStaleTarget
			}
		}
		// prepareTx refused a target with no row, and nothing deletes one.
		if err := rowstore.RestoreLinksTx(ctx, tx, restore); errors.Is(err, rowstore.ErrNotFound) {
			return rollbackcontract.ErrTargetNotFound
		} else if err != nil {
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
		if target.target.OperationKind == valuecodec.OperationCreate {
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
		var restore []valuecodec.RecordTagMutationValue
		for index := run[0]; index < run[1]; index++ {
			target := prepared[index]
			if target.target.OperationKind == valuecodec.OperationCreate {
				tombstoneIDs = append(tombstoneIDs, target.id)
				continue
			}
			restore = append(restore, restored[index])
		}
		if len(tombstoneIDs) > 0 {
			deleted, err := rowstore.TombstoneTagsTx(ctx, tx, tombstoneIDs, actorUserID, now)
			if err != nil {
				return err
			}
			if deleted != int64(len(tombstoneIDs)) {
				return rollbackcontract.ErrStaleTarget
			}
		}
		// prepareTx refused a target with no row, and nothing deletes one.
		if err := rowstore.RestoreTagsTx(ctx, tx, restore); errors.Is(err, rowstore.ErrNotFound) {
			return rollbackcontract.ErrTargetNotFound
		} else if err != nil {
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
	if !currentValue.Equal(afterValue) {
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
	if !currentValue.Equal(afterValue) {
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
