package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	sqlc "github.com/JochiRaider/cartulary/internal/gen/sql"
	workbookstartup "github.com/JochiRaider/cartulary/internal/modules/workbook/startup"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type Repository struct {
	db dbport.DB
}

func NewRepository(db dbport.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetDefaultPreferences(
	ctx context.Context,
	incidentID uuid.UUID,
) (workbookstartup.DefaultPreferencesRecord, error) {
	row, err := sqlc.New(r.db).GetDefaultWorkbookPreferences(ctx, pgUUID(incidentID))
	if errors.Is(err, pgx.ErrNoRows) {
		return workbookstartup.DefaultPreferencesRecord{}, workbookstartup.ErrPreferenceObjectMissing
	}
	if err != nil {
		return workbookstartup.DefaultPreferencesRecord{}, err
	}
	return defaultRecordFromSQL(row)
}

func (r *Repository) PutDefaultPreferences(
	ctx context.Context,
	incidentID uuid.UUID,
	actorUserID uuid.UUID,
	defaultSheetRef []byte,
	now time.Time,
) (workbookstartup.DefaultPreferencesRecord, error) {
	row, err := sqlc.New(r.db).PutDefaultWorkbookPreferences(ctx, sqlc.PutDefaultWorkbookPreferencesParams{
		IncidentID:      pgUUID(incidentID),
		DefaultSheetRef: sheetRefParam(defaultSheetRef),
		ChangedAt:       pgTimestamptz(now),
		ActorUserID:     pgUUID(actorUserID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return workbookstartup.DefaultPreferencesRecord{}, workbookstartup.ErrPreferenceObjectMissing
	}
	if err != nil {
		return workbookstartup.DefaultPreferencesRecord{}, err
	}
	return defaultRecordFromSQL(row)
}

func (r *Repository) GetUserPreferences(
	ctx context.Context,
	incidentID uuid.UUID,
	userID uuid.UUID,
) (workbookstartup.UserPreferencesRecord, error) {
	row, err := sqlc.New(r.db).GetUserWorkbookPreferences(ctx, sqlc.GetUserWorkbookPreferencesParams{
		IncidentID: pgUUID(incidentID),
		UserID:     pgUUID(userID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return workbookstartup.UserPreferencesRecord{}, workbookstartup.ErrPreferenceObjectMissing
	}
	if err != nil {
		return workbookstartup.UserPreferencesRecord{}, err
	}
	return userRecordFromSQL(row)
}

func (r *Repository) PutUserPreferences(
	ctx context.Context,
	incidentID uuid.UUID,
	userID uuid.UUID,
	homeSheetRef []byte,
	now time.Time,
) (workbookstartup.UserPreferencesRecord, error) {
	row, err := sqlc.New(r.db).PutUserWorkbookPreferences(ctx, sqlc.PutUserWorkbookPreferencesParams{
		IncidentID:   pgUUID(incidentID),
		UserID:       pgUUID(userID),
		HomeSheetRef: sheetRefParam(homeSheetRef),
		ChangedAt:    pgTimestamptz(now),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return workbookstartup.UserPreferencesRecord{}, workbookstartup.ErrPreferenceObjectMissing
	}
	if err != nil {
		return workbookstartup.UserPreferencesRecord{}, err
	}
	return userRecordFromSQL(row)
}

type Session struct {
	tx pgx.Tx
}

func NewSession(tx pgx.Tx) Session {
	return Session{tx: tx}
}

func (s Session) UserPreferenceRef(ctx context.Context, incidentID uuid.UUID, userID uuid.UUID) ([]byte, error) {
	ref, err := sqlc.New(s.tx).GetUserWorkbookPreferenceRefForUpdate(ctx, sqlc.GetUserWorkbookPreferenceRefForUpdateParams{
		IncidentID: pgUUID(incidentID),
		UserID:     pgUUID(userID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, workbookstartup.ErrPreferenceObjectMissing
	}
	if err != nil {
		return nil, fmt.Errorf("query startup user preference: %w", err)
	}
	return cloneBytes(ref), nil
}

func (s Session) DefaultPreferenceRef(ctx context.Context, incidentID uuid.UUID) ([]byte, error) {
	ref, err := sqlc.New(s.tx).GetDefaultWorkbookPreferenceRefForUpdate(ctx, pgUUID(incidentID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, workbookstartup.ErrPreferenceObjectMissing
	}
	if err != nil {
		return nil, fmt.Errorf("query startup default preference: %w", err)
	}
	return cloneBytes(ref), nil
}

func (s Session) ClearUserPreferenceIfCurrent(
	ctx context.Context,
	incidentID uuid.UUID,
	userID uuid.UUID,
	expected []byte,
	now time.Time,
) (bool, error) {
	rows, err := sqlc.New(s.tx).ClearUserWorkbookPreferenceRef(ctx, sqlc.ClearUserWorkbookPreferenceRefParams{
		IncidentID: pgUUID(incidentID),
		UserID:     pgUUID(userID),
		Column3:    expected,
		UpdatedAt:  pgTimestamptz(now),
	})
	if err != nil {
		return false, fmt.Errorf("clear startup home pointer: %w", err)
	}
	return rows == 1, nil
}

func (s Session) ClearDefaultPreferenceIfCurrent(
	ctx context.Context,
	incidentID uuid.UUID,
	actorUserID uuid.UUID,
	expected []byte,
	now time.Time,
) (bool, error) {
	rows, err := sqlc.New(s.tx).ClearDefaultWorkbookPreferenceRef(ctx, sqlc.ClearDefaultWorkbookPreferenceRefParams{
		IncidentID:      pgUUID(incidentID),
		Column2:         expected,
		UpdatedByUserID: pgUUID(actorUserID),
		UpdatedAt:       pgTimestamptz(now),
	})
	if err != nil {
		return false, fmt.Errorf("clear startup default pointer: %w", err)
	}
	return rows == 1, nil
}

func defaultRecordFromSQL(row sqlc.IncidentWorkbookPreference) (workbookstartup.DefaultPreferencesRecord, error) {
	incidentID, err := uuidFromPG(row.IncidentID)
	if err != nil {
		return workbookstartup.DefaultPreferencesRecord{}, err
	}
	return workbookstartup.DefaultPreferencesRecord{
		IncidentID:      incidentID,
		DefaultSheetRef: cloneBytes(row.DefaultSheetRef),
		CreatedAt:       row.CreatedAt.Time.UTC(),
		UpdatedAt:       row.UpdatedAt.Time.UTC(),
		UpdatedByUserID: optionalUUIDFromPG(row.UpdatedByUserID),
	}, nil
}

func userRecordFromSQL(row sqlc.UserWorkbookPreference) (workbookstartup.UserPreferencesRecord, error) {
	incidentID, err := uuidFromPG(row.IncidentID)
	if err != nil {
		return workbookstartup.UserPreferencesRecord{}, err
	}
	userID, err := uuidFromPG(row.UserID)
	if err != nil {
		return workbookstartup.UserPreferencesRecord{}, err
	}
	return workbookstartup.UserPreferencesRecord{
		IncidentID:   incidentID,
		UserID:       userID,
		HomeSheetRef: cloneBytes(row.HomeSheetRef),
		CreatedAt:    row.CreatedAt.Time.UTC(),
		UpdatedAt:    row.UpdatedAt.Time.UTC(),
	}, nil
}

func sheetRefParam(raw []byte) []byte {
	if len(raw) == 0 {
		return nil
	}
	return cloneBytes(raw)
}

func pgUUID(value uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: [16]byte(value), Valid: true}
}

func uuidFromPG(value pgtype.UUID) (uuid.UUID, error) {
	if !value.Valid {
		return uuid.Nil, errors.New("workbook startup preferences: UUID is null")
	}
	return uuid.UUID(value.Bytes), nil
}

func optionalUUIDFromPG(value pgtype.UUID) *uuid.UUID {
	if !value.Valid {
		return nil
	}
	parsed := uuid.UUID(value.Bytes)
	return &parsed
}

func pgTimestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value.UTC(), Valid: true}
}

func cloneBytes(raw []byte) []byte {
	if raw == nil {
		return nil
	}
	return append([]byte(nil), raw...)
}
