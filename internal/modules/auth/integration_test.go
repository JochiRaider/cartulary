package auth_test

import (
	"context"
	"database/sql"
	"encoding/base32"
	"encoding/json"

	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport/incidentwstest"

	"github.com/coder/websocket"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/JochiRaider/cartulary/internal/modules/auth"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/enterpriseauthtest"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/httpauth"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/auditassert"
	"github.com/JochiRaider/cartulary/internal/testutil/fixtures"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/securityassert"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

func TestLoginSessionLifecycle_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	assertConcurrentSessionLimit(t, runtime)
	assertLocalLoginAuthorityAtAdmission(t, runtime)

	t.Run("an address names one account under its ASCII case fold", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-address-comparison")
		defer db.Close()
		const password = "  address secret  "
		// These two addresses differ only in the case of a letter outside
		// ASCII, so they are two accounts.
		capital := seedLocalUser(t, db, "Änne@Example.test", "Capital", password, false)
		small := seedLocalUser(t, db, "änne@example.test", "Small", password, false)
		seedLocalUser(t, db, "Öle@example.test", "Alone", password, false)
		for username, want := range map[string]string{
			"  ÄNNE@EXAMPLE.TEST ": capital, "A\u0308nne@example.test": capital, "äNNE@Example.Test": small,
		} {
			login := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, username, password, nil)
			response := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(login.Session))
			if got := httptestx.RequireSuccessData(t, response, http.StatusOK)["user_id"]; got != want {
				t.Fatalf("%q signed in as %v, want %s", username, got, want)
			}
		}
		unknown := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/login", map[string]any{"username": "öle@example.test", "password": password})
		httptestx.RequireErrorEnvelope(t, unknown, http.StatusUnauthorized, "invalid_credentials")
	})

	t.Run("persists login inspection idle sliding and logout", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-i-1-01-lifecycle")
		defer db.Close()

		loginAt := time.Date(2026, time.April, 29, 17, 35, 4, 261991000, time.UTC)
		appserver.SetClockFixed(t, server, loginAt)

		userID := seedLocalUser(t, db, "analyst@example.test", "Analyst One", "  parol\u00e9 secret  ", false)
		invalidKind := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/login", map[string]any{
			"username": "analyst@example.test", "password": "  parol\u00e9 secret  ",
			"second_factor": map[string]any{"kind": "webauthn", "assertion": map[string]any{"code": "123456"}},
		})
		requireInvalidAuthField(t, invalidKind, "second_factor.kind")
		login := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "analyst@example.test", "  parol\u00e9 secret  ", nil)

		stored := querySessionRow(t, db, userID)
		if stored.revokedAt.Valid {
			t.Fatal("new login should create one active session")
		}
		if !stored.sessionExpiresAt.Equal(stored.idleExpiresAt) {
			t.Fatalf("expected initial session_expires_at to match idle_expires_at: session=%s idle=%s", stored.sessionExpiresAt, stored.idleExpiresAt)
		}

		sessionResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(login.Session))
		body := httptestx.RequireSuccessEnvelope(t, sessionResp, http.StatusOK)
		data := body["data"].(map[string]any)
		if got := data["user_id"]; got != userID {
			t.Fatalf("unexpected session user_id: got %v want %s", got, userID)
		}
		if got := data["provider_type"]; got != "local" {
			t.Fatalf("unexpected provider_type: got %v", got)
		}
		for _, key := range []string{"authenticated_at", "idle_expires_at", "absolute_expires_at", "session_expires_at"} {
			if got, ok := data[key].(string); !ok || got == "" {
				t.Fatalf("expected session resource to expose %s, got %#v", key, data[key])
			}
		}
		if memberships, ok := data["memberships"].([]any); !ok || memberships == nil {
			t.Fatalf("expected memberships[] to be present, got %T", data["memberships"])
		}

		unauthenticatedClockSet := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/test/clock/set", map[string]any{
			"offset_seconds": int64(7200),
		})
		httptestx.RequireErrorEnvelope(t, unauthenticatedClockSet, http.StatusForbidden, "test_route_forbidden")
		stillValidResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(login.Session))
		httptestx.RequireSuccessEnvelope(t, stillValidResp, http.StatusOK)

		afterInspect := querySessionByID(t, db, stored.sessionID)
		if !afterInspect.lastQualifyingActivityAt.Equal(stored.lastQualifyingActivityAt) {
			t.Fatalf("session inspection must not slide idle expiry: before=%s after=%s", stored.lastQualifyingActivityAt, afterInspect.lastQualifyingActivityAt)
		}

		// Qualifying product activity slides idle expiry (Core 04 REQ-04-010),
		// persisted at most once per write interval (REQ-04-011): a request
		// inside the interval leaves the stored timing and one after it slides.
		qualifyingRead := func() {
			t.Helper()
			resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/credential-state", nil, httptestx.WithCookies(login.Session))
			httptestx.RequireSuccessEnvelope(t, resp, http.StatusOK)
		}
		appserver.SetClockAfter(t, server, afterInspect.lastQualifyingActivityAt, httpauth.SessionSlideWriteInterval-time.Second)
		qualifyingRead()
		if withinInterval := querySessionByID(t, db, stored.sessionID); !withinInterval.lastQualifyingActivityAt.Equal(afterInspect.lastQualifyingActivityAt) || !withinInterval.idleExpiresAt.Equal(afterInspect.idleExpiresAt) {
			t.Fatalf("qualifying activity inside the write interval persisted a slide: last_qualifying %s -> %s, idle %s -> %s", afterInspect.lastQualifyingActivityAt, withinInterval.lastQualifyingActivityAt, afterInspect.idleExpiresAt, withinInterval.idleExpiresAt)
		}
		slideAt := appserver.SetClockAfter(t, server, afterInspect.lastQualifyingActivityAt, httpauth.SessionSlideWriteInterval+time.Second)
		qualifyingRead()
		afterSlide := querySessionByID(t, db, stored.sessionID)
		if !afterSlide.lastQualifyingActivityAt.Equal(slideAt) {
			t.Fatalf("qualifying activity after the write interval: last_qualifying_activity_at=%s want %s", afterSlide.lastQualifyingActivityAt, slideAt)
		}
		if !afterSlide.idleExpiresAt.After(afterInspect.idleExpiresAt) || afterSlide.sessionExpiresAt.After(afterSlide.absoluteExpiresAt) {
			t.Fatalf("expected idle expiry to slide within the absolute bound: idle %s -> %s, session=%s absolute=%s", afterInspect.idleExpiresAt, afterSlide.idleExpiresAt, afterSlide.sessionExpiresAt, afterSlide.absoluteExpiresAt)
		}

		requireCookieCSRFRejected(t, server, http.MethodPost, "/api/v1/auth/logout", nil, login.Session, login.CSRF)
		if querySessionByID(t, db, stored.sessionID).revokedAt.Valid {
			t.Fatal("CSRF rejection revoked the session")
		}
		logoutResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/logout", nil, httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
		httptestx.RequireSuccessEnvelope(t, logoutResp, http.StatusOK)

		afterLogout := querySessionByID(t, db, stored.sessionID)
		if !afterLogout.revokedAt.Valid {
			t.Fatal("logout must revoke the current session")
		}
		if afterLogout.revokeReasonCode.String != "session_revoked" {
			t.Fatalf("unexpected logout revoke_reason_code: got %q", afterLogout.revokeReasonCode.String)
		}
	})

	t.Run("idle expiry fails closed and records session_expired", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-i-1-01-expiry")
		defer db.Close()

		loginAt := time.Date(2026, time.April, 29, 18, 0, 0, 0, time.UTC)
		appserver.SetClockFixed(t, server, loginAt)

		userID := seedLocalUser(t, db, "idle-expiry@example.test", "Idle Expiry", "IdleExpiryPass1!", false)
		login := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "idle-expiry@example.test", "IdleExpiryPass1!", nil)
		sessionBeforeExpiry := querySessionRow(t, db, userID)

		appserver.SetClockAfter(t, server, sessionBeforeExpiry.idleExpiresAt, time.Second)

		expiredSession := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(login.Session))
		httptestx.RequireErrorEnvelope(t, expiredSession, http.StatusUnauthorized, "session_required")

		sessionAfterExpiry := querySessionByID(t, db, sessionBeforeExpiry.sessionID)
		if !sessionAfterExpiry.revokedAt.Valid {
			t.Fatal("expected expired session to be revoked on next authenticated request")
		}
		if sessionAfterExpiry.revokeReasonCode.String != "session_expired" {
			t.Fatalf("unexpected expiry revoke_reason_code: got %q", sessionAfterExpiry.revokeReasonCode.String)
		}
	})

	t.Run("sixth login revokes least recently used non-current session", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-i-1-01-concurrency")
		defer db.Close()

		userID := seedLocalUser(t, db, "analyst2@example.test", "Analyst Two", "ConcurrencyPass1!", false)
		loginBase := time.Date(2026, time.April, 29, 18, 30, 0, 0, time.UTC)

		var expectedVictimSessionID string
		for i := 0; i < 6; i++ {
			appserver.SetClockFixed(t, server, loginBase.Add(time.Duration(i)*time.Second))
			login := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "analyst2@example.test", "ConcurrencyPass1!", nil)
			if i == 0 {
				expectedVictimSessionID = queryLeastRecentlyUsedSessionRow(t, db, userID).sessionID
			}
			_ = login.Session
		}

		activeCount := queryCount(t, db, `SELECT COUNT(*) FROM user_sessions WHERE user_id = $1 AND revoked_at IS NULL`, userID)
		if activeCount != 5 {
			t.Fatalf("expected five active sessions after sixth login, got %d; sessions=%s", activeCount, flowtest.FormatUserSessions(t, db, userID))
		}

		expectedVictimSession := querySessionByID(t, db, expectedVictimSessionID)
		if !expectedVictimSession.revokedAt.Valid {
			t.Fatalf(
				"expected least-recently-used non-current session %s to be revoked; active_count=%d revoked_concurrency_session_ids=%s audit_events=%s sessions=%s",
				expectedVictimSessionID,
				activeCount,
				strings.Join(queryRevokedSessionIDsByReason(t, db, userID, authn.ConcurrencyLimitReasonCode), ","),
				formatAuditEventsByReason(t, db, userID, authn.ConcurrencyLimitReasonCode),
				flowtest.FormatUserSessions(t, db, userID),
			)
		}
		if expectedVictimSession.revokeReasonCode.String != authn.ConcurrencyLimitReasonCode {
			t.Fatalf("unexpected concurrency revoke_reason_code for session %s: got %q want %q; sessions=%s", expectedVictimSessionID, expectedVictimSession.revokeReasonCode.String, authn.ConcurrencyLimitReasonCode, flowtest.FormatUserSessions(t, db, userID))
		}

		auditCount := queryCount(t, db, `SELECT COUNT(*) FROM deployment_admin_audit_events WHERE target_user_id = $1 AND reason_code = $2`, userID, authn.ConcurrencyLimitReasonCode)
		if auditCount != 1 {
			t.Fatalf("expected one concurrency_limit audit event, got %d; audit_events=%s sessions=%s", auditCount, formatAuditEventsByReason(t, db, userID, authn.ConcurrencyLimitReasonCode), flowtest.FormatUserSessions(t, db, userID))
		}
	})
}

func TestSessionRevocationClosesAttachedSocket_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)

	t.Run("logout revokes attached session socket", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-i-1-02-session-revoked")
		defer db.Close()

		userID := seedLocalUser(t, db, "socket-owner@example.test", "Socket Owner", "SocketPass123!", false)
		incidentID := storesupport.SeedIncidentMembershipSQL(t, db, userID, "authentication-i-1-02-logout")
		login := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "socket-owner@example.test", "SocketPass123!", nil)
		socket := incidentwstest.ConnectAndHello(t, server.HTTP.URL, incidentID, incidentwstest.ConnectOptions{SessionToken: login.Session.Value})
		defer socket.Close(websocket.StatusNormalClosure, "integration_cleanup")

		logoutResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			server.HTTP.URL+"/api/v1/auth/logout",
			nil,
			httptestx.WithCookies(login.Session, login.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
		)
		httptestx.RequireSuccessEnvelope(t, logoutResp, http.StatusOK)
		incidentwstest.ExpectSessionRevoked(t, socket, "session_revoked")
	})

	t.Run("concurrency limit revokes attached least recently used session socket", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-i-1-02-concurrency-socket")
		defer db.Close()

		userID := seedLocalUser(t, db, "socket-concurrency@example.test", "Socket Concurrency", "SocketConcurrencyPass1!", false)
		incidentID := storesupport.SeedIncidentMembershipSQL(t, db, userID, "authentication-i-1-02-concurrency")
		loginBase := time.Date(2026, time.April, 29, 19, 0, 0, 0, time.UTC)
		appserver.SetClockFixed(t, server, loginBase)
		login := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "socket-concurrency@example.test", "SocketConcurrencyPass1!", nil)
		firstSessionID := queryLeastRecentlyUsedSessionRow(t, db, userID).sessionID
		if sessionCount := queryCount(t, db, `SELECT COUNT(*) FROM user_sessions WHERE user_id = $1`, userID); sessionCount != 1 {
			t.Fatalf("expected one session row after initial login, got %d; sessions=%s", sessionCount, flowtest.FormatUserSessions(t, db, userID))
		}
		socket := incidentwstest.ConnectAndHello(t, server.HTTP.URL, incidentID, incidentwstest.ConnectOptions{SessionToken: login.Session.Value})
		defer socket.Close(websocket.StatusNormalClosure, "integration_cleanup")

		for i := 0; i < 4; i++ {
			appserver.SetClockFixed(t, server, loginBase.Add(time.Duration(i+1)*time.Second))
			flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "socket-concurrency@example.test", "SocketConcurrencyPass1!", nil)
		}

		appserver.SetClockFixed(t, server, loginBase.Add(5*time.Second))
		activeLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "socket-concurrency@example.test", "SocketConcurrencyPass1!", nil)
		if activeCount := queryCount(t, db, `SELECT COUNT(*) FROM user_sessions WHERE user_id = $1 AND revoked_at IS NULL`, userID); activeCount != 5 {
			t.Fatalf("expected five active sessions after sixth login, got %d; sessions=%s", activeCount, flowtest.FormatUserSessions(t, db, userID))
		}
		if err := incidentwstest.AwaitSessionRevoked(socket, authn.ConcurrencyLimitReasonCode); err != nil {
			firstSession := querySessionByID(t, db, firstSessionID)
			t.Fatalf(
				"await session_revoked for first session %s: %v (revoked_at_valid=%t revoke_reason_code=%q sessions=%s)",
				firstSessionID,
				err,
				firstSession.revokedAt.Valid,
				firstSession.revokeReasonCode.String,
				flowtest.FormatUserSessions(t, db, userID),
			)
		}

		firstSession := querySessionByID(t, db, firstSessionID)
		if !firstSession.revokedAt.Valid {
			t.Fatal("expected least-recently-used attached session to be revoked")
		}
		if firstSession.revokeReasonCode.String != authn.ConcurrencyLimitReasonCode {
			t.Fatalf("unexpected concurrency revoke_reason_code: got %q", firstSession.revokeReasonCode.String)
		}

		revokedSession := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(login.Session))
		httptestx.RequireErrorEnvelope(t, revokedSession, http.StatusUnauthorized, "session_required")

		activeSession := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(activeLogin.Session))
		httptestx.RequireSuccessEnvelope(t, activeSession, http.StatusOK)
	})

	// Core 04 AC-159: an enterprise sign-in that exceeds the session cap evicts
	// the least recently used session, and its sockets receive
	// session_revoked with reason_code concurrency_limit.
	t.Run("enterprise sign-in concurrency limit revokes attached least recently used session socket", func(t *testing.T) {
		server, db := startEnterpriseServer(t, runtime, "authentication-i-1-02-enterprise-concurrency-socket")
		defer db.Close()

		userID := seedLocalUser(t, db, "socket-enterprise@example.test", "Socket Enterprise", "SocketEnterprisePass1!", false)
		incidentID := storesupport.SeedIncidentMembershipSQL(t, db, userID, "authentication-i-1-02-enterprise-concurrency")
		loginBase := time.Date(2026, time.April, 29, 19, 0, 0, 0, time.UTC)
		appserver.SetClockFixed(t, server, loginBase)
		login := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "socket-enterprise@example.test", "SocketEnterprisePass1!", nil)
		firstSessionID := queryLeastRecentlyUsedSessionRow(t, db, userID).sessionID
		socket := incidentwstest.ConnectAndHello(t, server.HTTP.URL, incidentID, incidentwstest.ConnectOptions{SessionToken: login.Session.Value})
		defer socket.Close(websocket.StatusNormalClosure, "integration_cleanup")
		for i := 0; i < 4; i++ {
			appserver.SetClockFixed(t, server, loginBase.Add(time.Duration(i+1)*time.Second))
			flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "socket-enterprise@example.test", "SocketEnterprisePass1!", nil)
		}

		appserver.SetClockFixed(t, server, loginBase.Add(5*time.Second))
		providerID := seedEnterpriseProvider(t, db, enterpriseProviderSeed{Key: "socket-eviction", Type: "oidc", Name: "Socket Eviction", Enabled: true, Interactive: true, Issuer: "https://idp.example.test", Audience: "cartulary-sp"})
		seedEnterpriseBinding(t, db, userID, providerID, "socket-eviction-subject", userID)
		begin := beginEnterpriseAuth(t, server, "socket-eviction")
		redirect := parseEnterpriseRedirect(t, begin.redirectURL)
		callback := oidcCallbackURL(server, "socket-eviction", redirect.Query().Get("state"), redirect.Query().Get("nonce"), "valid-code", "socket-eviction-subject")
		if completed := doNoRedirect(t, http.MethodGet, callback, nil, httptestx.WithCookies(begin.cookie)); completed.StatusCode != http.StatusSeeOther {
			t.Fatalf("enterprise completion status = %d", completed.StatusCode)
		}
		if activeCount := queryCount(t, db, `SELECT COUNT(*) FROM user_sessions WHERE user_id = $1 AND revoked_at IS NULL`, userID); activeCount != 5 {
			t.Fatalf("expected five active sessions after the enterprise sign-in, got %d; sessions=%s", activeCount, flowtest.FormatUserSessions(t, db, userID))
		}
		if err := incidentwstest.AwaitSessionRevoked(socket, authn.ConcurrencyLimitReasonCode); err != nil {
			firstSession := querySessionByID(t, db, firstSessionID)
			t.Fatalf("await session_revoked for evicted session %s: %v (revoked_at_valid=%t revoke_reason_code=%q)", firstSessionID, err, firstSession.revokedAt.Valid, firstSession.revokeReasonCode.String)
		}
		if evicted := querySessionByID(t, db, firstSessionID); !evicted.revokedAt.Valid || evicted.revokeReasonCode.String != authn.ConcurrencyLimitReasonCode {
			t.Fatalf("enterprise sign-in evicted the wrong session: revoked=%t reason=%q", evicted.revokedAt.Valid, evicted.revokeReasonCode.String)
		}
	})
}

func TestCredentialStateAndBootstrapFlows_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	assertBootstrapAdmission(t, runtime)
	assertTOTPActivationAdmission(t, runtime)
	assertTOTPBeginAdmission(t, runtime)

	t.Run("first enrollment then password change revokes all sessions", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-i-1-04-first-enrollment")
		defer db.Close()

		userID := seedLocalUser(t, db, "mfa-user@example.test", "MFA User", "BootstrapPass123!", true)
		bootstrapToken := flowtest.RequireBootstrapLogin(t, http.DefaultClient, server.HTTP.URL, "mfa-user@example.test", "BootstrapPass123!")

		begin := flowtest.BeginTOTPEnrollment(t, http.DefaultClient, server.HTTP.URL, bootstrapToken, map[string]any{
			"client_txn_id": "txn-totp-begin-1",
		})
		setup := begin["totp_setup"].(map[string]any)
		secretBase32 := setup["secret_base32"].(string)
		enrollmentID := begin["enrollment_id"].(string)

		beginReplay := flowtest.BeginTOTPEnrollment(t, http.DefaultClient, server.HTTP.URL, bootstrapToken, map[string]any{
			"client_txn_id": "txn-totp-begin-1",
		})
		if got := beginReplay["enrollment_id"]; got != enrollmentID {
			t.Fatalf("expected begin replay to return original enrollment_id, got %v want %s", got, enrollmentID)
		}
		replaySetup := beginReplay["totp_setup"].(map[string]any)
		if got := replaySetup["secret_base32"]; got != secretBase32 {
			t.Fatalf("expected begin replay to return original secret_base32, got %v want %s", got, secretBase32)
		}

		completeResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/mfa/totp/complete", map[string]any{
			"client_txn_id": "txn-totp-complete-1",
			"enrollment_id": enrollmentID,
			"code":          flowtest.GenerateTOTPCode(t, secretBase32),
		}, httptestx.WithHeader("Authorization", "Bearer "+bootstrapToken))
		completeBody := httptestx.RequireSuccessEnvelope(t, completeResp, http.StatusOK)
		if data := completeBody["data"].(map[string]any); data["sessions_revoked"] != false {
			t.Fatalf("first enrollment complete must not revoke sessions, got %v", data["sessions_revoked"])
		}

		loginWithoutFactor := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/login", map[string]any{
			"username": "mfa-user@example.test",
			"password": "BootstrapPass123!",
		})
		httptestx.RequireErrorEnvelope(t, loginWithoutFactor, http.StatusUnauthorized, "mfa_required")

		loginWithFactor := flowtest.LoginLocalUserWithSecondFactor(t, server.HTTP.Client(), server.HTTP.URL, "mfa-user@example.test", "BootstrapPass123!", flowtest.GenerateTOTPCode(t, secretBase32))
		sessionCookie, csrfCookie := loginWithFactor.Session, loginWithFactor.CSRF

		credentialStateResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/credential-state", nil, httptestx.WithCookies(sessionCookie))
		credentialState := httptestx.RequireSuccessEnvelope(t, credentialStateResp, http.StatusOK)["data"].(map[string]any)
		totpState := credentialState["totp"].(map[string]any)
		if got := totpState["state"]; got != "active" {
			t.Fatalf("unexpected credential-state totp.state: got %v want active", got)
		}
		if credentialState["user_id"] != userID {
			t.Fatalf("unexpected credential-state user_id: got %v want %s", credentialState["user_id"], userID)
		}

		changeResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/password/change", map[string]any{
			"client_txn_id":    "txn-password-change-1",
			"current_password": "BootstrapPass123!",
			"new_password":     "ChangedPass12345!",
			"second_factor": map[string]any{
				"kind": "totp",
				"assertion": map[string]any{
					"code": flowtest.GenerateTOTPCode(t, secretBase32),
				},
			},
		}, httptestx.WithCookies(sessionCookie, csrfCookie), httptestx.WithHeader(authn.CSRFHeaderName, csrfCookie.Value))
		changeData := httptestx.RequireSuccessEnvelope(t, changeResp, http.StatusOK)["data"].(map[string]any)
		if changeData["sessions_revoked"] != true {
			t.Fatalf("password change must revoke all sessions, got %v", changeData["sessions_revoked"])
		}

		postChangeSession := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(sessionCookie))
		httptestx.RequireErrorEnvelope(t, postChangeSession, http.StatusUnauthorized, "session_required")

		activeSessions := queryCount(t, db, `SELECT COUNT(*) FROM user_sessions WHERE user_id = $1 AND revoked_at IS NULL`, userID)
		if activeSessions != 0 {
			t.Fatalf("expected password change to revoke all sessions, found %d active", activeSessions)
		}

		idempotencyCount := queryCount(t, db, `
SELECT COUNT(*)
  FROM route_idempotency
 WHERE route_key = $1
   AND actor_user_id::text = $2
   AND scope_key = $3
   AND client_txn_id = $4
`, "auth.password.change", userID, "actor", "txn-password-change-1")
		if idempotencyCount != 1 {
			t.Fatalf("expected one password-change idempotency record, got %d", idempotencyCount)
		}
	})

	t.Run("replacement enrollment revokes current session and swaps the active factor", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-i-1-04-replacement-enrollment")
		defer db.Close()

		seedLocalUser(t, db, "replace-user@example.test", "Replace User", "ReplacePass123!", true)
		bootstrapToken := flowtest.RequireBootstrapLogin(t, http.DefaultClient, server.HTTP.URL, "replace-user@example.test", "ReplacePass123!")

		firstBegin := flowtest.BeginTOTPEnrollment(t, http.DefaultClient, server.HTTP.URL, bootstrapToken, map[string]any{
			"client_txn_id": "txn-initial-begin",
		})
		firstSecret := firstBegin["totp_setup"].(map[string]any)["secret_base32"].(string)
		flowtest.CompleteInitialEnrollment(t, http.DefaultClient, server.HTTP.URL, bootstrapToken, firstBegin["enrollment_id"].(string), firstSecret, "txn-initial-complete")

		login := flowtest.LoginLocalUserWithSecondFactor(t, server.HTTP.Client(), server.HTTP.URL, "replace-user@example.test", "ReplacePass123!", flowtest.GenerateTOTPCode(t, firstSecret))

		replaceBegin := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/mfa/totp/begin", map[string]any{
			"client_txn_id":    "txn-replace-begin",
			"current_password": "ReplacePass123!",
			"second_factor": map[string]any{
				"kind": "totp",
				"assertion": map[string]any{
					"code": flowtest.GenerateTOTPCode(t, firstSecret),
				},
			},
		}, httptestx.WithCookies(login.Session), httptestx.WithHeader("Authorization", "Bearer "+login.Session.Value))
		replaceBeginData := httptestx.RequireSuccessEnvelope(t, replaceBegin, http.StatusOK)["data"].(map[string]any)
		replaceSecret := replaceBeginData["totp_setup"].(map[string]any)["secret_base32"].(string)
		replaceEnrollmentID := replaceBeginData["enrollment_id"].(string)

		replaceComplete := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/mfa/totp/complete", map[string]any{
			"client_txn_id": "txn-replace-complete",
			"enrollment_id": replaceEnrollmentID,
			"code":          flowtest.GenerateTOTPCode(t, replaceSecret),
		}, httptestx.WithHeader("Authorization", "Bearer "+login.Session.Value))
		replaceCompleteData := httptestx.RequireSuccessEnvelope(t, replaceComplete, http.StatusOK)["data"].(map[string]any)
		if replaceCompleteData["sessions_revoked"] != true {
			t.Fatalf("replacement complete must revoke all sessions, got %v", replaceCompleteData["sessions_revoked"])
		}

		revokedSession := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(login.Session))
		httptestx.RequireErrorEnvelope(t, revokedSession, http.StatusUnauthorized, "session_required")

		// An old-factor code may legitimately collide with one accepted new-factor
		// code. Select a distinct instant before asserting credential replacement.
		factorAt := time.Now().UTC()
		oldCode := ""
		for attempt := 0; attempt < 20; attempt++ {
			candidate := flowtest.GenerateTOTPCodeAt(t, firstSecret, factorAt)
			collides := false
			for offset := -1; offset <= 1; offset++ {
				if candidate == flowtest.GenerateTOTPCodeAt(t, replaceSecret, factorAt.Add(time.Duration(offset)*30*time.Second)) {
					collides = true
				}
			}
			if !collides {
				oldCode = candidate
				break
			}
			factorAt = factorAt.Add(30 * time.Second)
		}
		if oldCode == "" {
			t.Fatal("could not construct distinct old/new factor fixture")
		}
		appserver.SetClockFixed(t, server, factorAt)
		oldFactorLogin := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/login", map[string]any{
			"username": "replace-user@example.test",
			"password": "ReplacePass123!",
			"second_factor": map[string]any{
				"kind": "totp",
				"assertion": map[string]any{
					"code": oldCode,
				},
			},
		})
		httptestx.RequireErrorEnvelope(t, oldFactorLogin, http.StatusUnauthorized, "invalid_second_factor")

		_ = flowtest.LoginLocalUserWithSecondFactor(t, server.HTTP.Client(), server.HTTP.URL, "replace-user@example.test", "ReplacePass123!", flowtest.GenerateTOTPCodeAt(t, replaceSecret, factorAt))
	})
}

func TestBootstrapTokenRouteBoundaries_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)

	server, db := startServer(t, runtime, "authentication-i-1-06-bootstrap-boundaries")
	defer db.Close()

	seedLocalUser(t, db, "bootstrap-boundary@example.test", "Bootstrap Boundary", "BootstrapRoute123!", true)
	bootstrapToken := flowtest.RequireBootstrapLogin(t, http.DefaultClient, server.HTTP.URL, "bootstrap-boundary@example.test", "BootstrapRoute123!")
	targetUserID := flowtest.SeedActor(t, db, flowtest.ActorAttributes{Email: "bootstrap-ws-target@example.test", DisplayName: "Bootstrap WS Target"}).ID.String()
	incidentID := storesupport.SeedIncidentMembershipSQL(t, db, targetUserID, "authentication-i-1-06-bootstrap")

	begin := flowtest.BeginTOTPEnrollment(t, http.DefaultClient, server.HTTP.URL, bootstrapToken, map[string]any{
		"client_txn_id": "txn-bootstrap-boundary-begin",
	})
	secretBase32 := begin["totp_setup"].(map[string]any)["secret_base32"].(string)

	for _, operation := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/api/v1/auth/session", nil},
		{http.MethodPost, "/api/v1/auth/logout", nil},
		{http.MethodGet, "/api/v1/auth/credential-state", nil},
		{http.MethodPost, "/api/v1/auth/password/change", map[string]any{"client_txn_id": "bootstrap-password", "current_password": "BootstrapRoute123!", "new_password": "BootstrapChanged1!"}},
		{http.MethodGet, "/api/v1/administrative-audit-events", nil},
		{http.MethodGet, "/api/v1/users", nil},
		{http.MethodPost, "/api/v1/users", map[string]any{"client_txn_id": "bootstrap-create", "auth_kind": "local", "email": "bootstrap-created@example.test", "display_name": "Bootstrap Created", "initial_password": "BootstrapCreated1!"}},
		{http.MethodGet, "/api/v1/users/" + targetUserID, nil},
		{http.MethodPatch, "/api/v1/users/" + targetUserID, map[string]any{"base_user_version": 1, "display_name": "Bootstrap Patched"}},
		{http.MethodPost, "/api/v1/users/" + targetUserID + "/password/reset", map[string]any{"base_user_version": 1, "client_txn_id": "bootstrap-reset", "new_password": "BootstrapReset1!"}},
		{http.MethodPost, "/api/v1/users/" + targetUserID + "/mfa/totp/reset", map[string]any{"base_user_version": 1, "client_txn_id": "bootstrap-totp-reset"}},
		{http.MethodPost, "/api/v1/users/" + targetUserID + "/sessions/revoke-all", map[string]any{"client_txn_id": "bootstrap-revoke", "reason": "bootstrap rejected"}},
		{http.MethodGet, "/api/v1/incidents", nil},
	} {
		resp := httptestx.DoJSON(t, http.DefaultClient, operation.method, server.HTTP.URL+operation.path, operation.body, httptestx.WithHeader("Authorization", "Bearer "+bootstrapToken), flowtest.WithTestRouteToken())
		body := httptestx.RequireErrorEnvelope(t, resp, http.StatusConflict, "credential_bootstrap_rejected")
		details := body["error"].(map[string]any)["details"].(map[string]any)
		if got := details["reason_code"]; got != "not_allowed_for_route" {
			t.Fatalf("unexpected bootstrap rejection reason for %s %s: got %v want not_allowed_for_route", operation.method, operation.path, got)
		}
	}

	incidentwstest.RequireBootstrapTokenRejectedWithClient(t, http.DefaultClient, server.HTTP.URL, incidentID, bootstrapToken)

	flowtest.CompleteInitialEnrollment(t, http.DefaultClient, server.HTTP.URL, bootstrapToken, begin["enrollment_id"].(string), secretBase32, "txn-bootstrap-boundary-complete")

	consumed := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/mfa/totp/begin", map[string]any{
		"client_txn_id": "txn-bootstrap-boundary-after-complete",
	}, httptestx.WithHeader("Authorization", "Bearer "+bootstrapToken))
	consumedBody := httptestx.RequireErrorEnvelope(t, consumed, http.StatusConflict, "credential_bootstrap_rejected")
	if got := consumedBody["error"].(map[string]any)["details"].(map[string]any)["reason_code"]; got != "consumed" {
		t.Fatalf("unexpected consumed bootstrap rejection reason: got %v want consumed", got)
	}
}

func TestUserAdminLifecycle_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)

	server, db := startServer(t, runtime, "authentication-i-1-03-user-admin")
	defer db.Close()

	adminID := seedLocalUserFlags(t, db, "admin-users@example.test", "Users Admin", "AdminUsersPass123!", false, true, true)
	adminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "admin-users@example.test", "AdminUsersPass123!", nil)

	createRequest := map[string]any{
		"client_txn_id":    "txn-user-create-1",
		"auth_kind":        "local",
		"email":            "  created-user@example.test  ",
		"display_name":     "  Created User  ",
		"initial_password": "CreatedPass123!",
	}
	beforeCreate := observeUserAdministration(t, db, "", adminID)
	requireCookieCSRFRejected(t, server, http.MethodPost, "/api/v1/users", createRequest, adminLogin.Session, adminLogin.CSRF)
	beforeCreate.requireUnchanged(t, observeUserAdministration(t, db, "", adminID))
	if queryCount(t, db, `SELECT COUNT(*) FROM users WHERE email=$1`, "created-user@example.test") != 0 {
		t.Fatal("CSRF rejection created a user")
	}
	createRequest["auth_kind"] = "ldap"
	invalidKind := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users", createRequest, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	invalidBody := httptestx.RequireErrorEnvelope(t, invalidKind, http.StatusBadRequest, "invalid_mutation_payload")
	details := invalidBody["error"].(map[string]any)["details"].(map[string]any)
	if details["field"] != "auth_kind" || details["reason_code"] != "invalid_auth_kind" {
		t.Fatal("user-create vocabulary error lost its field or reason")
	}
	beforeCreate.requireUnchanged(t, observeUserAdministration(t, db, "", adminID))
	createRequest["auth_kind"] = "local"
	createResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users", createRequest, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("user create failed: status=%d body=%#v", createResp.StatusCode, httptestx.ReadJSONBody(t, createResp))
	}
	createBody := httptestx.RequireSuccessEnvelope(t, createResp, http.StatusCreated)["data"].(map[string]any)
	createdUserID := createBody["user_id"].(string)
	if createBody["email"] != "created-user@example.test" || createBody["display_name"] != "Created User" {
		t.Fatal("user create did not return literal normalized values")
	}
	if createBody["mfa_required"] != true || createBody["is_deployment_admin"] != false || createBody["is_active"] != true {
		t.Fatalf("unexpected user-create defaults: %#v", createBody)
	}

	replayResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users", map[string]any{
		"client_txn_id":    "txn-user-create-1",
		"auth_kind":        "local",
		"email":            "created-user@example.test",
		"display_name":     "Created User",
		"initial_password": "CreatedPass123!",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	replayBody := httptestx.RequireSuccessEnvelope(t, replayResp, http.StatusOK)["data"].(map[string]any)
	if replayBody["user_id"] != createdUserID {
		t.Fatalf("expected create replay to return original user_id, got %v want %s", replayBody["user_id"], createdUserID)
	}

	listResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/users", nil, httptestx.WithCookies(adminLogin.Session))
	listBody := httptestx.RequireSuccessEnvelope(t, listResp, http.StatusOK)
	users := listBody["data"].(map[string]any)["users"].([]any)
	if len(users) < 2 {
		t.Fatalf("expected users list to include admin and created user, got %#v", users)
	}
	meta := listBody["meta"].(map[string]any)
	paging := meta["paging"].(map[string]any)
	if paging["limit"] != float64(100) || paging["has_more"] != false || paging["next_cursor"] != nil {
		t.Fatalf("unexpected users paging contract: %#v", paging)
	}

	getResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/users/"+createdUserID, nil, httptestx.WithCookies(adminLogin.Session))
	getBody := httptestx.RequireSuccessEnvelope(t, getResp, http.StatusOK)["data"].(map[string]any)
	if getBody["user_id"] != createdUserID {
		t.Fatalf("unexpected get user_id: got %v want %s", getBody["user_id"], createdUserID)
	}

	patchRequest := map[string]any{
		"base_user_version": getBody["user_version"],
		"email":             "  PatchedUser@Example.Test  ",
		"display_name":      "  Created User Patched  ", "mfa_required": false,
	}
	beforePatch := observeUserAdministration(t, db, createdUserID, adminID)
	requireCookieCSRFRejected(t, server, http.MethodPatch, "/api/v1/users/"+createdUserID, patchRequest, adminLogin.Session, adminLogin.CSRF)
	beforePatch.requireUnchanged(t, observeUserAdministration(t, db, createdUserID, adminID))
	patchResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPatch, server.HTTP.URL+"/api/v1/users/"+createdUserID, patchRequest, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	if patchResp.StatusCode != http.StatusOK {
		t.Fatalf("user patch failed: status=%d body=%#v", patchResp.StatusCode, httptestx.ReadJSONBody(t, patchResp))
	}
	patchBody := httptestx.RequireSuccessEnvelope(t, patchResp, http.StatusOK)["data"].(map[string]any)
	if patchBody["email"] != "PatchedUser@Example.Test" || patchBody["display_name"] != "Created User Patched" || patchBody["user_version"] != getBody["user_version"].(float64)+1 {
		t.Fatalf("unexpected patched user resource: %#v", patchBody)
	}

	if queryCount(t, db, `SELECT COUNT(*) FROM users WHERE id::text=$1 AND email::text=$2 AND display_name=$3 AND user_version=$4`, createdUserID, "PatchedUser@Example.Test", "Created User Patched", patchBody["user_version"]) != 1 {
		t.Fatal("patched normalized values and returned version were not persisted")
	}
	beforeStale := observeUserAdministration(t, db, createdUserID, adminID)
	stalePatch := httptestx.DoJSON(t, http.DefaultClient, http.MethodPatch, server.HTTP.URL+"/api/v1/users/"+createdUserID, map[string]any{
		"base_user_version": 1,
		"display_name":      "Stale Patch",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	httptestx.RequireErrorEnvelope(t, stalePatch, http.StatusConflict, "user_version_conflict")
	beforeStale.requireUnchanged(t, observeUserAdministration(t, db, createdUserID, adminID))

	// An email that already belongs to another local user is rejected on create
	// and on patch, and nothing commits (REQ-01-123, REQ-01-124).
	usersBeforeDuplicate := queryCount(t, db, `SELECT COUNT(*) FROM users`)
	beforeDuplicate := observeUserAdministration(t, db, createdUserID, adminID)
	duplicateCreate := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users", map[string]any{
		"client_txn_id":    "txn-user-create-duplicate-email",
		"auth_kind":        "local",
		"email":            "  Admin-Users@Example.TEST  ",
		"display_name":     "Duplicate Email",
		"initial_password": "DuplicatePass123!",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	httptestx.RequireErrorDetail(t, httptestx.RequireErrorEnvelope(t, duplicateCreate, http.StatusConflict, "user_email_conflict"), "field", "email")
	duplicatePatch := httptestx.DoJSON(t, http.DefaultClient, http.MethodPatch, server.HTTP.URL+"/api/v1/users/"+createdUserID, map[string]any{
		"base_user_version": patchBody["user_version"],
		"email":             "admin-users@example.test",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	httptestx.RequireErrorDetail(t, httptestx.RequireErrorEnvelope(t, duplicatePatch, http.StatusConflict, "user_email_conflict"), "field", "email")
	beforeDuplicate.requireUnchanged(t, observeUserAdministration(t, db, createdUserID, adminID))
	if queryCount(t, db, `SELECT COUNT(*) FROM users`) != usersBeforeDuplicate {
		t.Fatal("a duplicate-email create committed a user")
	}

	var bootstrapAdminID string
	if err := db.QueryRowContext(context.Background(), `SELECT id::text FROM users WHERE email = $1`, "bootstrap-admin@example.test").Scan(&bootstrapAdminID); err != nil {
		t.Fatalf("lookup bootstrap admin user: %v", err)
	}
	bootstrapAdminDemotion := httptestx.DoJSON(t, http.DefaultClient, http.MethodPatch, server.HTTP.URL+"/api/v1/users/"+bootstrapAdminID, map[string]any{
		"base_user_version":   1,
		"is_deployment_admin": false,
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	httptestx.RequireSuccessEnvelope(t, bootstrapAdminDemotion, http.StatusOK)

	// A rejected deactivation must not run its session-revocation side effect.
	// Witness both existing sessions and an unrelated user's session over HTTP.
	secondAdminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "admin-users@example.test", "AdminUsersPass123!", nil)
	unrelatedLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "PatchedUser@Example.Test", "CreatedPass123!", nil)
	userState := func() string {
		var state string
		if err := db.QueryRowContext(context.Background(), `SELECT to_jsonb(users)::text FROM users WHERE id::text = $1`, adminID).Scan(&state); err != nil {
			t.Fatalf("read last-admin durable state: %v", err)
		}
		return state
	}
	beforeGuard := userState()
	beforeLastAdmin := observeUserAdministration(t, db, adminID, adminID)
	for _, field := range []string{"is_deployment_admin", "is_active"} {
		t.Run("last admin rejects "+field, func(t *testing.T) {
			lastAdminGuard := httptestx.DoJSON(t, http.DefaultClient, http.MethodPatch, server.HTTP.URL+"/api/v1/users/"+adminID, map[string]any{
				"base_user_version": 1,
				field:               false,
			}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
			httptestx.RequireErrorEnvelope(t, lastAdminGuard, http.StatusConflict, "last_deployment_admin")
			beforeLastAdmin.requireUnchanged(t, observeUserAdministration(t, db, adminID, adminID))
			if userState() != beforeGuard {
				t.Fatal("last-admin rejection changed durable user state")
			}
			if got := queryCount(t, db, `SELECT COUNT(*) FROM user_sessions WHERE user_id::text = $1 AND revoked_at IS NULL`, adminID); got != 2 {
				t.Fatalf("last-admin rejection left %d active sessions, want 2", got)
			}
			for _, session := range []*http.Cookie{adminLogin.Session, secondAdminLogin.Session, unrelatedLogin.Session} {
				response := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(session))
				httptestx.RequireSuccessEnvelope(t, response, http.StatusOK)
			}
		})
	}

	auditCount := queryCount(t, db, `SELECT COUNT(*) FROM deployment_admin_audit_events WHERE target_user_id::text = $1`, createdUserID)
	if auditCount < 2 {
		t.Fatalf("expected create and patch audit records, got %d", auditCount)
	}
	for actionCode, want := range map[string]int{
		"user_created":         1,
		"user_profile_updated": 1,
	} {
		if got := queryCount(t, db, `
SELECT COUNT(*)
  FROM administrative_audit_projections
 WHERE scope_kind = 'deployment'
   AND scope_id IS NULL
   AND target_kind = 'user'
   AND target_id = $1
   AND action_code = $2
`, createdUserID, actionCode); got != want {
			t.Fatalf("unexpected %s projection count: got %d want %d", actionCode, got, want)
		}
	}

	// Core 01 REQ-01-118: a user_id naming no user fails every user route with
	// 404 user_not_found and empty details, after the deployment-admin check
	// and before any receipt, mutation, session or audit effect.
	const absentUserID = "6f1c2d3e-0000-4000-8000-000000000118"
	for _, route := range []struct {
		name, method, path string
		body               map[string]any
	}{
		{"get", http.MethodGet, "", nil},
		{"patch", http.MethodPatch, "", map[string]any{"base_user_version": 1, "display_name": "Absent User"}},
		{"password reset", http.MethodPost, "/password/reset", map[string]any{"base_user_version": 1, "client_txn_id": "txn-absent-password-reset", "new_password": "AbsentPassword123!"}},
		{"totp reset", http.MethodPost, "/mfa/totp/reset", map[string]any{"base_user_version": 1, "client_txn_id": "txn-absent-totp-reset"}},
		{"revoke all", http.MethodPost, "/sessions/revoke-all", map[string]any{"client_txn_id": "txn-absent-revoke-all"}},
	} {
		t.Run("absent user/"+route.name, func(t *testing.T) {
			before := observeUserAdministration(t, db, absentUserID, adminID)
			var body any
			if route.body != nil {
				body = route.body
			}
			response := httptestx.DoJSON(t, http.DefaultClient, route.method, server.HTTP.URL+"/api/v1/users/"+absentUserID+route.path, body,
				httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
			if details := httptestx.RequireErrorDetails(t, httptestx.RequireErrorEnvelope(t, response, http.StatusNotFound, "user_not_found")); len(details) != 0 {
				t.Fatalf("user_not_found details = %#v, want empty", details)
			}
			before.requireUnchanged(t, observeUserAdministration(t, db, absentUserID, adminID))
		})
	}
	assertConcurrentLastAdminGuard(t, runtime)

}

func TestAdminCredentialActions_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)

	t.Run("password reset revokes attached sockets and preserves active totp", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-i-1-05-password-reset")
		defer db.Close()

		adminID := seedLocalUserFlags(t, db, "admin-reset@example.test", "Reset Admin", "ResetAdminPass123!", false, true, true)
		adminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "admin-reset@example.test", "ResetAdminPass123!", nil)

		targetSecret := "RPS5CE6AQ4OODIJC22FH374UBK33BGWY37H5TKC2UXA2ZQBGE6PA"
		targetID := seedLocalUserWithActiveTOTP(t, db, "target-reset@example.test", "Target Reset", "TargetResetPass123!", true, false, targetSecret)
		targetIncidentID := storesupport.SeedIncidentMembershipSQL(t, db, targetID, "authentication-i-1-05-password-reset")
		targetLogin := flowtest.LoginLocalUserWithSecondFactor(t, server.HTTP.Client(), server.HTTP.URL, "target-reset@example.test", "TargetResetPass123!", flowtest.GenerateTOTPCode(t, targetSecret))
		targetSocket := incidentwstest.ConnectAndHello(t, server.HTTP.URL, targetIncidentID, incidentwstest.ConnectOptions{SessionToken: targetLogin.Session.Value})
		defer targetSocket.Close(websocket.StatusNormalClosure, "integration_cleanup")

		current := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/users/"+targetID, nil, httptestx.WithCookies(adminLogin.Session))
		resource := httptestx.RequireSuccessEnvelope(t, current, http.StatusOK)["data"].(map[string]any)
		actionRequest := map[string]any{
			"base_user_version": resource["user_version"],
			"client_txn_id":     "txn-admin-password-reset-1",
			"new_password":      "TargetResetChanged123!",
			"reason":            "admin reset",
		}
		beforeCSRF := observeUserAdministration(t, db, targetID, adminID)
		requireCookieCSRFRejected(t, server, http.MethodPost, "/api/v1/users/"+targetID+"/password/reset", actionRequest, adminLogin.Session, adminLogin.CSRF)
		beforeCSRF.requireUnchanged(t, observeUserAdministration(t, db, targetID, adminID))
		resetResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/password/reset", actionRequest, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
		if resetResp.StatusCode != http.StatusOK {
			t.Fatalf("admin password reset failed: status=%d body=%#v", resetResp.StatusCode, httptestx.ReadJSONBody(t, resetResp))
		}
		resetBody := httptestx.RequireSuccessEnvelope(t, resetResp, http.StatusOK)["data"].(map[string]any)
		if resetBody["user_version"] != float64(2) {
			t.Fatalf("unexpected user_version after password reset: %#v", resetBody)
		}

		incidentwstest.ExpectSessionRevoked(t, targetSocket, "session_revoked")
		revokedSession := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(targetLogin.Session))
		httptestx.RequireErrorEnvelope(t, revokedSession, http.StatusUnauthorized, "session_required")

		oldPassword := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/login", map[string]any{
			"username": "target-reset@example.test",
			"password": "TargetResetPass123!",
		})
		httptestx.RequireErrorEnvelope(t, oldPassword, http.StatusUnauthorized, "invalid_credentials")

		mfaRequired := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/login", map[string]any{
			"username": "target-reset@example.test",
			"password": "TargetResetChanged123!",
		})
		httptestx.RequireErrorEnvelope(t, mfaRequired, http.StatusUnauthorized, "mfa_required")

		_ = flowtest.LoginLocalUserWithSecondFactor(t, server.HTTP.Client(), server.HTTP.URL, "target-reset@example.test", "TargetResetChanged123!", flowtest.GenerateTOTPCode(t, targetSecret))
	})

	t.Run("totp reset revokes attached sockets and reopens bootstrap flow", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-i-1-05-totp-reset")
		defer db.Close()

		adminID := seedLocalUserFlags(t, db, "admin-totp-reset@example.test", "TOTP Reset Admin", "TotpResetAdmin123!", false, true, true)
		adminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "admin-totp-reset@example.test", "TotpResetAdmin123!", nil)

		targetSecret := "BSSBKZHRDS77C7GTONCVUS5RFAJC5DBQCIBOEDGFXWOJFXHRSYSA"
		targetID := seedLocalUserWithActiveTOTP(t, db, "target-totp-reset@example.test", "Target TOTP Reset", "TargetTotpPass123!", true, false, targetSecret)
		targetIncidentID := storesupport.SeedIncidentMembershipSQL(t, db, targetID, "authentication-i-1-05-totp-reset")
		targetLogin := flowtest.LoginLocalUserWithSecondFactor(t, server.HTTP.Client(), server.HTTP.URL, "target-totp-reset@example.test", "TargetTotpPass123!", flowtest.GenerateTOTPCode(t, targetSecret))
		targetSocket := incidentwstest.ConnectAndHello(t, server.HTTP.URL, targetIncidentID, incidentwstest.ConnectOptions{SessionToken: targetLogin.Session.Value})
		defer targetSocket.Close(websocket.StatusNormalClosure, "integration_cleanup")

		current := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/users/"+targetID, nil, httptestx.WithCookies(adminLogin.Session))
		resource := httptestx.RequireSuccessEnvelope(t, current, http.StatusOK)["data"].(map[string]any)
		actionRequest := map[string]any{
			"base_user_version": resource["user_version"],
			"client_txn_id":     "txn-admin-totp-reset-1",
			"reason":            "reset factor",
		}
		beforeCSRF := observeUserAdministration(t, db, targetID, adminID)
		requireCookieCSRFRejected(t, server, http.MethodPost, "/api/v1/users/"+targetID+"/mfa/totp/reset", actionRequest, adminLogin.Session, adminLogin.CSRF)
		beforeCSRF.requireUnchanged(t, observeUserAdministration(t, db, targetID, adminID))
		resetResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/mfa/totp/reset", actionRequest, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
		if resetResp.StatusCode != http.StatusOK {
			t.Fatalf("admin totp reset failed: status=%d body=%#v", resetResp.StatusCode, httptestx.ReadJSONBody(t, resetResp))
		}
		resetBody := httptestx.RequireSuccessEnvelope(t, resetResp, http.StatusOK)["data"].(map[string]any)
		if resetBody["user_version"] != float64(2) {
			t.Fatalf("unexpected user_version after totp reset: %#v", resetBody)
		}

		incidentwstest.ExpectSessionRevoked(t, targetSocket, "session_revoked")

		bootstrapBody := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/login", map[string]any{
			"username": "target-totp-reset@example.test",
			"password": "TargetTotpPass123!",
		})
		httptestx.RequireErrorEnvelope(t, bootstrapBody, http.StatusUnauthorized, "mfa_setup_required")
	})

	t.Run("revoke-all revokes attached sockets without mutating credentials", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-i-1-05-revoke-all")
		defer db.Close()

		adminID := seedLocalUserFlags(t, db, "admin-revoke-all@example.test", "Revoke All Admin", "RevokeAllAdmin123!", false, true, true)
		adminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "admin-revoke-all@example.test", "RevokeAllAdmin123!", nil)

		targetSecret := "S4GWW6YHAXC6RLWWYI3NCCF2DRSYXEL5PJAPHEVCHL6HIZIQURZQ"
		targetID := seedLocalUserWithActiveTOTP(t, db, "target-revoke-all@example.test", "Target Revoke All", "TargetRevokePass123!", true, false, targetSecret)
		targetIncidentID := storesupport.SeedIncidentMembershipSQL(t, db, targetID, "authentication-i-1-05-revoke-all")
		targetLogin := flowtest.LoginLocalUserWithSecondFactor(t, server.HTTP.Client(), server.HTTP.URL, "target-revoke-all@example.test", "TargetRevokePass123!", flowtest.GenerateTOTPCode(t, targetSecret))
		targetSocket := incidentwstest.ConnectAndHello(t, server.HTTP.URL, targetIncidentID, incidentwstest.ConnectOptions{SessionToken: targetLogin.Session.Value})
		defer targetSocket.Close(websocket.StatusNormalClosure, "integration_cleanup")

		actionRequest := map[string]any{
			"client_txn_id": "txn-admin-revoke-all-1",
			"reason":        "revoke every session",
		}
		beforeCSRF := observeUserAdministration(t, db, targetID, adminID)
		requireCookieCSRFRejected(t, server, http.MethodPost, "/api/v1/users/"+targetID+"/sessions/revoke-all", actionRequest, adminLogin.Session, adminLogin.CSRF)
		beforeCSRF.requireUnchanged(t, observeUserAdministration(t, db, targetID, adminID))
		revokeResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/sessions/revoke-all", actionRequest, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
		if revokeResp.StatusCode != http.StatusOK {
			t.Fatalf("admin revoke-all failed: status=%d body=%#v", revokeResp.StatusCode, httptestx.ReadJSONBody(t, revokeResp))
		}
		revokeBody := httptestx.RequireSuccessEnvelope(t, revokeResp, http.StatusOK)["data"].(map[string]any)
		if revokeBody["sessions_revoked"] != true {
			t.Fatalf("unexpected revoke-all response: %#v", revokeBody)
		}

		incidentwstest.ExpectSessionRevoked(t, targetSocket, "session_revoked")

		_ = flowtest.LoginLocalUserWithSecondFactor(t, server.HTTP.Client(), server.HTTP.URL, "target-revoke-all@example.test", "TargetRevokePass123!", flowtest.GenerateTOTPCode(t, targetSecret))
	})
}

func TestCredentialStateTransitions_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)

	server, db := startServer(t, runtime, "authentication-i-1-04-state-transitions")
	defer db.Close()

	userID := seedLocalUser(t, db, "state-transitions@example.test", "State Transitions", "StateTransitions1!", false)
	login := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "state-transitions@example.test", "StateTransitions1!", nil)

	initialStateResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/credential-state", nil, httptestx.WithCookies(login.Session))
	initialState := httptestx.RequireSuccessEnvelope(t, initialStateResp, http.StatusOK)["data"].(map[string]any)
	if got := initialState["user_id"]; got != userID {
		t.Fatalf("unexpected initial credential-state user_id: got %v want %s", got, userID)
	}
	if got := initialState["totp"].(map[string]any)["state"]; got != "not_enrolled" {
		t.Fatalf("unexpected initial totp.state: got %v want not_enrolled", got)
	}
	securityassert.RequireSecretSafePayload(t, initialState, []string{"password_hash", "bootstrap_token", "secret_base32", "otpauth_uri"})

	beginRequest := map[string]any{"client_txn_id": "txn-stateful-begin"}
	requireCookieCSRFRejected(t, server, http.MethodPost, "/api/v1/auth/mfa/totp/begin", beginRequest, login.Session, login.CSRF)
	malformedBegin := httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/mfa/totp/begin", `{`, httptestx.WithCookies(login.Session, login.CSRF))
	httptestx.RequireErrorEnvelope(t, malformedBegin, http.StatusForbidden, "csrf_verification_failed")
	if got := queryCount(t, db, `SELECT COUNT(*) FROM pending_totp_enrollments WHERE user_id::text=$1`, userID); got != 0 {
		t.Fatal("CSRF rejection created a pending enrollment")
	}
	beginResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/auth/mfa/totp/begin",
		beginRequest,
		httptestx.WithCookies(login.Session, login.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
	)
	beginData := httptestx.RequireSuccessEnvelope(t, beginResp, http.StatusOK)["data"].(map[string]any)
	enrollmentID := beginData["enrollment_id"].(string)
	secretBase32 := beginData["totp_setup"].(map[string]any)["secret_base32"].(string)

	pendingStateResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/credential-state", nil, httptestx.WithCookies(login.Session))
	pendingState := httptestx.RequireSuccessEnvelope(t, pendingStateResp, http.StatusOK)["data"].(map[string]any)
	if got := pendingState["totp"].(map[string]any)["state"]; got != "pending" {
		t.Fatalf("unexpected pending totp.state: got %v want pending", got)
	}

	beginReplay := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/auth/mfa/totp/begin",
		map[string]any{
			"client_txn_id": "txn-stateful-begin",
		},
		httptestx.WithCookies(login.Session, login.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
	)
	replayed := httptestx.RequireSuccessEnvelope(t, beginReplay, http.StatusOK)["data"].(map[string]any)
	if replayed["enrollment_id"] != enrollmentID {
		t.Fatalf("expected begin replay enrollment_id %s, got %v", enrollmentID, replayed["enrollment_id"])
	}
	if got := replayed["totp_setup"].(map[string]any)["secret_base32"]; got != secretBase32 {
		t.Fatalf("expected begin replay secret_base32 %s, got %v", secretBase32, got)
	}

	if got := queryCount(t, db, `SELECT COUNT(*) FROM pending_totp_enrollments WHERE user_id::text=$1 AND client_txn_id=$2 AND consumed_at IS NULL`, userID, "txn-stateful-begin"); got != 1 {
		t.Fatalf("expected one pending enrollment after replay, got %d", got)
	}
	securityassert.RequireSecretSafePayload(t, pendingState, forbiddenSecretKeys())
	divergentBegin := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/auth/mfa/totp/begin",
		map[string]any{
			"client_txn_id": "txn-stateful-begin-divergent",
		},
		httptestx.WithCookies(login.Session, login.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
	)
	httptestx.RequireErrorEnvelope(t, divergentBegin, http.StatusConflict, "client_txn_conflict")

	completeRequest := map[string]any{
		"client_txn_id": "txn-stateful-complete", "enrollment_id": enrollmentID,
		"code": flowtest.GenerateTOTPCode(t, secretBase32),
	}
	requireCookieCSRFRejected(t, server, http.MethodPost, "/api/v1/auth/mfa/totp/complete", completeRequest, login.Session, login.CSRF)
	malformedComplete := httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/mfa/totp/complete", `{`, httptestx.WithCookies(login.Session, login.CSRF))
	httptestx.RequireErrorEnvelope(t, malformedComplete, http.StatusForbidden, "csrf_verification_failed")
	if got := queryCount(t, db, `SELECT COUNT(*) FROM pending_totp_enrollments WHERE id::text=$1 AND consumed_at IS NULL`, enrollmentID); got != 1 {
		t.Fatal("CSRF rejection consumed the pending enrollment")
	}
	completeResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/auth/mfa/totp/complete",
		completeRequest,
		httptestx.WithCookies(login.Session, login.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
	)
	completeData := httptestx.RequireSuccessEnvelope(t, completeResp, http.StatusOK)["data"].(map[string]any)
	if completeData["sessions_revoked"] != false {
		t.Fatalf("first session-scoped enrollment must not revoke sessions, got %v", completeData["sessions_revoked"])
	}

	securityassert.RequireSecretSafePayload(t, completeData, forbiddenSecretKeys())
	if _, exists := completeData["totp_setup"]; exists {
		t.Fatal("completion exposed provisioning material")
	}
	if got := queryCount(t, db, `SELECT COUNT(*) FROM pending_totp_enrollments WHERE id::text=$1 AND consumed_at IS NOT NULL`, enrollmentID); got != 1 {
		t.Fatal("successful activation did not consume the enrollment")
	}
	activeStateResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/credential-state", nil, httptestx.WithCookies(login.Session))
	activeState := httptestx.RequireSuccessEnvelope(t, activeStateResp, http.StatusOK)["data"].(map[string]any)
	if got := activeState["totp"].(map[string]any)["state"]; got != "active" {
		t.Fatalf("unexpected active totp.state: got %v want active", got)
	}
	securityassert.RequireSecretSafePayload(t, activeState, []string{"password_hash", "bootstrap_token", "secret_base32", "otpauth_uri"})

	for _, path := range []string{"/api/v1/auth/password/change", "/api/v1/auth/mfa/totp/begin"} {
		body := map[string]any{
			"client_txn_id": "invalid-factor-kind", "current_password": "StateTransitions1!",
			"second_factor": map[string]any{"kind": "webauthn", "assertion": map[string]any{"code": "123456"}},
		}
		if path == "/api/v1/auth/password/change" {
			body["new_password"] = "StateTransitionsChanged1!"
		}
		invalidKind := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+path, body, httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
		requireInvalidAuthField(t, invalidKind, "second_factor.kind")
	}
	invalidCurrent := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/auth/password/change",
		map[string]any{
			"client_txn_id":    "txn-stateful-password-invalid-current",
			"current_password": "WrongCurrentPass1!",
			"new_password":     "StateTransitionsChanged1!",
			"second_factor": map[string]any{
				"kind": "totp",
				"assertion": map[string]any{
					"code": flowtest.GenerateTOTPCode(t, secretBase32),
				},
			},
		},
		httptestx.WithCookies(login.Session, login.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
	)
	httptestx.RequireErrorEnvelope(t, invalidCurrent, http.StatusConflict, "invalid_current_password")

	missingFactor := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/auth/password/change",
		map[string]any{
			"client_txn_id":    "txn-stateful-password-missing-factor",
			"current_password": "StateTransitions1!",
			"new_password":     "StateTransitionsChanged1!",
		},
		httptestx.WithCookies(login.Session, login.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
	)
	httptestx.RequireErrorEnvelope(t, missingFactor, http.StatusUnauthorized, "invalid_second_factor")

	changeRequest := map[string]any{
		"client_txn_id":    "txn-stateful-password-change",
		"current_password": "StateTransitions1!",
		"new_password":     "StateTransitionsChanged1!",
		"second_factor": map[string]any{
			"kind": "totp",
			"assertion": map[string]any{
				"code": flowtest.GenerateTOTPCode(t, secretBase32),
			},
		},
	}
	requireCookieCSRFRejected(t, server, http.MethodPost, "/api/v1/auth/password/change", changeRequest, login.Session, login.CSRF)
	malformedChange := httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/password/change", `{`, httptestx.WithCookies(login.Session, login.CSRF))
	httptestx.RequireErrorEnvelope(t, malformedChange, http.StatusForbidden, "csrf_verification_failed")
	incidentID := storesupport.SeedIncidentMembershipSQL(t, db, userID, "auth-self-password-socket")
	socket := incidentwstest.ConnectAndHello(t, server.HTTP.URL, incidentID, incidentwstest.ConnectOptions{SessionToken: login.Session.Value})
	defer socket.Close(websocket.StatusNormalClosure, "integration_cleanup")
	changeResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/password/change", changeRequest,
		httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
	changeData := httptestx.RequireSuccessEnvelope(t, changeResp, http.StatusOK)["data"].(map[string]any)
	if changeData["sessions_revoked"] != true {
		t.Fatalf("password change must revoke all sessions, got %v", changeData["sessions_revoked"])
	}

	incidentwstest.ExpectSessionRevoked(t, socket, "session_revoked")
	if got := queryCount(t, db, `SELECT COUNT(*) FROM user_sessions WHERE user_id::text=$1 AND revoked_at IS NULL`, userID); got != 0 {
		t.Fatalf("password change left %d active sessions", got)
	}

	postChangeSession := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(login.Session))
	httptestx.RequireErrorEnvelope(t, postChangeSession, http.StatusUnauthorized, "session_required")

	oldPassword := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/login", map[string]any{
		"username": "state-transitions@example.test",
		"password": "StateTransitions1!",
	})
	httptestx.RequireErrorEnvelope(t, oldPassword, http.StatusUnauthorized, "invalid_credentials")

	flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "state-transitions@example.test", "StateTransitionsChanged1!", nil)
}

func TestBootstrapEnrollmentConsumption_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)

	server, db := startServer(t, runtime, "authentication-i-1-04-bootstrap-consumption")
	defer db.Close()

	userID := seedLocalUser(t, db, "bootstrap-consumption@example.test", "Bootstrap Consumption", "BootstrapConsumption1!", true)
	bootstrapToken := flowtest.RequireBootstrapLogin(t, http.DefaultClient, server.HTTP.URL, "bootstrap-consumption@example.test", "BootstrapConsumption1!")

	begin := flowtest.BeginTOTPEnrollment(t, http.DefaultClient, server.HTTP.URL, bootstrapToken, map[string]any{
		"client_txn_id": "txn-bootstrap-consumption-begin",
	})
	enrollmentID := begin["enrollment_id"].(string)
	secretBase32 := begin["totp_setup"].(map[string]any)["secret_base32"].(string)

	beginReplay := flowtest.BeginTOTPEnrollment(t, http.DefaultClient, server.HTTP.URL, bootstrapToken, map[string]any{
		"client_txn_id": "txn-bootstrap-consumption-begin",
	})
	if beginReplay["enrollment_id"] != enrollmentID {
		t.Fatalf("expected bootstrap begin replay enrollment_id %s, got %v", enrollmentID, beginReplay["enrollment_id"])
	}

	if beginReplay["totp_setup"].(map[string]any)["secret_base32"] != secretBase32 {
		t.Fatal("bootstrap replay changed the pending seed")
	}
	if got := queryCount(t, db, `SELECT COUNT(*) FROM pending_totp_enrollments WHERE user_id::text=$1 AND client_txn_id=$2`, userID, "txn-bootstrap-consumption-begin"); got != 1 {
		t.Fatalf("expected one bootstrap enrollment, got %d", got)
	}
	completeResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/mfa/totp/complete", map[string]any{
		"client_txn_id": "txn-bootstrap-consumption-complete",
		"enrollment_id": enrollmentID,
		"code":          flowtest.GenerateTOTPCode(t, secretBase32),
	}, httptestx.WithHeader("Authorization", "Bearer "+bootstrapToken))
	completeData := httptestx.RequireSuccessEnvelope(t, completeResp, http.StatusOK)["data"].(map[string]any)
	if completeData["sessions_revoked"] != false {
		t.Fatalf("bootstrap completion must not revoke sessions, got %v", completeData["sessions_revoked"])
	}
	securityassert.RequireSecretSafePayload(t, completeData, forbiddenSecretKeys())
	if _, exists := completeData["totp_setup"]; exists {
		t.Fatal("bootstrap completion exposed provisioning material")
	}
	for _, cookie := range completeResp.Cookies() {
		if cookie.Name == authn.SessionCookieName {
			t.Fatal("bootstrap completion must not issue a session cookie")
		}
	}

	consumed := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/mfa/totp/begin", map[string]any{
		"client_txn_id": "txn-bootstrap-consumption-after-complete",
	}, httptestx.WithHeader("Authorization", "Bearer "+bootstrapToken))
	consumedBody := httptestx.RequireErrorEnvelope(t, consumed, http.StatusConflict, "credential_bootstrap_rejected")
	if got := consumedBody["error"].(map[string]any)["details"].(map[string]any)["reason_code"]; got != "consumed" {
		t.Fatalf("unexpected consumed bootstrap reason_code: got %v want consumed", got)
	}

	repeatComplete := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/mfa/totp/complete", map[string]any{
		"client_txn_id": "txn-bootstrap-consumption-complete", "enrollment_id": enrollmentID,
		"code": flowtest.GenerateTOTPCode(t, secretBase32),
	}, httptestx.WithHeader("Authorization", "Bearer "+bootstrapToken))
	repeatBody := httptestx.RequireErrorEnvelope(t, repeatComplete, http.StatusConflict, "credential_bootstrap_rejected")
	if repeatBody["error"].(map[string]any)["details"].(map[string]any)["reason_code"] != "consumed" {
		t.Fatal("repeat completion must reject the consumed bootstrap token")
	}
	loginWithoutFactor := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/login", map[string]any{
		"username": "bootstrap-consumption@example.test",
		"password": "BootstrapConsumption1!",
	})
	httptestx.RequireErrorEnvelope(t, loginWithoutFactor, http.StatusUnauthorized, "mfa_required")

	_ = flowtest.LoginLocalUserWithSecondFactor(t, server.HTTP.Client(), server.HTTP.URL, "bootstrap-consumption@example.test", "BootstrapConsumption1!", flowtest.GenerateTOTPCode(t, secretBase32))
}

func TestUserAdminAudit_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)

	server, db := startServer(t, runtime, "authentication-i-1-03-audit")
	defer db.Close()

	adminID := seedLocalUserFlags(t, db, "audit-admin@example.test", "Audit Admin", "AuditAdminPass1!", false, true, true)
	adminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "audit-admin@example.test", "AuditAdminPass1!", nil)

	createResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users", map[string]any{
		"client_txn_id":    "txn-user-audit-create",
		"auth_kind":        "local",
		"email":            "audit-target@example.test",
		"display_name":     "Audit Target",
		"initial_password": "AuditTargetPass1!",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	createData := httptestx.RequireSuccessEnvelope(t, createResp, http.StatusCreated)["data"].(map[string]any)
	if _, ok := createData["initial_password"]; ok {
		t.Fatal("user create response must not echo initial_password")
	}
	targetUserID := createData["user_id"].(string)

	patchResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPatch, server.HTTP.URL+"/api/v1/users/"+targetUserID, map[string]any{
		"base_user_version": 1,
		"display_name":      "Audit Target Patched",
		"mfa_required":      false,
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	httptestx.RequireSuccessEnvelope(t, patchResp, http.StatusOK)

	events := lookupUserAuditEvents(t, db, targetUserID)
	if len(events) < 2 {
		t.Fatalf("expected at least create and patch audit events, got %d", len(events))
	}

	createEvent := requireAuditEventBySource(t, events, "users.create")
	auditassert.RequireMutationAttribution(t, auditassert.MutationAttribution{
		ActorUserID: createEvent.ActorUserID,
		Source:      createEvent.EventSource,
		ClientTxnID: createEvent.ClientTxnID,
		RequestID:   createEvent.RequestID,
		CreatedAt:   createEvent.CreatedAt,
	}, adminID, "users.create", "txn-user-audit-create")
	securityassert.RequireSecretSafePayload(t, createEvent.Before, forbiddenSecretKeys())
	securityassert.RequireSecretSafePayload(t, createEvent.After, forbiddenSecretKeys())
	if createEvent.RequestID != createResp.Header.Get(httpapi.RequestIDHeader) {
		t.Fatal("create audit request ID differs from the response")
	}
	if got := createEvent.After["user_id"]; got != targetUserID {
		t.Fatalf("unexpected users.create audit after_json user_id: got %v want %s", got, targetUserID)
	}

	patchEvent := requireAuditEventBySource(t, events, "users.patch")
	auditassert.RequireMutationAttribution(t, auditassert.MutationAttribution{
		ActorUserID: patchEvent.ActorUserID,
		Source:      patchEvent.EventSource,
		ClientTxnID: patchEvent.ClientTxnID,
		RequestID:   patchEvent.RequestID,
		CreatedAt:   patchEvent.CreatedAt,
	}, adminID, "users.patch", "")
	securityassert.RequireSecretSafePayload(t, patchEvent.Before, forbiddenSecretKeys())
	securityassert.RequireSecretSafePayload(t, patchEvent.After, forbiddenSecretKeys())
	if patchEvent.RequestID != patchResp.Header.Get(httpapi.RequestIDHeader) {
		t.Fatal("patch audit request ID differs from the response")
	}
	if got := patchEvent.Before["user_version"]; got != float64(1) {
		t.Fatalf("unexpected users.patch before_json: %#v", patchEvent.Before)
	}
	if got := patchEvent.After["user_version"]; got != float64(2) {
		t.Fatalf("unexpected users.patch after_json: %#v", patchEvent.After)
	}
}

func TestAdminCredentialAuditAndScope_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)

	t.Run("password reset audit is deployment-local and incident admins are denied", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-i-1-05-audit-scope")
		defer db.Close()

		adminID := seedLocalUserFlags(t, db, "scope-admin@example.test", "Scope Admin", "ScopeAdminPass1!", false, true, true)
		adminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "scope-admin@example.test", "ScopeAdminPass1!", nil)

		targetID := seedLocalUserWithActiveTOTP(t, db, "scope-target@example.test", "Scope Target", "ScopeTargetPass1!", true, false, "XN4DOIDIW3XSJSME7ZVGXQWHYK74O2N5DZ5JGA7XDJI2XZSFFGJA")
		incidentAdminID := seedLocalUserFlags(t, db, "incident-admin@example.test", "Incident Admin", "IncidentAdminPass1!", false, false, true)
		incidentAdminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "incident-admin@example.test", "IncidentAdminPass1!", nil)

		incident := createIncidentResource(t, server, adminLogin.Session, adminLogin.CSRF, map[string]any{
			"client_txn_id": "txn-authentication-scope-incident",
			"incident_key":  "IR-AUTHENTICATION-SCOPE",
			"title":         "Authentication Scope",
		})
		incidentID := incident["incident_id"].(string)
		createIncidentMembership(t, server, incidentID, adminLogin.Session, adminLogin.CSRF, map[string]any{
			"client_txn_id": "txn-authentication-scope-membership",
			"email":         "incident-admin@example.test",
			"role":          "admin",
		})

		for _, path := range []string{
			"/api/v1/users/" + targetID + "/password/reset",
			"/api/v1/users/" + targetID + "/mfa/totp/reset",
			"/api/v1/users/" + targetID + "/sessions/revoke-all",
		} {
			var body map[string]any
			switch path {
			case "/api/v1/users/" + targetID + "/password/reset":
				body = map[string]any{
					"base_user_version": 1,
					"client_txn_id":     "txn-incident-admin-password-reset",
					"new_password":      "ScopeTargetChanged1!",
					"reason":            "incident admin denied",
				}
			case "/api/v1/users/" + targetID + "/mfa/totp/reset":
				body = map[string]any{
					"base_user_version": 1,
					"client_txn_id":     "txn-incident-admin-totp-reset",
					"reason":            "incident admin denied",
				}
			default:
				body = map[string]any{
					"client_txn_id": "txn-incident-admin-revoke-all",
					"reason":        "incident admin denied",
				}
			}
			beforeDenied := observeUserAdministration(t, db, targetID, incidentAdminID)
			resp := httptestx.DoJSON(t, http.DefaultClient,
				http.MethodPost,
				server.HTTP.URL+path,
				body,
				httptestx.WithCookies(incidentAdminLogin.Session, incidentAdminLogin.CSRF),
				httptestx.WithHeader(authn.CSRFHeaderName, incidentAdminLogin.CSRF.Value),
			)
			httptestx.RequireErrorEnvelope(t, resp, http.StatusForbidden, "authorization_denied")
			beforeDenied.requireUnchanged(t, observeUserAdministration(t, db, targetID, incidentAdminID))
		}

		passwordReset := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/password/reset", map[string]any{
			"base_user_version": 1,
			"client_txn_id":     "txn-authentication-admin-audit-password-reset",
			"new_password":      "ScopeTargetChanged1!",
			"reason":            "deployment admin reset",
		}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
		httptestx.RequireSuccessEnvelope(t, passwordReset, http.StatusOK)

		events := lookupUserAuditEvents(t, db, targetID)
		event := requireAuditEventBySource(t, events, "users.password.reset")
		auditassert.RequireMutationAttribution(t, auditassert.MutationAttribution{
			ActorUserID: event.ActorUserID,
			Source:      event.EventSource,
			ClientTxnID: event.ClientTxnID,
			RequestID:   event.RequestID,
			CreatedAt:   event.CreatedAt,
		}, adminID, "users.password.reset", "txn-authentication-admin-audit-password-reset")
		securityassert.RequireSecretSafePayload(t, event.Before, forbiddenSecretKeys())
		securityassert.RequireSecretSafePayload(t, event.After, forbiddenSecretKeys())
		if event.RequestID != passwordReset.Header.Get(httpapi.RequestIDHeader) {
			t.Fatal("administrative audit request ID differs from the response")
		}
		if got := event.After["user_version"]; got != float64(2) {
			t.Fatalf("unexpected users.password.reset after_json: %#v", event.After)
		}
		if got := queryCount(t, db, `SELECT COUNT(*) FROM incident_memberships WHERE incident_id::text = $1 AND user_id::text = $2 AND role = 'admin'`, incidentID, incidentAdminID); got != 1 {
			t.Fatalf("expected incident admin membership to remain incident-scoped, got %d", got)
		}
	})

	t.Run("totp reset and revoke-all write safe deployment-admin audit records", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-i-1-05-audit-events")
		defer db.Close()

		adminID := seedLocalUserFlags(t, db, "audit-events-admin@example.test", "Audit Events Admin", "AuditEventsAdmin1!", false, true, true)
		adminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "audit-events-admin@example.test", "AuditEventsAdmin1!", nil)

		totpTargetID := seedLocalUserWithActiveTOTP(t, db, "audit-events-totp@example.test", "Audit Events TOTP", "AuditEventsTotp1!", true, false, "HBPQNSXK47RG42VSTSZPSWMRNG6AM5G6WBCW6RWHKVPDZ2J7PRWQ")
		revokeTargetID := seedLocalUserWithActiveTOTP(t, db, "audit-events-revoke@example.test", "Audit Events Revoke", "AuditEventsRevoke1!", true, false, "I76DOTTEYB2O7I3HLEI6W3UYPEWKKV45RIGOEWI7VB7Y3FRFRR2Q")

		totpReset := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+totpTargetID+"/mfa/totp/reset", map[string]any{
			"base_user_version": 1,
			"client_txn_id":     "txn-authentication-admin-audit-totp-reset",
			"reason":            "deployment admin totp reset",
		}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
		httptestx.RequireSuccessEnvelope(t, totpReset, http.StatusOK)

		revokeAll := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+revokeTargetID+"/sessions/revoke-all", map[string]any{
			"client_txn_id": "txn-authentication-admin-audit-revoke-all",
			"reason":        "deployment admin revoke all",
		}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
		httptestx.RequireSuccessEnvelope(t, revokeAll, http.StatusOK)

		totpEvents := lookupUserAuditEvents(t, db, totpTargetID)
		totpEvent := requireAuditEventBySource(t, totpEvents, "users.totp.reset")
		auditassert.RequireMutationAttribution(t, auditassert.MutationAttribution{
			ActorUserID: totpEvent.ActorUserID,
			Source:      totpEvent.EventSource,
			ClientTxnID: totpEvent.ClientTxnID,
			RequestID:   totpEvent.RequestID,
			CreatedAt:   totpEvent.CreatedAt,
		}, adminID, "users.totp.reset", "txn-authentication-admin-audit-totp-reset")
		securityassert.RequireSecretSafePayload(t, totpEvent.Before, forbiddenSecretKeys())
		securityassert.RequireSecretSafePayload(t, totpEvent.After, forbiddenSecretKeys())
		if totpEvent.RequestID != totpReset.Header.Get(httpapi.RequestIDHeader) {
			t.Fatal("administrative audit request ID differs from the response")
		}
		if got := totpEvent.After["user_version"]; got != float64(2) {
			t.Fatalf("unexpected users.totp.reset after_json: %#v", totpEvent.After)
		}

		revokeEvents := lookupUserAuditEvents(t, db, revokeTargetID)
		revokeEvent := requireAuditEventBySource(t, revokeEvents, "users.sessions.revoke_all")
		auditassert.RequireMutationAttribution(t, auditassert.MutationAttribution{
			ActorUserID: revokeEvent.ActorUserID,
			Source:      revokeEvent.EventSource,
			ClientTxnID: revokeEvent.ClientTxnID,
			RequestID:   revokeEvent.RequestID,
			CreatedAt:   revokeEvent.CreatedAt,
		}, adminID, "users.sessions.revoke_all", "txn-authentication-admin-audit-revoke-all")
		securityassert.RequireSecretSafePayload(t, revokeEvent.Before, forbiddenSecretKeys())
		securityassert.RequireSecretSafePayload(t, revokeEvent.After, forbiddenSecretKeys())
		if revokeEvent.RequestID != revokeAll.Header.Get(httpapi.RequestIDHeader) {
			t.Fatal("administrative audit request ID differs from the response")
		}
		if _, ok := revokeEvent.After["revoked_at"].(string); !ok {
			t.Fatalf("unexpected users.sessions.revoke_all after_json: %#v", revokeEvent.After)
		}
	})
}

func TestUserCreateReplayReturnsOriginalCommittedResource_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)

	server, db := startServer(t, runtime, "authentication-i-1-03-create-replay")
	defer db.Close()

	adminID := seedLocalUserFlags(t, db, "create-replay-admin@example.test", "Create Replay Admin", "CreateReplayAdmin1!", false, true, true)
	adminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "create-replay-admin@example.test", "CreateReplayAdmin1!", nil)

	createRequest := map[string]any{
		"client_txn_id":    "txn-user-create-replay",
		"auth_kind":        "local",
		"email":            "create-replay-target@example.test",
		"display_name":     "Create Replay Target",
		"initial_password": "CreateReplayTarget1!",
		"mfa_required":     false,
	}
	createResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/users",
		createRequest,
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	createData := httptestx.RequireSuccessEnvelope(t, createResp, http.StatusCreated)["data"].(map[string]any)
	targetUserID := createData["user_id"].(string)

	requireCurrentPasswordHash(t, queryUserPasswordHash(t, db, targetUserID), "CreateReplayTarget1!", "WrongCreateReplay1!")

	idempotency := lookupRouteIdempotency(t, db, "users.create", adminID, "actor", "txn-user-create-replay")
	if idempotency.StatusCode != http.StatusCreated {
		t.Fatalf("unexpected users.create idempotency status_code: got %d want %d", idempotency.StatusCode, http.StatusCreated)
	}
	requireJSONEquivalent(t, idempotency.Response, createData)
	securityassert.RequireSecretSafePayload(t, idempotency.Response, forbiddenSecretKeys())

	replayResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/users",
		createRequest,
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	replayData := httptestx.RequireSuccessEnvelope(t, replayResp, http.StatusOK)["data"].(map[string]any)
	requireJSONEquivalent(t, replayData, createData)

	divergentResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/users",
		map[string]any{
			"client_txn_id":    "txn-user-create-replay",
			"auth_kind":        "local",
			"email":            "create-replay-target@example.test",
			"display_name":     "Create Replay Target Divergent",
			"initial_password": "CreateReplayTarget1!",
			"mfa_required":     false,
		},
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	httptestx.RequireErrorEnvelope(t, divergentResp, http.StatusConflict, "client_txn_conflict")

	patchResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPatch,
		server.HTTP.URL+"/api/v1/users/"+targetUserID,
		map[string]any{
			"base_user_version": 1,
			"display_name":      "Create Replay Mutated",
		},
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	httptestx.RequireSuccessEnvelope(t, patchResp, http.StatusOK)

	replayAfterPatchResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/users",
		createRequest,
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	replayAfterPatchData := httptestx.RequireSuccessEnvelope(t, replayAfterPatchResp, http.StatusOK)["data"].(map[string]any)
	requireJSONEquivalent(t, replayAfterPatchData, createData)

	if got := queryCount(t, db, `SELECT COUNT(*) FROM route_idempotency WHERE route_key = $1 AND actor_user_id::text = $2 AND scope_key = $3 AND client_txn_id = $4`, "users.create", adminID, "actor", "txn-user-create-replay"); got != 1 {
		t.Fatalf("expected one users.create route_idempotency row, got %d", got)
	}
	if got := queryCount(t, db, `SELECT COUNT(*) FROM users WHERE email = $1`, "create-replay-target@example.test"); got != 1 {
		t.Fatalf("expected one created user row, got %d", got)
	}
	assertConcurrentLocalReceipts(t, runtime, "create")
}

func TestPasswordChangeReplayAndStoredPayload_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)

	server, db := startServer(t, runtime, "authentication-i-1-04-password-change-replay")
	defer db.Close()

	userID := seedLocalUserWithActiveTOTP(t, db, "password-replay@example.test", "Password Replay", "PasswordReplay1!", true, false, "ZILKBF5BZGY567F262KQMFGNYPCBREN3OKX65SN4EMQ7ZDSSMBOA")
	initialLogin := flowtest.LoginLocalUserWithSecondFactor(t, server.HTTP.Client(), server.HTTP.URL, "password-replay@example.test", "PasswordReplay1!", flowtest.GenerateTOTPCode(t, "ZILKBF5BZGY567F262KQMFGNYPCBREN3OKX65SN4EMQ7ZDSSMBOA"))
	sessionCookie := initialLogin.Session
	csrfCookie := initialLogin.CSRF

	changeRequest := map[string]any{
		"client_txn_id":    "txn-password-change-replay",
		"current_password": "PasswordReplay1!",
		"new_password":     "PasswordReplayChanged1!",
		"second_factor": map[string]any{
			"kind": "totp",
			"assertion": map[string]any{
				"code": flowtest.GenerateTOTPCode(t, "ZILKBF5BZGY567F262KQMFGNYPCBREN3OKX65SN4EMQ7ZDSSMBOA"),
			},
		},
	}
	changeResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/auth/password/change",
		changeRequest,
		httptestx.WithCookies(sessionCookie, csrfCookie),
		httptestx.WithHeader(authn.CSRFHeaderName, csrfCookie.Value),
	)
	changeData := httptestx.RequireSuccessEnvelope(t, changeResp, http.StatusOK)["data"].(map[string]any)

	requireCurrentPasswordHash(t, queryUserPasswordHash(t, db, userID), "PasswordReplayChanged1!", "PasswordReplay1!")

	idempotency := lookupRouteIdempotency(t, db, "auth.password.change", userID, "actor", "txn-password-change-replay")
	if idempotency.StatusCode != http.StatusOK {
		t.Fatalf("unexpected auth.password.change idempotency status_code: got %d want %d", idempotency.StatusCode, http.StatusOK)
	}
	requireJSONEquivalent(t, idempotency.Response, changeData)
	securityassert.RequireSecretSafePayload(t, idempotency.Response, forbiddenSecretKeys())

	replayLogin := flowtest.LoginLocalUserWithSecondFactor(t, server.HTTP.Client(), server.HTTP.URL, "password-replay@example.test", "PasswordReplayChanged1!", flowtest.GenerateTOTPCode(t, "ZILKBF5BZGY567F262KQMFGNYPCBREN3OKX65SN4EMQ7ZDSSMBOA"))
	beforeReplay := observeUserAdministration(t, db, userID, userID)
	replayResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/auth/password/change",
		changeRequest,
		httptestx.WithCookies(replayLogin.Session, replayLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, replayLogin.CSRF.Value),
	)
	replayData := httptestx.RequireSuccessEnvelope(t, replayResp, http.StatusOK)["data"].(map[string]any)
	requireJSONEquivalent(t, replayData, changeData)
	if len(replayResp.Header.Values("Set-Cookie")) != 0 {
		t.Fatal("committed replay must not mutate later-session cookies")
	}
	beforeReplay.requireUnchanged(t, observeUserAdministration(t, db, userID, userID))
	inspection := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet,
		server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(replayLogin.Session))
	inspectionData := httptestx.RequireSuccessEnvelope(t, inspection, http.StatusOK)["data"].(map[string]any)
	if inspectionData["user_id"] != userID {
		t.Fatal("committed replay must preserve the later authenticated session")
	}

	divergentLogin := flowtest.LoginLocalUserWithSecondFactor(t, server.HTTP.Client(), server.HTTP.URL, "password-replay@example.test", "PasswordReplayChanged1!", flowtest.GenerateTOTPCode(t, "ZILKBF5BZGY567F262KQMFGNYPCBREN3OKX65SN4EMQ7ZDSSMBOA"))
	divergentResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/auth/password/change",
		map[string]any{
			"client_txn_id":    "txn-password-change-replay",
			"current_password": "PasswordReplay1!",
			"new_password":     "PasswordReplayChanged2!",
			"second_factor": map[string]any{
				"kind": "totp",
				"assertion": map[string]any{
					"code": flowtest.GenerateTOTPCode(t, "ZILKBF5BZGY567F262KQMFGNYPCBREN3OKX65SN4EMQ7ZDSSMBOA"),
				},
			},
		},
		httptestx.WithCookies(divergentLogin.Session, divergentLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, divergentLogin.CSRF.Value),
	)
	httptestx.RequireErrorEnvelope(t, divergentResp, http.StatusConflict, "client_txn_conflict")

	if got := queryCount(t, db, `SELECT COUNT(*) FROM route_idempotency WHERE route_key = $1 AND actor_user_id::text = $2 AND scope_key = $3 AND client_txn_id = $4`, "auth.password.change", userID, "actor", "txn-password-change-replay"); got != 1 {
		t.Fatalf("expected one auth.password.change route_idempotency row, got %d", got)
	}
	assertConcurrentLocalReceipts(t, runtime, "password-change")
}

func TestAdminPasswordResetReplayReturnsOriginalCommittedResource_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)

	server, db := startServer(t, runtime, "authentication-i-1-05-password-reset-replay")
	defer db.Close()

	adminID := seedLocalUserFlags(t, db, "admin-password-replay@example.test", "Admin Password Replay", "AdminPasswordReplay1!", false, true, true)
	adminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "admin-password-replay@example.test", "AdminPasswordReplay1!", nil)
	targetUserID := seedLocalUser(t, db, "target-password-replay@example.test", "Target Password Replay", "TargetPasswordReplay1!", false)
	scopeKey := targetUserID

	resetRequest := map[string]any{
		"base_user_version": 1,
		"client_txn_id":     "txn-admin-password-replay",
		"new_password":      "TargetPasswordReplayChanged1!",
		"reason":            "  admin reset replay  ",
	}
	resetResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/users/"+targetUserID+"/password/reset",
		resetRequest,
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	resetData := httptestx.RequireSuccessEnvelope(t, resetResp, http.StatusOK)["data"].(map[string]any)

	requireCurrentPasswordHash(t, queryUserPasswordHash(t, db, targetUserID), "TargetPasswordReplayChanged1!", "TargetPasswordReplay1!")

	idempotency := lookupRouteIdempotency(t, db, "users.password.reset", adminID, scopeKey, "txn-admin-password-replay")
	if idempotency.StatusCode != http.StatusOK {
		t.Fatalf("unexpected users.password.reset idempotency status_code: got %d want %d", idempotency.StatusCode, http.StatusOK)
	}
	requireJSONEquivalent(t, idempotency.Response, resetData)
	securityassert.RequireSecretSafePayload(t, idempotency.Response, forbiddenSecretKeys())

	resetRequest["reason"] = "admin reset replay"
	replayResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/users/"+targetUserID+"/password/reset",
		resetRequest,
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	replayData := httptestx.RequireSuccessEnvelope(t, replayResp, http.StatusOK)["data"].(map[string]any)
	requireJSONEquivalent(t, replayData, resetData)

	divergentResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/users/"+targetUserID+"/password/reset",
		map[string]any{
			"base_user_version": 1,
			"client_txn_id":     "txn-admin-password-replay",
			"new_password":      "TargetPasswordReplayChanged2!",
			"reason":            "admin reset replay divergent",
		},
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	httptestx.RequireErrorEnvelope(t, divergentResp, http.StatusConflict, "client_txn_conflict")

	patchResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPatch,
		server.HTTP.URL+"/api/v1/users/"+targetUserID,
		map[string]any{
			"base_user_version": 2,
			"display_name":      "Target Password Replay Mutated",
		},
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	httptestx.RequireSuccessEnvelope(t, patchResp, http.StatusOK)

	replayAfterPatchResp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/users/"+targetUserID+"/password/reset",
		resetRequest,
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	replayAfterPatchData := httptestx.RequireSuccessEnvelope(t, replayAfterPatchResp, http.StatusOK)["data"].(map[string]any)
	requireJSONEquivalent(t, replayAfterPatchData, resetData)

	if got := queryCount(t, db, `SELECT COUNT(*) FROM route_idempotency WHERE route_key = $1 AND actor_user_id::text = $2 AND scope_key = $3 AND client_txn_id = $4`, "users.password.reset", adminID, scopeKey, "txn-admin-password-replay"); got != 1 {
		t.Fatalf("expected one users.password.reset route_idempotency row, got %d", got)
	}
	assertConcurrentLocalReceipts(t, runtime, "password-reset")
}

func TestAdminTOTPResetAndRevokeAllReplay_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)

	t.Run("totp reset replays the original response and rejects divergent reuse", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-i-1-05-totp-reset-replay")
		defer db.Close()

		adminID := seedLocalUserFlags(t, db, "admin-totp-replay@example.test", "Admin TOTP Replay", "AdminTotpReplay1!", false, true, true)
		adminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "admin-totp-replay@example.test", "AdminTotpReplay1!", nil)
		targetUserID := seedLocalUserWithActiveTOTP(t, db, "target-totp-replay@example.test", "Target TOTP Replay", "TargetTotpReplay1!", true, false, "Y3P3AV7KBVADLGZFAWIA3NR2HBSCS3FCPTWCF56FHC2ZBVSJC2WA")
		scopeKey := targetUserID

		resetRequest := map[string]any{
			"base_user_version": 1,
			"client_txn_id":     "txn-admin-totp-replay",
			"reason":            "  admin totp replay  ",
		}
		resetResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			server.HTTP.URL+"/api/v1/users/"+targetUserID+"/mfa/totp/reset",
			resetRequest,
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		resetData := httptestx.RequireSuccessEnvelope(t, resetResp, http.StatusOK)["data"].(map[string]any)

		idempotency := lookupRouteIdempotency(t, db, "users.totp.reset", adminID, scopeKey, "txn-admin-totp-replay")
		if idempotency.StatusCode != http.StatusOK {
			t.Fatalf("unexpected users.totp.reset idempotency status_code: got %d want %d", idempotency.StatusCode, http.StatusOK)
		}
		requireJSONEquivalent(t, idempotency.Response, resetData)
		securityassert.RequireSecretSafePayload(t, idempotency.Response, forbiddenSecretKeys())

		resetRequest["reason"] = "admin totp replay"
		replayResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			server.HTTP.URL+"/api/v1/users/"+targetUserID+"/mfa/totp/reset",
			resetRequest,
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		replayData := httptestx.RequireSuccessEnvelope(t, replayResp, http.StatusOK)["data"].(map[string]any)
		requireJSONEquivalent(t, replayData, resetData)

		divergentResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			server.HTTP.URL+"/api/v1/users/"+targetUserID+"/mfa/totp/reset",
			map[string]any{
				"base_user_version": 1,
				"client_txn_id":     "txn-admin-totp-replay",
				"reason":            "admin totp replay divergent",
			},
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		httptestx.RequireErrorEnvelope(t, divergentResp, http.StatusConflict, "client_txn_conflict")

		if got := queryCount(t, db, `SELECT COUNT(*) FROM route_idempotency WHERE route_key = $1 AND actor_user_id::text = $2 AND scope_key = $3 AND client_txn_id = $4`, "users.totp.reset", adminID, scopeKey, "txn-admin-totp-replay"); got != 1 {
			t.Fatalf("expected one users.totp.reset route_idempotency row, got %d", got)
		}
	})

	t.Run("revoke-all replays the original response and rejects divergent reuse", func(t *testing.T) {
		server, db := startServer(t, runtime, "authentication-i-1-05-revoke-all-replay")
		defer db.Close()

		adminID := seedLocalUserFlags(t, db, "admin-revoke-replay@example.test", "Admin Revoke Replay", "AdminRevokeReplay1!", false, true, true)
		adminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "admin-revoke-replay@example.test", "AdminRevokeReplay1!", nil)
		targetUserID := seedLocalUser(t, db, "target-revoke-replay@example.test", "Target Revoke Replay", "TargetRevokeReplay1!", false)
		targetLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "target-revoke-replay@example.test", "TargetRevokeReplay1!", nil)
		if targetLogin.Session == nil {
			t.Fatal("expected target session cookie before revoke-all")
		}
		scopeKey := targetUserID

		revokeRequest := map[string]any{
			"client_txn_id": "txn-admin-revoke-replay",
			"reason":        "  admin revoke replay  ",
		}
		revokeResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			server.HTTP.URL+"/api/v1/users/"+targetUserID+"/sessions/revoke-all",
			revokeRequest,
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		revokeData := httptestx.RequireSuccessEnvelope(t, revokeResp, http.StatusOK)["data"].(map[string]any)

		idempotency := lookupRouteIdempotency(t, db, "users.sessions.revoke_all", adminID, scopeKey, "txn-admin-revoke-replay")
		if idempotency.StatusCode != http.StatusOK {
			t.Fatalf("unexpected users.sessions.revoke_all idempotency status_code: got %d want %d", idempotency.StatusCode, http.StatusOK)
		}
		requireJSONEquivalent(t, idempotency.Response, revokeData)
		securityassert.RequireSecretSafePayload(t, idempotency.Response, forbiddenSecretKeys())

		revokeRequest["reason"] = "admin revoke replay"
		replayResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			server.HTTP.URL+"/api/v1/users/"+targetUserID+"/sessions/revoke-all",
			revokeRequest,
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		replayData := httptestx.RequireSuccessEnvelope(t, replayResp, http.StatusOK)["data"].(map[string]any)
		requireJSONEquivalent(t, replayData, revokeData)

		divergentResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			server.HTTP.URL+"/api/v1/users/"+targetUserID+"/sessions/revoke-all",
			map[string]any{
				"client_txn_id": "txn-admin-revoke-replay",
				"reason":        "admin revoke replay divergent",
			},
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		httptestx.RequireErrorEnvelope(t, divergentResp, http.StatusConflict, "client_txn_conflict")

		if got := queryCount(t, db, `SELECT COUNT(*) FROM route_idempotency WHERE route_key = $1 AND actor_user_id::text = $2 AND scope_key = $3 AND client_txn_id = $4`, "users.sessions.revoke_all", adminID, scopeKey, "txn-admin-revoke-replay"); got != 1 {
			t.Fatalf("expected one users.sessions.revoke_all route_idempotency row, got %d", got)
		}
	})
	assertConcurrentLocalReceipts(t, runtime, "totp-reset")
	assertConcurrentLocalReceipts(t, runtime, "revoke-all")
}

type sessionRow struct {
	authenticatedAt          time.Time
	sessionID                string
	lastQualifyingActivityAt time.Time
	idleExpiresAt            time.Time
	absoluteExpiresAt        time.Time
	sessionExpiresAt         time.Time
	revokedAt                sql.NullTime
	revokeReasonCode         sql.NullString
}

func startServer(t testing.TB, runtime *appsupport.Runtime, prefix string) (*appserver.Server, *sql.DB) {
	return startServerWithExtensionClaims(t, runtime, prefix, false)
}

func startEnterpriseServer(t testing.TB, runtime *appsupport.Runtime, prefix string) (*appserver.Server, *sql.DB) {
	return startServerWithExtensionClaims(t, runtime, prefix, true)
}

func startServerWithExtensionClaims(
	t testing.TB,
	runtime *appsupport.Runtime,
	prefix string,
	enterpriseClaimed bool,
) (*appserver.Server, *sql.DB) {
	t.Helper()
	harness := startServerHarness(t, runtime, prefix, enterpriseClaimed)
	return harness.Server, harness.DB
}

func startServerHarness(t testing.TB, runtime *appsupport.Runtime, prefix string, enterpriseClaimed bool) *appsupport.ServerHarness {
	t.Helper()

	env := map[string]string{}
	if enterpriseClaimed {
		env["CARTULARY__ENTERPRISE_AUTHENTICATION__CLAIMED"] = "true"
		env["CARTULARY__ENTERPRISE_AUTHENTICATION__PROVIDER_MANIFEST_PATH"] = fixtures.Path("enterprise-auth", "empty.json")
	}
	deps := httpapi.DependencySet{
		ModuleOverrides: map[string]any{
			auth.EnterpriseProtocolOverrideKey: enterpriseauthtest.DeterministicProtocol(),
		},
	}
	return runtime.StartServer(t, appsupport.ServerOptions{Prefix: prefix, Dependencies: deps, Env: env, TestRouteMode: appserver.TestRouteModeHarnessOwned})
}

func seedLocalUser(t testing.TB, db *sql.DB, email string, displayName string, password string, mfaRequired bool) string {
	t.Helper()

	hash, err := authn.HashPassword(context.Background(), password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	var userID string
	if err := db.QueryRowContext(context.Background(), `
INSERT INTO users (email, display_name, password_hash, mfa_required, is_active, is_deployment_admin)
VALUES ($1, $2, $3, $4, true, false)
RETURNING id::text
`, email, displayName, hash, mfaRequired).Scan(&userID); err != nil {
		t.Fatalf("seed local user: %v", err)
	}
	return userID
}

func seedLocalUserFlags(t testing.TB, db *sql.DB, email string, displayName string, password string, mfaRequired bool, isDeploymentAdmin bool, isActive bool) string {
	t.Helper()

	hash, err := authn.HashPassword(context.Background(), password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	var userID string
	if err := db.QueryRowContext(context.Background(), `
INSERT INTO users (email, display_name, password_hash, mfa_required, is_active, is_deployment_admin)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id::text
`, email, displayName, hash, mfaRequired, isActive, isDeploymentAdmin).Scan(&userID); err != nil {
		t.Fatalf("seed local user with flags: %v", err)
	}
	return userID
}

func seedLocalUserWithActiveTOTP(t testing.TB, db *sql.DB, email string, displayName string, password string, mfaRequired bool, isDeploymentAdmin bool, secretBase32 string) string {
	t.Helper()

	hash, err := authn.HashPassword(context.Background(), password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	keys, err := authn.LoadMasterKeys(nil)
	if err != nil {
		t.Fatalf("load auth master keys: %v", err)
	}
	secretBytes, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secretBase32)
	if err != nil {
		t.Fatalf("decode base32 totp secret: %v", err)
	}
	userID := uuid.New()
	envelope, err := authn.SealSecret(keys, authn.SecretBinding{Purpose: authn.ActiveTOTPSecret, RecordID: userID, SubjectID: userID}, secretBytes)
	if err != nil {
		t.Fatalf("encrypt totp secret: %v", err)
	}

	var returnedID string
	if err := db.QueryRowContext(context.Background(), `
INSERT INTO users (id, email, display_name, password_hash, mfa_required, is_active, is_deployment_admin, totp_enrolled_at, totp_secret_envelope)
VALUES ($1, $2, $3, $4, $5, true, $6, now(), $7)
RETURNING id::text
`, userID, email, displayName, hash, mfaRequired, isDeploymentAdmin, envelope).Scan(&returnedID); err != nil {
		t.Fatalf("seed local user with totp: %v", err)
	}
	return returnedID
}

func requireCookieCSRFRejected(t testing.TB, server *appserver.Server, method, path string, body any, session, csrf *http.Cookie) {
	t.Helper()
	response := httptestx.DoJSON(t, http.DefaultClient, method, server.HTTP.URL+path, body, httptestx.WithCookies(session, csrf))
	httptestx.RequireErrorEnvelope(t, response, http.StatusForbidden, "csrf_verification_failed")
}

func requireInvalidAuthField(t testing.TB, response *http.Response, field string) {
	t.Helper()
	body := httptestx.RequireErrorEnvelope(t, response, http.StatusBadRequest, "invalid_auth_request")
	if got := body["error"].(map[string]any)["details"].(map[string]any)["field"]; got != field {
		t.Fatalf("invalid auth field: got %v want %s", got, field)
	}
}

func querySessionRow(t testing.TB, db *sql.DB, userID string) sessionRow {
	t.Helper()

	row := querySingleSession(t, db, `SELECT authenticated_at, id::text, last_qualifying_activity_at, idle_expires_at, absolute_expires_at, session_expires_at, revoked_at, revoke_reason_code FROM user_sessions WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`, userID)
	return row
}

func queryLeastRecentlyUsedSessionRow(t testing.TB, db *sql.DB, userID string) sessionRow {
	t.Helper()

	return querySingleSession(
		t,
		db,
		`SELECT authenticated_at, id::text, last_qualifying_activity_at, idle_expires_at, absolute_expires_at, session_expires_at, revoked_at, revoke_reason_code FROM user_sessions WHERE user_id = $1 ORDER BY last_qualifying_activity_at ASC, authenticated_at ASC, id ASC LIMIT 1`,
		userID,
	)
}

func querySessionByID(t testing.TB, db *sql.DB, sessionID string) sessionRow {
	t.Helper()
	return querySingleSession(t, db, `SELECT authenticated_at, id::text, last_qualifying_activity_at, idle_expires_at, absolute_expires_at, session_expires_at, revoked_at, revoke_reason_code FROM user_sessions WHERE id::text = $1`, sessionID)
}

func querySingleSession(t testing.TB, db *sql.DB, query string, args ...any) sessionRow {
	t.Helper()

	var row sessionRow
	if err := db.QueryRowContext(context.Background(), query, args...).Scan(
		&row.authenticatedAt,
		&row.sessionID,
		&row.lastQualifyingActivityAt,
		&row.idleExpiresAt,
		&row.absoluteExpiresAt,
		&row.sessionExpiresAt,
		&row.revokedAt,
		&row.revokeReasonCode,
	); err != nil {
		t.Fatalf("query session row: %v", err)
	}
	return row
}

func queryCount(t testing.TB, db *sql.DB, query string, args ...any) int {
	t.Helper()

	var count int
	if err := db.QueryRowContext(context.Background(), query, args...).Scan(&count); err != nil {
		t.Fatalf("query count: %v", err)
	}
	return count
}

func queryRevokedSessionIDsByReason(t testing.TB, db *sql.DB, userID string, reasonCode string) []string {
	t.Helper()

	rows, err := db.QueryContext(context.Background(), `
SELECT id::text
  FROM user_sessions
 WHERE user_id::text = $1
   AND revoked_at IS NOT NULL
   AND revoke_reason_code = $2
 ORDER BY revoked_at ASC, id ASC
`, userID, reasonCode)
	if err != nil {
		t.Fatalf("query revoked session ids: %v", err)
	}
	defer rows.Close()

	sessionIDs := []string{}
	for rows.Next() {
		var sessionID string
		if err := rows.Scan(&sessionID); err != nil {
			t.Fatalf("scan revoked session id: %v", err)
		}
		sessionIDs = append(sessionIDs, sessionID)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate revoked session ids: %v", err)
	}
	return sessionIDs
}

type auditEventRecord struct {
	EventKind    string
	ActorUserID  string
	TargetUserID string
	EventSource  string
	ReasonCode   string
	ClientTxnID  string
	RequestID    string
	CreatedAt    time.Time
	Before       map[string]any
	After        map[string]any
}

func lookupUserAuditEvents(t testing.TB, db *sql.DB, targetUserID string) []auditEventRecord {
	t.Helper()

	rows, err := db.QueryContext(context.Background(), `
SELECT event_kind,
       actor_user_id::text,
       target_user_id::text,
       event_source,
       reason_code,
       COALESCE(client_txn_id, ''),
       COALESCE(request_id, ''),
       created_at,
       before_json,
       after_json
  FROM deployment_admin_audit_events
 WHERE target_user_id::text = $1
 ORDER BY created_at ASC
`, targetUserID)
	if err != nil {
		t.Fatalf("query user audit events: %v", err)
	}
	defer rows.Close()

	events := make([]auditEventRecord, 0, 4)
	for rows.Next() {
		var (
			record     auditEventRecord
			beforeJSON []byte
			afterJSON  []byte
		)
		if err := rows.Scan(
			&record.EventKind,
			&record.ActorUserID,
			&record.TargetUserID,
			&record.EventSource,
			&record.ReasonCode,
			&record.ClientTxnID,
			&record.RequestID,
			&record.CreatedAt,
			&beforeJSON,
			&afterJSON,
		); err != nil {
			t.Fatalf("scan user audit event: %v", err)
		}
		record.Before = decodeJSONMap(t, beforeJSON)
		record.After = decodeJSONMap(t, afterJSON)
		events = append(events, record)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate user audit events: %v", err)
	}
	return events
}

func formatAuditEventsByReason(t testing.TB, db *sql.DB, targetUserID string, reasonCode string) string {
	t.Helper()

	events := lookupUserAuditEvents(t, db, targetUserID)
	parts := make([]string, 0, len(events))
	for _, event := range events {
		if event.ReasonCode != reasonCode {
			continue
		}
		beforeJSON, err := json.Marshal(event.Before)
		if err != nil {
			t.Fatalf("marshal audit before_json: %v", err)
		}
		afterJSON, err := json.Marshal(event.After)
		if err != nil {
			t.Fatalf("marshal audit after_json: %v", err)
		}
		parts = append(parts, "source="+event.EventSource+" kind="+event.EventKind+" request_id="+event.RequestID+" before="+string(beforeJSON)+" after="+string(afterJSON))
	}
	return strings.Join(parts, "; ")
}

func decodeJSONMap(t testing.TB, payload []byte) map[string]any {
	t.Helper()
	if len(payload) == 0 {
		return map[string]any{}
	}
	var decoded map[string]any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("decode json map: %v", err)
	}
	return decoded
}

func requireAuditEventBySource(t testing.TB, events []auditEventRecord, source string) auditEventRecord {
	t.Helper()
	for _, event := range events {
		if event.EventSource == source {
			return event
		}
	}
	t.Fatalf("expected audit event source %q in %#v", source, events)
	return auditEventRecord{}
}

func createIncidentResource(t testing.TB, server *appserver.Server, sessionCookie *http.Cookie, csrfCookie *http.Cookie, body map[string]any) map[string]any {
	t.Helper()

	resp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/incidents",
		body,
		httptestx.WithCookies(sessionCookie, csrfCookie),
		httptestx.WithHeader(authn.CSRFHeaderName, csrfCookie.Value),
	)
	return httptestx.RequireSuccessEnvelope(t, resp, http.StatusCreated)["data"].(map[string]any)
}

func createIncidentMembership(t testing.TB, server *appserver.Server, incidentID string, sessionCookie *http.Cookie, csrfCookie *http.Cookie, body map[string]any) map[string]any {
	t.Helper()

	resp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/memberships",
		body,
		httptestx.WithCookies(sessionCookie, csrfCookie),
		httptestx.WithHeader(authn.CSRFHeaderName, csrfCookie.Value),
	)
	return httptestx.RequireSuccessEnvelope(t, resp, http.StatusCreated)["data"].(map[string]any)
}

type routeIdempotencyRecord struct {
	StatusCode int
	Response   map[string]any
}

func lookupRouteIdempotency(t testing.TB, db *sql.DB, routeKey string, actorUserID string, scopeKey string, clientTxnID string) routeIdempotencyRecord {
	t.Helper()

	var (
		record       routeIdempotencyRecord
		responseJSON []byte
	)
	if err := db.QueryRowContext(context.Background(), `
SELECT status_code, response_json
  FROM route_idempotency
 WHERE route_key = $1
   AND actor_user_id::text = $2
   AND scope_key = $3
   AND client_txn_id = $4
`, routeKey, actorUserID, scopeKey, clientTxnID).Scan(&record.StatusCode, &responseJSON); err != nil {
		t.Fatalf("lookup route idempotency: %v", err)
	}
	record.Response = decodeJSONMap(t, responseJSON)
	return record
}

func queryUserPasswordHash(t testing.TB, db *sql.DB, userID string) string {
	t.Helper()

	var passwordHash string
	if err := db.QueryRowContext(context.Background(), `
SELECT password_hash
  FROM users
 WHERE id::text = $1
`, userID).Scan(&passwordHash); err != nil {
		t.Fatalf("query user password hash: %v", err)
	}
	return passwordHash
}

func requireCurrentPasswordHash(t testing.TB, passwordHash string, acceptedPassword string, rejectedPassword string) {
	t.Helper()

	if !strings.HasPrefix(passwordHash, "pbkdf2-sha256$v=1$i=600000$") {
		t.Fatalf("expected PBKDF2 password hash, got %q", passwordHash)
	}
	accepted, err := authn.VerifyPasswordHash(context.Background(), passwordHash, acceptedPassword)
	if err != nil {
		t.Fatalf("verify accepted password hash: %v", err)
	}
	if !accepted {
		t.Fatalf("expected password hash to accept %q", acceptedPassword)
	}
	rejected, err := authn.VerifyPasswordHash(context.Background(), passwordHash, rejectedPassword)
	if err != nil {
		t.Fatalf("verify rejected password hash: %v", err)
	}
	if rejected {
		t.Fatalf("expected password hash to reject %q", rejectedPassword)
	}
}

func requireJSONEquivalent(t testing.TB, got any, want any) {
	t.Helper()

	gotJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal got json: %v", err)
	}
	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal want json: %v", err)
	}
	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("unexpected json payload:\n got: %s\nwant: %s", gotJSON, wantJSON)
	}
}

func forbiddenSecretKeys() []string {
	return []string{
		"password_hash",
		"initial_password",
		"current_password",
		"new_password",
		"bootstrap_token",
		"secret_base32",
		"otpauth_uri",
	}
}
