package links

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/mergeeffects"
)

// RepointMergedLinksCommand moves the links of a merged loser record to its
// survivor.
type RepointMergedLinksCommand = mergeeffects.RepointLinksCommand

// RepointMergedLinksResult reports a link repoint: how many links moved, how
// many duplicated a survivor link, and the history entries.
type RepointMergedLinksResult struct {
	mutations                 []Mutation
	RepointedCount            int
	DedupedCount              int
	linkTypesBySourceRecordID map[uuid.UUID][]string
}

// Mutations returns a copy of the history entries.
func (result RepointMergedLinksResult) Mutations() []Mutation {
	return slices.Clone(result.mutations)
}

// LinkTypesBySourceRecordID returns, for each source record whose links the
// repoint changed, the types of those links, for projection invalidation.
func (result RepointMergedLinksResult) LinkTypesBySourceRecordID() map[uuid.UUID][]string {
	return cloneLinkTypeInvalidations(result.linkTypesBySourceRecordID)
}

// RepointMergedTagsCommand moves the tags of a merged loser record to its
// survivor.
type RepointMergedTagsCommand = mergeeffects.RepointTagsCommand

// RepointMergedTagsResult reports a tag repoint: how many tags moved, how many
// duplicated a survivor tag, and the history entries.
type RepointMergedTagsResult struct {
	mutations      []Mutation
	RepointedCount int
	DedupedCount   int
}

// Mutations returns a copy of the history entries.
func (result RepointMergedTagsResult) Mutations() []Mutation {
	return slices.Clone(result.mutations)
}

// RepointMergedLinksTx repoints the loser's links to the survivor in the
// caller's transaction, including links whose other endpoint is soft-deleted.
// The caller holds the locks of the survivor, the loser and their link
// counterparts.
func (Coordinator) RepointMergedLinksTx(
	ctx context.Context,
	tx pgx.Tx,
	command RepointMergedLinksCommand,
) (RepointMergedLinksResult, error) {
	result, err := mergeeffects.RepointLinksTx(ctx, tx, command)
	if err != nil {
		return RepointMergedLinksResult{}, err
	}
	// The package's result is fresh and not retained, so the facade copies
	// only on read.
	return RepointMergedLinksResult{
		mutations:                 result.Mutations,
		RepointedCount:            result.RepointedCount,
		DedupedCount:              result.DedupedCount,
		linkTypesBySourceRecordID: result.LinkTypesBySourceRecordID,
	}, nil
}

// RepointMergedTagsTx repoints the loser's tags to the survivor in the
// caller's transaction.
func (Coordinator) RepointMergedTagsTx(
	ctx context.Context,
	tx pgx.Tx,
	command RepointMergedTagsCommand,
) (RepointMergedTagsResult, error) {
	result, err := mergeeffects.RepointTagsTx(ctx, tx, command)
	if err != nil {
		return RepointMergedTagsResult{}, err
	}
	return RepointMergedTagsResult{
		mutations:      result.Mutations,
		RepointedCount: result.RepointedCount,
		DedupedCount:   result.DedupedCount,
	}, nil
}

func cloneLinkTypeInvalidations(source map[uuid.UUID][]string) map[uuid.UUID][]string {
	if source == nil {
		return nil
	}
	result := make(map[uuid.UUID][]string, len(source))
	for recordID, linkTypes := range source {
		result[recordID] = append([]string(nil), linkTypes...)
	}
	return result
}
