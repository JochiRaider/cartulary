package parties_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// TestPartyActiveKeyClaimSchema_Integration holds the current schema's claim
// objects: the claim table, its routines and triggers exist, a Party row gets
// its claims whichever writer inserts it, and neither purpose role may write
// the table, while only the recovery role may truncate it.
func TestPartyActiveKeyClaimSchema_Integration(t *testing.T) {
	db := pgtest.Start(t).OpenIsolatedDatabaseT(t, "parties-claim-schema", postgres.PurposeMigration)
	requirePartyClaimObjects(t, db)
	incidentID, actorID := seedPartyClaimIncident(t, db, "IR-PARTY-CLAIM-SCHEMA")
	recordID := seedPartyClaimRow(t, db, incidentID, actorID, "Claim Owner", "Owner@Example.Test", "EXT-Claim")
	requirePartyClaimOwner(t, db, incidentID, "primary_email", "owner@example.test", recordID)
	requirePartyClaimOwner(t, db, incidentID, "external_ref", "EXT-Claim", recordID)
	if !partyClaimsValid(t, db) {
		t.Fatal("Party claim set is invalid after a source insert")
	}
	requirePartyClaimPrivileges(t, db)
}

// TestPartyClaimRebuildRestoresMissingClaims_Integration holds the recovery
// path: validation reports a claim the table lost, and the rebuild restores
// it for the same owner.
func TestPartyClaimRebuildRestoresMissingClaims_Integration(t *testing.T) {
	database := pgtest.Start(t).PrepareIsolatedDatabaseT(t, "parties-claim-rebuild")
	migrationDB := openPartyClaimPurpose(t, database.DSN, postgres.PurposeMigration)
	recoveryDB := openPartyClaimPurpose(t, database.DSN, postgres.PurposeRecovery)
	incidentID, actorID := seedPartyClaimIncident(t, migrationDB, "IR-PARTY-CLAIM-REBUILD")
	recordID := seedPartyClaimRow(t, migrationDB, incidentID, actorID, "Rebuilt Owner", "Rebuilt@Example.Test", "EXT-REBUILD")

	if _, err := migrationDB.ExecContext(context.Background(), `DELETE FROM party_active_key_claims WHERE party_record_id = $1`, recordID); err != nil {
		t.Fatalf("remove derived Party claims through the migration role: %v", err)
	}
	if partyClaimsValid(t, recoveryDB) {
		t.Fatal("Party claim validation accepted missing claims")
	}
	var rebuilt int64
	if err := recoveryDB.QueryRowContext(context.Background(), `SELECT parties_rebuild_active_key_claims_v1()`).Scan(&rebuilt); err != nil {
		t.Fatalf("rebuild Party claims: %v", err)
	}
	if rebuilt < 2 || !partyClaimsValid(t, recoveryDB) {
		t.Fatalf("Party claim rebuild = %d with an invalid resulting set", rebuilt)
	}
	requirePartyClaimOwner(t, migrationDB, incidentID, "primary_email", "rebuilt@example.test", recordID)
	requirePartyClaimOwner(t, migrationDB, incidentID, "external_ref", "EXT-REBUILD", recordID)
}

// TestPartyConcurrentCreatesConverge_Integration holds create reuse under a
// race: two creates whose emails normalize alike converge on one Party, one
// as created and one as reused, and that Party owns the claim.
func TestPartyConcurrentCreatesConverge_Integration(t *testing.T) {
	server := startPartyClaimServer(t, "parties-concurrent-create", "IR-PARTY-CONCURRENT")
	// The requests are built here: a worker goroutine must not call a helper
	// that can end the test, so it only sends and reports what it got.
	type sent struct {
		response *http.Response
		err      error
	}
	start := make(chan struct{})
	results := make(chan sent, 2)
	for index, email := range []string{"Concurrent@Example.Test", " concurrent@example.test "} {
		request := server.createRequest(t, map[string]any{
			"client_txn_id":       "txn-party-concurrent-" + string(rune('a'+index)),
			"party.display_name":  "Concurrent Party",
			"party.party_kind":    "person",
			"party.primary_email": email,
		})
		go func() {
			<-start
			response, err := http.DefaultClient.Do(request)
			results <- sent{response: response, err: err}
		}()
	}
	close(start)
	var statuses []int
	var recordIDs []uuid.UUID
	for range 2 {
		result := <-results
		if result.err != nil {
			t.Fatalf("concurrent Party create: %v", result.err)
		}
		response := result.response
		if response.StatusCode != http.StatusCreated && response.StatusCode != http.StatusOK {
			t.Fatalf("concurrent Party create status = %d, want 200 or 201", response.StatusCode)
		}
		statuses = append(statuses, response.StatusCode)
		data := httptestx.RequireSuccessData(t, response, response.StatusCode)
		recordIDs = append(recordIDs, storesupport.MustUUID(t, data["row"].(map[string]any)["record_id"].(string)))
	}
	slices.Sort(statuses)
	if !slices.Equal(statuses, []int{http.StatusOK, http.StatusCreated}) || recordIDs[0] != recordIDs[1] {
		t.Fatalf("concurrent Party create did not converge: statuses=%v ids=%v", statuses, recordIDs)
	}
	requirePartyClaimOwner(t, server.harness.DB, server.incidentID, "primary_email", "concurrent@example.test", recordIDs[0])
}

// TestPartyMatchConflictConcealsClaimValues_Integration holds the public
// cross-key conflict: it names the conflicting fields and nothing else, so
// neither the claimed values nor the claim storage reach the client.
func TestPartyMatchConflictConcealsClaimValues_Integration(t *testing.T) {
	server := startPartyClaimServer(t, "parties-match-conflict", "IR-PARTY-MATCH-CONFLICT")
	for _, body := range []map[string]any{
		{
			"client_txn_id": "txn-party-cross-email", "party.display_name": "Email Owner",
			"party.party_kind": "organization", "party.primary_email": "cross@example.test",
		},
		{
			"client_txn_id": "txn-party-cross-reference", "party.display_name": "Reference Owner",
			"party.party_kind": "organization", "party.external_ref": "CROSS-REF",
		},
	} {
		httptestx.RequireSuccessData(t, server.create(t, body), http.StatusCreated)
	}
	conflictBody := httptestx.RequireErrorEnvelope(t, server.create(t, map[string]any{
		"client_txn_id": "txn-party-cross-conflict", "party.display_name": "Cross Candidate",
		"party.party_kind": "organization", "party.primary_email": "cross@example.test",
		"party.external_ref": "CROSS-REF",
	}), http.StatusConflict, "party_match_conflict")
	conflictDetails := conflictBody["error"].(map[string]any)["details"].(map[string]any)
	if conflictDetails["reason_code"] != "cross_key_exact_match" {
		t.Fatalf("Party cross-key reason = %#v", conflictDetails)
	}
	fields, ok := conflictDetails["conflicting_field_keys"].([]any)
	if !ok || len(fields) != 2 || fields[0] != "party.external_ref" || fields[1] != "party.primary_email" {
		t.Fatalf("Party cross-key fields = %#v", conflictDetails["conflicting_field_keys"])
	}
	encodedConflict, err := json.Marshal(conflictBody)
	if err != nil {
		t.Fatalf("encode Party conflict body: %v", err)
	}
	for _, forbidden := range []string{"cross@example.test", "CROSS-REF", "party_active_key_claims", "constraint"} {
		if strings.Contains(string(encodedConflict), forbidden) {
			t.Fatalf("Party conflict exposed forbidden value %q: %s", forbidden, encodedConflict)
		}
	}
}

// partyClaimServer is an application with a bootstrap administrator and one
// incident, for the claim behavior a client sees.
type partyClaimServer struct {
	harness    *appsupport.ServerHarness
	login      authcookietest.AuthCookies
	incidentID uuid.UUID
	createURL  string
}

func startPartyClaimServer(t *testing.T, prefix, incidentKey string) partyClaimServer {
	t.Helper()
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: prefix, TestRouteMode: appserver.TestRouteModeDisabled})
	login, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-" + prefix + "-incident",
		"incident_key":  incidentKey,
		"title":         "Party claims " + incidentKey,
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
	return partyClaimServer{
		harness:    harness,
		login:      login,
		incidentID: incidentID,
		createURL:  harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID.String() + "/views/" + parties.ViewSchemaID + "/rows",
	}
}

func (s partyClaimServer) create(t testing.TB, body map[string]any) *http.Response {
	t.Helper()
	return httptestx.Do(t, http.DefaultClient, s.createRequest(t, body))
}

// createRequest builds the authenticated create request without sending it.
func (s partyClaimServer) createRequest(t testing.TB, body map[string]any) *http.Request {
	t.Helper()
	request := httptestx.NewJSONRequest(t, http.MethodPost, s.createURL, body)
	httptestx.WithCookies(s.login.Session, s.login.CSRF)(request)
	httptestx.WithHeader(authn.CSRFHeaderName, s.login.CSRF.Value)(request)
	return request
}

func openPartyClaimPurpose(t testing.TB, dsn string, purpose postgres.Purpose) *sql.DB {
	t.Helper()
	db, err := pgtest.OpenPurposeDatabase(t.Context(), dsn, purpose)
	if err != nil {
		t.Fatalf("open Party claim probe for purpose %d: %v", purpose, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// seedPartyClaimIncident inserts an incident directly, attributed to an
// actor that cannot log in, so the claim triggers see a writer other than
// Parties.
func seedPartyClaimIncident(t testing.TB, db *sql.DB, incidentKey string) (uuid.UUID, uuid.UUID) {
	t.Helper()
	actorID := uuid.New()
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO users (id, email, display_name, password_hash, is_active)
VALUES ($1, $2, 'Party Claim Actor', 'party-claim-fixture-no-login', false)
`, actorID, strings.ToLower(incidentKey)+"@example.test"); err != nil {
		t.Fatalf("seed Party claim actor: %v", err)
	}
	incidentID := uuid.New()
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO incidents (
    id, incident_key, incident_key_canonical, title, status,
    created_by_user_id, updated_by_user_id
) VALUES ($1, $2, lower($2), $3, 'active', $4, $4)
`, incidentID, incidentKey, "Party claim "+incidentKey, actorID); err != nil {
		t.Fatalf("seed Party claim incident: %v", err)
	}
	return incidentID, actorID
}

func seedPartyClaimRow(t testing.TB, db *sql.DB, incidentID, actorID uuid.UUID, displayName, email, externalRef string) uuid.UUID {
	t.Helper()
	recordID := uuid.New()
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO records (
    record_id, incident_id, record_type, created_by_user_id, updated_by_user_id
) VALUES ($1, $2, 'party', $3, $3)
`, recordID, incidentID, actorID); err != nil {
		t.Fatalf("seed Party claim envelope: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO parties (
    record_id, incident_id, display_name, party_kind, primary_email, external_ref
) VALUES ($1, $2, $3, 'organization', $4, $5)
`, recordID, incidentID, displayName, email, externalRef); err != nil {
		t.Fatalf("seed Party claim source: %v", err)
	}
	return recordID
}

func requirePartyClaimObjects(t testing.TB, db *sql.DB) {
	t.Helper()
	for _, object := range []struct {
		kind  string
		name  string
		query string
	}{
		{"table", "party_active_key_claims", `SELECT to_regclass('public.' || $1) IS NOT NULL`},
		{"routine", "parties_normalize_active_key_v1(text,text)", `SELECT to_regprocedure('public.' || $1) IS NOT NULL`},
		{"routine", "parties_rebuild_active_key_claims_v1()", `SELECT to_regprocedure('public.' || $1) IS NOT NULL`},
		{"trigger", "parties_sync_active_key_claims", `SELECT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = $1 AND NOT tgisinternal)`},
		{"trigger", "records_sync_party_active_key_claims", `SELECT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = $1 AND NOT tgisinternal)`},
	} {
		var exists bool
		if err := db.QueryRowContext(context.Background(), object.query, object.name).Scan(&exists); err != nil {
			t.Fatalf("inspect %s %s: %v", object.kind, object.name, err)
		}
		if !exists {
			t.Fatalf("%s %s is missing", object.kind, object.name)
		}
	}
}

func requirePartyClaimOwner(t testing.TB, db *sql.DB, incidentID uuid.UUID, keyKind, normalizedValue string, recordID uuid.UUID) {
	t.Helper()
	var ownerID uuid.UUID
	if err := db.QueryRowContext(context.Background(), `
SELECT party_record_id
  FROM party_active_key_claims
 WHERE incident_id = $1 AND key_kind = $2 AND normalized_value = $3
`, incidentID, keyKind, normalizedValue).Scan(&ownerID); err != nil {
		t.Fatalf("load Party claim %s: %v", keyKind, err)
	}
	if ownerID != recordID {
		t.Fatalf("Party claim %s owner = %s, want %s", keyKind, ownerID, recordID)
	}
}

func partyClaimsValid(t testing.TB, db *sql.DB) bool {
	t.Helper()
	var valid bool
	if err := db.QueryRowContext(context.Background(), `SELECT parties_active_key_claims_are_valid_v1()`).Scan(&valid); err != nil {
		t.Fatalf("validate Party claims: %v", err)
	}
	return valid
}

func requirePartyClaimPrivileges(t testing.TB, db *sql.DB) {
	t.Helper()
	for _, role := range []string{"cartulary_runtime", "cartulary_recovery"} {
		var canSelect, canWrite, canTruncate bool
		if err := db.QueryRowContext(context.Background(), `
SELECT has_table_privilege($1, 'party_active_key_claims', 'SELECT'),
       has_table_privilege($1, 'party_active_key_claims', 'INSERT')
        OR has_table_privilege($1, 'party_active_key_claims', 'UPDATE')
        OR has_table_privilege($1, 'party_active_key_claims', 'DELETE'),
       has_table_privilege($1, 'party_active_key_claims', 'TRUNCATE')
`, role).Scan(&canSelect, &canWrite, &canTruncate); err != nil {
			t.Fatalf("inspect %s Party claim privileges: %v", role, err)
		}
		wantTruncate := role == "cartulary_recovery"
		if !canSelect || canWrite || canTruncate != wantTruncate {
			t.Fatalf("%s Party claim privileges: select=%t write=%t truncate=%t", role, canSelect, canWrite, canTruncate)
		}
	}
}
