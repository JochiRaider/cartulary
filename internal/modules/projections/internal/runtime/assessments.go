package runtime

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	assessmentprojection "github.com/JochiRaider/cartulary/internal/modules/assessments/workbookprojection"
)

func (s *Store) refreshAssessmentRowsTx(
	ctx context.Context,
	tx pgx.Tx,
	recordIDs []uuid.UUID,
	source assessmentprojection.SourceReader,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("assessment projection source is required")
	}
	return refreshRowsTx(ctx, tx, recordIDs, source.LoadProjectionInputsTx,
		func(input assessmentprojection.ProjectionInput) uuid.UUID { return input.RecordID },
		s.physical.UpsertAssessmentRowsTx, s.physical.DeleteAssessmentRowsTx)
}

func (s *Store) rebuildIncidentAssessmentsTxCore(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	source assessmentprojection.SourceReader,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("assessment projection source is required")
	}
	if err := s.physical.DeleteAssessmentIncidentTx(ctx, tx, incidentID); err != nil {
		return err
	}
	var afterRecordID *uuid.UUID
	for {
		page, err := source.ListProjectionInputsTx(
			ctx,
			tx,
			incidentID,
			afterRecordID,
			500,
		)
		if err != nil {
			return err
		}
		for _, input := range page.Inputs {
			if err := input.Validate(); err != nil {
				return err
			}
		}
		if err := s.physical.UpsertAssessmentRowsTx(ctx, tx, page.Inputs); err != nil {
			return err
		}
		if page.NextRecordID == nil {
			break
		}
		afterRecordID = page.NextRecordID
	}
	return nil
}
