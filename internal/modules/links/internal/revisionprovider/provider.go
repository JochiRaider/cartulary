// Package revisionprovider rolls back record_link and record_tag history
// entries for Revisions. It decodes each target's history entry once, from the
// entry alone, and checks it against current state before reversing it.
package revisionprovider

import (
	"context"
	"errors"
	"maps"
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

// Provider describes and applies the inverses of record_link and record_tag
// history entries.
type Provider struct{}

var _ rollbackcontract.NonRowTargetProvider = Provider{}

// NewProvider returns the Links rollback provider.
func NewProvider() Provider {
	return Provider{}
}

// preparedTarget is one target with what its checks found.
type preparedTarget struct {
	target     rollbackcontract.NonRowTarget
	descriptor rollbackcontract.TargetDescriptor
	// err is the precondition the target fails; once set, later checks skip
	// the target.
	err error
	// Once the target's history entry is admitted, exactly one of link and
	// tag holds it.
	link *linkTarget
	tag  *tagTarget
}

// linkTarget is an admitted record_link entry and, once prepareTx has checked
// it, the link's stored row, which equals the entry's after value.
type linkTarget struct {
	mutation valuecodec.RecordLinkMutation
	current  valuecodec.RecordLinkMutationValue
}

// tagTarget is an admitted record_tag entry and its stored row, as linkTarget
// is for links.
type tagTarget struct {
	mutation valuecodec.RecordTagMutation
	current  valuecodec.RecordTagMutationValue
}

// parseTarget runs a target's checks that read nothing, in the order a
// description runs them: the entry must be admitted and reversible here, and
// then belong to the target's incident. changeSet lists the mutations of the
// target's change set; only an attached-evidence link reads it.
func parseTarget(target rollbackcontract.NonRowTarget, changeSet []rollbackcontract.SiblingTarget) preparedTarget {
	prepared := preparedTarget{target: target}
	switch target.TargetKind {
	case valuecodec.TargetRecordLink:
		mutation, err := valuecodec.DecodeRecordLinkMutation(target.TargetID, target.OperationKind, target.BeforeValue, target.AfterValue)
		switch {
		case err != nil || !reversible(mutation.Operation):
			prepared.err = rollbackcontract.ErrTargetNotReversible
		case mutation.After.IncidentID != target.IncidentID:
			prepared.err = rollbackcontract.ErrTargetNotFound
		default:
			prepared.link = &linkTarget{mutation: mutation}
			prepared.descriptor = linkDescriptor(target, mutation, changeSet)
		}
	case valuecodec.TargetRecordTag:
		mutation, err := valuecodec.DecodeRecordTagMutation(target.TargetID, target.OperationKind, target.BeforeValue, target.AfterValue)
		switch {
		case err != nil || !reversible(mutation.Operation):
			prepared.err = rollbackcontract.ErrTargetNotReversible
		case mutation.After.IncidentID != target.IncidentID:
			prepared.err = rollbackcontract.ErrTargetNotFound
		default:
			prepared.tag = &tagTarget{mutation: mutation}
			affected := []uuid.UUID{mutation.After.RecordID}
			if mutation.Before != nil {
				affected = append(affected, mutation.Before.RecordID)
			}
			prepared.descriptor = rollbackcontract.TargetDescriptor{AffectedRecordIDs: canonicalIDs(affected...)}
		}
	default:
		prepared.err = rollbackcontract.ErrTargetNotReversible
	}
	return prepared
}

// reversible reports whether the provider reverses entries of the operation:
// creates, patches and deletes. An entry that a rollback wrote is not
// reversible here.
func reversible(operation string) bool {
	return operation == valuecodec.OperationCreate || operation == valuecodec.OperationPatch || operation == valuecodec.OperationDelete
}

// linkDescriptor names the link's endpoints, which are part of its identity
// and so the same on both sides of the entry. The inverse of a patch or a
// delete restores the entry's before value, which is a live link, so it
// leaves a live reference to both endpoints; the inverse of a create leaves a
// tombstone and none. An attached-evidence link in a change set also names
// the change set's row targets.
func linkDescriptor(target rollbackcontract.NonRowTarget, mutation valuecodec.RecordLinkMutation, changeSet []rollbackcontract.SiblingTarget) rollbackcontract.TargetDescriptor {
	link := mutation.After
	descriptor := rollbackcontract.TargetDescriptor{AffectedRecordIDs: canonicalIDs(link.SrcRecordID, link.DstRecordID)}
	if mutation.Before != nil && mutation.Before.DeletedAt == nil {
		descriptor.LiveReferenceRecordIDs = canonicalIDs(mutation.Before.SrcRecordID, mutation.Before.DstRecordID)
	}
	if link.LinkType == vocabulary.LinkTypeAttachedEvidence && target.ChangeSetID != uuid.Nil {
		for _, sibling := range changeSet {
			if sibling.SequenceNo != target.SequenceNo && sibling.DispatchClass == rollbackcontract.DispatchRow {
				descriptor.RequiresWholeChangeSetWith = append(descriptor.RequiresWholeChangeSetWith, sibling.TargetReference)
			}
		}
	}
	return descriptor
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
		if target.link != nil {
			linkIDs = append(linkIDs, target.link.mutation.After.RecordLinkID)
		} else {
			tagIDs = append(tagIDs, target.tag.mutation.After.RecordTagID)
		}
	}
	envelopes := map[uuid.UUID]enveloperead.Envelope{}
	if len(recordIDs) > 0 {
		var err error
		if envelopes, err = records.NewStore().LoadEnvelopesTx(ctx, tx, canonicalIDs(recordIDs...), false); err != nil {
			return err
		}
	}
	links, err := rowstore.LoadLinksTx(ctx, tx, linkIDs)
	if err != nil {
		return err
	}
	tags, err := rowstore.LoadTagsTx(ctx, tx, tagIDs)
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
		if target.link != nil {
			target.err = target.link.checkCurrent(links)
		} else {
			target.err = target.tag.checkCurrent(tags, envelopes)
		}
	}
	return nil
}

// checkCurrent compares the link's stored row with the entry's after value.
// A stored row that history cannot hold is not reversible, whatever it holds.
func (l *linkTarget) checkCurrent(stored map[uuid.UUID]valuecodec.RecordLinkMutationValue) error {
	current, ok := stored[l.mutation.After.RecordLinkID]
	switch {
	case !ok:
		return rollbackcontract.ErrTargetNotFound
	case current.Validate() != nil:
		return rollbackcontract.ErrTargetNotReversible
	case !current.Equal(l.mutation.After):
		return rollbackcontract.ErrStaleTarget
	}
	l.current = current
	return nil
}

// checkCurrent compares the tag's stored row with the entry's after value, as
// the link check does. Reversing a patch or delete of a Timeline event's tag
// restores its label, so the label must be canonical.
func (t *tagTarget) checkCurrent(stored map[uuid.UUID]valuecodec.RecordTagMutationValue, envelopes map[uuid.UUID]enveloperead.Envelope) error {
	current, ok := stored[t.mutation.After.RecordTagID]
	switch {
	case !ok:
		return rollbackcontract.ErrTargetNotFound
	case current.Validate() != nil:
		return rollbackcontract.ErrTargetNotReversible
	case !current.Equal(t.mutation.After):
		return rollbackcontract.ErrStaleTarget
	}
	t.current = current
	if before := t.mutation.Before; before != nil && envelopes[before.RecordID].RecordType == "timeline_event" &&
		!fieldnorm.IsCanonicalTagLabel(before.TagName, before.NormalizedTagName) {
		return rollbackcontract.ErrTargetNotReversible
	}
	return nil
}

// DescribeTargetsTx reports, in request order, what the inverse of each target
// would affect, or why the target cannot be reversed. It writes nothing.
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

// ApplyInversesTx applies the inverse of every target and returns each stored row
// before and after it, in request order. It writes nothing when a target cannot
// be reversed.
func (p Provider) ApplyInversesTx(ctx context.Context, tx pgx.Tx, request rollbackcontract.ApplyInversesRequest) ([]rollbackcontract.ApplyInverseResult, error) {
	prepared := make([]preparedTarget, len(request.Targets))
	for index, target := range request.Targets {
		prepared[index] = parseTarget(target, nil)
	}
	if err := prepareTx(ctx, tx, prepared); err != nil {
		return nil, err
	}
	var links []*linkTarget
	var tags []*tagTarget
	for _, target := range prepared {
		if target.err != nil {
			return nil, target.err
		}
		if target.link != nil {
			links = append(links, target.link)
		} else {
			tags = append(tags, target.tag)
		}
	}
	// Links and tags live in separate tables that no write of the other
	// reads, so writing all links before all tags has the effect of the
	// interleaved order.
	afterLinks, err := writeRecordLinksTx(ctx, tx, links, request.ActorUserID, request.Now)
	if err != nil {
		return nil, err
	}
	afterTags, err := writeRecordTagsTx(ctx, tx, tags, request.ActorUserID, request.Now)
	if err != nil {
		return nil, err
	}
	results := make([]rollbackcontract.ApplyInverseResult, len(prepared))
	for index, target := range prepared {
		result := rollbackcontract.ApplyInverseResult{AffectedRecordIDs: target.descriptor.AffectedRecordIDs}
		if target.link != nil {
			result.BeforeValue, result.AfterValue = target.link.current.Map(), afterLinks[target.link.current.RecordLinkID].Map()
		} else {
			result.BeforeValue, result.AfterValue = target.tag.current.Map(), afterTags[target.tag.current.RecordTagID].Map()
		}
		results[index] = result
	}
	return results, nil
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

// writeRecordLinksTx reverses link entries: a create by a tombstone, a patch
// or delete by restoring the entry's before value. Each run of targets whose
// active entries do not meet is written with one tombstone statement and one
// restore statement. It returns the stored row of every target, by link ID.
func writeRecordLinksTx(ctx context.Context, tx pgx.Tx, links []*linkTarget, actorUserID uuid.UUID, now time.Time) (map[uuid.UUID]valuecodec.RecordLinkMutationValue, error) {
	after := make(map[uuid.UUID]valuecodec.RecordLinkMutationValue, len(links))
	keys := make([][]string, len(links))
	for index, link := range links {
		keys[index] = recordLinkKeys(link.current)
		if link.mutation.Before != nil {
			keys[index] = append(keys[index], recordLinkKeys(*link.mutation.Before)...)
		}
	}
	for _, run := range rollbackcontract.KeyDisjointRuns(len(links), func(index int) []string { return keys[index] }) {
		var tombstoneIDs, tombstoneIncidents []uuid.UUID
		var restore []valuecodec.RecordLinkMutationValue
		for _, link := range links[run[0]:run[1]] {
			if link.mutation.Operation == valuecodec.OperationCreate {
				tombstoneIDs = append(tombstoneIDs, link.current.RecordLinkID)
				tombstoneIncidents = append(tombstoneIncidents, link.current.IncidentID)
				continue
			}
			restore = append(restore, *link.mutation.Before)
		}
		if len(tombstoneIDs) > 0 {
			deleted, err := rowstore.TombstoneLinksTx(ctx, tx, tombstoneIDs, tombstoneIncidents, actorUserID, now)
			if err != nil {
				return nil, err
			}
			if len(deleted) != len(tombstoneIDs) {
				return nil, rollbackcontract.ErrStaleTarget
			}
			maps.Copy(after, deleted)
		}
		// prepareTx refused a target with no row, and nothing deletes one.
		restored, err := rowstore.RestoreLinksTx(ctx, tx, restore)
		if errors.Is(err, rowstore.ErrNotFound) {
			return nil, rollbackcontract.ErrTargetNotFound
		}
		if err != nil {
			return nil, err
		}
		maps.Copy(after, restored)
	}
	return after, nil
}

// recordTagKeys lists the active-tag unique-index entries a tag value holds:
// none when it is deleted.
func recordTagKeys(value valuecodec.RecordTagMutationValue) []string {
	if value.DeletedAt != nil {
		return nil
	}
	return []string{value.IncidentID.String() + "\x00" + value.RecordID.String() + "\x00" + value.NormalizedTagName}
}

// writeRecordTagsTx reverses tag entries as writeRecordLinksTx does links.
func writeRecordTagsTx(ctx context.Context, tx pgx.Tx, tags []*tagTarget, actorUserID uuid.UUID, now time.Time) (map[uuid.UUID]valuecodec.RecordTagMutationValue, error) {
	after := make(map[uuid.UUID]valuecodec.RecordTagMutationValue, len(tags))
	keys := make([][]string, len(tags))
	for index, tag := range tags {
		keys[index] = recordTagKeys(tag.current)
		if tag.mutation.Before != nil {
			keys[index] = append(keys[index], recordTagKeys(*tag.mutation.Before)...)
		}
	}
	for _, run := range rollbackcontract.KeyDisjointRuns(len(tags), func(index int) []string { return keys[index] }) {
		var tombstoneIDs []uuid.UUID
		var restore []valuecodec.RecordTagMutationValue
		for _, tag := range tags[run[0]:run[1]] {
			if tag.mutation.Operation == valuecodec.OperationCreate {
				tombstoneIDs = append(tombstoneIDs, tag.current.RecordTagID)
				continue
			}
			restore = append(restore, *tag.mutation.Before)
		}
		if len(tombstoneIDs) > 0 {
			deleted, err := rowstore.TombstoneTagsTx(ctx, tx, tombstoneIDs, actorUserID, now)
			if err != nil {
				return nil, err
			}
			if len(deleted) != len(tombstoneIDs) {
				return nil, rollbackcontract.ErrStaleTarget
			}
			maps.Copy(after, deleted)
		}
		// prepareTx refused a target with no row, and nothing deletes one.
		restored, err := rowstore.RestoreTagsTx(ctx, tx, restore)
		if errors.Is(err, rowstore.ErrNotFound) {
			return nil, rollbackcontract.ErrTargetNotFound
		}
		if err != nil {
			return nil, err
		}
		maps.Copy(after, restored)
	}
	return after, nil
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
