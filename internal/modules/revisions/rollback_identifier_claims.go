package revisions

import (
	"context"
	"reflect"
	"slices"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// identifierClaimRestore is one claim provider's restore input for a finalized
// plan. Deriving it has no side effects; preparing it locks claim tuples.
type identifierClaimRestore struct {
	providerID string
	provider   rollbackcontract.IdentifierClaimRestoreProvider
	request    rollbackcontract.IdentifierClaimRestoreRequest
}

// identifierClaimSource is what a rollback's identifier-claim restores derive
// from: the targets it reverses, in apply order, or the snapshot a row restore
// returns its record to, and the records it affects.
type identifierClaimSource struct {
	steps           []rollbackMutationTarget
	restoreKind     string
	restoreSnapshot map[string]any
	affected        []uuid.UUID
}

func planIdentifierClaimSource(plan rollbackPlan) identifierClaimSource {
	return identifierClaimSource{
		steps:           stepTargets(plan.ApplyOrder),
		restoreKind:     plan.Target.TargetKind,
		restoreSnapshot: plan.RestoreSnapshot,
		affected:        plan.Affected,
	}
}

type identifierClaimPreparation struct {
	providerID string
	provider   rollbackcontract.IdentifierClaimRestoreProvider
	records    map[uuid.UUID]map[string]any
}

func (a rollbackTransactionalApplier) identifierClaimRestoresTx(
	ctx context.Context,
	tx pgx.Tx,
	record rollbackRecordEnvelope,
	source identifierClaimSource,
) ([]identifierClaimRestore, error) {
	preparations := make(map[string]identifierClaimPreparation)
	rowRecordIDs := []uuid.UUID{record.RecordID}
	if source.restoreSnapshot == nil {
		rowRecordIDs = rowTargetRecordIDs(a.targetSemantics, source.steps)
	}
	envelopes, err := a.loadEnvelopeMapTx(ctx, tx, rowRecordIDs)
	if err != nil {
		return nil, err
	}
	add := func(targetKind string, recordID uuid.UUID, retainedValue map[string]any) error {
		if recordID == uuid.Nil {
			return nil
		}
		envelope, found := envelopes[recordID]
		if !found {
			// A record a non-row owner names for its claims is read alone.
			var err error
			if envelope, err = a.repository.loadRollbackRecordEnvelopeTx(ctx, tx, recordID, false); err != nil {
				return err
			}
		}
		provider, err := a.targetSemantics.rowProvider(targetKind, envelope.RecordType)
		if err != nil {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		claimProvider, ok := provider.(rollbackcontract.IdentifierClaimRestoreProvider)
		if !ok {
			return nil
		}
		providerID := "row/" + envelope.RecordType
		preparation, found := preparations[providerID]
		if !found {
			preparation = identifierClaimPreparation{
				providerID: providerID,
				provider:   claimProvider,
				records:    make(map[uuid.UUID]map[string]any),
			}
		}
		if _, found := preparation.records[recordID]; found && retainedValue == nil {
			return nil
		}
		preparation.records[recordID] = retainedValue
		preparations[providerID] = preparation
		return nil
	}
	if source.restoreSnapshot != nil {
		if err := add(source.restoreKind, record.RecordID, source.restoreSnapshot); err != nil {
			return nil, err
		}
	} else {
		for _, target := range source.steps {
			dispatch, err := a.targetSemantics.dispatchClass(target.TargetKind)
			if err != nil {
				continue
			}
			switch dispatch {
			case rollbackcontract.DispatchRow:
				recordID, err := uuid.Parse(target.TargetID)
				if err != nil {
					return nil, ErrRollbackTargetNotFound
				}
				if err := add(target.TargetKind, recordID, target.BeforeValue); err != nil {
					return nil, err
				}
			case rollbackcontract.DispatchNonRow:
				provider, err := a.targetSemantics.nonRowProvider(target.TargetKind)
				if err != nil {
					return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
				}
				claimProvider, ok := provider.(rollbackcontract.IdentifierClaimNonRowProvider)
				if !ok {
					continue
				}
				recordID, err := claimProvider.IdentifierClaimRecordTx(ctx, tx, nonRowContractTarget(record.IncidentID, target))
				if err != nil {
					return nil, adaptRowRollbackProviderError(err)
				}
				if err := add("record", recordID, nil); err != nil {
					return nil, err
				}
			}
		}
	}
	ordered := make([]identifierClaimPreparation, 0, len(preparations))
	for _, preparation := range preparations {
		ordered = append(ordered, preparation)
	}
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].providerID < ordered[j].providerID
	})
	restores := make([]identifierClaimRestore, 0, len(ordered))
	affected := canonicalRecordIDs(source.affected)
	for _, preparation := range ordered {
		recordIDs := make([]uuid.UUID, 0, len(preparation.records))
		for recordID := range preparation.records {
			recordIDs = append(recordIDs, recordID)
		}
		recordIDs = canonicalRecordIDs(recordIDs)
		records := make([]rollbackcontract.IdentifierClaimRestoreRecord, 0, len(recordIDs))
		for _, recordID := range recordIDs {
			records = append(records, rollbackcontract.IdentifierClaimRestoreRecord{
				RecordID:      recordID,
				RetainedValue: preparation.records[recordID],
			})
		}
		restores = append(restores, identifierClaimRestore{
			providerID: preparation.providerID,
			provider:   preparation.provider,
			request: rollbackcontract.IdentifierClaimRestoreRequest{
				IncidentID:        record.IncidentID,
				AffectedRecordIDs: affected,
				Records:           records,
			},
		})
	}
	return restores, nil
}

func prepareIdentifierClaimRestoresTx(ctx context.Context, tx pgx.Tx, restores []identifierClaimRestore) error {
	for _, restore := range restores {
		if err := restore.provider.PrepareIdentifierClaimRestoreTx(ctx, tx, restore.request); err != nil {
			return adaptRowRollbackProviderError(err)
		}
	}
	return nil
}

func finalizeIdentifierClaimRestoresTx(ctx context.Context, tx pgx.Tx, restores []identifierClaimRestore) error {
	if len(restores) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `SELECT pg_catalog.set_config('cartulary.entities_defer_active_identifier_claims', 'off', true)`); err != nil {
		return err
	}
	for _, restore := range restores {
		recordIDs := make([]uuid.UUID, 0, len(restore.request.Records))
		for _, record := range restore.request.Records {
			recordIDs = append(recordIDs, record.RecordID)
		}
		if err := restore.provider.FinalizeIdentifierClaimRestoreTx(ctx, tx, recordIDs); err != nil {
			return adaptRowRollbackProviderError(err)
		}
	}
	return nil
}

func sameIdentifierClaimRestores(left, right []identifierClaimRestore) bool {
	return slices.EqualFunc(left, right, func(left, right identifierClaimRestore) bool {
		return left.providerID == right.providerID && reflect.DeepEqual(left.request, right.request)
	})
}
