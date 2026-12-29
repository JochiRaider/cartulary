package storesupport

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/incidents"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/admissiontest"
	incidentstoretest "github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/storetest"
	workbookstartuppostgres "github.com/JochiRaider/cartulary/internal/modules/workbook/startup/postgres"
	workbookstoretest "github.com/JochiRaider/cartulary/internal/modules/workbook/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// SeedMembership composes owner fixtures for a usable application member.
func SeedMembership(t testing.TB, db dbport.DB, incidentID, userID uuid.UUID, role string, addedByUserID uuid.UUID) {
	t.Helper()
	incidentstoretest.SeedMembership(t, db, incidentID, userID, role, addedByUserID)
	workbookstoretest.SeedUserPreferences(t, db, incidentID, userID)
}

// SeedMembershipSQL composes owner fixtures for a usable application member.
func SeedMembershipSQL(t testing.TB, db *sql.DB, incidentID, userID uuid.UUID, role string, addedByUserID uuid.UUID) {
	t.Helper()
	incidentstoretest.SeedMembershipSQL(t, db, incidentID, userID, role, addedByUserID)
	workbookstoretest.SeedUserPreferencesSQL(t, db, incidentID, userID)
}

// SeedIncidentMembershipSQL composes owner fixtures for a usable incident
// with its first admin: Incidents' rows and both Workbook preference objects.
func SeedIncidentMembershipSQL(t testing.TB, db *sql.DB, userID string, tag string) string {
	t.Helper()
	incidentID := incidentstoretest.SeedIncidentMembershipSQL(t, db, userID, tag)
	incident, user := MustUUID(t, incidentID), MustUUID(t, userID)
	workbookstoretest.SeedIncidentPreferencesSQL(t, db, incident, user)
	workbookstoretest.SeedUserPreferencesSQL(t, db, incident, user)
	return incidentID
}

func CreateMembershipInStore(
	t testing.TB,
	pool dbport.DB,
	actor authn.UserRecord,
	incidentID uuid.UUID,
	targetUser authn.UserRecord,
	clientTxnID string,
	role string,
) incidents.MembershipCreateResult {
	t.Helper()
	request := admissiontest.MembershipCreate(t, admissiontest.MembershipCreateInput{
		ClientTxnID: clientTxnID,
		UserID:      &targetUser.ID,
		Role:        role,
	})

	store, err := incidents.NewApplication(incidents.ApplicationDependencies{
		Postgres:            pool,
		PreferenceBootstrap: workbookstartuppostgres.NewWriter(),
		Now:                 time.Now,
	})
	if err != nil {
		t.Fatalf("construct Incidents application: %v", err)
	}
	result, err := store.CreateMembership(
		context.Background(),
		actor,
		incidentID,
		request,
		"req-"+clientTxnID,
	)
	if err != nil {
		t.Fatalf("create membership in store: %v", err)
	}
	return result
}
