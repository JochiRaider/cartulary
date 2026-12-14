package runtime

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	entitycontract "github.com/JochiRaider/cartulary/internal/modules/entities/projectioncontract"
	indicatorprojection "github.com/JochiRaider/cartulary/internal/modules/indicators/workbookprojection"
)

func (s *Store) refreshHostRowsTx(
	ctx context.Context,
	tx pgx.Tx,
	recordIDs []uuid.UUID,
	source entitycontract.SourceReader,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("host projection source is required")
	}
	return refreshRowsTx(ctx, tx, recordIDs, source.LoadHostProjectionInputsTx,
		func(input entitycontract.HostProjectionInput) uuid.UUID { return input.RecordID },
		s.physical.UpsertHostRowsTx, s.physical.DeleteHostRowsTx)
}

func (s *Store) rebuildIncidentHostsTxCore(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	source entitycontract.SourceReader,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("host projection source is required")
	}
	if err := s.physical.DeleteHostIncidentTx(ctx, tx, incidentID); err != nil {
		return err
	}
	var afterRecordID *uuid.UUID
	for {
		page, err := source.ListHostProjectionInputsTx(ctx, tx, incidentID, afterRecordID, 500)
		if err != nil {
			return err
		}
		if err := s.physical.UpsertHostRowsTx(ctx, tx, page.Inputs); err != nil {
			return err
		}
		if page.NextRecordID == nil {
			return nil
		}
		afterRecordID = page.NextRecordID
	}
}

func (s *Store) refreshIdentityRowsTx(
	ctx context.Context,
	tx pgx.Tx,
	recordIDs []uuid.UUID,
	source entitycontract.SourceReader,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("identity projection source is required")
	}
	return refreshRowsTx(ctx, tx, recordIDs, source.LoadIdentityProjectionInputsTx,
		func(input entitycontract.IdentityProjectionInput) uuid.UUID { return input.RecordID },
		s.physical.UpsertIdentityRowsTx, s.physical.DeleteIdentityRowsTx)
}

func (s *Store) rebuildIncidentIdentitiesTxCore(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	source entitycontract.SourceReader,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("identity projection source is required")
	}
	if err := s.physical.DeleteIdentityIncidentTx(ctx, tx, incidentID); err != nil {
		return err
	}
	var afterRecordID *uuid.UUID
	for {
		page, err := source.ListIdentityProjectionInputsTx(ctx, tx, incidentID, afterRecordID, 500)
		if err != nil {
			return err
		}
		if err := s.physical.UpsertIdentityRowsTx(ctx, tx, page.Inputs); err != nil {
			return err
		}
		if page.NextRecordID == nil {
			return nil
		}
		afterRecordID = page.NextRecordID
	}
}

func (s *Store) refreshIndicatorRowsTx(
	ctx context.Context,
	tx pgx.Tx,
	recordIDs []uuid.UUID,
	source indicatorprojection.SourceReader,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("indicator projection source is required")
	}
	return refreshRowsTx(ctx, tx, recordIDs, source.LoadProjectionInputsTx,
		func(input indicatorprojection.ProjectionInput) uuid.UUID { return input.RecordID },
		s.physical.UpsertIndicatorRowsTx, s.physical.DeleteIndicatorRowsTx)
}

func (s *Store) rebuildIncidentIndicatorsTxCore(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	source indicatorprojection.SourceReader,
) error {
	if s == nil || s.physical == nil {
		return errors.New("projection storage is required")
	}
	if source == nil {
		return errors.New("indicator projection source is required")
	}
	if err := s.physical.DeleteIndicatorIncidentTx(ctx, tx, incidentID); err != nil {
		return err
	}
	var afterRecordID *uuid.UUID
	for {
		page, err := source.ListProjectionInputsTx(ctx, tx, incidentID, afterRecordID, 500)
		if err != nil {
			return err
		}
		if err := s.physical.UpsertIndicatorRowsTx(ctx, tx, page.Inputs); err != nil {
			return err
		}
		if page.NextRecordID == nil {
			return nil
		}
		afterRecordID = page.NextRecordID
	}
}
