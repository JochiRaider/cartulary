package runtime

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	taskdecisionprojection "github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/projectioncontract"
)

type TaskRequestSource = taskdecisionprojection.TaskRequestSourceReader
type DecisionSource = taskdecisionprojection.DecisionSourceReader

func (s *Store) refreshTaskRequestRowsTx(
	ctx context.Context,
	tx pgx.Tx,
	recordIDs []uuid.UUID,
	source TaskRequestSource,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("task-request projection source is required")
	}
	return refreshRowsTx(ctx, tx, recordIDs, source.LoadTaskRequestProjectionInputsTx,
		func(input taskdecisionprojection.TaskRequestProjectionInput) uuid.UUID { return input.RecordID },
		s.physical.UpsertTaskRequestRowsTx, s.physical.DeleteTaskRequestRowsTx)
}

func (s *Store) refreshDecisionRowsTx(
	ctx context.Context,
	tx pgx.Tx,
	recordIDs []uuid.UUID,
	source DecisionSource,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("decision projection source is required")
	}
	return refreshRowsTx(ctx, tx, recordIDs, source.LoadDecisionProjectionInputsTx,
		func(input taskdecisionprojection.DecisionProjectionInput) uuid.UUID { return input.RecordID },
		s.physical.UpsertDecisionRowsTx, s.physical.DeleteDecisionRowsTx)
}

func (s *Store) rebuildIncidentTaskRequestsTxCore(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, source TaskRequestSource) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("task-request projection source is required")
	}
	if err := s.physical.DeleteTaskRequestIncidentTx(ctx, tx, incidentID); err != nil {
		return err
	}
	var afterRecordID *uuid.UUID
	for {
		page, err := source.ListTaskRequestProjectionInputsTx(ctx, tx, incidentID, afterRecordID, 500)
		if err != nil {
			return err
		}
		if err := s.physical.UpsertTaskRequestRowsTx(ctx, tx, page.Inputs); err != nil {
			return err
		}
		if page.NextRecordID == nil {
			return nil
		}
		afterRecordID = page.NextRecordID
	}
}

func (s *Store) rebuildIncidentDecisionsTxCore(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, source DecisionSource) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("decision projection source is required")
	}
	if err := s.physical.DeleteDecisionIncidentTx(ctx, tx, incidentID); err != nil {
		return err
	}
	var afterRecordID *uuid.UUID
	for {
		page, err := source.ListDecisionProjectionInputsTx(ctx, tx, incidentID, afterRecordID, 500)
		if err != nil {
			return err
		}
		if err := s.physical.UpsertDecisionRowsTx(ctx, tx, page.Inputs); err != nil {
			return err
		}
		if page.NextRecordID == nil {
			return nil
		}
		afterRecordID = page.NextRecordID
	}
}
