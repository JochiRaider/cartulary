package storetest

import (
	"context"
	"database/sql"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

func SeedUserPreferences(t testing.TB, db dbport.DB, incidentID, userID uuid.UUID) {
	t.Helper()
	if _, err := db.Exec(context.Background(), seedUserPreferences, incidentID, userID); err != nil {
		t.Fatalf("seed user workbook preferences: %v", err)
	}
}

func SeedUserPreferencesSQL(t testing.TB, db *sql.DB, incidentID, userID uuid.UUID) {
	t.Helper()
	if _, err := db.ExecContext(context.Background(), seedUserPreferences, incidentID, userID); err != nil {
		t.Fatalf("seed user workbook preferences: %v", err)
	}
}

// SeedIncidentPreferencesSQL writes the incident-wide preference object that
// incident creation makes in the product (Core 01 REQ-01-150).
func SeedIncidentPreferencesSQL(t testing.TB, db *sql.DB, incidentID, actorID uuid.UUID) {
	t.Helper()
	if _, err := db.ExecContext(context.Background(), seedIncidentPreferences, incidentID, actorID); err != nil {
		t.Fatalf("seed incident workbook preferences: %v", err)
	}
}

const seedIncidentPreferences = `INSERT INTO incident_workbook_preferences (incident_id, default_sheet_ref, created_at, updated_at, updated_by_user_id) VALUES ($1, NULL, now(), now(), $2) ON CONFLICT (incident_id) DO NOTHING`

const seedUserPreferences = `INSERT INTO user_workbook_preferences (incident_id, user_id, home_sheet_ref, created_at, updated_at) VALUES ($1, $2, NULL, now(), now()) ON CONFLICT (incident_id, user_id) DO NOTHING`
