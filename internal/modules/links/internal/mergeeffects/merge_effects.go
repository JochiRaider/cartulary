// Package mergeeffects moves the links and tags of a merged entity record to its
// survivor, deduplicating against the survivor's own, and reports the history
// entries and projection invalidations of the move.
package mergeeffects

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/mutationvalue"
	"github.com/JochiRaider/cartulary/internal/modules/links/internal/rowstore"
	"github.com/JochiRaider/cartulary/internal/modules/links/internal/valuecodec"
)

// RepointLinksCommand moves the links of a merged loser record to its
// survivor.
type RepointLinksCommand struct {
	IncidentID       uuid.UUID
	SurvivorRecordID uuid.UUID
	LoserRecordID    uuid.UUID
	ActorUserID      uuid.UUID
	Now              time.Time
}

// RepointLinksResult is what a link repointing did: its history entries, its
// counts, and the types of the loser's links by source record.
type RepointLinksResult struct {
	Mutations                 []mutationvalue.Value
	RepointedCount            int
	DedupedCount              int
	LinkTypesBySourceRecordID map[uuid.UUID][]string
}

// RepointTagsCommand moves the tags of a merged loser record to its
// survivor.
type RepointTagsCommand struct {
	IncidentID       uuid.UUID
	SurvivorRecordID uuid.UUID
	LoserRecordID    uuid.UUID
	ActorUserID      uuid.UUID
	Now              time.Time
}

// RepointTagsResult is what a tag repointing did: its history entries and its
// counts.
type RepointTagsResult struct {
	Mutations      []mutationvalue.Value
	RepointedCount int
	DedupedCount   int
}

// RepointLinksTx tombstones each of the loser's links that is not itself
// deleted and recreates it on the survivor, unless the survivor already has the
// same link or the link would join the survivor to itself. Every history side is
// a stored row.
//
// Repointing is not a fresh addition (Core 02 REQ-02-273), so it admits no
// endpoint. The merge holds the survivor, the loser and every counterpart, and a
// soft-deleted counterpart keeps its link, which stays inactive until that
// record is restored (REQ-02-066, REQ-02-170).
func RepointLinksTx(ctx context.Context, tx pgx.Tx, command RepointLinksCommand) (RepointLinksResult, error) {
	links, err := rowstore.LockActiveLinksOfRecordTx(ctx, tx, command.IncidentID, command.LoserRecordID)
	if err != nil {
		return RepointLinksResult{}, fmt.Errorf("load merged links: %w", err)
	}
	result := RepointLinksResult{
		Mutations:                 make([]mutationvalue.Value, 0),
		LinkTypesBySourceRecordID: make(map[uuid.UUID][]string),
	}
	for _, link := range links {
		// The table admits rows that history cannot hold, such as a manual
		// link with a confidence. Such a row stops the merge before anything
		// is written.
		if err := link.Validate(); err != nil {
			return RepointLinksResult{}, fmt.Errorf("invalid retained merge link: %w", err)
		}
		nextSrc := link.SrcRecordID
		nextDst := link.DstRecordID
		if nextSrc == command.LoserRecordID {
			nextSrc = command.SurvivorRecordID
		}
		if nextDst == command.LoserRecordID {
			nextDst = command.SurvivorRecordID
		}
		addMergeLinkInvalidation(&result, link.SrcRecordID, link.LinkType.String())
		if nextSrc != link.SrcRecordID {
			addMergeLinkInvalidation(&result, nextSrc, link.LinkType.String())
		}
		// A link between the loser and the survivor would become a self-link,
		// and a link the survivor already has would become a duplicate. Both
		// are tombstoned. Any other link is tombstoned and recreated on the
		// survivor.
		duplicate := nextSrc == nextDst
		if !duplicate {
			_, err := rowstore.LockActiveLinkTx(ctx, tx, rowstore.LinkKey{
				IncidentID:  command.IncidentID,
				SrcRecordID: nextSrc,
				DstRecordID: nextDst,
				LinkType:    link.LinkType,
				FieldKey:    link.FieldKey,
			})
			if err != nil && !errors.Is(err, rowstore.ErrNotFound) {
				return RepointLinksResult{}, fmt.Errorf("query active merged link: %w", err)
			}
			duplicate = err == nil
		}
		deleted, err := rowstore.TombstoneLinkTx(ctx, tx, link.RecordLinkID, command.ActorUserID, command.Now.UTC())
		if err != nil {
			return RepointLinksResult{}, fmt.Errorf("tombstone merged link: %w", err)
		}
		mutation, err := mutationvalue.NewRecordLink(valuecodec.OperationDelete, &link, &deleted)
		if err != nil {
			return RepointLinksResult{}, err
		}
		result.Mutations = append(result.Mutations, mutation)
		if duplicate {
			result.DedupedCount++
			continue
		}
		// The recreated link keeps every member but its identity and
		// endpoints.
		moved := link
		moved.RecordLinkID = uuid.Nil
		moved.SrcRecordID, moved.DstRecordID = nextSrc, nextDst
		created, err := rowstore.InsertLinkTx(ctx, tx, moved)
		if err != nil {
			return RepointLinksResult{}, fmt.Errorf("create repointed merged link: %w", err)
		}
		mutation, err = mutationvalue.NewRecordLink(valuecodec.OperationCreate, nil, &created)
		if err != nil {
			return RepointLinksResult{}, err
		}
		result.Mutations = append(result.Mutations, mutation)
		result.RepointedCount++
	}
	return result, nil
}

func addMergeLinkInvalidation(result *RepointLinksResult, sourceRecordID uuid.UUID, linkType string) {
	result.LinkTypesBySourceRecordID[sourceRecordID] = append(result.LinkTypesBySourceRecordID[sourceRecordID], linkType)
}

// RepointTagsTx moves each of the loser's active tags to the survivor, or
// tombstones it when the survivor already has an active tag with its key.
// Every history side is a stored row, and each entry addresses the tag's
// record before the move (Core 02 REQ-02-268).
func RepointTagsTx(ctx context.Context, tx pgx.Tx, command RepointTagsCommand) (RepointTagsResult, error) {
	tags, err := rowstore.LockActiveTagsTx(ctx, tx, command.IncidentID, command.LoserRecordID)
	if err != nil {
		return RepointTagsResult{}, fmt.Errorf("load merged tags: %w", err)
	}
	result := RepointTagsResult{Mutations: make([]mutationvalue.Value, 0)}
	for _, tag := range tags {
		targetID := valuecodec.RecordTagTargetID(tag.RecordID, tag.RecordTagID)
		collides, err := rowstore.ActiveTagExistsTx(ctx, tx, command.IncidentID, command.SurvivorRecordID, tag.NormalizedTagName)
		if err != nil {
			return RepointTagsResult{}, fmt.Errorf("lookup survivor tag collision: %w", err)
		}
		if !collides {
			moved, err := rowstore.RepointTagTx(ctx, tx, tag.RecordTagID, command.SurvivorRecordID, command.Now.UTC())
			if err != nil {
				return RepointTagsResult{}, fmt.Errorf("repoint merged tag: %w", err)
			}
			mutation, err := mutationvalue.NewRecordTag(valuecodec.OperationPatch, targetID, &tag, &moved)
			if err != nil {
				return RepointTagsResult{}, err
			}
			result.Mutations = append(result.Mutations, mutation)
			result.RepointedCount++
			continue
		}
		deleted, err := rowstore.TombstoneTagTx(ctx, tx, tag.RecordTagID, command.ActorUserID, command.Now.UTC())
		if err != nil {
			return RepointTagsResult{}, fmt.Errorf("dedupe merged tag: %w", err)
		}
		mutation, err := mutationvalue.NewRecordTag(valuecodec.OperationDelete, targetID, &tag, &deleted)
		if err != nil {
			return RepointTagsResult{}, err
		}
		result.Mutations = append(result.Mutations, mutation)
		result.DedupedCount++
	}
	return result, nil
}
