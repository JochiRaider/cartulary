package pgservice

import (
	"context"
	"database/sql"
	"errors"
	"maps"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	dbmigrations "github.com/JochiRaider/cartulary/db/migrations"
	database_migrations "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/pgcontract"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/JochiRaider/cartulary/internal/testutil/postgrescatalog"
	"github.com/JochiRaider/cartulary/internal/testutil/postgrescleanup"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
)

func TestTemplatePreparationCompletesCopyBeforePublication(t *testing.T) {
	if suiteservices.LookupEnvValue(nil, suiteservices.PGAdminDSNEnv) != "" {
		t.Fatal("self-owned lifecycle selection acquired an unused broker cluster")
	}
	for _, failure := range []struct {
		name string
		err  error
	}{
		{"seal_failure", errors.New("injected template sealing failure")},
		{"seal_cancellation", context.Canceled},
	} {
		t.Run(failure.name, func(t *testing.T) {
			owner := startTemplatePreparationHarness(t)
			ops := defaultTemplateOperations()
			original := ops.seal
			ops.seal = func(ctx context.Context, adminDSN, name string) error {
				if errors.Is(failure.err, context.Canceled) {
					cancelled, cancel := context.WithCancel(ctx)
					cancel()
					return original(cancelled, adminDSN, name)
				}
				return failure.err
			}
			owner.templateOps = &ops
			template, err := owner.PrepareTemplate(t.Context(), "")
			if !errors.Is(err, failure.err) || template != "" || owner.publishedTemplate() != "" {
				t.Fatalf("failed sealing published a template: returned=%q published=%q error=%v", template, owner.publishedTemplate(), err)
			}
			if binding, err := owner.Binding(); binding != nil || err == nil {
				t.Fatal("failed sealing published a binding")
			}
			name := TemplateName(owner.suiteID, owner.schemaHash)
			admin, err := sql.Open("pgx", owner.AdminDSN())
			if err != nil {
				t.Fatal(err)
			}
			defer admin.Close()
			var exists bool
			if err := admin.QueryRowContext(t.Context(), `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname=$1)`, name).Scan(&exists); err != nil {
				t.Fatal(err)
			}
			// Ownership is historical proof retained for idempotent cleanup;
			// physical absence, not removal of that proof, establishes settlement.
			if exists {
				t.Fatal("failed sealing did not settle its exact unpublished template")
			}
		})
	}
	// A separate physical cluster makes WAL publication and ownership assertions
	// independent of other test processes and their template preparation.
	owner := startTemplatePreparationHarness(t)
	ctx := t.Context()
	admin, err := sql.Open("pgx", owner.AdminDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	ops := defaultTemplateOperations()
	originalSeal := ops.seal
	sealCalls := 0
	ops.seal = func(ctx context.Context, adminDSN, name string) error {
		sealCalls++
		var initializedThrough string
		if err := admin.QueryRowContext(ctx, `SELECT pg_current_wal_insert_lsn()::text`).Scan(&initializedThrough); err != nil {
			return err
		}
		if err := originalSeal(ctx, adminDSN, name); err != nil {
			return err
		}
		var settled bool
		if err := admin.QueryRowContext(ctx, `SELECT redo_lsn >= $1::pg_lsn FROM pg_control_checkpoint()`, initializedThrough).Scan(&settled); err != nil {
			return err
		}
		if !settled {
			t.Fatal("template was sealed before its initialization checkpoint completed")
		}
		return nil
	}
	published := sync.Map{}
	owner.events = func(event suiteservices.Event) error {
		if err := suiteservices.RecordEvent(owner.environment(), event); err != nil {
			return err
		}
		if event.Type == suiteservices.EventPostgresDBCreated {
			published.Store(event.Name, true)
		}
		return nil
	}
	ownedBeforeProvisioning := func(name string, confirmed func() error) func() error {
		return func() error {
			if err := confirmed(); err != nil {
				return err
			}
			_, journaled := published.Load(name)
			if !owner.ownsTemplate(name) || !journaled {
				t.Fatal("provisioning preceded local or journal ownership")
			}
			return nil
		}
	}
	ops.create = func(ctx context.Context, dsn, name string, confirmed func() error) (bool, error) {
		return createTemplateDatabase(ctx, dsn, name, ownedBeforeProvisioning(name, confirmed))
	}
	adoptions := 0
	ops.adopt = func(ctx context.Context, dsn, name, seed string, confirmed func() error) (bool, error) {
		adoptions++
		return adoptSeedTemplate(ctx, dsn, name, seed, ownedBeforeProvisioning(name, confirmed))
	}
	owner.templateOps = &ops
	template, err := owner.PrepareTemplate(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if adoptions != 1 {
		t.Fatal("owned generation did not adopt its seed template", adoptions)
	}

	// A client attaches with the binding the cluster publishes. Attaching
	// leaves the physical owner and its prepared template usable, and the
	// registry retains the same admitted generation record.
	binding := ownedBinding(t, owner)
	client, err := pgtest.Attach(ctx, binding)
	if err != nil {
		t.Fatal(err)
	}
	if err := admin.PingContext(ctx); err != nil {
		t.Fatal("attachment terminated the physical owner", err)
	}
	if again, err := pgtest.Attach(ctx, binding); again != client || err != nil {
		t.Fatal("repeated attachment discarded generation state", err)
	}
	clone := func(prefix string) *pgtest.TestDatabase {
		t.Helper()
		database, err := client.PrepareDatabase(ctx, prefix)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := client.DropDatabase(context.Background(), database.Name); err != nil {
				t.Error(err)
			}
		})
		return database
	}
	var sealedCheckpoint string
	if err := admin.QueryRowContext(ctx, `SELECT checkpoint_lsn::text FROM pg_control_checkpoint()`).Scan(&sealedCheckpoint); err != nil {
		t.Fatal(err)
	}
	var durable bool
	if err := admin.QueryRowContext(ctx, `SELECT current_setting('fsync') = 'on'
AND current_setting('full_page_writes') = 'on' AND current_setting('synchronous_commit') = 'on'
AND current_setting('data_checksums') = 'on'`).Scan(&durable); err != nil {
		t.Fatal(err)
	}
	if !durable {
		t.Fatal("clone fixture disabled production durability settings")
	}
	var before string
	if err := admin.QueryRowContext(ctx, "SELECT pg_current_wal_insert_lsn()::text").Scan(&before); err != nil {
		t.Fatal(err)
	}
	first := clone("prepared_first")
	var walFlushed bool
	if err := admin.QueryRowContext(ctx, "SELECT pg_current_wal_flush_lsn() > $1::pg_lsn", before).Scan(&walFlushed); err != nil {
		t.Fatal(err)
	}
	if !walFlushed {
		t.Fatal("template copy was published without durable WAL progress")
	}
	second := clone("prepared_second")
	var unchangedCheckpoint bool
	if err := admin.QueryRowContext(ctx, `SELECT checkpoint_lsn = $1::pg_lsn FROM pg_control_checkpoint()`, sealedCheckpoint).Scan(&unchangedCheckpoint); err != nil {
		t.Fatal(err)
	}
	if sealCalls != 1 || !unchangedCheckpoint {
		t.Fatal("clone creation repeated template sealing or requested a checkpoint")
	}
	// Database ACLs are database-specific, not inherited template authority.
	for _, name := range []string{first.Name, second.Name} {
		for _, login := range []string{"cartulary_migration_login", "cartulary_runtime_login", "cartulary_recovery_login"} {
			var connect, temporary, create bool
			if err := admin.QueryRowContext(ctx, `SELECT has_database_privilege($1,$2,'CONNECT'),has_database_privilege($1,$2,'TEMPORARY'),has_database_privilege($1,$2,'CREATE')`, login, name).Scan(&connect, &temporary, &create); err != nil || !connect || temporary || create {
				t.Fatalf("clone grants %s: connect=%v temporary=%v create=%v error=%v", login, connect, temporary, create, err)
			}
		}
	}
	// Independent target locks permit concurrent clone finalization. The fixed
	// roles and privileges already exist; no consumer may repair them.
	var clones sync.WaitGroup
	cloneErrors := make(chan error, 2)
	for range 2 {
		clones.Go(func() {
			database, err := client.PrepareDatabase(ctx, "parallel_clone")
			if err == nil {
				err = client.DropDatabase(ctx, database.Name)
			}
			cloneErrors <- err
		})
	}
	clones.Wait()
	close(cloneErrors)
	for err := range cloneErrors {
		if err != nil {
			t.Fatal("concurrent isolated clone", err)
		}
	}
	firstDB, err := sql.Open("pgx", first.DSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = firstDB.Close() })
	if _, err := firstDB.ExecContext(ctx, "CREATE TABLE public.clone_isolation_probe (id integer PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	secondDB, err := sql.Open("pgx", second.DSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = secondDB.Close() })
	var isolated, migrated bool
	if err := secondDB.QueryRowContext(ctx, "SELECT to_regclass('public.clone_isolation_probe') IS NULL, to_regclass('public.goose_db_version') IS NOT NULL").Scan(&isolated, &migrated); err != nil {
		t.Fatal(err)
	}
	if !isolated || !migrated {
		t.Fatal("prepared clones lost template schema or shared mutable state")
	}
	if created, err := postgrescatalog.CloneDatabase(ctx, owner.AdminDSN(), second.Name, template, templateCatalogAdmissionTimeout, func(*sql.Conn) error { return nil }); created || err == nil {
		t.Fatal("template copy replaced an existing database")
	}
	if err := firstDB.Close(); err != nil {
		t.Fatal(err)
	}
	if err := client.DropDatabase(ctx, first.Name); err != nil {
		t.Fatal(err)
	}
	if err := secondDB.PingContext(ctx); err != nil {
		t.Fatalf("dropping one clone disrupted its live peer: %v", err)
	}
	var templatePresent bool
	if err := admin.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname=$1 AND datistemplate AND NOT datallowconn)", template).Scan(&templatePresent); err != nil || !templatePresent {
		t.Fatalf("template changed after clone cleanup: present=%v error=%v", templatePresent, err)
	}
	t.Run("clone_needs_no_checkpoint_privilege", func(t *testing.T) {
		// The authenticated fixture administrator may assume this role, which
		// can create its own databases but cannot checkpoint or provision roles.
		if _, err := admin.ExecContext(ctx, `CREATE ROLE ct_clone_preparation_limited CREATEDB`); err != nil {
			t.Fatal(err)
		}
		limited, err := url.Parse(owner.AdminDSN())
		if err != nil {
			t.Fatal(err)
		}
		query := limited.Query()
		query.Set("options", "-crole=ct_clone_preparation_limited")
		limited.RawQuery = query.Encode()
		probe, err := sql.Open("pgx", limited.String())
		if err != nil {
			t.Fatal(err)
		}
		defer probe.Close()
		var canCreate bool
		if err := probe.QueryRowContext(ctx, `SELECT rolcreatedb FROM pg_roles WHERE rolname = current_user`).Scan(&canCreate); err != nil || !canCreate {
			t.Fatalf("limited creation role is unavailable: %v", err)
		}
		_, err = probe.ExecContext(ctx, "CHECKPOINT")
		var permission *pgconn.PgError
		if !errors.As(err, &permission) || permission.Code != "42501" {
			t.Fatal("checkpoint permission boundary was not reached")
		}
		// CREATE's synchronous WAL commit is the publication boundary. An
		// unrelated cluster-wide checkpoint must not be a clone prerequisite.
		const cloneName = "ct_unprivileged_clone"
		created, cloneErr := postgrescatalog.CloneDatabase(ctx, limited.String(), cloneName, template, templateCatalogAdmissionTimeout, func(*sql.Conn) error { return nil })
		if created {
			t.Cleanup(func() {
				if err := postgrescleanup.DropOwnedDatabase(context.Background(), owner.AdminDSN(), cloneName); err != nil {
					t.Error(err)
				}
			})
		}
		if !created || cloneErr != nil {
			t.Fatalf("durable clone requires unrelated checkpoint privilege: created=%v error=%v", created, cloneErr)
		}
	})

	// A failed copy must not publish a database.
	const failedName = "ct_failed_copy"
	if created, err := postgrescatalog.CloneDatabase(ctx, owner.AdminDSN(), failedName, "ct_missing_preparation_template", templateCatalogAdmissionTimeout, func(*sql.Conn) error { return nil }); created || err == nil {
		t.Fatal("missing template was accepted")
	}
	var exists bool
	if err := admin.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname=$1)", failedName).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("failed template copy was published")
	}
}

func startTemplatePreparationHarness(t *testing.T) *Cluster {
	t.Helper()
	owner, err := Start(t.Context(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := owner.Close(ctx); err != nil {
			t.Error(err)
		}
	})
	return owner
}

// ownedBinding is what a caller that owns its cluster attaches with: the
// binding the cluster publishes and the exclusive allocation the cluster is.
func ownedBinding(t *testing.T, owner *Cluster) map[string]string {
	t.Helper()
	binding, err := owner.Binding()
	if err != nil {
		t.Fatal(err)
	}
	maps.Copy(binding, suiteservices.PostgresAllocation{Isolation: "exclusive", Ref: "owned:" + owner.Generation()}.Environment())
	return binding
}

// Generations copied from one seed share PostgreSQL's data-directory identity,
// so only the harness-assigned identity distinguishes them. Each adopts and
// seals a template that carries the complete canonical migration chain.
func TestSeededGenerationsAdoptTemplateWithDistinctIdentity(t *testing.T) {
	if suiteservices.LookupEnvValue(nil, suiteservices.PGAdminDSNEnv) != "" {
		t.Fatal("self-owned lifecycle selection acquired an unused broker cluster")
	}
	source, err := dbmigrations.Source()
	if err != nil {
		t.Fatal(err)
	}
	chain, err := database_migrations.InspectSource(source)
	if err != nil {
		t.Fatal(err)
	}
	type generation struct{ identity, system string }
	observe := func() generation {
		owner := startTemplatePreparationHarness(t)
		ctx := t.Context()
		admin, err := sql.Open("pgx", owner.AdminDSN())
		if err != nil {
			t.Fatal(err)
		}
		defer admin.Close()
		var observed generation
		var seedPending bool
		var walCompression, fsync, fullPageWrites, synchronousCommit string
		if err := admin.QueryRowContext(ctx, `SELECT current_setting('cluster_name'), (SELECT system_identifier::text FROM pg_control_system()), EXISTS (SELECT 1 FROM pg_database WHERE datname=$1 AND NOT datistemplate), current_setting('wal_compression'), current_setting('fsync'), current_setting('full_page_writes'), current_setting('synchronous_commit')`, pgcontract.SeedTemplateName()).Scan(&observed.identity, &observed.system, &seedPending, &walCompression, &fsync, &fullPageWrites, &synchronousCommit); err != nil {
			t.Fatal(err)
		}
		// WAL compression shrinks clone WAL; durability settings stay on.
		if walCompression != "lz4" || fsync != "on" || fullPageWrites != "on" || synchronousCommit != "on" {
			t.Fatalf("generation settings wal_compression=%s fsync=%s full_page_writes=%s synchronous_commit=%s", walCompression, fsync, fullPageWrites, synchronousCommit)
		}
		if observed.identity != owner.Generation() || !seedPending || owner.seedTemplate != pgcontract.SeedTemplateName() {
			t.Fatalf("generation %q reports %q; unadopted seed template present=%v", owner.Generation(), observed.identity, seedPending)
		}
		if reported, err := serverGeneration(ctx, owner.AdminDSN()); err != nil || reported != observed.identity {
			t.Fatal("the server does not report the assigned identity", reported, err)
		}
		template, err := owner.PrepareTemplate(ctx, "")
		if err != nil {
			t.Fatal(err)
		}
		var seedRemains, sealed bool
		if err := admin.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname=$1), EXISTS (SELECT 1 FROM pg_database WHERE datname=$2 AND datistemplate AND NOT datallowconn)`, pgcontract.SeedTemplateName(), template).Scan(&seedRemains, &sealed); err != nil {
			t.Fatal(err)
		}
		if seedRemains || !sealed {
			t.Fatalf("adoption left the seed template=%v or an unsealed template=%v", seedRemains, !sealed)
		}
		// A client is admitted only when the server behind the binding reports
		// the identity the binding names.
		client, err := pgtest.Attach(ctx, ownedBinding(t, owner))
		if err != nil || client.ProvisioningGeneration() != observed.identity {
			t.Fatal("attachment does not verify the assigned identity", err)
		}
		clone, err := client.PrepareDatabase(ctx, "seeded")
		if err != nil {
			t.Fatal(err)
		}
		db, err := pgtest.OpenPurposeDatabase(ctx, clone.DSN, postgres.PurposeMigration)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		var applied int
		var latest int64
		if err := db.QueryRowContext(ctx, `SELECT count(DISTINCT version_id) FILTER (WHERE version_id > 0 AND is_applied), coalesce(max(version_id), 0) FROM goose_db_version`).Scan(&applied, &latest); err != nil {
			t.Fatal(err)
		}
		if applied != len(chain.Entries) || latest != chain.MaxVersion {
			t.Fatalf("seeded clone carries %d migrations through %d, want %d through %d", applied, latest, len(chain.Entries), chain.MaxVersion)
		}
		closeCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		if err := owner.Close(closeCtx); err != nil {
			t.Fatal(err)
		}
		return observed
	}
	first, second := observe(), observe()
	if first.system != second.system {
		t.Fatal("generations did not start from one seed", first.system, second.system)
	}
	if first.identity == second.identity {
		t.Fatal("seeded generations share an identity", first.identity)
	}
}
