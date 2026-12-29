package revisions

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

type contributedTargetWitness struct {
	tx        pgx.Tx
	appliedTx pgx.Tx
	requests  []rollbackcontract.NonRowTarget
	applied   rollbackcontract.ApplyInversesRequest
	recordID  uuid.UUID
}

func (w *contributedTargetWitness) DescribeTargetsTx(_ context.Context, tx pgx.Tx, request rollbackcontract.DescribeTargetsRequest) ([]rollbackcontract.DescribeResult, error) {
	w.tx = tx
	w.requests = append(w.requests, request.Targets...)
	results := make([]rollbackcontract.DescribeResult, len(request.Targets))
	for index := range results {
		results[index].Descriptor.AffectedRecordIDs = []uuid.UUID{w.recordID}
	}
	return results, nil
}
func (w *contributedTargetWitness) ApplyInversesTx(_ context.Context, tx pgx.Tx, request rollbackcontract.ApplyInversesRequest) ([]rollbackcontract.ApplyInverseResult, error) {
	w.appliedTx = tx
	w.applied = request
	results := make([]rollbackcontract.ApplyInverseResult, len(request.Targets))
	for index, target := range request.Targets {
		results[index] = rollbackcontract.ApplyInverseResult{AffectedRecordIDs: []uuid.UUID{w.recordID}, BeforeValue: target.AfterValue, AfterValue: target.BeforeValue}
	}
	return results, nil
}
func TestGenericRollbackDispatchUsesContributedTarget_Unit(t *testing.T) {
	exerciseRuntimeHistoryActors(t)
	const kind = "future_relationship"
	id, incident, actor := uuid.New(), uuid.New(), uuid.New()
	witness := &contributedTargetWitness{recordID: id}
	catalog, err := compileTargetSemanticsCatalog([]targetSemanticsRequirement{{TargetKind: kind, SourceOwnerID: "links", DispatchClass: rollbackcontract.DispatchNonRow, HistoryRecordIDFields: []string{"record_id"}, Addressability: HistorySingleEntry}}, []ProviderContribution{{SourceOwnerModule: SourceOwnerLinks, NonRowTargets: []NonRowProviderContribution{{SourceOwnerModule: SourceOwnerLinks, TargetKind: kind, HistoryProjector: catalogTestHistoryProjector, HistoryReferences: catalogTestHistoryReferences, HistoryFacet: NewFieldAssociationHistoryFacet([]string{"record_id"}, HistorySingleEntry), RollbackProvider: witness}}}})
	if err != nil {
		t.Fatal(err)
	}
	target := rollbackMutationTarget{TargetKind: kind, TargetID: "future-relationship:1", ChangeSetID: uuid.New(), SequenceNo: 7, OperationKind: "patch", BeforeValue: map[string]any{"record_id": id.String(), "value": "before"}, AfterValue: map[string]any{"record_id": id.String(), "value": "after"}}
	tx := &commandObservedTx{}
	now := time.Now().UTC()
	applier := rollbackTransactionalApplier{commandStore: &commandStore{targetSemantics: catalog, importedAttributions: commandServiceTestAttributionResolver{}}}
	results, err := applier.executeNonRowInversesTx(context.Background(), tx, NewActorID(actor), incident, []rollbackMutationTarget{target}, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(witness.requests) != 1 || witness.tx != tx || witness.appliedTx != tx || witness.applied.ActorUserID != actor || witness.applied.Now != now || len(witness.applied.Targets) != 1 ||
		witness.applied.Targets[0].IncidentID != incident || witness.applied.Targets[0].TargetKind != kind || !reflect.DeepEqual(witness.applied.Targets[0].BeforeValue, target.BeforeValue) {
		t.Fatalf("provider did not receive generic command: %#v", witness)
	}
	if len(results) != 1 || !reflect.DeepEqual(results[0].AfterValue, target.BeforeValue) || !reflect.DeepEqual(results[0].AffectedRecordIDs, []uuid.UUID{id}) {
		t.Fatalf("provider result lost: %#v", results)
	}
	if _, err := applier.executeNonRowInversesTx(context.Background(), tx, NewActorID(actor), incident, []rollbackMutationTarget{{TargetKind: "unregistered"}}, nil, now); err == nil {
		t.Fatal("unregistered kind accepted")
	}
	// A plan's description stands in for the owner's: the owner is not asked
	// again, and its inverse must name the records that description named.
	if results, err := applier.executeNonRowInversesTx(context.Background(), tx, NewActorID(actor), incident, []rollbackMutationTarget{target}, [][]uuid.UUID{{id}}, now); err != nil || len(results) != 1 || len(witness.requests) != 1 {
		t.Fatalf("described round: results=%#v err=%v describe requests=%d", results, err, len(witness.requests))
	}
	if _, err := applier.executeNonRowInversesTx(context.Background(), tx, NewActorID(actor), incident, []rollbackMutationTarget{target}, [][]uuid.UUID{{uuid.New()}}, now); !errors.Is(err, ErrRollbackPreconditionFailed) || len(witness.requests) != 1 {
		t.Fatalf("inverse naming other records than the plan's description: err=%v describe requests=%d", err, len(witness.requests))
	}
	// The description step hands an owner no entry that a rollback request
	// appended, asked about alone or beside an entry the owner does describe.
	inverse := target
	inverse.SequenceNo, inverse.OperationKind = 8, operationRollback
	asked := len(witness.requests)
	changeSet := []rollbackMutationTarget{target, inverse}
	descriptions, err := rollbackQueryRepository{store: applier.commandStore}.describeRollbackTargetsTx(context.Background(), tx, incident, id, changeSet, changeSet)
	var refused *RollbackPreconditionError
	if err != nil || len(descriptions) != 2 || descriptions[0].err != nil || !errors.As(descriptions[1].err, &refused) || refused.ReasonCode != "target_not_reversible" {
		t.Fatalf("descriptions of a patch entry and a rollback's entry: %#v err=%v", descriptions, err)
	}
	if handed := witness.requests[asked:]; len(handed) != 1 || handed[0].OperationKind != target.OperationKind {
		t.Fatalf("the owner was handed %d entries, want the patch entry alone: %#v", len(handed), handed)
	}
}
