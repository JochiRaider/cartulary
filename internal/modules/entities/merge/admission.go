package merge

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
)

func (s *Store) classifyMissingMergeTargetTx(ctx context.Context, tx pgx.Tx, survivorRecordID uuid.UUID, loserRecordID uuid.UUID) error {
	if _, err := s.loadMergeTargetMetaTx(ctx, tx, survivorRecordID); err != nil {
		if errors.Is(err, ErrMergeTargetNotFound) {
			return ErrMergeTargetNotFound
		}
		return err
	}
	if _, err := s.loadMergeTargetMetaTx(ctx, tx, loserRecordID); err != nil {
		if errors.Is(err, ErrMergeTargetNotFound) {
			return ErrMergeTargetNotFound
		}
		return err
	}
	return &MergePreconditionError{ReasonCode: "target_not_found"}
}

// mergeProtectedRecords is the set a merge locks: the two entities, every
// assessment of the loser, and each record whose read model depends on one of
// them directly. Revisions names the set, as it does for delete, restore and
// rollback, so the merge refreshes and publishes exactly what it locked.
type mergeProtectedRecords struct {
	scope       []uuid.UUID
	assessments []uuid.UUID
}

func (s *Store) planMergeProtectedRecordsTx(ctx context.Context, tx pgx.Tx, survivorRecordID uuid.UUID, loserRecordID uuid.UUID, now time.Time) (mergeProtectedRecords, error) {
	recordIDs := []uuid.UUID{survivorRecordID, loserRecordID}
	survivorMeta, err := s.loadMergeTargetMetaTx(ctx, tx, survivorRecordID)
	if err != nil {
		if errors.Is(err, ErrMergeTargetNotFound) {
			return mergeProtectedRecords{}, ErrMergeTargetNotFound
		}
		return mergeProtectedRecords{}, err
	}
	loserMeta, err := s.loadMergeTargetMetaTx(ctx, tx, loserRecordID)
	if err != nil {
		if errors.Is(err, ErrMergeTargetNotFound) {
			return mergeProtectedRecords{}, ErrMergeTargetNotFound
		}
		return mergeProtectedRecords{}, err
	}
	if loserMeta.IncidentID != survivorMeta.IncidentID {
		return mergeProtectedRecords{}, ErrMergeTargetNotFound
	}
	if survivorRecordID == loserRecordID ||
		(survivorMeta.RecordType != "host" && survivorMeta.RecordType != "identity") ||
		loserMeta.RecordType != survivorMeta.RecordType {
		return mergeProtectedRecords{scope: recordIDs}, nil
	}
	assessmentRecordIDs, err := s.ports.assessments.LoadProtectedRecordIDsTx(ctx, tx, AssessmentProtectedSetCommand{
		IncidentID:       survivorMeta.IncidentID,
		RecordType:       survivorMeta.RecordType,
		SurvivorRecordID: survivorRecordID,
		LoserRecordID:    loserRecordID,
		Now:              now,
	})
	if err != nil {
		return mergeProtectedRecords{}, err
	}
	scope, err := s.ports.effects.ScopeTx(ctx, tx, survivorMeta.IncidentID, append(recordIDs, assessmentRecordIDs...))
	if err != nil {
		return mergeProtectedRecords{}, err
	}
	return mergeProtectedRecords{scope: scope, assessments: assessmentRecordIDs}, nil
}

func uuidSet(recordIDs []uuid.UUID) map[uuid.UUID]struct{} {
	result := make(map[uuid.UUID]struct{}, len(recordIDs))
	for _, recordID := range recordIDs {
		result[recordID] = struct{}{}
	}
	return result
}

func sameUUIDSet(left []uuid.UUID, right []uuid.UUID) bool {
	leftSet := uuidSet(left)
	rightSet := uuidSet(right)
	if len(leftSet) != len(rightSet) {
		return false
	}
	for recordID := range leftSet {
		if _, ok := rightSet[recordID]; !ok {
			return false
		}
	}
	return true
}

func mergeIdentifierConflict(entityType string, conflict *hostidentity.ActiveIdentifierTransitionConflict) error {
	return &MergePreconditionError{
		ReasonCode: "carry_forward_identifier_collision",
		Details: map[string]any{
			"record_type":        entityType,
			"identifier_class":   conflict.IdentifierClass,
			"normalized_value":   conflict.NormalizedValue,
			"blocking_record_id": conflict.BlockingRecordID.String(),
		},
	}
}

func (s *Store) loadMergeTargetMetaTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (mergeTargetMeta, error) {
	meta, err := s.ports.records.LoadTargetMetaTx(ctx, tx, recordID)
	if err != nil {
		if errors.Is(err, errEntityRecordEnvelopeNotFound) {
			return mergeTargetMeta{}, ErrMergeTargetNotFound
		}
		return mergeTargetMeta{}, fmt.Errorf("load merge target meta: %w", err)
	}
	return meta, nil
}

func (s *Store) loadHostByRecordIDTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (hostidentity.HostRecord, error) {
	record, err := s.hostIdentity.LoadHostTx(ctx, tx, recordID)
	if errors.Is(err, hostidentity.ErrHostIdentityRecordNotFound) {
		return hostidentity.HostRecord{}, ErrMergeTargetNotFound
	}
	if err != nil {
		return hostidentity.HostRecord{}, fmt.Errorf("load host merge target: %w", err)
	}
	return record, nil
}

func (s *Store) loadIdentityByRecordIDTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (hostidentity.IdentityRecord, error) {
	record, err := s.hostIdentity.LoadIdentityTx(ctx, tx, recordID)
	if errors.Is(err, hostidentity.ErrHostIdentityRecordNotFound) {
		return hostidentity.IdentityRecord{}, ErrMergeTargetNotFound
	}
	if err != nil {
		return hostidentity.IdentityRecord{}, fmt.Errorf("load identity merge target: %w", err)
	}
	return record, nil
}

func validateHostMergePair(survivor hostidentity.HostRecord, loser hostidentity.HostRecord) error {
	if survivor.IncidentID != loser.IncidentID {
		return &MergePreconditionError{ReasonCode: "cross_incident_pair"}
	}
	if survivor.HostState != "stub" && survivor.HostState != "canonical" {
		return &MergePreconditionError{ReasonCode: "survivor_not_active"}
	}
	if loser.HostState != "stub" && loser.HostState != "canonical" {
		return &MergePreconditionError{ReasonCode: "loser_not_active"}
	}
	return nil
}

func validateIdentityMergePair(survivor hostidentity.IdentityRecord, loser hostidentity.IdentityRecord) error {
	if survivor.IncidentID != loser.IncidentID {
		return &MergePreconditionError{ReasonCode: "cross_incident_pair"}
	}
	if survivor.IdentityState != "stub" && survivor.IdentityState != "canonical" {
		return &MergePreconditionError{ReasonCode: "survivor_not_active"}
	}
	if loser.IdentityState != "stub" && loser.IdentityState != "canonical" {
		return &MergePreconditionError{ReasonCode: "loser_not_active"}
	}
	return nil
}
