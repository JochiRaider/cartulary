package pgservice

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	dbmigrations "github.com/JochiRaider/cartulary/db/migrations"
	database_migrations "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/pgcontract"
	"github.com/JochiRaider/cartulary/internal/testutil/pgschema"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/JochiRaider/cartulary/internal/testutil/postgrescleanup"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
)

// templateOperations are the steps a cluster runs on its template. Each
// cluster carries its own, so a contract fault injected into one cannot alter
// another. create and adopt confirm ownership inside their catalog admission
// and report whether the database exists; drop goes through the cleanup owner.
type templateOperations struct {
	create     func(ctx context.Context, adminDSN, name string, confirmed func() error) (bool, error)
	adopt      func(ctx context.Context, adminDSN, name, seed string, confirmed func() error) (bool, error)
	drop       func(context.Context, string, string, func(postgrescleanup.DropAttempt)) error
	open       func(context.Context, string, postgres.Purpose) (*sql.DB, error)
	initialize func(context.Context, *sql.DB, string, *database_migrations.Source) error
	close      func(*sql.DB) error
	seal       func(context.Context, string, string) error
}

// defaultTemplateOperations run the contract's steps. Opening a purpose
// handle is the one call into the client.
func defaultTemplateOperations() templateOperations {
	return templateOperations{
		create: createTemplateDatabase,
		adopt:  adoptSeedTemplate,
		drop:   postgrescleanup.DropOwnedDatabaseWithObservation,
		open:   pgtest.OpenPurposeDatabase,
		initialize: func(ctx context.Context, db *sql.DB, dsn string, source *database_migrations.Source) error {
			return pgtest.InitializeFreshDatabase(ctx, db, dsn, source, pgtest.OpenPurposeDatabase)
		},
		close: (*sql.DB).Close,
		seal:  sealTemplate,
	}
}

func (owner *Cluster) templateOperations() templateOperations {
	if owner.templateOps != nil {
		return *owner.templateOps
	}
	return defaultTemplateOperations()
}

// Template request validation runs in this order: context, owner admission,
// then identity. Each failure is a caller error that acquires no attempt.
var (
	errTemplateContextRequired = errors.New("postgres template preparation requires a context")
	errTemplateOwnerRequired   = errors.New("postgres template preparation requires an admitted physical owner")
	errInvalidTemplateIdentity = errors.New("invalid postgres template identity")
)

// templateDisposalTimeout bounds the drop of a template whose preparation
// failed. The cleanup owner retains its own tighter bound.
const templateDisposalTimeout = 35 * time.Second

type templateAttempt struct {
	name string
	done chan struct{}
	err  error
}

// templateLedger is the cluster's record of its one template: the name whose
// creation or adoption was confirmed, and the name that was sealed and
// published. Ownership is kept after a drop; physical absence, not removal of
// this proof, establishes settlement.
type templateLedger struct {
	owned     string
	published string
}

func (owner *Cluster) ownTemplate(name string) {
	owner.templateMu.Lock()
	owner.template.owned = name
	owner.templateMu.Unlock()
}

func (owner *Cluster) ownsTemplate(name string) bool {
	owner.templateMu.Lock()
	defer owner.templateMu.Unlock()
	return name != "" && owner.template.owned == name
}

func (owner *Cluster) publishTemplate(name string) {
	owner.templateMu.Lock()
	owner.template.published = name
	owner.templateMu.Unlock()
}

func (owner *Cluster) publishedTemplate() string {
	owner.templateMu.Lock()
	defer owner.templateMu.Unlock()
	return owner.template.published
}

// TemplateName is the canonical template identity of a suite: it names the
// suite and the template digest of its schema, so a suite never takes a
// template another suite made, or one made under another digest. A cluster
// prepares this name when it is asked for none; an owner that announces the
// template before preparing it takes the name from here.
func TemplateName(suiteID, schemaHash string) string {
	return fmt.Sprintf("ct_tpl_%s_%s", suiteservices.ShortHash(suiteID, 8), pgschema.ShortHash(pgcontract.TemplateDigest(schemaHash)))
}

// validTemplateIdentity admits a database name of at most 63 lower-case
// letters, digits and underscores that neither starts nor ends with an
// underscore: the form of every harness-made database name.
func validTemplateIdentity(name string) bool {
	if name == "" || len(name) > 63 || name[0] == '_' || name[len(name)-1] == '_' {
		return false
	}
	for _, character := range name {
		if (character < 'a' || character > 'z') && (character < '0' || character > '9') && character != '_' {
			return false
		}
	}
	return true
}

// PrepareTemplate builds the physical owner's immutable ordinary-fixture
// template and returns its name. An empty name uses the canonical
// suite/schema/provisioning identity. Borrowers cannot prepare or replace the
// template advertised by their owner.
// A failed attempt is terminal; recovery requires a fresh physical owner.
func (owner *Cluster) PrepareTemplate(ctx context.Context, name string) (string, error) {
	if ctx == nil {
		return "", errTemplateContextRequired
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if owner == nil || owner.Container == nil || !owner.ready.Load() || owner.closed.Load() {
		return "", errTemplateOwnerRequired
	}
	if name == "" {
		name = TemplateName(owner.suiteID, owner.schemaHash)
	}
	if !validTemplateIdentity(name) {
		return "", errInvalidTemplateIdentity
	}
	owner.preparationMu.Lock()
	if attempt := owner.preparation; attempt != nil {
		owner.preparationMu.Unlock()
		if name != attempt.name {
			return "", errors.New("postgres owner already has a different template attempt")
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-attempt.done:
			if attempt.err != nil {
				return "", attempt.err
			}
			if err := owner.admit(); err != nil {
				return "", err
			}
			return attempt.name, nil
		}
	}
	if err := owner.admit(); err != nil {
		owner.preparationMu.Unlock()
		return "", err
	}
	attempt := &templateAttempt{name: name, done: make(chan struct{})}
	owner.preparation = attempt
	owner.preparationMu.Unlock()
	preparation, cancel := context.WithTimeout(ctx, TemplatePreparationTimeout)
	defer cancel()
	err := owner.prepareTemplate(preparation, name)
	// The recipe returns only after independent handle and disposal settlement.
	if err != nil {
		owner.failed.Store(true)
	}
	owner.preparationMu.Lock()
	attempt.err = err
	close(attempt.done)
	owner.preparationMu.Unlock()
	if err != nil {
		return "", err
	}
	return name, nil
}

func (owner *Cluster) prepareTemplate(ctx context.Context, name string) (retErr error) {
	ops := owner.templateOperations()
	if owner.seedTemplate != "" {
		// The seed build created and migrated this template through the fresh
		// path below. Adoption replaces both; sealing stays per generation.
		if err := owner.provisionTemplate(ctx, name, func(confirmed func() error) (bool, error) {
			return ops.adopt(ctx, owner.adminDSN, name, owner.seedTemplate, confirmed)
		}); err != nil {
			return fmt.Errorf("adopt postgres seed template: %w", err)
		}
	} else if err := owner.provisionTemplate(ctx, name, func(confirmed func() error) (bool, error) {
		return ops.create(ctx, owner.adminDSN, name, confirmed)
	}); err != nil {
		return fmt.Errorf("create postgres template: %w", err)
	}
	// Confirmed CREATE or adoption is already in the ledger and the journal
	// before any further step. Failure never publishes the template or a
	// binding.
	defer func() {
		if retErr != nil {
			retErr = errors.Join(retErr, owner.disposeTemplate(ctx, name))
		}
	}()
	if owner.seedTemplate == "" {
		if err := owner.migrateTemplate(ctx, ops, name); err != nil {
			return err
		}
	}
	if err := ops.seal(ctx, owner.adminDSN, name); err != nil {
		return fmt.Errorf("seal postgres template: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := owner.admit(); err != nil {
		return err
	}
	owner.publishTemplate(name)
	return nil
}

// prepareSeedTemplate creates and migrates a seed builder's template through
// the fresh path. It is not sealed: each adopting generation seals its own
// copy, so a failed publication can still drop it. The builder's clean
// shutdown checkpoint settles the migration before the image is committed.
func (owner *Cluster) prepareSeedTemplate(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, TemplatePreparationTimeout)
	defer cancel()
	ops := owner.templateOperations()
	name := pgcontract.SeedTemplateName()
	if err := owner.provisionTemplate(ctx, name, func(confirmed func() error) (bool, error) {
		return ops.create(ctx, owner.adminDSN, name, confirmed)
	}); err != nil {
		return fmt.Errorf("create postgres seed template: %w", err)
	}
	return owner.migrateTemplate(ctx, ops, name)
}

// provisionTemplate runs one creation or adoption of the cluster's template.
// The step confirms ownership inside its catalog admission, before any
// further statement: the ledger takes the name, then the creation event is
// published. A step that fails leaves the cluster failed, and one that fails
// after the database exists also drops it.
func (owner *Cluster) provisionTemplate(ctx context.Context, name string, provision func(confirmed func() error) (bool, error)) error {
	if err := suiteservices.CheckServiceDependencies(owner.environment(), "postgres"); err != nil {
		return err
	}
	if err := owner.admit(); err != nil {
		return err
	}
	start := time.Now()
	created, err := provision(func() error {
		owner.ownTemplate(name)
		return owner.recordEvent(suiteservices.Event{Type: suiteservices.EventPostgresDBCreated, Name: name, Kind: "template",
			Details: owner.templateDetails(suiteservices.PostgresPreparationTemplate, "", time.Since(start))})
	})
	if !created && err == nil {
		err = errors.New("postgres creation returned no ownership proof")
	}
	if err != nil {
		owner.failed.Store(true)
		if created {
			err = errors.Join(err, owner.disposeTemplate(ctx, name))
		}
		return err
	}
	return nil
}

// migrateTemplate replays the canonical chain into a freshly created template
// and returns only after its migration handle is closed.
func (owner *Cluster) migrateTemplate(ctx context.Context, ops templateOperations, name string) (retErr error) {
	dsn := owner.dsnFor(name)
	db, err := ops.open(ctx, dsn, postgres.PurposeMigration)
	if err != nil {
		return fmt.Errorf("open postgres template: %w", err)
	}
	closed := false
	closeHandle := func() error {
		if closed {
			return nil
		}
		closed = true
		if err := ops.close(db); err != nil {
			owner.failed.Store(true)
			return fmt.Errorf("close postgres template: %w", err)
		}
		return nil
	}
	defer func() { retErr = errors.Join(retErr, closeHandle()) }()
	source, err := dbmigrations.Source()
	if err != nil {
		return fmt.Errorf("load canonical migration source: %w", err)
	}
	duration, err := suiteservices.MeasureMigration(ctx, owner.environment(), func() error { return ops.initialize(ctx, db, dsn, source) })
	if err != nil {
		return fmt.Errorf("migrate postgres template: %w", err)
	}
	if err := owner.recordEvent(suiteservices.Event{Type: suiteservices.EventPostgresDBMigrated, Name: name, Kind: "template",
		Details: owner.templateDetails(suiteservices.PostgresPreparationTemplate, name, duration)}); err != nil {
		return err
	}
	return closeHandle()
}

// disposeTemplate drops the template after a failed step. Failed setup
// receives a fresh bounded cleanup lifetime; cancellation never discards
// confirmed ownership.
func (owner *Cluster) disposeTemplate(ctx context.Context, name string) error {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), templateDisposalTimeout)
	defer cancel()
	return owner.dropTemplate(cleanup, name)
}

// dropTemplate drops the template the ledger owns and publishes each drop
// attempt under the cluster's generation. A drop or publication that fails
// leaves the cluster failed.
func (owner *Cluster) dropTemplate(ctx context.Context, name string) error {
	if !owner.ownsTemplate(name) {
		return fmt.Errorf("refuse to drop postgres database %q without exact harness ownership", name)
	}
	start := time.Now()
	var observationErr error
	dropErr := owner.templateOperations().drop(ctx, owner.adminDSN, name, func(attempt postgrescleanup.DropAttempt) {
		if owner.generation != "" {
			generation := owner.generation
			attempt.ServiceGeneration = &generation
		}
		if attempt.Validate() == nil {
			observationErr = errors.Join(observationErr, owner.recordEvent(suiteservices.Event{Type: suiteservices.EventPostgresDropAttempt, Details: map[string]any{"attempt": attempt}}))
		}
	})
	if err := errors.Join(dropErr, observationErr); err != nil {
		owner.failed.Store(true)
		return err
	}
	if err := owner.recordEvent(suiteservices.Event{
		Type:    suiteservices.EventPostgresDBDropped,
		Name:    name,
		Details: owner.templateDetails("", "", time.Since(start)),
	}); err != nil {
		owner.failed.Store(true)
		return err
	}
	return nil
}

func (owner *Cluster) dsnFor(database string) string {
	return strings.ReplaceAll(owner.dsnTemplate, "{database}", database)
}

func (owner *Cluster) recordEvent(event suiteservices.Event) error {
	if owner.events != nil {
		return owner.events(event)
	}
	return suiteservices.RecordEvent(owner.environment(), event)
}

// templateDetails is the detail of the cluster's template events: a strategy
// for a creation or migration, none for a drop; templateDatabase names the
// template a migration made.
func (owner *Cluster) templateDetails(strategy, templateDatabase string, duration time.Duration) map[string]any {
	return suiteservices.PostgresFixtureDetails{
		Strategy:         strategy,
		TemplateDatabase: templateDatabase,
		ReuseScope:       suiteservices.FixtureReuseSuiteTemplate,
		Target:           owner.inputs[suiteservices.TargetEnv],
		FixturePolicy:    suiteservices.PostgresFixturePolicySuiteTemplate,
		SchemaHash:       owner.schemaHash,
		Duration:         duration,
	}.Details()
}
