package pgservice

import (
	"context"
	"database/sql"
	"errors"
	"maps"
	"net"
	"os"

	testcontainers "github.com/testcontainers/testcontainers-go"
	"reflect"
	"sync"
	"testing"
	"time"

	database_migrations "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/pgcontract"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/JochiRaider/cartulary/internal/testutil/postgrescleanup"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
)

// The cluster's template contract over injected operations: preparation,
// seeded adoption, the binding a prepared template publishes and the name a
// template takes when its owner gives none.
func TestTemplatePreparationContract(t *testing.T) {
	t.Setenv(suiteservices.HarnessServiceDependenciesEnv, "postgres")
	t.Run("template_preparation_contract", testTemplatePreparationContract)
	t.Run("seeded_template_adoption_contract", testSeededTemplateAdoptionContract)
	t.Run("binding_publishes_the_prepared_template", testClusterBinding)
	t.Run("canonical_template_name", testCanonicalTemplateName)
}

// admittedCluster is a ready cluster over a fake container. Its template
// operations are the test's, so no statement reaches a server.
func admittedCluster(ops *templateOperations) *Cluster {
	owner := &Cluster{Container: fakePostgresContainer{}, inputs: processInputs(), templateOps: ops}
	owner.ready.Store(true)
	return owner
}

// The canonical name is a valid template identity that follows its suite and
// its schema, and it is the name a cluster prepares when it is asked for
// none: an owner that announces the template first names the same database.
func testCanonicalTemplateName(t *testing.T) {
	name := TemplateName("suite-a", "schema-a")
	if !validTemplateIdentity(name) {
		t.Fatalf("canonical template name %q is not a valid template identity", name)
	}
	if name != TemplateName("suite-a", "schema-a") || name == TemplateName("suite-b", "schema-a") || name == TemplateName("suite-a", "schema-b") {
		t.Fatalf("canonical template name %q does not follow its suite and schema alone", name)
	}
	ops := defaultTemplateOperations()
	ops.adopt = func(_ context.Context, _, _, _ string, confirmed func() error) (bool, error) {
		return true, confirmed()
	}
	ops.seal = func(context.Context, string, string) error { return nil }
	owner := admittedCluster(&ops)
	owner.seedTemplate = pgcontract.SeedTemplateName()
	owner.events = func(suiteservices.Event) error { return nil }
	owner.suiteID, owner.schemaHash = "suite-a", "schema-a"
	if prepared, err := owner.PrepareTemplate(t.Context(), ""); err != nil || prepared != name {
		t.Fatalf("a cluster asked for no name prepared %q, %v; want %q", prepared, err, name)
	}
}

func testTemplatePreparationContract(t *testing.T) {
	for _, stage := range []string{"success", "create_rejected", "create_committed_error", "created_event", "open", "initialize", "cancelled", "migrated_event", "close", "seal", "initialize_and_cleanup"} {
		t.Run(stage, func(t *testing.T) {
			primary, closeFailure, dropFailure := errors.New("preparation fault"), errors.New("handle close fault"), errors.New("drop fault")
			var sequence []string
			ops := defaultTemplateOperations()
			ops.create = func(_ context.Context, _, _ string, confirmed func() error) (bool, error) {
				sequence = append(sequence, "create")
				if stage == "create_rejected" {
					return false, primary
				}
				if err := confirmed(); err != nil {
					return true, err
				}
				if stage == "create_committed_error" {
					return true, primary
				}
				return true, nil
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			ops.drop = func(cleanup context.Context, _, name string, _ func(postgrescleanup.DropAttempt)) error {
				sequence = append(sequence, "drop")
				deadline, ok := cleanup.Deadline()
				if name != "ct_tpl_contract" || cleanup.Err() != nil || !ok || time.Until(deadline) > 35*time.Second {
					t.Fatal("lost bounded exact cleanup authority")
				}
				if stage == "initialize_and_cleanup" {
					return dropFailure
				}
				return nil
			}
			ops.open = func(_ context.Context, _ string, purpose postgres.Purpose) (*sql.DB, error) {
				sequence = append(sequence, "open")
				if purpose != postgres.PurposeMigration {
					t.Fatal("wrong template purpose")
				}
				if stage == "open" {
					return nil, primary
				}
				return sql.Open("pgx", "postgres://fixture@localhost/postgres")
			}
			ops.initialize = func(_ context.Context, _ *sql.DB, _ string, source *database_migrations.Source) error {
				sequence = append(sequence, "initialize")
				if source == nil {
					t.Fatal("missing canonical source")
				}
				if stage == "cancelled" {
					cancel()
					return context.Canceled
				}
				if stage == "initialize" || stage == "initialize_and_cleanup" {
					return primary
				}
				return nil
			}
			ops.close = func(db *sql.DB) error {
				sequence = append(sequence, "close")
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
				if stage == "close" {
					return primary
				}
				if stage == "initialize_and_cleanup" {
					return closeFailure
				}
				return nil
			}
			ops.seal = func(context.Context, string, string) error {
				sequence = append(sequence, "seal")
				if stage == "seal" {
					return primary
				}
				return nil
			}
			owner := admittedCluster(&ops)
			owner.events = func(event suiteservices.Event) error {
				switch event.Type {
				case suiteservices.EventPostgresDBCreated:
					sequence = append(sequence, "created")
					if !owner.ownsTemplate(event.Name) {
						t.Fatal("creation published before ownership")
					}
					if stage == "created_event" {
						return primary
					}
				case suiteservices.EventPostgresDBMigrated:
					sequence = append(sequence, "migrated")
					if stage == "migrated_event" {
						return primary
					}
				case suiteservices.EventPostgresDBDropped:
					sequence = append(sequence, "dropped")
				}
				return nil
			}

			if stage == "success" {
				var preparations sync.WaitGroup
				for range 8 {
					preparations.Go(func() {
						template, err := owner.PrepareTemplate(ctx, "ct_tpl_contract")
						if err != nil || template != "ct_tpl_contract" {
							t.Error("template not published", err)
						}
					})
				}
				preparations.Wait()
				want := []string{"create", "created", "open", "initialize", "migrated", "close", "seal"}
				if !reflect.DeepEqual(sequence, want) || owner.publishedTemplate() != "ct_tpl_contract" {
					t.Fatal("concurrent preparation replayed or published out of order", sequence)
				}
				return
			}
			template, err := owner.PrepareTemplate(ctx, "ct_tpl_contract")

			wantErr := primary
			if stage == "cancelled" {
				wantErr = context.Canceled
			}
			if !errors.Is(err, wantErr) || template != "" || owner.publishedTemplate() != "" {
				t.Fatalf("failed preparation published or lost its cause: %q, %v", template, err)
			}
			if binding, err := owner.Binding(); binding != nil || err == nil {
				t.Fatal("failed preparation published a binding")
			}
			if stage == "create_rejected" {
				if owner.ownsTemplate("ct_tpl_contract") || !reflect.DeepEqual(sequence, []string{"create"}) {
					t.Fatal("failed CREATE acquired deletion authority")
				}
			} else {
				if !owner.ownsTemplate("ct_tpl_contract") {
					t.Fatal("lost confirmed creation")
				}
				drops := 0
				closed := stage == "open" || stage == "created_event" || stage == "create_committed_error"
				for _, operation := range sequence {
					if operation == "close" {
						closed = true
					}
					if operation == "drop" {
						drops++
						if !closed {
							t.Fatal("drop preceded handle closure")
						}
					}
				}
				if drops != 1 {
					t.Fatalf("disposal count = %d", drops)
				}
			}
			if stage == "initialize_and_cleanup" && (!errors.Is(err, closeFailure) || !errors.Is(err, dropFailure) || !owner.failed.Load()) {
				t.Fatal("lost secondary failures or quarantine", err)
			}
			settledOperations := len(sequence)
			if template, repeated := owner.PrepareTemplate(t.Context(), "ct_tpl_contract"); template != "" || !errors.Is(repeated, wantErr) || len(sequence) != settledOperations {
				t.Error("failed preparation did not retain its terminal result", repeated, sequence)
			}
		})
	}
	t.Run("cancelled_waiter_leaves_owner_running", testTemplateCancelledWaiter)
	t.Run("connection_admission_cancellation", testTemplateAdmissionCancellation)
	t.Run("invalid_request_does_not_retire", testInvalidTemplateRequest)
	t.Run("real_transport_open_cancellation", testPurposeOpenCancellation)
}

func testTemplateCancelledWaiter(t *testing.T) {
	ops := defaultTemplateOperations()
	ops.create = func(_ context.Context, _, _ string, confirmed func() error) (bool, error) {
		return true, confirmed()
	}
	ops.drop = func(context.Context, string, string, func(postgrescleanup.DropAttempt)) error { return nil }
	ops.open = func(context.Context, string, postgres.Purpose) (*sql.DB, error) {
		return sql.Open("pgx", "postgres://unused/postgres")
	}
	entered, release := make(chan struct{}), make(chan struct{})
	ops.initialize = func(context.Context, *sql.DB, string, *database_migrations.Source) error {
		close(entered)
		<-release
		return nil
	}
	ops.seal = func(context.Context, string, string) error { return nil }
	owner := admittedCluster(&ops)
	owner.events = func(suiteservices.Event) error { return nil }
	finished := make(chan error, 1)
	go func() { _, err := owner.PrepareTemplate(t.Context(), "ct_tpl_waiter"); finished <- err }()
	<-entered
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	waiter := make(chan error, 1)
	go func() { _, err := owner.PrepareTemplate(ctx, "ct_tpl_waiter"); waiter <- err }()
	select {
	case err := <-waiter:
		if !errors.Is(err, context.Canceled) {
			t.Error("waiter lost cancellation", err)
		}
	case <-time.After(time.Second):
		t.Error("cancelled waiter remained blocked behind preparation")
	}
	deadline, expire := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer expire()
	deadlineWaiter := make(chan error, 1)
	go func() { _, err := owner.PrepareTemplate(deadline, "ct_tpl_waiter"); deadlineWaiter <- err }()
	select {
	case err := <-deadlineWaiter:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Error("waiting deadline lost", err)
		}
	case <-time.After(time.Second):
		t.Error("waiting caller ignored its deadline")
	}
	close(release)
	if err := <-finished; err != nil || owner.publishedTemplate() == "" || owner.failed.Load() {
		t.Fatal("waiter cancelled the owning preparation", err)
	}
}

func testTemplateAdmissionCancellation(t *testing.T) {
	for _, stage := range []string{"work", "guard"} {
		for _, termination := range []string{"cancel", "deadline"} {
			t.Run(stage+"_"+termination, func(t *testing.T) {
				ops := defaultTemplateOperations()
				ops.create = func(_ context.Context, _, _ string, confirmed func() error) (bool, error) {
					return true, confirmed()
				}
				settling, release := make(chan struct{}), make(chan struct{})
				ops.drop = func(ctx context.Context, _, _ string, _ func(postgrescleanup.DropAttempt)) error {
					if ctx.Err() != nil {
						t.Error("cleanup inherited cancellation")
					}
					close(settling)
					<-release
					return nil
				}
				entered := make(chan struct{})
				stalled := func(ctx context.Context, _ string, _ postgres.Purpose) (*sql.DB, error) {
					close(entered)
					<-ctx.Done()
					return nil, ctx.Err()
				}
				ops.open = stalled
				if stage == "guard" {
					ops.open = func(context.Context, string, postgres.Purpose) (*sql.DB, error) {
						return sql.Open("pgx", "postgres://unused/postgres")
					}
					ops.initialize = func(ctx context.Context, db *sql.DB, dsn string, source *database_migrations.Source) error {
						return pgtest.InitializeFreshDatabase(ctx, db, dsn, source, stalled)
					}
				}
				ops.seal = func(context.Context, string, string) error { t.Error("failed admission reached sealing"); return nil }
				owner := admittedCluster(&ops)
				owner.events = func(suiteservices.Event) error { return nil }
				ctx, cancel := context.WithCancel(t.Context())
				expected := context.Canceled
				if termination == "deadline" {
					cancel()
					ctx, cancel = context.WithTimeout(t.Context(), 100*time.Millisecond)
					expected = context.DeadlineExceeded
				}
				defer cancel()
				finished := make(chan error, 1)
				go func() { _, err := owner.PrepareTemplate(ctx, "ct_tpl_stalled"); finished <- err }()
				<-entered
				if termination == "cancel" {
					cancel()
				}
				select {
				case <-settling:
				case <-time.After(time.Second):
					t.Fatal("admission did not respect cancellation")
				}
				select {
				case err := <-finished:
					t.Error("terminal failure published before settlement", err)
				default:
				}
				close(release)
				if err := <-finished; !errors.Is(err, expected) || !owner.failed.Load() || owner.publishedTemplate() != "" {
					t.Fatal("lost cancellation, retirement, or publication boundary", err)
				}
				if _, err := owner.PrepareTemplate(t.Context(), "ct_tpl_stalled"); !errors.Is(err, expected) {
					t.Fatal("failure did not remain terminal", err)
				}
			})
		}
	}
}

func testInvalidTemplateRequest(t *testing.T) {
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	// Each case changes exactly one input of an otherwise valid request, so
	// it fails only on its own validation step (context, owner, identity).
	for _, tc := range []struct {
		name     string
		ctx      context.Context
		admitted bool
		template string
		want     error
	}{
		{name: "nil context", ctx: nil, admitted: true, template: "valid_template", want: errTemplateContextRequired},
		{name: "cancelled context", ctx: cancelled, admitted: true, template: "valid_template", want: context.Canceled},
		{name: "unadmitted owner", ctx: t.Context(), admitted: false, template: "valid_template", want: errTemplateOwnerRequired},
		{name: "invalid identity", ctx: t.Context(), admitted: true, template: "invalid/name", want: errInvalidTemplateIdentity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			admitted := &Cluster{Container: fakePostgresContainer{}}
			admitted.ready.Store(true)
			owner := admitted
			if !tc.admitted {
				owner = nil
			}
			if _, err := owner.PrepareTemplate(tc.ctx, tc.template); !errors.Is(err, tc.want) {
				t.Fatalf("PrepareTemplate error = %v, want %v", err, tc.want)
			}
			if admitted.preparation != nil || admitted.failed.Load() {
				t.Fatal("caller error acquired or retired an attempt")
			}
		})
	}
	//lint:ignore SA1012 Verify the helper rejects a nil context before I/O.
	if _, err := pgtest.OpenPurposeDatabase(nil, "invalid", postgres.PurposeMigration); err == nil {
		t.Fatal("nil context accepted")
	}
	if _, err := pgtest.OpenPurposeDatabase(cancelled, "invalid", postgres.PurposeMigration); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled request reached DSN admission", err)
	}
}

func testPurposeOpenCancellation(t *testing.T) {
	_, directory, err := preparePostgresTLS(testcontainers.ContainerRequest{}, "12345", false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(directory); err != nil {
			t.Error(err)
		}
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	host, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	dsn := certificateDSN(host, port, "postgres", "cartulary", directory)
	for _, deadline := range []bool{false, true} {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		expected := context.Canceled
		if deadline {
			expected = context.DeadlineExceeded
		}
		finished := make(chan error, 1)
		go func() {
			db, err := pgtest.OpenPurposeDatabase(ctx, dsn, postgres.PurposeMigration)
			if db != nil {
				_ = db.Close()
			}
			finished <- err
		}()
		_ = listener.(*net.TCPListener).SetDeadline(time.Now().Add(2 * time.Second))
		connection, err := listener.Accept()
		if err != nil {
			cancel()
			t.Fatal("purpose open did not reach transport", err)
		}
		if !deadline {
			cancel()
		}
		select {
		case err := <-finished:
			if !errors.Is(err, expected) {
				t.Error("transport admission lost context cause", err)
			}
		case <-time.After(2 * time.Second):
			t.Error("purpose open ignored cancellation")
		}
		cancel()
		_ = connection.Close()
	}
}

// A seeded generation adopts the seed's sealed template under the owner's
// identity with the same ownership ledger, and never opens a migration handle.
func testSeededTemplateAdoptionContract(t *testing.T) {
	for _, stage := range []string{"success", "adopt_rejected", "adopt_committed_error", "created_event", "seal"} {
		t.Run(stage, func(t *testing.T) {
			primary := errors.New("adoption fault")
			var sequence []string
			ops := defaultTemplateOperations()
			ops.create = func(context.Context, string, string, func() error) (bool, error) {
				t.Fatal("seeded generation created a template")
				return false, nil
			}
			ops.adopt = func(_ context.Context, _, name, seed string, confirmed func() error) (bool, error) {
				sequence = append(sequence, "adopt")
				if name != "ct_tpl_contract" || seed != pgcontract.SeedTemplateName() {
					t.Fatal("adoption lost its exact identities", name, seed)
				}
				if stage == "adopt_rejected" {
					return false, primary
				}
				if err := confirmed(); err != nil {
					return true, err
				}
				if stage == "adopt_committed_error" {
					return true, primary
				}
				return true, nil
			}
			ops.drop = func(cleanup context.Context, _, name string, _ func(postgrescleanup.DropAttempt)) error {
				sequence = append(sequence, "drop")
				if deadline, ok := cleanup.Deadline(); name != "ct_tpl_contract" || !ok || time.Until(deadline) > 35*time.Second {
					t.Fatal("lost bounded exact cleanup authority")
				}
				return nil
			}
			ops.open = func(context.Context, string, postgres.Purpose) (*sql.DB, error) {
				t.Fatal("seeded generation opened a migration handle")
				return nil, nil
			}
			ops.seal = func(context.Context, string, string) error {
				sequence = append(sequence, "seal")
				if stage == "seal" {
					return primary
				}
				return nil
			}
			owner := admittedCluster(&ops)
			owner.seedTemplate = pgcontract.SeedTemplateName()
			owner.events = func(event suiteservices.Event) error {
				switch event.Type {
				case suiteservices.EventPostgresDBCreated:
					sequence = append(sequence, "created")
					if !owner.ownsTemplate(event.Name) || event.Kind != "template" {
						t.Fatal("adoption published before ownership or as another kind", event.Kind)
					}
					if stage == "created_event" {
						return primary
					}
				case suiteservices.EventPostgresDBMigrated:
					t.Fatal("seeded generation reported a migration")
				case suiteservices.EventPostgresDBDropped:
					sequence = append(sequence, "dropped")
				}
				return nil
			}
			template, err := owner.PrepareTemplate(t.Context(), "ct_tpl_contract")
			want := map[string][]string{
				"success":               {"adopt", "created", "seal"},
				"adopt_rejected":        {"adopt"},
				"adopt_committed_error": {"adopt", "created", "drop", "dropped"},
				"created_event":         {"adopt", "created", "drop", "dropped"},
				"seal":                  {"adopt", "created", "seal", "drop", "dropped"},
			}[stage]
			if !reflect.DeepEqual(sequence, want) {
				t.Fatalf("adoption sequence = %v, want %v", sequence, want)
			}
			if stage == "success" {
				if err != nil || template != "ct_tpl_contract" || owner.publishedTemplate() != "ct_tpl_contract" {
					t.Fatal("adopted template not published", err)
				}
				return
			}
			if !errors.Is(err, primary) || template != "" || owner.publishedTemplate() != "" || !owner.failed.Load() {
				t.Fatalf("failed adoption published or lost its cause: %q, %v", template, err)
			}
			if owns := owner.ownsTemplate("ct_tpl_contract"); owns == (stage == "adopt_rejected") {
				t.Fatal("rejected adoption acquired deletion authority, or confirmed adoption lost it")
			}
		})
	}
}

// A cluster has a binding only once its template is prepared and only while
// it is open. The binding states exactly what a client attaches with.
func testClusterBinding(t *testing.T) {
	ops := defaultTemplateOperations()
	ops.adopt = func(_ context.Context, _, _, _ string, confirmed func() error) (bool, error) {
		return true, confirmed()
	}
	ops.seal = func(context.Context, string, string) error { return nil }
	owner := admittedCluster(&ops)
	owner.seedTemplate = pgcontract.SeedTemplateName()
	owner.events = func(suiteservices.Event) error { return nil }
	owner.adminDSN, owner.dsnTemplate = "postgres://admin@fixture/postgres", "postgres://admin@fixture/{database}"
	owner.generation, owner.schemaHash = "12345", "schema-digest"
	if binding, err := owner.Binding(); binding != nil || err == nil {
		t.Fatal("cluster without a prepared template published a binding")
	}
	if _, err := owner.PrepareTemplate(t.Context(), "ct_tpl_binding"); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		suiteservices.PGAdminDSNEnv:           "postgres://admin@fixture/postgres",
		suiteservices.PGDSNTemplateEnv:        "postgres://admin@fixture/{database}",
		suiteservices.PGTemplateDBEnv:         "ct_tpl_binding",
		suiteservices.PGSchemaHashEnv:         "schema-digest",
		suiteservices.PGGenerationEnv:         "12345",
		suiteservices.PGProvisioningDigestEnv: pgcontract.ProvisioningDigest(),
		suiteservices.PGTemplateDigestEnv:     pgcontract.TemplateDigest("schema-digest"),
	}
	binding, err := owner.Binding()
	if err != nil || !maps.Equal(binding, want) {
		t.Fatalf("binding = %v, %v; want %v", binding, err, want)
	}
	// A caller lays its allocation over the binding, so each call returns a
	// map of its own.
	binding[suiteservices.PGIsolationEnv] = "exclusive"
	if again, err := owner.Binding(); err != nil || !maps.Equal(again, want) {
		t.Fatal("a caller's allocation leaked into the cluster's binding", again, err)
	}
	// A suite without a cluster publishes the same names with no endpoint,
	// which clears a binding its environment inherited.
	none := NoBinding()
	if len(none) != len(want) {
		t.Fatalf("unbound names = %v", none)
	}
	for name := range want {
		value, present := none[name]
		digest := name == suiteservices.PGProvisioningDigestEnv || name == suiteservices.PGTemplateDigestEnv
		if !present || (value != "") != digest {
			t.Fatalf("unbound %s = %q, present=%v", name, value, present)
		}
	}
	if err := owner.Close(t.Context()); err != nil {
		t.Fatal(err)
	}
	if binding, err := owner.Binding(); binding != nil || err == nil {
		t.Fatal("closed cluster published a binding")
	}
	var absent *Cluster
	if binding, err := absent.Binding(); binding != nil || err == nil {
		t.Fatal("absent cluster published a binding")
	}
}
