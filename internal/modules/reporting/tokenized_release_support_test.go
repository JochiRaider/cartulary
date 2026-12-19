package reporting_test

import (
	"database/sql"
	"net/http"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// seedTokenizableParty creates a Party in the incident through its public
// view. A snapshot taken afterwards holds a tokenizable subject, so a
// tokenized release of it stores a token manifest and a reveal map; without
// one the release has nothing to tokenize and stores neither.
func seedTokenizableParty(t testing.TB, base string, login authcookietest.AuthCookies, incidentID, txn string) {
	t.Helper()
	response := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, base+"/api/v1/incidents/"+incidentID+"/views/cartulary.view.parties.v1/rows", map[string]any{
		"client_txn_id": txn, "party.display_name": "External recipient", "party.party_kind": "organization",
		"party.organization_name": "Example", "party.primary_email": "recipient@example.test",
	}, httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
	httptestx.RequireSuccessEnvelope(t, response, http.StatusCreated)
}

// requireTokenizedReleaseEvidence fails unless the release stores exactly one
// reveal map and one token manifest file.
func requireTokenizedReleaseEvidence(t testing.TB, db *sql.DB, releaseID string) {
	t.Helper()
	var revealMaps, tokenManifests int
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM reporting_release_reveal_maps WHERE release_id=$1),(SELECT count(*) FROM reporting_render_bundle_files WHERE release_id=$1 AND role='token_manifest')`, releaseID).Scan(&revealMaps, &tokenManifests); err != nil {
		t.Fatal(err)
	}
	if revealMaps != 1 || tokenManifests != 1 {
		t.Fatalf("tokenized release %s stores %d reveal maps and %d token manifest files, want one of each; seed a tokenizable subject before its snapshot", releaseID, revealMaps, tokenManifests)
	}
}
