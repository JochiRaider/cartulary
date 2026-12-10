package harnessruntime

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/bootstrap"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/configtest"
	"github.com/JochiRaider/cartulary/internal/testutil/fixtures"
	"github.com/JochiRaider/cartulary/internal/testutil/httpapiextensions"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
)

const testRuntimeResetToken = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFG"

func TestTestRuntimeIdentityRouteDisabledByDefault(t *testing.T) {
	server := startTestRuntimeIdentityServer(t, map[string]string{}, RegisterTestRuntimeIdentityRoute())
	resp := doTestRuntimeResetRequest(t, server.Client(), newTestRuntimeResetJSONRequest(t, http.MethodGet, server.URL+"/api/v1/test/runtime/identity", nil))
	defer resp.Body.Close()
	requireTestRuntimeResetStatus(t, resp, http.StatusNotFound)
}

func TestTestRuntimeIdentityRouteRequiresHarnessAuthorization(t *testing.T) {
	server := startTestRuntimeIdentityServer(t, testRuntimeEnabledEnv(), RegisterTestRuntimeIdentityRoute())

	missing := doTestRuntimeResetRequest(t, server.Client(), newTestRuntimeResetJSONRequest(t, http.MethodGet, server.URL+"/api/v1/test/runtime/identity", nil))
	requireTestRuntimeResetErrorEnvelope(t, missing, http.StatusForbidden, "test_route_forbidden")

	wrong := newTestRuntimeResetJSONRequest(t, http.MethodGet, server.URL+"/api/v1/test/runtime/identity", nil)
	wrong.Header.Set(testRouteTokenHeader, "ABCDEFGabcdefghijklmnopqrstuvwxyz0123456789")
	requireTestRuntimeResetErrorEnvelope(t, doTestRuntimeResetRequest(t, server.Client(), wrong), http.StatusForbidden, "test_route_forbidden")

	success := doTestRuntimeResetRequest(t, server.Client(), authorizeTestRuntimeResetRequest(newTestRuntimeResetJSONRequest(t, http.MethodGet, server.URL+"/api/v1/test/runtime/identity", nil)))
	body := requireTestRuntimeResetSuccessEnvelope(t, success, http.StatusOK)
	data := body["data"].(map[string]any)
	if data["schema_id"] != testRuntimeIdentitySchemaID || data["runtime_marker"] != testRuntimeMarkerValue || data["test_routes_enabled"] != true {
		t.Fatalf("unexpected runtime identity: %#v", data)
	}
	if _, ok := data["server_pid"].(float64); !ok {
		t.Fatalf("identity route must report server_pid: %#v", data)
	}
	requireNoPermissiveTestRuntimeCORS(t, success)
}

func TestTestRuntimeIdentityRouteRejectsNonHarnessOriginAndHost(t *testing.T) {
	guard := httpapi.TestRouteGuard{
		Token:        testRuntimeResetToken,
		ExpectedHost: "127.0.0.1:8080",
		AllowedOrigins: map[string]struct{}{
			"http://127.0.0.1:8080": {},
			"http://127.0.0.1:4173": {},
		},
	}

	for _, tc := range []struct {
		name   string
		host   string
		origin string
	}{
		{name: "wrong-host", host: "evil.example.test", origin: "http://127.0.0.1:4173"},
		{name: "missing-origin", host: "127.0.0.1:8080"},
		{name: "wrong-origin", host: "127.0.0.1:8080", origin: "http://evil.example.test"},
		{name: "malformed-origin", host: "127.0.0.1:8080", origin: "http://127.0.0.1:4173/path"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := authorizeTestRuntimeResetRequest(newTestRuntimeResetJSONRequest(t, http.MethodGet, "http://127.0.0.1:8080/api/v1/test/runtime/identity", nil))
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			recorder := httptest.NewRecorder()
			guard.ProtectMethod(http.MethodGet, handleTestRuntimeIdentity)(recorder, req)
			requireTestRuntimeResetErrorEnvelope(t, recorder.Result(), http.StatusForbidden, "test_route_forbidden")
		})
	}

	allowed := authorizeTestRuntimeResetRequest(newTestRuntimeResetJSONRequest(t, http.MethodGet, "http://127.0.0.1:8080/api/v1/test/runtime/identity", nil))
	allowed.Host = "127.0.0.1:8080"
	allowed.Header.Set("Origin", "http://127.0.0.1:4173")
	recorder := httptest.NewRecorder()
	guard.ProtectMethod(http.MethodGet, handleTestRuntimeIdentity)(recorder, allowed)
	resp := recorder.Result()
	requireTestRuntimeResetStatus(t, resp, http.StatusOK)
	requireNoPermissiveTestRuntimeCORS(t, resp)
	_ = readTestRuntimeResetJSONBody(t, resp)
}

func TestTestRuntimeIdentityRouteRejectsInvalidHarnessPredicates(t *testing.T) {
	wrongMarker := testRuntimeEnabledEnv()
	wrongMarker[testRuntimeMarkerEnv] = "not-owned"
	requireTestRuntimeIdentityStartupError(t, wrongMarker, "must be \"harness-owned\"")

	weakToken := testRuntimeEnabledEnv()
	weakToken[testRouteTokenEnv] = "short"
	requireTestRuntimeIdentityStartupError(t, weakToken, "must be a visible ASCII token")
}

func TestTestRuntimeResetRouteIsRetired(t *testing.T) {
	server := startTestRuntimeIdentityServer(t, testRuntimeEnabledEnv(), RegisterTestRuntimeIdentityRoute())
	resp := doTestRuntimeResetRequest(t, server.Client(), authorizeTestRuntimeResetRequest(newTestRuntimeResetJSONRequest(t, http.MethodPost, server.URL+"/api/v1/test/runtime/reset", nil)))
	defer resp.Body.Close()
	requireTestRuntimeResetStatus(t, resp, http.StatusNotFound)
}

func TestResetDatabaseRestoresBootstrapAndPreservesMigrationMetadata(t *testing.T) {
	postgresHarness := pgtest.Start(t)
	testDB := postgresHarness.PrepareIsolatedDatabaseT(t, "recovery-reset")
	env := testDB.Env()
	tempRoots := configtest.SetupTempRoots(t)
	for key, value := range tempRoots.Paths {
		env[key] = value
	}
	configtest.BindPostgresEnvToDatabaseRoot(t, tempRoots.Paths["CARTULARY__ROOTS__DATABASE_STORAGE__PATH"], env, postgres.PurposeRuntime)
	env["CARTULARY__BOOTSTRAP__FIRST_ADMIN_MANIFEST_PATH"] = fixtures.Path("bootstrap-admin", "canonical.json")
	cfg := configtest.LoadFixture(t, []string{"config", "valid.toml"}, env).Deployment()

	ctx := context.Background()
	runtimePool, err := storesupport.OpenPostgres(ctx, cfg, env)
	if err != nil {
		t.Fatalf("open runtime database: %v", err)
	}
	t.Cleanup(runtimePool.Close)
	bootstrapSettings := bootstrap.Settings{ManifestPath: cfg.Bootstrap.FirstAdminManifestPath}
	if err := bootstrap.Preflight(ctx, bootstrapSettings, runtimePool.Pool()); err != nil {
		t.Fatalf("bootstrap reset fixture: %v", err)
	}
	recoveryPool, err := postgres.Setup(ctx, postgres.Settings{
		BindingKind:  "managed_service",
		DSN:          env[suiteservices.PostgresDSNEnv],
		Purpose:      postgres.PurposeRecovery,
		ExpectedRole: "cartulary_recovery",
	})
	if err != nil {
		t.Fatalf("open Recovery database: %v", err)
	}
	t.Cleanup(recoveryPool.Close)
	db, err := sql.Open("pgx", testDB.DSN)
	if err != nil {
		t.Fatalf("open reset assertion database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	// The normal fixture is admitted. Prepare the missing-marker scenario
	// explicitly through its migration handle; reset must never stamp it.
	requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM application_crypto_format WHERE format_id = 'cartulary.application_crypto_format.v1'`, 1)
	if _, err := db.ExecContext(ctx, `DELETE FROM application_crypto_format`); err != nil {
		t.Fatalf("prepare missing migration identity: %v", err)
	}
	beforeGooseVersions := requireSQLCount(t, db, `SELECT COUNT(*) FROM goose_db_version`)
	beforeLineage := requireSQLCount(t, db, `SELECT COUNT(*) FROM schema_migration_lineage`)
	catalog, err := recoveryassembly.CurrentRecoveryStateCatalog()
	if err != nil {
		t.Fatal(err)
	}
	plan := DatabaseResetPlan{InspectRecoveryControl: inspectFixtureRecoveryControl, Catalog: catalog, ResolveRebuild: recovery.PostgresDerivedRebuild, RestoreBootstrap: func(ctx context.Context, tx pgx.Tx) error { return bootstrap.PreflightTx(ctx, bootstrapSettings, tx) }}
	storageSnapshot := func() string {
		t.Helper()
		var snapshot string
		err := db.QueryRowContext(ctx, `SELECT jsonb_agg(jsonb_build_array(c.oid, pg_relation_filenode(c.oid)) ORDER BY c.oid)::text
FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
WHERE n.nspname IN ('public','pg_toast') AND c.relkind IN ('r','i','t','S')`).Scan(&snapshot)
		if err != nil {
			t.Fatal(err)
		}
		return snapshot
	}
	beforeStorage := storageSnapshot()
	if _, err := db.ExecContext(ctx, `SELECT setval('record_revisions_revision_id_seq', 12345, true)`); err != nil {
		t.Fatal(err)
	}
	seedTestRuntimeResetRows(t, db)
	// Recovery's target-local control tables survive a reset: a candidate
	// register row recorded before the reset is still there after it.
	if _, err := db.ExecContext(ctx, `INSERT INTO recovery_backup_candidates(backup_set_id, operation_id, allocated_at) VALUES (gen_random_uuid(), gen_random_uuid(), now())`); err != nil {
		t.Fatal(err)
	}
	beforeCandidates := requireSQLCount(t, db, `SELECT COUNT(*) FROM recovery_backup_candidates`)
	// Seed a real host envelope/source so the typed FK is satisfied, then inject
	// a stale derived claim using the fixture's migration handle. Recovery has
	// read/rebuild authority over claims, not arbitrary INSERT authority.
	if _, err := db.ExecContext(ctx, `WITH envelope AS (
 INSERT INTO records(incident_id,record_type,created_by_user_id,updated_by_user_id)
 SELECT incident_id,'host',created_by_user_id,updated_by_user_id FROM records LIMIT 1
 RETURNING *
)
INSERT INTO hosts(record_id,incident_id,display_name,host_state,row_version,created_at,updated_at,created_by_user_id,updated_by_user_id)
SELECT record_id,incident_id,'Reset host','stub',row_version,created_at,updated_at,created_by_user_id,updated_by_user_id FROM envelope;
INSERT INTO entity_active_identifier_claims (incident_id,entity_type,identifier_type,normalized_value,record_id)
SELECT incident_id,'host','hostname','stale-reset-claim',record_id FROM records WHERE record_type='host';
INSERT INTO party_active_key_claims (incident_id,key_kind,normalized_value,party_record_id)
SELECT incident_id,'external_ref','stale-reset-claim',record_id FROM records WHERE record_type='timeline_event';`); err != nil {
		t.Fatal(err)
	}
	result, err := ResetDatabase(ctx, recoveryPool.Pool(), plan)
	if err != nil {
		t.Fatalf("reset database: %v", err)
	}
	if result.TransactionSettlement != "committed" || !result.MigrationMetadataPreserved || !result.BootstrapAdminRestored || result.MutableTableCount != len(result.TablesReset) {
		t.Fatalf("unexpected reset proof: %#v", result)
	}
	if !sortStringsAreStrict(result.TablesReset) {
		t.Fatalf("mutable table proof must be sorted and unique: %#v", result.TablesReset)
	}
	if len(result.TableCounts) != len(result.TablesReset) {
		t.Fatalf("mutable table counts must cover every reset table: %#v", result.TableCounts)
	}
	for index, table := range result.TablesReset {
		if result.TableCounts[index].Table != table || result.TableCounts[index].Rows < 0 {
			t.Fatalf("mutable table counts must remain sorted and non-negative: %#v", result.TableCounts)
		}
	}
	requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM goose_db_version`, beforeGooseVersions)
	requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM schema_migration_lineage`, beforeLineage)
	requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM recovery_backup_candidates`, beforeCandidates)
	for _, control := range recovery.ControlTableNames() {
		if slices.Contains(result.TablesReset, control) {
			t.Fatalf("reset selected Recovery control table %s as mutable data", control)
		}
	}
	requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM users WHERE is_active = true AND is_deployment_admin = true`, 1)
	requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM deployment_bootstrap_state`, 1)
	requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM incidents`, 0)
	requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM records`, 0)
	requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM user_sessions`, 0)
	requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM route_idempotency`, 0)

	// Missing identity remains missing. Reset is never initialization admission.
	requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM application_crypto_format`, 0)
	if slices.Contains(result.TablesReset, "application_crypto_format") {
		t.Fatal("reset selected migration identity as mutable data")
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO application_crypto_format(singleton, format_id) VALUES (true, 'cartulary.application_crypto_format.v1')`); err != nil {
		t.Fatal(err)
	}
	result, err = ResetDatabase(ctx, recoveryPool.Pool(), plan)
	if err != nil || !result.MigrationMetadataPreserved {
		t.Fatalf("reset changed admitted identity: %v", err)
	}
	var format string
	if err := db.QueryRowContext(ctx, `SELECT format_id FROM application_crypto_format WHERE singleton`).Scan(&format); err != nil || format != "cartulary.application_crypto_format.v1" {
		t.Fatalf("identity changed: %q %v", format, err)
	}
	var canWrite bool
	if err := recoveryPool.Pool().QueryRow(ctx, `SELECT has_table_privilege(current_user, 'application_crypto_format', 'INSERT,UPDATE,DELETE,TRUNCATE')`).Scan(&canWrite); err != nil || canWrite {
		t.Fatalf("recovery acquired identity write permission: %t %v", canWrite, err)
	}

	if got := storageSnapshot(); got != beforeStorage {
		t.Fatal("reset replaced relation storage")
	}
	requireSQLCountEqual(t, db, `SELECT nextval('record_revisions_revision_id_seq')`, 12346)
	requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM entity_active_identifier_claims`, 0)
	requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM party_active_key_claims`, 0)
	for _, table := range []string{"entity_active_identifier_claims", "party_active_key_claims"} {
		var allowed bool
		if err := recoveryPool.Pool().QueryRow(ctx, `SELECT has_table_privilege(current_user,$1,'DELETE')`, table).Scan(&allowed); err != nil || allowed {
			t.Fatalf("derived delete privilege widened: %s %v", table, err)
		}
	}
	seedTestRuntimeResetRows(t, db)
	failReset := func(name, stage string, resetPlan DatabaseResetPlan, resetCtx context.Context, settlement string) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			result, err := ResetDatabase(resetCtx, recoveryPool.Pool(), resetPlan)
			var failure *DatabaseResetFailure
			if !errors.As(err, &failure) || failure.Stage() != stage || result.TransactionSettlement != settlement {
				t.Fatalf("reset failure: stage=%v settlement=%s", err, result.TransactionSettlement)
			}
			requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM incidents`, 1)
			requireSQLCountEqual(t, db, `SELECT COUNT(*) FROM user_sessions`, 1)
			var role string
			if err := recoveryPool.Pool().QueryRow(ctx, `SHOW session_replication_role`).Scan(&role); err != nil || role != "origin" {
				t.Fatalf("transaction setting leaked: %s %v", role, err)
			}
		})
	}
	tamperedControl := plan
	tamperedControl.RestoreBootstrap = func(ctx context.Context, tx pgx.Tx) error {
		if err := plan.RestoreBootstrap(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE recovery_target_state SET revision=revision+1`)
		return err
	}
	failReset("protected control rollback", "recovery_reset_metadata_verification_failed", tamperedControl, ctx, "rolled_back")
	if _, err := recoveryPool.Exec(ctx, `UPDATE recovery_target_state SET state='unproven'`); err != nil {
		t.Fatal(err)
	}
	failReset("unproven installation rejected", "recovery_reset_metadata_inventory_failed", plan, ctx, "rolled_back")
	control, err := recovery.ReadTargetControl(ctx, recoveryPool)
	if err != nil || control.State != recovery.TargetUnproven {
		t.Fatalf("fixture reset blessed unproven installation: %v", err)
	}
	if _, err := recoveryPool.Exec(ctx, `UPDATE recovery_target_state SET state='initialized'`); err != nil {
		t.Fatal(err)
	}
	brokenBootstrap := plan
	brokenBootstrap.RestoreBootstrap = func(context.Context, pgx.Tx) error { return errors.New("injected bootstrap failure") }
	failReset("bootstrap rollback", "recovery_reset_bootstrap_failed", brokenBootstrap, ctx, "rolled_back")
	extraBootstrap := plan
	extraBootstrap.RestoreBootstrap = func(ctx context.Context, tx pgx.Tx) error {
		if err := plan.RestoreBootstrap(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO incidents (incident_key,incident_key_canonical,title,status,created_by_user_id,updated_by_user_id)
SELECT 'UNEXPECTED','unexpected','Unexpected bootstrap residue','active',id,id FROM users LIMIT 1`)
		return err
	}
	failReset("bootstrap residue rollback", "recovery_reset_bootstrap_verification_failed", extraBootstrap, ctx, "rolled_back")
	unknownAlgorithm := plan
	unknownAlgorithm.ResolveRebuild = func(string) (func(context.Context, pgx.Tx) error, error) {
		return nil, recovery.ErrUnsupportedPostgresRebuild
	}
	failReset("unknown derived algorithm", "recovery_reset_inventory_failed", unknownAlgorithm, ctx, "rolled_back")
	if _, err := db.ExecContext(ctx, `CREATE TABLE reset_unknown_state (id integer)`); err != nil {
		t.Fatal(err)
	}
	failReset("unknown table", "recovery_reset_inventory_failed", plan, ctx, "rolled_back")
	if _, err := db.ExecContext(ctx, `DROP TABLE reset_unknown_state`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `ALTER TABLE incidents ENABLE ROW LEVEL SECURITY`); err != nil {
		t.Fatal(err)
	}
	failReset("unexpected row security", "recovery_reset_clear_failed", plan, ctx, "rolled_back")
	if _, err := db.ExecContext(ctx, `ALTER TABLE incidents DISABLE ROW LEVEL SECURITY`); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	failReset("canceled before admission", "recovery_reset_target_admission_failed", plan, canceled, "not_started")
	canceledWork, cancelWork := context.WithCancel(ctx)
	duringBootstrap := plan
	duringBootstrap.RestoreBootstrap = func(context.Context, pgx.Tx) error { cancelWork(); return canceledWork.Err() }
	failReset("canceled during transaction", "recovery_reset_bootstrap_failed", duringBootstrap, canceledWork, "rolled_back")
	if result, err := ResetDatabase(ctx, recoveryPool.Pool(), plan); err != nil || result.TransactionSettlement != "committed" {
		t.Fatalf("reset after rollbacks: %v", err)
	}
	if got := storageSnapshot(); got != beforeStorage {
		t.Fatal("failed reset replaced relation storage")
	}

	recoveryPool.Close()
	if _, err := db.ExecContext(ctx, "ALTER DATABASE "+pgx.Identifier{testDB.Name}.Sanitize()+" SET lock_timeout = '100ms'"); err != nil {
		t.Fatalf("configure isolated contention lock timeout: %v", err)
	}
	contentionRecovery, err := postgres.Setup(ctx, postgres.Settings{
		BindingKind:  "managed_service",
		DSN:          env[suiteservices.PostgresDSNEnv],
		Purpose:      postgres.PurposeRecovery,
		ExpectedRole: "cartulary_recovery",
	})
	if err != nil {
		t.Fatalf("open contention Recovery database: %v", err)
	}
	t.Cleanup(contentionRecovery.Close)
	lockTransaction, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin conflicting transaction: %v", err)
	}
	t.Cleanup(func() { _ = lockTransaction.Rollback() })
	if _, err := lockTransaction.ExecContext(ctx, `LOCK TABLE incidents IN ACCESS SHARE MODE`); err != nil {
		t.Fatalf("hold reset-conflicting table lock: %v", err)
	}
	started := time.Now()
	result, err = ResetDatabase(ctx, contentionRecovery.Pool(), plan)
	if result.TransactionSettlement != "rolled_back" || time.Since(started) > 5*time.Second {
		t.Fatalf("contention did not settle within budget: %#v", result)
	}
	var contentionFailure *DatabaseResetFailure
	if !errors.As(err, &contentionFailure) {
		t.Fatalf("contention reset must return a typed failure: %v", err)
	}
	if contentionFailure.Stage() != "recovery_reset_lock_failed" || contentionFailure.SQLState() != "55P03" {
		t.Fatalf("unexpected contention diagnostic: stage=%q sqlstate=%q", contentionFailure.Stage(), contentionFailure.SQLState())
	}
	if err := lockTransaction.Rollback(); err != nil {
		t.Fatal(err)
	}
	// A connection lost while COMMIT is in flight cannot publish reusable state.
	if _, err := db.ExecContext(ctx, `CREATE FUNCTION reset_interrupt_commit() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN PERFORM pg_terminate_backend(pg_backend_pid()); RETURN NEW; END $$;
CREATE CONSTRAINT TRIGGER reset_interrupt_commit AFTER INSERT ON deployment_bootstrap_state
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION reset_interrupt_commit();`); err != nil {
		t.Fatal(err)
	}
	result, err = ResetDatabase(ctx, contentionRecovery.Pool(), plan)
	var commitFailure *DatabaseResetFailure
	if !errors.As(err, &commitFailure) || commitFailure.Stage() != "recovery_reset_commit_failed" || result.TransactionSettlement != "unknown" {
		t.Fatalf("lost commit settlement was admitted: %v %#v", err, result)
	}
}

func TestDatabaseResetFailurePreservesCauseAndExposesOnlyStageAndSQLState(t *testing.T) {
	cause := &pgconn.PgError{Code: "55P03", Message: "relation secret_table contains secret-row"}
	failure := NewDatabaseResetFailure("recovery_reset_lock_failed", cause)
	if failure.Error() != "recovery_reset_lock_failed" || failure.Stage() != "recovery_reset_lock_failed" {
		t.Fatalf("unexpected public reset failure: %q", failure.Error())
	}
	if failure.SQLState() != "55P03" {
		t.Fatalf("unexpected SQLSTATE: %q", failure.SQLState())
	}
	if strings.Contains(failure.Error(), "secret") {
		t.Fatalf("public reset failure leaked wrapped error: %q", failure.Error())
	}
	var postgresError *pgconn.PgError
	if !errors.As(failure, &postgresError) || postgresError != cause {
		t.Fatal("wrapped PostgreSQL cause must remain available internally")
	}
}

func startTestRuntimeIdentityServer(t testing.TB, env map[string]string, routes ...httpapi.RouteRegistrar) *httptest.Server {
	t.Helper()
	handler, err := httpapi.NewHandler(httpapi.Options{
		Dependencies:     testHTTPDependencies(t, httpapi.DependencySet{Env: env}),
		AdditionalRoutes: routes,
	})
	if err != nil {
		t.Fatalf("start test runtime identity server: %v", err)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func testHTTPDependencies(t testing.TB, deps httpapi.DependencySet) httpapi.DependencySet {
	return httpapiextensions.New(t, nil).Dependencies(deps)
}

func newTestRuntimeResetJSONRequest(t testing.TB, method string, url string, body any) *http.Request {
	t.Helper()
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	return req
}

func authorizeTestRuntimeResetRequest(req *http.Request) *http.Request {
	req.Header.Set(testRouteTokenHeader, testRuntimeResetToken)
	return req
}

func testRuntimeEnabledEnv() map[string]string {
	return map[string]string{
		testRoutesEnabledEnv: "1",
		testRuntimeMarkerEnv: testRuntimeMarkerValue,
		testRouteTokenEnv:    testRuntimeResetToken,
	}
}

func requireTestRuntimeIdentityStartupError(t testing.TB, env map[string]string, want string) {
	t.Helper()
	err := RegisterTestRuntimeIdentityRoute()(http.NewServeMux(), httpapi.DependencySet{Env: env})
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("unexpected route registration error: got %v want containing %q", err, want)
	}
}

func doTestRuntimeResetRequest(t testing.TB, client *http.Client, req *http.Request) *http.Response {
	t.Helper()
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	return resp
}

func requireTestRuntimeResetStatus(t testing.TB, resp *http.Response, want int) {
	t.Helper()
	if resp.StatusCode != want {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("unexpected status: got %d want %d; read redacted response: %v", resp.StatusCode, want, err)
		}
		t.Fatalf("unexpected status: got %d want %d; redacted response=%s", resp.StatusCode, want, body)
	}
}

func readTestRuntimeResetJSONBody(t testing.TB, resp *http.Response) map[string]any {
	t.Helper()
	defer resp.Body.Close()
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	return body
}

func requireTestRuntimeResetSuccessEnvelope(t testing.TB, resp *http.Response, want int) map[string]any {
	t.Helper()
	requireTestRuntimeResetStatus(t, resp, want)
	if resp.Header.Get(httpapi.RequestIDHeader) == "" {
		t.Fatal("missing request id header")
	}
	body := readTestRuntimeResetJSONBody(t, resp)
	if _, ok := body["data"].(map[string]any); !ok {
		t.Fatalf("expected success envelope data object, got %T", body["data"])
	}
	return body
}

func requireTestRuntimeResetErrorEnvelope(t testing.TB, resp *http.Response, want int, wantCode string) map[string]any {
	t.Helper()
	requireTestRuntimeResetStatus(t, resp, want)
	body := readTestRuntimeResetJSONBody(t, resp)
	errorValue, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatalf("expected error envelope, got %#v", body)
	}
	if errorValue["code"] != wantCode {
		t.Fatalf("unexpected error code: got %#v want %q", errorValue["code"], wantCode)
	}
	return body
}

func requireNoPermissiveTestRuntimeCORS(t testing.TB, resp *http.Response) {
	t.Helper()
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("test runtime route must not emit permissive CORS, got Access-Control-Allow-Origin=%q", got)
	}
}

func seedTestRuntimeResetRows(t testing.TB, db *sql.DB) {
	t.Helper()
	var userID string
	if err := db.QueryRowContext(context.Background(), `SELECT id::text FROM users WHERE is_deployment_admin = true LIMIT 1`).Scan(&userID); err != nil {
		t.Fatalf("lookup bootstrap user: %v", err)
	}
	var incidentID string
	if err := db.QueryRowContext(context.Background(), `
		INSERT INTO incidents (incident_key, incident_key_canonical, title, status, created_by_user_id, updated_by_user_id)
		VALUES ('RESET-1', 'reset-1', 'Reset proof incident', 'active', $1, $1)
		RETURNING id::text
	`, userID).Scan(&incidentID); err != nil {
		t.Fatalf("seed incident: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), `
		INSERT INTO records (incident_id, record_type, created_by_user_id, updated_by_user_id)
		VALUES ($1, 'timeline_event', $2, $2)
	`, incidentID, userID); err != nil {
		t.Fatalf("seed record: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), `
		INSERT INTO user_sessions (user_id, token_fingerprint, authenticated_at, last_qualifying_activity_at, idle_expires_at, absolute_expires_at, session_expires_at)
		VALUES ($1, decode('001122', 'hex'), now(), now(), now() + interval '1 hour', now() + interval '1 hour', now() + interval '1 hour')
	`, userID); err != nil {
		t.Fatalf("seed user session: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), `
		INSERT INTO route_idempotency (route_key, scope_key, client_txn_id, actor_user_id, request_hash, status_code, response_json)
		VALUES ('test.reset', 'scope', 'txn-reset', $1, decode('334455', 'hex'), 200, '{}'::jsonb)
	`, userID); err != nil {
		t.Fatalf("seed route idempotency: %v", err)
	}
}

func requireSQLCount(t testing.TB, db *sql.DB, query string) int {
	t.Helper()
	var count int
	if err := db.QueryRowContext(context.Background(), query).Scan(&count); err != nil {
		t.Fatalf("count query failed: %v", err)
	}
	return count
}

func requireSQLCountEqual(t testing.TB, db *sql.DB, query string, want int) {
	t.Helper()
	if got := requireSQLCount(t, db, query); got != want {
		t.Fatalf("unexpected count for %q: got %d want %d", query, got, want)
	}
}

func sortStringsAreStrict(values []string) bool {
	for index := 1; index < len(values); index++ {
		if values[index-1] >= values[index] {
			return false
		}
	}
	return true
}

func inspectFixtureRecoveryControl(ctx context.Context, tx pgx.Tx) (string, error) {
	control, err := recovery.ReadTargetControl(ctx, tx)
	if err != nil {
		return "", err
	}
	if control.State != recovery.TargetInitialized {
		return "", recovery.ErrTargetIncomplete
	}
	return recovery.TargetStateTableName, nil
}
