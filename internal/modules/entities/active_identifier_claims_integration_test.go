package entities_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode"

	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"

	contractentities "github.com/JochiRaider/cartulary/internal/gen/contractentities"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	viewtest "github.com/JochiRaider/cartulary/internal/platform/viewschema/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

const entityIdentifierCorpusPath = "contracts/entities/identifier-normalization-corpus.v1.json"

type entityIdentifierNormalizationCorpus struct {
	SchemaID     string                              `json:"schema_id"`
	NormalizerID string                              `json:"normalizer_id"`
	Cases        []entityIdentifierNormalizationCase `json:"cases"`
}

type entityIdentifierNormalizationCase struct {
	CaseID          string  `json:"case_id"`
	IdentifierType  string  `json:"identifier_type"`
	RawValue        string  `json:"raw_value"`
	Admitted        bool    `json:"admitted"`
	NormalizedValue *string `json:"normalized_value"`
}

func TestEntityIdentifierNormalizationAndClaimsBaseline_Integration(t *testing.T) {

	db := pgtest.Start(t).MigrationDatabaseT(t).SQL()
	fixture := seedSourceIntegrityFixture(t, db)
	assertEntityActiveIdentifierClaimObjects(t, db, true)
	assertLegacyEntityExactMatchIndexes(t, db, false)
	assertEntityActiveIdentifierClaimPrivileges(t, db)
	assertEntityIdentifierNormalizationParity(t, db)
	assertEntityIdentifierScalarCasingParity(t, db)
	if !entityIdentifierClaimsValid(t, db) {
		t.Fatal("fresh source claims failed exact-set validation")
	}
	if _, err := db.ExecContext(t.Context(), `UPDATE identities SET sid = 'ß' WHERE record_id = $1`, fixture.identityID); err != nil {
		t.Fatal(err)
	}
	requireEntityIdentifierClaim(t, db, fixture.incidentID, "identity", "sid", "ẞ", fixture.identityID)
	if _, err := db.ExecContext(t.Context(), `UPDATE hosts SET hostname = 'Ⓐ' WHERE record_id = $1`, fixture.hostID); err != nil {
		t.Fatal(err)
	}
	requireEntityIdentifierClaim(t, db, fixture.incidentID, "host", "hostname", "ⓐ", fixture.hostID)

	// Claims refresh only when a claim input changes. A refresh deletes and
	// reinserts a record's claims, so their xmin values show whether one ran.
	hostClaims := entityIdentifierClaimVersions(t, db, fixture.hostID)
	if _, err := db.ExecContext(t.Context(), `UPDATE hosts SET display_name = 'Source host renamed' WHERE record_id = $1`, fixture.hostID); err != nil {
		t.Fatal(err)
	}
	if got := entityIdentifierClaimVersions(t, db, fixture.hostID); got != hostClaims {
		t.Fatalf("host claims after a display-name update = %s, want unchanged %s", got, hostClaims)
	}
	identityClaims := entityIdentifierClaimVersions(t, db, fixture.identityID)
	if _, err := db.ExecContext(t.Context(), `UPDATE identities SET email = upper(email::text) WHERE record_id = $1`, fixture.identityID); err != nil {
		t.Fatal(err)
	}
	if got := entityIdentifierClaimVersions(t, db, fixture.identityID); got == identityClaims {
		t.Fatalf("identity claims after a case-only email change = %s, want a refresh", got)
	}
	if !entityIdentifierClaimsValid(t, db) {
		t.Fatal("source claims failed exact-set validation after input and non-input updates")
	}
}

// entityIdentifierClaimVersions lists a record's active identifier claims
// with the xmin of each row, so a refresh that rewrites them shows.
func entityIdentifierClaimVersions(t testing.TB, db *sql.DB, recordID uuid.UUID) string {
	t.Helper()
	var versions sql.NullString
	if err := db.QueryRowContext(context.Background(), `
SELECT string_agg(identifier_type || '=' || normalized_value || '@' || xmin::text, ',' ORDER BY identifier_type, normalized_value)
  FROM entity_active_identifier_claims
 WHERE record_id = $1
`, recordID).Scan(&versions); err != nil {
		t.Fatalf("load entity identifier claim versions: %v", err)
	}
	if !versions.Valid {
		t.Fatalf("record %s holds no active identifier claims", recordID)
	}
	return versions.String
}

func TestEntityActiveIdentifierClaimsAndConcurrentMatching_Integration(t *testing.T) {
	ctx := context.Background()
	runtime := appsupport.StartRuntime(t)
	database := runtime.PrepareIsolatedDatabase(t, "entities-active-identifier-claims")
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "entities-active-identifier-claims", Database: database, TestRouteMode: appserver.TestRouteModeDisabled})
	adminLogin, adminUserID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-entities-active-claims-incident",
		"incident_key":  "IR-ENT-CLAIMS",
		"title":         "Entities active identifier claims",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))

	hostURL := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID.String() +
		"/views/" + viewtest.HostsViewSchemaID + "/rows"
	request := func(method, url string, payload map[string]any) *http.Request {
		t.Helper()
		req := httptestx.NewJSONRequest(t, method, url, payload)
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF)(req)
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value)(req)
		return req
	}
	createRequests := make([]*http.Request, 0, 2)
	for index, hostname := range []string{"\u2003Concurrent.Host\u2003", "concurrent.host"} {
		createRequests = append(createRequests, request(http.MethodPost, hostURL, map[string]any{
			"client_txn_id":     "txn-entities-concurrent-host-" + string(rune('a'+index)),
			"host.display_name": "Concurrent host", "host.hostname": hostname,
		}))
	}
	responses := sendConcurrentEntityClaimRequests(t, createRequests)

	statuses := make([]int, 0, 2)
	recordIDs := make([]uuid.UUID, 0, 2)
	for _, response := range responses {
		if response.StatusCode != http.StatusCreated && response.StatusCode != http.StatusOK {
			t.Fatalf("concurrent create status = %d, want 200 or 201", response.StatusCode)
		}
		statuses = append(statuses, response.StatusCode)
		data := httptestx.RequireSuccessData(t, response, response.StatusCode)
		recordIDs = append(recordIDs, storesupport.MustUUID(t, data["row"].(map[string]any)["record_id"].(string)))
	}
	slices.Sort(statuses)
	if !slices.Equal(statuses, []int{http.StatusOK, http.StatusCreated}) {
		t.Fatalf("concurrent create statuses = %#v, want one reuse and one create", statuses)
	}
	if recordIDs[0] != recordIDs[1] {
		t.Fatalf("concurrent exact matches created different records: %#v", recordIDs)
	}
	hostRecordID := recordIDs[0]
	requireEntityIdentifierClaim(t, harness.DB, incidentID, "host", "hostname", "concurrent.host", hostRecordID)
	if got := storesupport.QueryCount(t, harness.DB, `
SELECT count(*) FROM hosts WHERE incident_id = $1 AND lower(hostname) = 'concurrent.host'
`, incidentID); got != 1 {
		t.Fatalf("concurrent matching host count = %d, want 1", got)
	}

	left := createEntityClaimTestRow(t, hostURL, adminLogin, map[string]any{
		"client_txn_id":     "txn-entities-claims-opposing-left",
		"host.display_name": "Opposing left",
		"host.hostname":     "opposing-left.example",
	}, http.StatusCreated)
	right := createEntityClaimTestRow(t, hostURL, adminLogin, map[string]any{
		"client_txn_id":     "txn-entities-claims-opposing-right",
		"host.display_name": "Opposing right",
		"host.hostname":     "opposing-right.example",
	}, http.StatusCreated)
	leftID := storesupport.MustUUID(t, left["row"].(map[string]any)["record_id"].(string))
	rightID := storesupport.MustUUID(t, right["row"].(map[string]any)["record_id"].(string))
	patchRequests := make([]*http.Request, 0, 2)
	for index, patch := range []struct {
		recordID uuid.UUID
		value    string
	}{
		{recordID: leftID, value: "opposing-right.example"},
		{recordID: rightID, value: "opposing-left.example"},
	} {
		patchRequests = append(patchRequests, request(http.MethodPatch, harness.Server.HTTP.URL+"/api/v1/records/"+patch.recordID.String(), map[string]any{
			"view_schema_id": viewtest.HostsViewSchemaID, "base_row_version": 1,
			"client_txn_id": "txn-entities-claims-opposing-patch-" + string(rune('a'+index)),
			"changes":       []map[string]any{{"field_key": "host.hostname", "value": patch.value}},
		}))
	}
	for _, response := range sendConcurrentEntityClaimRequests(t, patchRequests) {
		httptestx.RequireErrorEnvelope(t, response, http.StatusConflict, "entity_match_conflict")
	}
	requireEntityIdentifierClaim(t, harness.DB, incidentID, "host", "hostname", "opposing-left.example", leftID)
	requireEntityIdentifierClaim(t, harness.DB, incidentID, "host", "hostname", "opposing-right.example", rightID)

	identityURL := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID.String() +
		"/views/" + viewtest.IdentitiesViewSchemaID + "/rows"
	identityA := createEntityClaimTestRow(t, identityURL, adminLogin, map[string]any{
		"client_txn_id":             "txn-entities-claims-identity-a",
		"identity.display_name":     "Identity A",
		"identity.email":            "identity-a@example.test",
		"identity.sam_account_name": "CORP\\IDENTITY-A",
	}, http.StatusCreated)
	identityB := createEntityClaimTestRow(t, identityURL, adminLogin, map[string]any{
		"client_txn_id":             "txn-entities-claims-identity-b",
		"identity.display_name":     "Identity B",
		"identity.email":            "identity-b@example.test",
		"identity.sam_account_name": "CORP\\IDENTITY-B",
	}, http.StatusCreated)
	identityAID := storesupport.MustUUID(t, identityA["row"].(map[string]any)["record_id"].(string))
	identityBID := storesupport.MustUUID(t, identityB["row"].(map[string]any)["record_id"].(string))

	sameRecord := createEntityClaimTestRow(t, identityURL, adminLogin, map[string]any{
		"client_txn_id":             "txn-entities-claims-identity-same-record",
		"identity.display_name":     "Identity A",
		"identity.email":            "IDENTITY-A@EXAMPLE.TEST",
		"identity.sam_account_name": "corp\\identity-a",
	}, http.StatusOK)
	if got := storesupport.MustUUID(t, sameRecord["row"].(map[string]any)["record_id"].(string)); got != identityAID {
		t.Fatalf("multi-class same-record match = %s, want %s", got, identityAID)
	}

	crossRecordResponse := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		identityURL,
		map[string]any{
			"client_txn_id":             "txn-entities-claims-identity-cross-record",
			"identity.display_name":     "Ambiguous identity",
			"identity.email":            "identity-a@example.test",
			"identity.sam_account_name": "CORP\\IDENTITY-B",
		},
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	conflictBody := httptestx.RequireErrorEnvelope(t, crossRecordResponse, http.StatusConflict, "entity_match_conflict")
	details := conflictBody["error"].(map[string]any)["details"].(map[string]any)
	if details["reason_code"] != "merge_required" || details["identifier_class"] != "email" {
		t.Fatalf("cross-record match conflict details = %#v", details)
	}
	if got := storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM identities WHERE incident_id = $1`, incidentID); got != 2 {
		t.Fatalf("cross-record conflict identity count = %d, want 2", got)
	}
	requireEntityIdentifierClaim(t, harness.DB, incidentID, "identity", "email", "identity-a@example.test", identityAID)
	requireEntityIdentifierClaim(t, harness.DB, incidentID, "identity", "sam_account_name", "corp\\identity-b", identityBID)

	for _, test := range []struct{ entityType, identifierType, raw, equivalent string }{
		{"host", "hostname", "Ⓐ", "ⓐ"},
		{"host", "hostname", "ΟΣ", "οσ"},
		{"identity", "sid", "ß", "ẞ"},
		{"identity", "sid", "ᾀ", "ᾈ"},
	} {
		url := hostURL
		if test.entityType == "identity" {
			url = identityURL
		}
		first := createEntityClaimTestRow(t, url, adminLogin, map[string]any{
			"client_txn_id":                             "txn-unicode-first-" + test.raw,
			test.entityType + ".display_name":           "Unicode claim owner",
			test.entityType + "." + test.identifierType: test.raw,
		}, http.StatusCreated)
		firstRow := first["row"].(map[string]any)
		id := storesupport.MustUUID(t, firstRow["record_id"].(string))
		revisionCount := storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM record_revisions WHERE record_id = $1`, id)
		reused := createEntityClaimTestRow(t, url, adminLogin, map[string]any{
			"client_txn_id":                             "txn-unicode-reuse-" + test.raw,
			test.entityType + ".display_name":           "Unicode claim owner",
			test.entityType + "." + test.identifierType: test.equivalent,
		}, http.StatusOK)
		// The create response carries the input clock's nanoseconds; a subsequent
		// database read has PostgreSQL microsecond precision. Compare that one
		// timestamp at storage precision and retain all other row/history checks.
		cells := firstRow["cells"].(map[string]any)
		editedAt := cells[test.entityType+".edited_at"].(map[string]any)
		createdAt, err := time.Parse(time.RFC3339Nano, editedAt["value"].(string))
		if err != nil {
			t.Fatal(err)
		}
		editedAt["value"] = createdAt.Truncate(time.Microsecond).Format(time.RFC3339Nano)
		beforeJSON, _ := json.Marshal(firstRow)
		afterJSON, _ := json.Marshal(reused["row"])
		if string(beforeJSON) != string(afterJSON) || storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM record_revisions WHERE record_id = $1`, id) != revisionCount {
			t.Fatalf("Unicode %s %q reuse changed the existing record or history", test.identifierType, test.raw)
		}
		normalized, ok := fieldnorm.NormalizeIdentifier(test.identifierType, test.raw)
		if !ok {
			t.Fatal("owner Unicode fixture was rejected")
		}
		requireEntityIdentifierClaim(t, harness.DB, incidentID, test.entityType, test.identifierType, normalized, id)
	}

	migrationDB, err := pgtest.OpenPurposeDatabase(t.Context(), database.DSN, postgres.PurposeMigration)
	if err != nil {
		t.Fatalf("open migration-purpose claim probe: %v", err)
	}
	t.Cleanup(func() { _ = migrationDB.Close() })
	recoveryDB, err := pgtest.OpenPurposeDatabase(t.Context(), database.DSN, postgres.PurposeRecovery)
	if err != nil {
		t.Fatalf("open recovery-purpose claim probe: %v", err)
	}
	t.Cleanup(func() { _ = recoveryDB.Close() })
	runtimeRoleDB, err := pgtest.OpenPurposeDatabase(t.Context(), database.DSN, postgres.PurposeRuntime)
	if err != nil {
		t.Fatalf("open runtime-purpose claim probe: %v", err)
	}
	t.Cleanup(func() { _ = runtimeRoleDB.Close() })

	transitionEntityClaimLifecycle(t, migrationDB, hostRecordID, adminUserID, true)
	requireNoEntityIdentifierClaims(t, harness.DB, hostRecordID)
	transitionEntityClaimLifecycle(t, migrationDB, hostRecordID, adminUserID, false)
	requireEntityIdentifierClaim(t, harness.DB, incidentID, "host", "hostname", "concurrent.host", hostRecordID)

	targetHost := createEntityClaimTestRow(t, hostURL, adminLogin, map[string]any{
		"client_txn_id":     "txn-entities-claims-merge-target",
		"host.display_name": "Merge target host",
		"host.hostname":     "merge-target.example",
	}, http.StatusCreated)
	targetHostID := storesupport.MustUUID(t, targetHost["row"].(map[string]any)["record_id"].(string))
	setEntityClaimMergeState(t, migrationDB, hostRecordID, targetHostID, adminUserID, true)
	requireNoEntityIdentifierClaims(t, harness.DB, hostRecordID)
	setEntityClaimMergeState(t, migrationDB, hostRecordID, targetHostID, adminUserID, false)
	requireEntityIdentifierClaim(t, harness.DB, incidentID, "host", "hostname", "concurrent.host", hostRecordID)

	var runtimeCanWrite bool
	if err := runtimeRoleDB.QueryRowContext(ctx, `
SELECT has_table_privilege(current_user, 'entity_active_identifier_claims', 'INSERT')
    OR has_table_privilege(current_user, 'entity_active_identifier_claims', 'UPDATE')
    OR has_table_privilege(current_user, 'entity_active_identifier_claims', 'DELETE')
`).Scan(&runtimeCanWrite); err != nil {
		t.Fatalf("inspect runtime claim privileges: %v", err)
	}
	if runtimeCanWrite {
		t.Fatal("runtime role has direct claim DML")
	}
	if _, err := migrationDB.ExecContext(ctx, `DELETE FROM entity_active_identifier_claims WHERE record_id = $1`, hostRecordID); err != nil {
		t.Fatalf("corrupt derived entity claim through migration role: %v", err)
	}
	if entityIdentifierClaimsValid(t, recoveryDB) {
		t.Fatal("claim validation accepted missing derived state")
	}
	var rebuilt int64
	if err := recoveryDB.QueryRowContext(ctx, `SELECT entities_rebuild_active_identifier_claims_v1()`).Scan(&rebuilt); err != nil {
		t.Fatalf("rebuild entity identifier claims: %v", err)
	}
	if rebuilt < 1 || !entityIdentifierClaimsValid(t, recoveryDB) {
		t.Fatalf("rebuild result = %d with invalid claim set", rebuilt)
	}
	requireEntityIdentifierClaim(t, harness.DB, incidentID, "host", "hostname", "concurrent.host", hostRecordID)
	assertEntityClaimLookupUsesPrimaryKey(t, harness.DB, incidentID)
}

func assertEntityIdentifierNormalizationParity(t *testing.T, db *sql.DB) {
	t.Helper()
	artifact, ok := contractentities.Index[entityIdentifierCorpusPath]
	if !ok {
		t.Fatalf("generated Entities normalizer corpus %s is unavailable", entityIdentifierCorpusPath)
	}
	var corpus entityIdentifierNormalizationCorpus
	if err := json.Unmarshal([]byte(artifact.JSON), &corpus); err != nil {
		t.Fatalf("decode generated Entities normalizer corpus: %v", err)
	}
	if corpus.SchemaID != "cartulary.entities_identifier_normalization_corpus.v1" ||
		corpus.NormalizerID != "entities.identifier_normalization.v1" {
		t.Fatalf("unexpected Entities normalizer corpus identity: %#v", corpus)
	}
	for _, test := range corpus.Cases {
		t.Run(test.CaseID, func(t *testing.T) {
			goValue, goAdmitted := fieldnorm.NormalizeIdentifier(test.IdentifierType, test.RawValue)
			var sqlValue sql.NullString
			if err := db.QueryRowContext(context.Background(), `
SELECT entities_normalize_identifier_v1($1, $2)
`, test.IdentifierType, test.RawValue).Scan(&sqlValue); err != nil {
				t.Fatalf("normalize identifier through SQL projection: %v", err)
			}
			if goAdmitted != test.Admitted || sqlValue.Valid != test.Admitted {
				t.Fatalf("admission parity: Go=%t SQL=%t corpus=%t", goAdmitted, sqlValue.Valid, test.Admitted)
			}
			if !test.Admitted {
				return
			}
			if test.NormalizedValue == nil || goValue != *test.NormalizedValue || sqlValue.String != *test.NormalizedValue {
				t.Fatalf("normalization parity: Go=%q SQL=%q corpus=%v", goValue, sqlValue.String, test.NormalizedValue)
			}
		})
	}
}

// Enumerate simple case-bearing scalars, including uncased expansion inputs.
// SQL is the existing stored-state boundary; parity must not depend on a small
// happy-path corpus masking another runtime Unicode difference.
func assertEntityIdentifierScalarCasingParity(t *testing.T, db *sql.DB) {
	t.Helper()
	var databaseUnicode string
	if err := db.QueryRowContext(context.Background(), `SELECT unicode_version()`).Scan(&databaseUnicode); err != nil {
		t.Fatalf("read database Unicode version: %v", err)
	}
	t.Logf("normalization Unicode versions: Go=%s NFC=%s PostgreSQL=%s", unicode.Version, norm.Version, databaseUnicode)
	decompositions := make([]string, 0, 14000)
	decompositions = append(decompositions, "A"+strings.Repeat("\u0301", 31))
	values := make([]string, 0, 4000)
	for value := rune(1); value <= unicode.MaxRune; value++ {
		if value >= 0xD800 && value <= 0xDFFF {
			continue
		}
		if decomposed := norm.NFD.String(string(value)); decomposed != string(value) {
			decompositions = append(decompositions, decomposed)
		}
		if unicode.IsMark(value) {
			decompositions = append(decompositions, "A\u0315"+string(value))
		}
		if unicode.IsUpper(value) || unicode.IsLower(value) || unicode.IsTitle(value) ||
			unicode.ToUpper(value) != value || unicode.ToLower(value) != value {
			values = append(values, string(value))
		}
	}
	for _, class := range []string{"hostname", "sid"} {
		rows, err := db.QueryContext(context.Background(), `
SELECT candidate, entities_normalize_identifier_v1($1, candidate)
  FROM unnest($2::text[]) AS candidate`, class, values)
		if err != nil {
			t.Fatalf("query scalar casing parity: %v", err)
		}
		mismatches := 0
		for rows.Next() {
			var raw, sqlValue string
			if err := rows.Scan(&raw, &sqlValue); err != nil {
				t.Fatalf("scan scalar casing: %v", err)
			}
			goValue, ok := fieldnorm.NormalizeIdentifier(class, raw)
			if !ok || sqlValue != goValue {
				mismatches++
				if mismatches <= 30 {
					t.Errorf("scalar casing %s raw=%U Go=%q SQL=%q", class, []rune(raw), goValue, sqlValue)
				}
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("read scalar casing: %v", err)
		}
		_ = rows.Close()
		if mismatches > 0 {
			t.Errorf("scalar casing %s: %d mismatches", class, mismatches)
		}
	}
	nfcRows, err := db.QueryContext(context.Background(), `SELECT candidate, entities_normalize_identifier_v1('hostname', candidate) FROM unnest($1::text[]) AS candidate`, decompositions)
	if err != nil {
		t.Fatalf("query canonical decomposition parity: %v", err)
	}
	for nfcRows.Next() {
		var raw string
		var sqlValue sql.NullString
		if err := nfcRows.Scan(&raw, &sqlValue); err != nil {
			t.Fatal(err)
		}
		if goValue, ok := fieldnorm.NormalizeIdentifier("hostname", raw); ok != sqlValue.Valid || goValue != sqlValue.String {
			t.Errorf("NFC parity raw=%U Go=%U SQL=%U admitted=%t/%t", []rune(raw), []rune(goValue), []rune(sqlValue.String), ok, sqlValue.Valid)
		}
	}
	if err := nfcRows.Err(); err != nil {
		t.Fatal(err)
	}
	_ = nfcRows.Close()
}

func assertEntityActiveIdentifierClaimObjects(t testing.TB, db *sql.DB, present bool) {
	t.Helper()
	ctx := context.Background()
	for _, object := range []struct {
		kind string
		name string
	}{
		{kind: "table", name: "entity_active_identifier_claims"},
		{kind: "routine", name: "entities_normalize_identifier_v1(text,text)"},
		{kind: "routine", name: "entities_rebuild_active_identifier_claims_v1()"},
		{kind: "trigger", name: "hosts_sync_active_identifier_claims_insert_delete"},
		{kind: "trigger", name: "hosts_sync_active_identifier_claims_update"},
		{kind: "trigger", name: "identities_sync_active_identifier_claims_insert_delete"},
		{kind: "trigger", name: "identities_sync_active_identifier_claims_update"},
		{kind: "trigger", name: "records_sync_entity_active_identifier_claims"},
	} {
		var exists bool
		var err error
		switch object.kind {
		case "table":
			err = db.QueryRowContext(ctx, `SELECT to_regclass('public.' || $1) IS NOT NULL`, object.name).Scan(&exists)
		case "routine":
			err = db.QueryRowContext(ctx, `SELECT to_regprocedure('public.' || $1) IS NOT NULL`, object.name).Scan(&exists)
		case "trigger":
			err = db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = $1 AND NOT tgisinternal)`, object.name).Scan(&exists)
		}
		if err != nil {
			t.Fatalf("inspect %s %s: %v", object.kind, object.name, err)
		}
		if exists != present {
			t.Fatalf("%s %s present = %t, want %t", object.kind, object.name, exists, present)
		}
	}
	if !present {
		return
	}
	var alwaysTriggerCount int
	if err := db.QueryRowContext(ctx, `
SELECT count(*)
  FROM pg_trigger
 WHERE tgname IN (
    'hosts_sync_active_identifier_claims_insert_delete',
    'hosts_sync_active_identifier_claims_update',
    'identities_sync_active_identifier_claims_insert_delete',
    'identities_sync_active_identifier_claims_update',
    'entity_preserved_identifiers_sync_active_claims',
    'records_sync_entity_active_identifier_claims'
 )
   AND tgenabled = 'A'
`).Scan(&alwaysTriggerCount); err != nil {
		t.Fatalf("inspect always-enabled entity claim triggers: %v", err)
	}
	if alwaysTriggerCount != 6 {
		t.Fatalf("always-enabled entity claim triggers = %d, want 6", alwaysTriggerCount)
	}
	// The update triggers carry the claim-input condition; the insert and
	// delete triggers fire on every row. The superseded triggers are gone.
	rows, err := db.QueryContext(ctx, `
SELECT tgname, tgqual IS NOT NULL
  FROM pg_trigger
 WHERE NOT tgisinternal
   AND tgname IN (
    'hosts_sync_active_identifier_claims',
    'identities_sync_active_identifier_claims',
    'hosts_sync_active_identifier_claims_insert_delete',
    'hosts_sync_active_identifier_claims_update',
    'identities_sync_active_identifier_claims_insert_delete',
    'identities_sync_active_identifier_claims_update'
 )
 ORDER BY tgname
`)
	if err != nil {
		t.Fatalf("inspect entity claim trigger conditions: %v", err)
	}
	defer rows.Close()
	conditioned := map[string]bool{}
	for rows.Next() {
		var name string
		var hasCondition bool
		if err := rows.Scan(&name, &hasCondition); err != nil {
			t.Fatal(err)
		}
		conditioned[name] = hasCondition
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		"hosts_sync_active_identifier_claims_insert_delete":      false,
		"hosts_sync_active_identifier_claims_update":             true,
		"identities_sync_active_identifier_claims_insert_delete": false,
		"identities_sync_active_identifier_claims_update":        true,
	}
	if !maps.Equal(conditioned, want) {
		t.Fatalf("entity claim trigger conditions = %v, want %v", conditioned, want)
	}
}

func assertLegacyEntityExactMatchIndexes(t testing.TB, db *sql.DB, present bool) {
	t.Helper()
	for _, name := range []string{
		"entity_preserved_identifiers_exact_lookup_idx",
		"hosts_incident_aad_device_id_idx",
		"hosts_incident_fqdn_idx",
		"hosts_incident_hostname_idx",
		"identities_incident_aad_object_id_idx",
		"identities_incident_email_idx",
		"identities_incident_sam_account_name_idx",
		"identities_incident_sid_idx",
		"identities_incident_upn_idx",
	} {
		var exists bool
		if err := db.QueryRowContext(
			context.Background(),
			`SELECT to_regclass('public.' || $1) IS NOT NULL`,
			name,
		).Scan(&exists); err != nil {
			t.Fatalf("inspect legacy exact-match index %s: %v", name, err)
		}
		if exists != present {
			t.Fatalf("legacy exact-match index %s present = %t, want %t", name, exists, present)
		}
	}
}

func assertEntityActiveIdentifierClaimPrivileges(t testing.TB, db *sql.DB) {
	t.Helper()
	ctx := context.Background()
	for _, role := range []string{"public", "cartulary_runtime", "cartulary_recovery"} {
		var canExecute bool
		if err := db.QueryRowContext(ctx, `SELECT has_function_privilege($1, 'public.entities_normalize_identifier_v1(text,text)', 'EXECUTE')`, role).Scan(&canExecute); err != nil {
			t.Fatalf("inspect %s private normalizer privilege: %v", role, err)
		}
		if canExecute {
			t.Fatalf("%s has direct EXECUTE on the private entity normalizer", role)
		}
	}
	var publicCanUseClaimType bool
	if err := db.QueryRowContext(ctx, `
SELECT has_type_privilege(
    'public',
    'public.entity_active_identifier_claims',
    'USAGE'
)
`).Scan(&publicCanUseClaimType); err != nil {
		t.Fatalf("inspect PUBLIC active claim row-type privilege: %v", err)
	}
	if publicCanUseClaimType {
		t.Fatal("PUBLIC has USAGE on active claim row type")
	}
	for _, role := range []string{"cartulary_runtime", "cartulary_recovery"} {
		var canSelect, canWrite, canTruncate bool
		if err := db.QueryRowContext(ctx, `
SELECT has_table_privilege($1, 'entity_active_identifier_claims', 'SELECT'),
       has_table_privilege($1, 'entity_active_identifier_claims', 'INSERT')
        OR has_table_privilege($1, 'entity_active_identifier_claims', 'UPDATE')
        OR has_table_privilege($1, 'entity_active_identifier_claims', 'DELETE'),
       has_table_privilege($1, 'entity_active_identifier_claims', 'TRUNCATE')
`, role).Scan(&canSelect, &canWrite, &canTruncate); err != nil {
			t.Fatalf("inspect %s claim table privileges: %v", role, err)
		}
		wantTruncate := role == "cartulary_recovery"
		if !canSelect || canWrite || canTruncate != wantTruncate {
			t.Fatalf("%s claim privileges: select=%t write=%t truncate=%t", role, canSelect, canWrite, canTruncate)
		}
	}
	for _, signature := range []string{
		"public.entities_rebuild_active_identifier_claims_v1()",
		"public.entities_active_identifier_claims_are_valid_v1()",
	} {
		var recoveryCanExecute, publicCanExecute bool
		if err := db.QueryRowContext(ctx, `
SELECT has_function_privilege('cartulary_recovery', $1, 'EXECUTE'),
       has_function_privilege('public', $1, 'EXECUTE')
`, signature).Scan(&recoveryCanExecute, &publicCanExecute); err != nil {
			t.Fatalf("inspect claim recovery routine privileges: %v", err)
		}
		if !recoveryCanExecute || publicCanExecute {
			t.Fatalf("claim recovery routine %s: recovery=%t public=%t", signature, recoveryCanExecute, publicCanExecute)
		}
	}
	for _, signature := range []string{
		"public.entities_release_active_identifier_claims_v2(uuid[])",
		"public.entities_refresh_active_identifier_claims_v2(uuid[])",
		"public.entities_refresh_active_identifier_claims_v1(uuid)",
	} {
		var runtimeCanExecute, publicCanExecute bool
		if err := db.QueryRowContext(ctx, `
SELECT has_function_privilege('cartulary_runtime', $1, 'EXECUTE'),
       has_function_privilege('public', $1, 'EXECUTE')
`, signature).Scan(&runtimeCanExecute, &publicCanExecute); err != nil {
			t.Fatalf("inspect claim handoff routine privileges: %v", err)
		}
		if !runtimeCanExecute || publicCanExecute {
			t.Fatalf("claim handoff routine %s: runtime=%t public=%t", signature, runtimeCanExecute, publicCanExecute)
		}
	}
}

func createEntityClaimTestRow(t testing.TB, url string, login authcookietest.AuthCookies, body map[string]any, wantStatus int) map[string]any {
	t.Helper()
	response := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		url,
		body,
		httptestx.WithCookies(login.Session, login.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
	)
	return httptestx.RequireSuccessData(t, response, wantStatus)
}

func transitionEntityClaimLifecycle(t testing.TB, db *sql.DB, recordID uuid.UUID, actorID uuid.UUID, deleted bool) {
	t.Helper()
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin entity claim lifecycle transition: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if deleted {
		if _, err := tx.ExecContext(ctx, `
UPDATE records
   SET deleted_at = now(), deleted_by_user_id = $2,
       updated_at = now(), updated_by_user_id = $2,
       row_version = row_version + 1
 WHERE record_id = $1
`, recordID, actorID); err != nil {
			t.Fatalf("delete entity Records envelope: %v", err)
		}
	} else if _, err := tx.ExecContext(ctx, `
UPDATE records
   SET deleted_at = NULL, deleted_by_user_id = NULL,
       updated_at = now(), updated_by_user_id = $2,
       row_version = row_version + 1
 WHERE record_id = $1
`, recordID, actorID); err != nil {
		t.Fatalf("restore entity Records envelope: %v", err)
	}
	if _, err := tx.ExecContext(ctx, `
UPDATE hosts h
   SET row_version = r.row_version,
       updated_at = r.updated_at,
       updated_by_user_id = r.updated_by_user_id
  FROM records r
 WHERE h.record_id = $1
   AND r.record_id = h.record_id
`, recordID); err != nil {
		t.Fatalf("synchronize host lifecycle mirror: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit entity claim lifecycle transition: %v", err)
	}
}

func setEntityClaimMergeState(t testing.TB, db *sql.DB, recordID uuid.UUID, targetID uuid.UUID, actorID uuid.UUID, merged bool) {
	t.Helper()
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin entity claim merge transition: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
UPDATE records
   SET updated_at = now(), updated_by_user_id = $2,
       row_version = row_version + 1
 WHERE record_id = $1
`, recordID, actorID); err != nil {
		t.Fatalf("advance merge source envelope: %v", err)
	}
	state := "stub"
	var mergedInto any
	if merged {
		state = "merged"
		mergedInto = targetID
	}
	if _, err := tx.ExecContext(ctx, `
UPDATE hosts h
   SET host_state = $2,
       merged_into_record_id = $3,
       row_version = r.row_version,
       updated_at = r.updated_at,
       updated_by_user_id = r.updated_by_user_id
  FROM records r
 WHERE h.record_id = $1
   AND r.record_id = h.record_id
`, recordID, state, mergedInto); err != nil {
		t.Fatalf("update host merge state: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit entity claim merge transition: %v", err)
	}
}

func requireEntityIdentifierClaim(t testing.TB, db *sql.DB, incidentID uuid.UUID, entityType string, identifierType string, normalizedValue string, recordID uuid.UUID) {
	t.Helper()
	var claimedRecordID uuid.UUID
	if err := db.QueryRowContext(context.Background(), `
SELECT record_id
  FROM entity_active_identifier_claims
 WHERE incident_id = $1
   AND entity_type = $2
   AND identifier_type = $3
   AND normalized_value = $4
`, incidentID, entityType, identifierType, normalizedValue).Scan(&claimedRecordID); err != nil {
		t.Fatalf("load active entity identifier claim: %v", err)
	}
	if claimedRecordID != recordID {
		t.Fatalf("active entity identifier claim = %s, want %s", claimedRecordID, recordID)
	}
}

func requireNoEntityIdentifierClaims(t testing.TB, db *sql.DB, recordID uuid.UUID) {
	t.Helper()
	var count int
	if err := db.QueryRowContext(context.Background(), `
SELECT count(*) FROM entity_active_identifier_claims WHERE record_id = $1
`, recordID).Scan(&count); err != nil {
		t.Fatalf("count active entity identifier claims: %v", err)
	}
	if count != 0 {
		t.Fatalf("active entity identifier claims = %d, want 0", count)
	}
}

func entityIdentifierClaimsValid(t testing.TB, db *sql.DB) bool {
	t.Helper()
	var valid bool
	if err := db.QueryRowContext(context.Background(), `
SELECT entities_active_identifier_claims_are_valid_v1()
`).Scan(&valid); err != nil {
		t.Fatalf("validate active entity identifier claims: %v", err)
	}
	return valid
}

func assertEntityClaimLookupUsesPrimaryKey(t testing.TB, db *sql.DB, incidentID uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin entity claim plan probe: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `SET LOCAL enable_seqscan = off`); err != nil {
		t.Fatalf("disable sequential scan for claim plan probe: %v", err)
	}
	rows, err := tx.QueryContext(ctx, `
EXPLAIN (COSTS OFF)
SELECT record_id
  FROM entity_active_identifier_claims
 WHERE incident_id = $1
   AND entity_type = 'host'
   AND identifier_type = 'hostname'
   AND normalized_value = 'concurrent.host'
`, incidentID)
	if err != nil {
		t.Fatalf("explain entity claim lookup: %v", err)
	}
	defer rows.Close()
	planLines := make([]string, 0)
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatalf("scan entity claim lookup plan: %v", err)
		}
		planLines = append(planLines, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate entity claim lookup plan: %v", err)
	}
	if plan := strings.Join(planLines, "\n"); !strings.Contains(plan, "entity_active_identifier_claims_pkey") {
		t.Fatalf("entity claim lookup plan does not use the primary key:\n%s", plan)
	}
}

// Only the parent goroutine owns test assertions. Every request settles before
// a failure is reported; response cleanup also covers an early caller assertion.
func sendConcurrentEntityClaimRequests(t *testing.T, requests []*http.Request) []*http.Response {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	t.Cleanup(cancel)
	responses := make([]*http.Response, len(requests))
	errors := make([]error, len(requests))
	start := make(chan struct{})
	var workers sync.WaitGroup
	for index, request := range requests {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			responses[index], errors[index] = http.DefaultClient.Do(request.WithContext(ctx))
			if errors[index] != nil {
				cancel()
			}
		}()
	}
	close(start)
	workers.Wait()
	for _, response := range responses {
		if response != nil {
			t.Cleanup(func() { _ = response.Body.Close() })
		}
	}
	failed := false
	for index, err := range errors {
		if err != nil {
			t.Errorf("concurrent entity request %d: %v", index, err)
			failed = true
		}
	}
	if failed {
		t.FailNow()
	}
	return responses
}
