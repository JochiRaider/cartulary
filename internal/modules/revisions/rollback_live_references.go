package revisions

import (
	"context"
	"errors"
	"slices"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// A rollback leaves no live reference on a record that admits none (Core 02
// REQ-02-220: a merged Host or Identity holds no live link and no live mention
// resolution). The rule is about the state the whole rollback leaves, so no
// inverse can check it for itself: a merge's rollback applies the inverses
// that write references back to the losing entity while that entity is still
// merged. Revisions therefore checks the plan. Each referencing owner names
// the records its inverse leaves live references to
// (rollbackcontract.TargetDescriptor.LiveReferenceRecordIDs), and the owner of
// each named record says whether the record is closed once the plan's own
// restore of it, if any, is applied
// (rollbackcontract.ReferenceClosureProvider). History and the route make the
// same check, so history offers no action the route would refuse for it.

// finalLiveReferences returns the records that the inverses of mutations
// leave live references to once all of them are applied. mutations are of one
// change set, in the order given by reverses: its sequence order for a whole
// change set, whose rollback reverses the latest mutation first. The first
// mutation of a target is therefore reversed last and decides the state the
// target ends in, and only its description counts. descriptions holds the
// description of each mutation, or the zero value for one no owner describes.
func finalLiveReferences(mutations []rollbackMutationTarget, descriptions []rollbackDescription) []uuid.UUID {
	type targetIdentity struct{ kind, id string }
	decided := make(map[targetIdentity]struct{}, len(mutations))
	var references []uuid.UUID
	for index, mutation := range mutations {
		identity := targetIdentity{kind: mutation.TargetKind, id: mutation.TargetID}
		if _, seen := decided[identity]; seen {
			continue
		}
		decided[identity] = struct{}{}
		references = append(references, descriptions[index].descriptor.LiveReferenceRecordIDs...)
	}
	return canonicalRecordIDs(references)
}

// restoredReferenceRows returns, for each of references whose row the rollback
// of mutations restores, the row mutation whose before value the row ends on:
// the record's first row mutation in mutations, ordered as for
// finalLiveReferences.
func (r rollbackQueryRepository) restoredReferenceRows(references []uuid.UUID, mutations []rollbackMutationTarget) []rollbackMutationTarget {
	if len(references) == 0 {
		return nil
	}
	var restored []rollbackMutationTarget
	seen := make(map[uuid.UUID]struct{})
	for _, mutation := range mutations {
		dispatch, err := r.store.targetSemantics.dispatchClass(mutation.TargetKind)
		if err != nil || dispatch != rollbackcontract.DispatchRow {
			continue
		}
		recordID, err := uuid.Parse(mutation.TargetID)
		if err != nil || !slices.Contains(references, recordID) {
			continue
		}
		if _, duplicate := seen[recordID]; duplicate {
			continue
		}
		seen[recordID] = struct{}{}
		restored = append(restored, mutation)
	}
	return restored
}

// ensureLiveReferencesOpenTx fails as target_not_reversible when one of
// references, the records a rollback's inverses leave live references to,
// admits no live reference once the rollback is applied. restored holds the
// row mutations the same rollback restores referenced records from
// (restoredReferenceRows), with their retained values. Each record is judged
// by the row owner of its record type, with one read of the envelopes and one
// owner call per record type; most record types have no closed state and are
// not asked. A reference to a record that does not exist is left to the
// inverse that writes it.
func (r rollbackQueryRepository) ensureLiveReferencesOpenTx(ctx context.Context, tx pgx.Tx, references []uuid.UUID, restored []rollbackMutationTarget) error {
	if len(references) == 0 {
		return nil
	}
	envelopes, err := r.store.loadEnvelopeMapTx(ctx, tx, references)
	if err != nil {
		return err
	}
	retained := make(map[uuid.UUID]map[string]any, len(restored))
	for _, mutation := range restored {
		if recordID, err := uuid.Parse(mutation.TargetID); err == nil {
			retained[recordID] = mutation.BeforeValue
		}
	}
	semantics := r.store.targetSemantics
	asked := make(map[string][]rollbackcontract.ReferenceClosureRecord)
	providers := make(map[string]rollbackcontract.ReferenceClosureProvider)
	for _, recordID := range canonicalRecordIDs(references) {
		envelope, found := envelopes[recordID]
		if !found {
			continue
		}
		provider, known := providers[envelope.RecordType]
		if !known {
			if targetKind, err := semantics.defaultRowTargetKind(envelope.RecordType); err == nil {
				if rowProvider, err := semantics.rowProvider(targetKind, envelope.RecordType); err == nil {
					provider, _ = rowProvider.(rollbackcontract.ReferenceClosureProvider)
				}
			}
			providers[envelope.RecordType] = provider
		}
		if provider == nil {
			continue
		}
		asked[envelope.RecordType] = append(asked[envelope.RecordType], rollbackcontract.ReferenceClosureRecord{RecordID: recordID, RetainedValue: retained[recordID]})
	}
	recordTypes := make([]string, 0, len(asked))
	for recordType := range asked {
		recordTypes = append(recordTypes, recordType)
	}
	sort.Strings(recordTypes)
	for _, recordType := range recordTypes {
		closed, err := providers[recordType].ClosedToLiveReferencesTx(ctx, tx, asked[recordType])
		if err != nil {
			return adaptRowRollbackProviderError(err)
		}
		if len(closed) > 0 {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
	}
	return nil
}

// reversedMutations returns the mutations the plan reverses, ordered as
// finalLiveReferences and restoredReferenceRows read them: a whole change
// set's in sequence order, and otherwise the target and its companions, which
// are distinct targets.
func (plan rollbackPlan) reversedMutations() []rollbackMutationTarget {
	if plan.WholeSet {
		return plan.Targets
	}
	return append([]rollbackMutationTarget{plan.Target}, plan.Companion...)
}

// ensurePlanLiveReferencesOpenTx makes the check of ensureLiveReferencesOpenTx
// for a plan, whose mutations carry their retained values.
func (r rollbackQueryRepository) ensurePlanLiveReferencesOpenTx(ctx context.Context, tx pgx.Tx, plan rollbackPlan) error {
	return r.ensureLiveReferencesOpenTx(ctx, tx, plan.LiveReferences, r.restoredReferenceRows(plan.LiveReferences, plan.reversedMutations()))
}

// requireLiveReferencesOpenTx makes the plan's reference check under the
// rollback's locks. A referenced record can be outside the records the
// rollback protects: a single entry's scope is the records its own
// description names and their current dependents, and the record a restored
// resolution names need be neither. Such a record is locked here, without
// waiting, so that no merge can close it between the check and the rollback's
// commit; a record that does not exist cannot take a reference.
func (c rollbackCoordinator) requireLiveReferencesOpenTx(ctx context.Context, tx pgx.Tx, plan rollbackPlan, protected []uuid.UUID) error {
	var unprotected []uuid.UUID
	for _, recordID := range plan.LiveReferences {
		if !slices.Contains(protected, recordID) {
			unprotected = append(unprotected, recordID)
		}
	}
	if err := c.locker.lockTx(ctx, tx, unprotected); err != nil {
		if errors.Is(err, ErrRecordNotFound) {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		return err
	}
	return c.repository.ensurePlanLiveReferencesOpenTx(ctx, tx, plan)
}
