package auth_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/performancefixture"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// TestPerformanceFixtureAnalystMatchesProductionUserCreate_Integration is the
// adapter evidence for the Auth performance fixture: an analyst it creates is
// stored, audited and receipted exactly as `POST /api/v1/users` stores the
// same input, signs in the same way, and is refused wherever the route refuses
// the input.
func TestPerformanceFixtureAnalystMatchesProductionUserCreate_Integration(t *testing.T) {
	ctx := context.Background()
	harness := startServerHarness(t, appsupport.StartRuntime(t), "authentication-performance-fixture", false)
	server, db := harness.Server, harness.DB

	const adminEmail, adminPassword = "fixture-admin@example.test", "FixtureAdminPass123!"
	adminID := seedLocalUserFlags(t, db, adminEmail, "Fixture Admin", adminPassword, false, true, true)
	admin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, adminEmail, adminPassword, nil)
	actor, err := authn.NewStore(harness.Pool).GetUserByID(ctx, uuid.MustParse(adminID))
	if err != nil {
		t.Fatalf("load fixture actor: %v", err)
	}
	application, err := performancefixture.NewProductionApplication(harness.Pool, actor)
	if err != nil {
		t.Fatalf("compose fixture adapter: %v", err)
	}
	createThroughRoute := func(clientTxnID, email, displayName, password string) *http.Response {
		return httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users", map[string]any{
			"client_txn_id":       clientTxnID,
			"auth_kind":           "local",
			"email":               email,
			"display_name":        displayName,
			"initial_password":    password,
			"mfa_required":        false,
			"is_deployment_admin": false,
		}, httptestx.WithCookies(admin.Session, admin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, admin.CSRF.Value))
	}

	const password = "AnalystPass123!"
	const displayName = "  Performance Analyst 01  "
	routeResponse := createThroughRoute("txn-performance-fixture-parity", "  route-analyst@example.test  ", displayName, password)
	routeUserID := httptestx.RequireSuccessEnvelope(t, routeResponse, http.StatusCreated)["data"].(map[string]any)["user_id"].(string)
	account, err := application.CreateFixtureAnalyst(ctx, performancefixture.CreateFixtureAnalystRequest{
		Email:           "  fixture-analyst@example.test  ",
		DisplayName:     displayName,
		InitialPassword: password,
	})
	if err != nil {
		t.Fatalf("fixture analyst: %v", err)
	}

	routeState := createdUserState(t, db, routeUserID, "route-analyst@example.test")
	fixtureState := createdUserState(t, db, account.UserID, "fixture-analyst@example.test")
	if !reflect.DeepEqual(fixtureState, routeState) {
		fixtureJSON, _ := json.MarshalIndent(fixtureState, "", "  ")
		routeJSON, _ := json.MarshalIndent(routeState, "", "  ")
		t.Fatalf("fixture analyst differs from the route-created user:\nfixture %s\nroute %s", fixtureJSON, routeJSON)
	}
	// The fixture's receipt is keyed by the analyst, so creating the same analyst
	// again conflicts on that receipt and leaves the first one as it was.
	if _, err := application.CreateFixtureAnalyst(ctx, performancefixture.CreateFixtureAnalystRequest{
		Email:           "fixture-analyst@example.test",
		DisplayName:     displayName,
		InitialPassword: password,
	}); !errors.Is(err, authn.ErrClientTxnConflict) {
		t.Fatalf("repeated fixture analyst = %v, want the receipt conflict", err)
	}
	if repeated := createdUserState(t, db, account.UserID, "fixture-analyst@example.test"); !reflect.DeepEqual(repeated, fixtureState) {
		t.Fatal("a refused repeat changed the fixture analyst")
	}
	flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "route-analyst@example.test", password, nil)
	flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "fixture-analyst@example.test", password, nil)

	for _, tc := range []struct {
		name, clientTxnID, email, displayName, password, field, reason string
	}{
		{"email without a domain", "txn-performance-fixture-email-without-domain", "analyst-without-domain", "Rejected Analyst", password, "email", "invalid_email"},
		{"blank display name", "txn-performance-fixture-blank-display-name", "blank-name-%s@example.test", " \t ", password, "display_name", "invalid_display_name"},
		{"short password", "txn-performance-fixture-short-password", "short-password-%s@example.test", "Rejected Analyst", "Short1!", "initial_password", "invalid_password"},
		{"control character in password", "txn-performance-fixture-control-character-password", "control-password-%s@example.test", "Rejected Analyst", "AnalystPass\x07123!", "initial_password", "invalid_password"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			routeEmail, fixtureEmail := emailFor(tc.email, "route"), emailFor(tc.email, "fixture")
			rejected := createThroughRoute(tc.clientTxnID, routeEmail, tc.displayName, tc.password)
			details := httptestx.RequireErrorEnvelope(t, rejected, http.StatusBadRequest, "invalid_mutation_payload")["error"].(map[string]any)["details"].(map[string]any)
			if details["field"] != tc.field || details["reason_code"] != tc.reason {
				t.Fatalf("route refusal = %v/%v, want %s/%s", details["field"], details["reason_code"], tc.field, tc.reason)
			}
			if _, err := application.CreateFixtureAnalyst(ctx, performancefixture.CreateFixtureAnalystRequest{
				Email:           fixtureEmail,
				DisplayName:     tc.displayName,
				InitialPassword: tc.password,
			}); err == nil {
				t.Fatal("fixture adapter admitted an input the route refuses")
			}
			if count := queryCount(t, db, `SELECT COUNT(*) FROM users WHERE email IN ($1, $2)`, routeEmail, fixtureEmail); count != 0 {
				t.Fatalf("a refused creation stored %d users", count)
			}
		})
	}
}

// emailFor gives each path its own address when the case's email is valid;
// an invalid email is the refusal under test and is shared.
func emailFor(pattern, path string) string {
	return strings.Replace(pattern, "%s", path, 1)
}

// createdUserState reads the user row, its creation receipt and its audit rows
// with identities, receipt keys and times replaced by stable markers. The
// password hash is salted; signing in compares the credential instead.
func createdUserState(t *testing.T, db *sql.DB, userID, email string) any {
	t.Helper()
	var raw []byte
	if err := db.QueryRowContext(context.Background(), `SELECT jsonb_build_object(
  'user', (SELECT to_jsonb(u) - 'password_hash' FROM users u WHERE u.id = $1::uuid),
  'receipts', (SELECT coalesce(jsonb_agg(to_jsonb(r) ORDER BY r.route_key), '[]') FROM route_idempotency r WHERE r.target_user_id = $1::uuid),
  'audit_events', (SELECT coalesce(jsonb_agg(to_jsonb(a) ORDER BY a.event_kind), '[]') FROM deployment_admin_audit_events a WHERE a.target_user_id = $1::uuid),
  'audit_projections', (SELECT coalesce(jsonb_agg(to_jsonb(p) ORDER BY p.action_code), '[]') FROM administrative_audit_projections p WHERE p.target_kind = 'user' AND p.target_id = $1::uuid::text)
)`, userID).Scan(&raw); err != nil {
		t.Fatalf("read created user state: %v", err)
	}
	var state any
	if err := json.Unmarshal(raw, &state); err != nil {
		t.Fatal(err)
	}
	return normalizeCreatedUserState(state, userID, email)
}

func normalizeCreatedUserState(value any, userID, email string) any {
	switch typed := value.(type) {
	case map[string]any:
		normalized := map[string]any{}
		for key, member := range typed {
			switch key {
			case "id", "audit_event_id", "client_txn_id", "request_id", "request_hash":
				continue
			case "created_at", "updated_at", "occurred_at", "password_changed_at", "last_login_at", "totp_enrolled_at":
				normalized[key] = member != nil
			default:
				normalized[key] = normalizeCreatedUserState(member, userID, email)
			}
		}
		return normalized
	case []any:
		normalized := make([]any, len(typed))
		for index, member := range typed {
			normalized[index] = normalizeCreatedUserState(member, userID, email)
		}
		return normalized
	case string:
		switch typed {
		case userID:
			return "<user>"
		case email:
			return "<email>"
		}
	}
	return value
}
