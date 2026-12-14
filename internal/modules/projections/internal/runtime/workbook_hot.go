package runtime

import (
	"context"
	"errors"

	artifactprojection "github.com/JochiRaider/cartulary/internal/modules/artifacts/workbookprojection"
	evidenceprojection "github.com/JochiRaider/cartulary/internal/modules/evidence/projectioncontract"
	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *Store) refreshArtifactRowsTx(
	ctx context.Context,
	tx pgx.Tx,
	recordIDs []uuid.UUID,
	source artifactprojection.SourceReader,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("artifact projection source is required")
	}
	return refreshRowsTx(ctx, tx, recordIDs, source.LoadProjectionInputsTx,
		func(input artifactprojection.ProjectionInput) uuid.UUID { return input.Envelope().RecordID() },
		s.physical.UpsertArtifactRowsTx, s.physical.DeleteArtifactRowsTx)
}

func (s *Store) rebuildIncidentArtifactsTxCore(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	source artifactprojection.SourceReader,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("artifact projection source is required")
	}
	if err := s.physical.DeleteArtifactIncidentTx(ctx, tx, incidentID); err != nil {
		return err
	}
	var afterRecordID *uuid.UUID
	for {
		page, err := source.ListProjectionInputsTx(ctx, tx, incidentID, afterRecordID, 500)
		if err != nil {
			return err
		}
		if err := s.physical.UpsertArtifactRowsTx(ctx, tx, page.Inputs()); err != nil {
			return err
		}
		nextRecordID := page.NextRecordID()
		if nextRecordID == nil {
			return nil
		}
		afterRecordID = nextRecordID
	}
}

func (s *Store) refreshEvidenceRowsTx(
	ctx context.Context,
	tx pgx.Tx,
	recordIDs []uuid.UUID,
	source evidenceprojection.SourceReader,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("evidence projection source is required")
	}
	return refreshRowsTx(ctx, tx, recordIDs, source.LoadProjectionInputsTx,
		func(input evidenceprojection.ProjectionInput) uuid.UUID { return input.RecordID },
		s.physical.UpsertEvidenceRowsTx, s.physical.DeleteEvidenceRowsTx)
}

func (s *Store) rebuildIncidentEvidenceTxCore(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	source evidenceprojection.SourceReader,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("evidence projection source is required")
	}
	if err := s.physical.DeleteEvidenceIncidentTx(ctx, tx, incidentID); err != nil {
		return err
	}
	var afterRecordID *uuid.UUID
	for {
		page, err := source.ListProjectionInputsTx(ctx, tx, incidentID, afterRecordID, 500)
		if err != nil {
			return err
		}
		if err := s.physical.UpsertEvidenceRowsTx(ctx, tx, page.Inputs); err != nil {
			return err
		}
		if page.NextRecordID == nil {
			return nil
		}
		afterRecordID = page.NextRecordID
	}
}

func (s *Store) refreshPartyRowsTx(
	ctx context.Context,
	tx pgx.Tx,
	recordIDs []uuid.UUID,
	source partyprojection.SourceReader,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("party projection source is required")
	}
	return refreshRowsTx(ctx, tx, recordIDs, source.LoadProjectionInputsTx,
		func(input partyprojection.ProjectionInput) uuid.UUID { return input.RecordID },
		s.physical.UpsertPartyRowsTx, s.physical.DeletePartyRowsTx)
}

func (s *Store) rebuildIncidentPartiesTxCore(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	source partyprojection.SourceReader,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("party projection source is required")
	}
	if err := s.physical.DeletePartyIncidentTx(ctx, tx, incidentID); err != nil {
		return err
	}
	var afterRecordID *uuid.UUID
	for {
		page, err := source.ListProjectionInputsTx(ctx, tx, incidentID, afterRecordID, 500)
		if err != nil {
			return err
		}
		if err := s.physical.UpsertPartyRowsTx(ctx, tx, page.Inputs); err != nil {
			return err
		}
		if page.NextRecordID == nil {
			return nil
		}
		afterRecordID = page.NextRecordID
	}
}
