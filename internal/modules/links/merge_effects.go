package links

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/mergeeffects"
	"github.com/JochiRaider/cartulary/internal/modules/links/internal/mutationvalue"
)

// RepointMergedLinksCommand moves the links of a merged loser record to its
// survivor.
type RepointMergedLinksCommand struct {
	IncidentID       uuid.UUID
	SurvivorRecordID uuid.UUID
	LoserRecordID    uuid.UUID
	ActorUserID      uuid.UUID
	Now              time.Time
}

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
	return mutationvalue.Copy(result.mutations)
}

// LinkTypesBySourceRecordID returns, for each source record whose links the
// repoint changed, the types of those links, for projection invalidation.
func (result RepointMergedLinksResult) LinkTypesBySourceRecordID() map[uuid.UUID][]string {
	return cloneLinkTypeInvalidations(result.linkTypesBySourceRecordID)
}

// RepointMergedTagsCommand moves the tags of a merged loser record to its
// survivor.
type RepointMergedTagsCommand struct {
	IncidentID       uuid.UUID
	SurvivorRecordID uuid.UUID
	LoserRecordID    uuid.UUID
	ActorUserID      uuid.UUID
	Now              time.Time
}

// RepointMergedTagsResult reports a tag repoint: how many tags moved, how many
// duplicated a survivor tag, and the history entries.
type RepointMergedTagsResult struct {
	mutations      []Mutation
	RepointedCount int
	DedupedCount   int
}

// Mutations returns a copy of the history entries.
func (result RepointMergedTagsResult) Mutations() []Mutation {
	return mutationvalue.Copy(result.mutations)
}

// RepointMergedLinksTx repoints the loser's links to the survivor in the
// caller's transaction.
func (Coordinator) RepointMergedLinksTx(
	ctx context.Context,
	tx pgx.Tx,
	command RepointMergedLinksCommand,
) (RepointMergedLinksResult, error) {
	result, err := mergeeffects.RepointLinksTx(ctx, tx, mergeeffects.RepointLinksCommand(command), mergeeffects.LinkDependencies{
		ValidateEndpoints: validateActiveLinkEndpointsTx,
		Tombstone: func(ctx context.Context, tx pgx.Tx, recordLinkID uuid.UUID, actorUserID uuid.UUID, now time.Time) (*time.Time, error) {
			state, err := tombstoneRecordLinkStateTx(ctx, tx, recordLinkID, actorUserID, now)
			return state.deletedAt, err
		},
	})
	if err != nil {
		return RepointMergedLinksResult{}, err
	}
	return RepointMergedLinksResult{
		mutations:                 mutationvalue.Copy(result.Mutations),
		RepointedCount:            result.RepointedCount,
		DedupedCount:              result.DedupedCount,
		linkTypesBySourceRecordID: cloneLinkTypeInvalidations(result.LinkTypesBySourceRecordID),
	}, nil
}

// RepointMergedTagsTx repoints the loser's tags to the survivor in the
// caller's transaction.
func (Coordinator) RepointMergedTagsTx(
	ctx context.Context,
	tx pgx.Tx,
	command RepointMergedTagsCommand,
) (RepointMergedTagsResult, error) {
	result, err := mergeeffects.RepointTagsTx(ctx, tx, mergeeffects.RepointTagsCommand(command))
	if err != nil {
		return RepointMergedTagsResult{}, err
	}
	return RepointMergedTagsResult{
		mutations:      mutationvalue.Copy(result.Mutations),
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
