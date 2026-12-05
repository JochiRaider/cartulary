package networkflow

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/graphprojection"
	"github.com/JochiRaider/cartulary/internal/modules/graphprojection/postgresresult"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

const (
	graphResultCleanupMaximumResults  = 8
	graphResultCleanupMaximumDuration = 30 * time.Second
)

type graphResultCleanupSweepResult struct {
	Examined       int
	DeletedResults int
	HasMore        bool
	Exhausted      bool
	NextCursor     *graphprojection.ResultCleanupCandidateV2
}

type graphResultCleanupSweeper interface {
	SweepGraphResults(
		context.Context,
		time.Time,
		*graphprojection.ResultCleanupCandidateV2,
	) (graphResultCleanupSweepResult, error)
}

type graphResultCleanupService struct {
	db              dbport.DB
	declarations    *store
	maximumResults  int
	maximumDuration time.Duration
}

func newGraphResultCleanupService(db dbport.DB, declarations *store) (*graphResultCleanupService, error) {
	if db == nil || declarations == nil {
		return nil, errors.New("compose Network Flow graph-result cleanup: persistence is required")
	}
	return &graphResultCleanupService{
		db:              db,
		declarations:    declarations,
		maximumResults:  graphResultCleanupMaximumResults,
		maximumDuration: graphResultCleanupMaximumDuration,
	}, nil
}

func (service *graphResultCleanupService) SweepGraphResults(
	ctx context.Context,
	observedAt time.Time,
	after *graphprojection.ResultCleanupCandidateV2,
) (graphResultCleanupSweepResult, error) {
	if ctx == nil || service == nil || service.db == nil || service.declarations == nil || observedAt.IsZero() ||
		service.maximumResults < 1 || service.maximumResults > graphResultCleanupMaximumResults || service.maximumDuration <= 0 {
		return graphResultCleanupSweepResult{}, errors.New("network flow graph-result cleanup is not configured")
	}
	ctx, cancel := context.WithTimeout(ctx, service.maximumDuration)
	defer cancel()
	started := time.Now()
	observedAt = observedAt.UTC()
	result := graphResultCleanupSweepResult{}
	cursor := cloneCleanupCandidate(after)
	for result.Examined < service.maximumResults {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if time.Since(started) >= service.maximumDuration {
			result.HasMore = true
			result.NextCursor = cursor
			return result, nil
		}
		candidate, deleted, err := service.processNextCandidate(ctx, observedAt, cursor)
		if err != nil {
			result.NextCursor = cursor
			return result, err
		}
		if candidate == nil {
			result.Exhausted = true
			result.NextCursor = cursor
			return result, nil
		}
		cursor = candidate
		result.NextCursor = cloneCleanupCandidate(candidate)
		result.Examined++
		if deleted {
			result.DeletedResults++
		}
	}
	result.HasMore = true
	return result, nil
}

func (service *graphResultCleanupService) processNextCandidate(
	ctx context.Context,
	observedAt time.Time,
	after *graphprojection.ResultCleanupCandidateV2,
) (*graphprojection.ResultCleanupCandidateV2, bool, error) {
	var candidate *graphprojection.ResultCleanupCandidateV2
	deleted := false
	err := withinTransaction(ctx, service.db, pgx.TxOptions{}, func(tx pgx.Tx) error {
		cleaner, err := postgresresult.NewCleaner(tx)
		if err != nil {
			return err
		}
		locked, err := cleaner.LockCleanupCandidate(ctx, ProfileID, after)
		if err != nil || locked == nil {
			return err
		}
		selected, err := service.declarations.LockGraphViewDeclarationsSelectingResultTx(ctx, tx, locked.ProjectionResultID)
		if err != nil {
			return err
		}
		if !selected {
			deleted, err = cleaner.DeleteLockedResult(ctx, locked.ProjectionResultID)
			if err != nil {
				return err
			}
			if !deleted {
				return graphprojection.ErrResultV2IdentityConflict
			}
		}
		candidate = locked
		return nil
	})
	if err != nil {
		return nil, false, fmt.Errorf("process Network Flow graph-result cleanup candidate: %w", err)
	}
	return cloneCleanupCandidate(candidate), deleted, nil
}

func cloneCleanupCandidate(candidate *graphprojection.ResultCleanupCandidateV2) *graphprojection.ResultCleanupCandidateV2 {
	if candidate == nil {
		return nil
	}
	cloned := *candidate
	return &cloned
}
