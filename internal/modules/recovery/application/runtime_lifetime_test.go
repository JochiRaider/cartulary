package application_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/application"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/recoverystate"
)

// These tests characterize resource lifetimes only through the public
// operations, so a change to the private openers cannot change what they
// observe. Every acquisition, failed acquisition, use, journal write and
// release is recorded in one ordered event log.

// liveRestoreAcquisitions is the acquisition order of the three live-source
// operations. Configuration loads hold nothing to release. Restore reads no
// source object bytes, so the source object store is never opened.
var liveRestoreAcquisitions = []string{
	"source-configuration",
	"target-configuration",
	"source-postgres",
	"target-postgres",
	"target-objects",
	"source-backups",
}

var sourceOnlyAcquisitions = []string{
	"source-configuration",
	"source-postgres",
	"source-backups",
}

type acquisitionStep struct {
	resource string
	context  string
	kind     application.FailureKind
	// deadlineKind is the reported kind when the acquisition fails because the
	// operation deadline expired; empty when the step takes no context.
	deadlineKind application.FailureKind
}

var liveRestoreAcquisitionSteps = []acquisitionStep{
	{"source-configuration", "load source deployment configuration", application.FailureLocalConfigInvalid, ""},
	{"target-configuration", "load target deployment configuration", application.FailureLocalConfigInvalid, ""},
	{"source-postgres", "open source postgres", application.FailureLocalConfigInvalid, application.FailureTimeoutElapsed},
	{"target-postgres", "open target postgres", application.FailureLocalConfigInvalid, application.FailureTimeoutElapsed},
	{"target-objects", "open target object store", application.FailureLocalConfigInvalid, application.FailureTimeoutElapsed},
	{"source-backups", "open source backup storage", application.FailureLocalConfigInvalid, application.FailureTimeoutElapsed},
}

var sourceOnlyAcquisitionSteps = []acquisitionStep{
	{"source-configuration", "load source deployment configuration", application.FailureLocalConfigInvalid, ""},
	{"source-postgres", "open source postgres", application.FailureLocalConfigInvalid, application.FailureTimeoutElapsed},
	{"source-backups", "open source backup storage", application.FailureLocalConfigInvalid, application.FailureTimeoutElapsed},
}

type lifetimeOperation struct {
	name string
	// invariantKind is the operation's failure kind for a post-acquisition
	// state-catalog failure.
	invariantKind application.FailureKind
	run           func(context.Context, application.Service) (application.Result, error)
}

func liveRestoreOperations() []lifetimeOperation {
	return []lifetimeOperation{
		{"restore latest", application.FailureRestoreInvariantCheck, func(ctx context.Context, service application.Service) (application.Result, error) {
			return service.RestoreLatest(ctx, application.RestoreLatestRequest{
				OperationID: uuid.New(), SourceConfigPath: lifetimeSourceConfig, TargetConfigPath: lifetimeTargetConfig, ConfirmedBackupSet: uuid.New(),
			}, nil)
		}},
		{"restore-verify latest", application.FailureVerificationInvariantCheck, func(ctx context.Context, service application.Service) (application.Result, error) {
			return service.RestoreVerifyLatest(ctx, application.RestoreVerifyLatestRequest{
				OperationID: uuid.New(), SourceConfigPath: lifetimeSourceConfig, TargetConfigPath: lifetimeTargetConfig,
			}, nil)
		}},
		{"restore-verify due", application.FailureVerificationInvariantCheck, func(ctx context.Context, service application.Service) (application.Result, error) {
			return service.RestoreVerifyDue(ctx, application.RestoreVerifyDueRequest{
				OperationID: uuid.New(), SourceConfigPath: lifetimeSourceConfig, TargetConfigPath: lifetimeTargetConfig, AttemptTimeout: time.Minute,
			}, nil)
		}},
	}
}

func sourceOnlyOperations() []lifetimeOperation {
	return []lifetimeOperation{
		{"backup inspect latest", "", func(ctx context.Context, service application.Service) (application.Result, error) {
			return service.BackupInspectLatest(ctx, application.BackupInspectLatestRequest{OperationID: uuid.New(), SourceConfigPath: lifetimeSourceConfig}, nil)
		}},
		{"backup create", "", func(ctx context.Context, service application.Service) (application.Result, error) {
			return service.BackupCreate(ctx, application.BackupCreateRequest{OperationID: uuid.New(), SourceConfigPath: lifetimeSourceConfig}, nil)
		}},
		{"backup export latest", "", func(ctx context.Context, service application.Service) (application.Result, error) {
			return service.BackupExportLatest(ctx, application.BackupExportLatestRequest{OperationID: uuid.New(), SourceConfigPath: lifetimeSourceConfig, OutputDirectory: "/lifetime/export"}, nil)
		}},
	}
}

func portableRestoreOperation() lifetimeOperation {
	return lifetimeOperation{name: "restore bundle", run: func(ctx context.Context, service application.Service) (application.Result, error) {
		return service.RestoreBundle(ctx, application.RestoreBundleRequest{
			OperationID: uuid.New(), BundleDirectory: "/lifetime/bundle", TargetConfigPath: lifetimeTargetConfig, ConfirmedBackupSet: uuid.New(),
		}, nil)
	}}
}

// TestRestoreRuntimeFailureClosesCreatedResourcesInReverseOrder_Unit fails
// each live-source acquisition in turn, for every live operation. Resources
// acquired before the failure are released once in reverse order, nothing is
// acquired after it, and the original failure is reported.
func TestRestoreRuntimeFailureClosesCreatedResourcesInReverseOrder_Unit(t *testing.T) {
	for _, operation := range liveRestoreOperations() {
		for _, step := range liveRestoreAcquisitionSteps {
			assertAcquisitionFailure(t, operation, liveRestoreAcquisitions, step, step.kind, errInjectedAcquisition)
			if step.deadlineKind != "" {
				assertAcquisitionFailure(t, operation, liveRestoreAcquisitions, step, step.deadlineKind, errInjectedDeadline)
			}
		}
	}
}

// TestSourceRuntimeFailureClosesCreatedPostgres_Unit covers the separate
// source-only opener used by capture, inspection and export.
func TestSourceRuntimeFailureClosesCreatedPostgres_Unit(t *testing.T) {
	for _, operation := range sourceOnlyOperations() {
		for _, step := range sourceOnlyAcquisitionSteps {
			assertAcquisitionFailure(t, operation, sourceOnlyAcquisitions, step, step.kind, errInjectedAcquisition)
			if step.deadlineKind != "" {
				assertAcquisitionFailure(t, operation, sourceOnlyAcquisitions, step, step.deadlineKind, errInjectedDeadline)
			}
		}
	}
}

// TestLiveRestoreOperationsReleaseRuntimeOnceAfterUse_Unit returns early after
// every live resource is acquired and used, and completes a no-due
// verification. Each handle is released exactly once, after its last use and
// after terminal evidence, in reverse acquisition order.
func TestLiveRestoreOperationsReleaseRuntimeOnceAfterUse_Unit(t *testing.T) {
	catalog, err := recoveryassembly.CurrentRecoveryStateCatalog()
	if err != nil {
		t.Fatal(err)
	}
	release := []string{
		"release source-backups",
		"release target-objects",
		"release target-postgres",
		"release source-postgres",
	}
	for _, operation := range liveRestoreOperations() {
		fixture := newLifetimeFixture(t, nil)
		service := fixture.service()
		service.RecoveryStateCatalog = catalog
		service.ValidateStateCoverage = func(_ context.Context, db dbport.DB, _ *recoverystate.Catalog) error {
			fixture.use(db, "use")
			return errInjectedCoverage
		}
		_, err := operation.run(context.Background(), service)
		if !errors.Is(err, errInjectedCoverage) {
			t.Fatalf("%s: error = %v; want the injected state-coverage failure", operation.name, err)
		}
		if kind, _ := application.FailureKindOf(err); kind != operation.invariantKind {
			t.Fatalf("%s: failure kind = %q; want %q", operation.name, kind, operation.invariantKind)
		}
		want := append(acquired(liveRestoreAcquisitions), "use source-postgres")
		fixture.assertEvents(operation.name+" early return", append(want, release...))
	}

	fixture := newLifetimeFixture(t, nil)
	service := fixture.service()
	service.RecoveryStateCatalog = catalog
	service.ValidateStateCoverage = func(_ context.Context, db dbport.DB, _ *recoverystate.Catalog) error {
		fixture.use(db, "use")
		return nil
	}
	extensions, err := recovery.NewExtensionBackupCatalog(nil)
	if err != nil {
		t.Fatal(err)
	}
	service.ExtensionBackups = extensions
	service.NewEvidenceRepository = func(pool dbport.DB) (application.RecoveryEvidenceRepository, error) {
		return lifetimeJournal{fixture: fixture, pool: pool}, nil
	}
	fixture.queryableSource = true
	result, err := liveRestoreOperations()[2].run(context.Background(), service)
	if err != nil {
		t.Fatalf("no-due verification failed: %v", err)
	}
	if result.Status != application.ResultNoOp {
		t.Fatalf("no-due verification status = %q; want %q", result.Status, application.ResultNoOp)
	}
	want := append(acquired(liveRestoreAcquisitions),
		"use source-postgres",
		"query source-postgres",
		"journal-admission source-postgres",
		"journal-completion source-postgres no_op",
	)
	fixture.assertEvents("no-due verification", append(want, release...))

	// Restore latest and restore-verify latest choose their backup under the
	// operation lock (Core 01 REQ-01-595): the lock is taken before the first
	// source read, and a source that refuses the lock is never read. This
	// source holds no backup, so a selection that runs finds none.
	for _, operation := range liveRestoreOperations()[:2] {
		for _, lockable := range []bool{true, false} {
			fixture := newLifetimeFixture(t, nil)
			fixture.lockableSource, fixture.queryableSource = lockable, true
			service := fixture.service()
			service.RecoveryStateCatalog, service.ExtensionBackups = catalog, extensions
			service.ValidateStateCoverage = func(_ context.Context, db dbport.DB, _ *recoverystate.Catalog) error {
				fixture.use(db, "use")
				return nil
			}
			_, err := operation.run(context.Background(), service)
			want := append(acquired(liveRestoreAcquisitions), "use source-postgres")
			wantKind := operation.invariantKind
			if lockable {
				want = append(want, "lock source-postgres", "query source-postgres")
				wantKind = application.FailureNoSuccessfulRetainedBackup
			}
			label := fmt.Sprintf("%s selection with a lockable source %t", operation.name, lockable)
			if kind, _ := application.FailureKindOf(err); kind != wantKind {
				t.Errorf("%s: failure kind %q (%v); want %q", label, kind, err, wantKind)
			}
			if want = append(want, release...); !reflect.DeepEqual(fixture.events, want) {
				t.Errorf("%s: events\n got %q\nwant %q", label, fixture.events, want)
			}
		}
	}

	t.Run("a reused operation identity", func(t *testing.T) {
		exerciseOperationIdentityReuse(t, catalog, extensions)
	})
}

// exerciseOperationIdentityReuse runs backup creation, export and a no-due
// verification against each kind of prior journal evidence for their
// operation identity. A fresh identity is admitted. A succeeded backup
// creation replays only while its backup set is published and retained; this
// fixture holds no retained backup set, so the replay fails closed (the
// process rows cover a replay that succeeds). Every other prior record fails
// closed with the operation's journal failure and writes nothing.
func exerciseOperationIdentityReuse(t *testing.T, catalog *recoverystate.Catalog, extensions *recovery.ExtensionBackupCatalog) {
	backupSetID := uuid.New()
	point := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	completion := func(result application.ResultStatus) *application.RecoveryCompletionRecord {
		return &application.RecoveryCompletionRecord{Result: result, BackupSetID: &backupSetID, ConsistencyPointAt: &point, StartedAt: point, CompletedAt: point.Add(time.Minute)}
	}
	priors := []struct {
		name  string
		prior application.RecoveryOperationEvidence
	}{
		{"fresh", application.RecoveryOperationEvidence{}},
		{"started only", application.RecoveryOperationEvidence{Admitted: true}},
		{"failed", application.RecoveryOperationEvidence{Admitted: true, Completion: completion(application.ResultFailed)}},
		{"succeeded", application.RecoveryOperationEvidence{Admitted: true, Completion: completion(application.ResultSucceeded)}},
	}
	releaseSource := []string{"release source-backups", "release source-postgres"}
	for _, operation := range []struct {
		name string
		run  func(context.Context, application.Service) (application.Result, error)
		// fresh is what a fresh identity records from its admission on, and
		// freshKind its failure in this fixture.
		fresh     []string
		freshKind application.FailureKind
		journal   application.FailureKind
	}{
		{"backup create", sourceOnlyOperations()[1].run,
			[]string{"journal-admission source-postgres", "use source-postgres", "journal-completion source-postgres failed"},
			application.FailureBackupPublication, application.FailureBackupJournalWrite},
		{"backup export latest", sourceOnlyOperations()[2].run,
			[]string{"journal-admission source-postgres", "journal-completion source-postgres failed"},
			application.FailureTransferPublication, application.FailureExportJournalWrite},
	} {
		for _, prior := range priors {
			fixture := newLifetimeFixture(t, nil)
			fixture.lockableSource, fixture.queryableSource = true, true
			service := fixture.service()
			service.RecoveryStateCatalog, service.ExtensionBackups = catalog, extensions
			service.ValidateStateCoverage = func(_ context.Context, db dbport.DB, _ *recoverystate.Catalog) error {
				fixture.use(db, "use")
				return errInjectedCoverage
			}
			service.ProjectFailureEvidence = func(kind application.FailureKind) (string, string) { return "recovery_failed", string(kind) }
			service.NewEvidenceRepository = func(pool dbport.DB) (application.RecoveryEvidenceRepository, error) {
				return lifetimeJournal{fixture: fixture, pool: pool, prior: prior.prior}, nil
			}
			_, err := operation.run(context.Background(), service)
			want := append(acquired(sourceOnlyAcquisitions), "lock source-postgres")
			wantKind := operation.journal
			switch {
			case prior.name == "fresh":
				want, wantKind = append(want, operation.fresh...), operation.freshKind
			case prior.name == "succeeded" && operation.name == "backup create":
				want = append(want, "journal-refusal source-postgres", "query source-postgres")
			default:
				want = append(want, "journal-refusal source-postgres")
			}
			if kind, _ := application.FailureKindOf(err); kind != wantKind {
				t.Errorf("%s after %s: failure kind %q (%v); want %q", operation.name, prior.name, kind, err, wantKind)
			}
			fixture.assertEvents(operation.name+" after "+prior.name, append(want, releaseSource...))
		}
	}
	for _, prior := range priors[1:] {
		fixture := newLifetimeFixture(t, nil)
		fixture.queryableSource = true
		service := fixture.service()
		service.RecoveryStateCatalog, service.ExtensionBackups = catalog, extensions
		service.ValidateStateCoverage = func(_ context.Context, db dbport.DB, _ *recoverystate.Catalog) error {
			fixture.use(db, "use")
			return nil
		}
		service.NewEvidenceRepository = func(pool dbport.DB) (application.RecoveryEvidenceRepository, error) {
			return lifetimeJournal{fixture: fixture, pool: pool, prior: prior.prior}, nil
		}
		_, err := liveRestoreOperations()[2].run(context.Background(), service)
		if kind, _ := application.FailureKindOf(err); kind != application.FailureVerificationJournalWrite {
			t.Errorf("no-due verification after %s: failure kind %q (%v)", prior.name, kind, err)
		}
		want := append(acquired(liveRestoreAcquisitions), "use source-postgres", "query source-postgres", "journal-refusal source-postgres")
		fixture.assertEvents("no-due verification after "+prior.name, append(want,
			"release source-backups", "release target-objects", "release target-postgres", "release source-postgres"))
	}
}

// TestRestoreEntryPointsRequireEveryTargetOpener_Unit removes each target
// participant opener in turn, the temporary-work opener that stages proof
// scratch included. Every restore entry point, portable restore included,
// rejects the target as invalid configuration after loading it and before
// opening any resource, so no later stage can skip a participant.
func TestRestoreEntryPointsRequireEveryTargetOpener_Unit(t *testing.T) {
	removals := []struct {
		opener  string
		remove  func(*application.Deployment)
		service func(*application.Service)
	}{
		{"postgres opener", func(deployment *application.Deployment) { deployment.OpenPostgres = nil }, nil},
		{"object-store opener", func(deployment *application.Deployment) { deployment.OpenObjectStore = nil }, nil},
		{"Reference Pack storage opener", func(deployment *application.Deployment) { deployment.OpenReferencePacks = nil }, nil},
		{"export-output storage opener", func(deployment *application.Deployment) { deployment.OpenExportOutputs = nil }, nil},
		{"temporary work opener", nil, func(service *application.Service) { service.OpenTemporaryWork = nil }},
	}
	portable := portableRestoreOperation()
	for _, operation := range append(liveRestoreOperations(), portable) {
		loads := []string{"acquire source-configuration", "acquire target-configuration"}
		if operation.name == portable.name {
			loads = loads[1:]
		}
		for _, removal := range removals {
			fixture := newLifetimeFixture(t, nil)
			fixture.editTarget = removal.remove
			service := fixture.portableService()
			if removal.service != nil {
				removal.service(&service)
			}
			_, err := operation.run(context.Background(), service)
			label := fmt.Sprintf("%s without the target %s", operation.name, removal.opener)
			if kind, ok := application.FailureKindOf(err); !ok || kind != application.FailureLocalConfigInvalid || !strings.Contains(err.Error(), removal.opener) {
				t.Fatalf("%s: error = %v (kind %q); want local_config_invalid naming the %s", label, err, kind, removal.opener)
			}
			fixture.assertEvents(label, loads)
		}
	}
	// Before it opens anything, a portable restore rejects a bundle inside a
	// target root and target roots inside each other.
	for _, overlap := range []struct {
		name   string
		bundle string
		edit   func(*application.Deployment)
	}{
		{"bundle inside the target backup storage", "/lifetime/target/backups/bundle", nil},
		{"target export outputs inside the target backup storage", "/lifetime/bundle", func(deployment *application.Deployment) {
			deployment.ExportOutputs.Path = deployment.BackupStorage.Path + "/exports"
		}},
	} {
		fixture := newLifetimeFixture(t, nil)
		fixture.editTarget = overlap.edit
		_, err := fixture.portableService().RestoreBundle(context.Background(), application.RestoreBundleRequest{
			OperationID: uuid.New(), BundleDirectory: overlap.bundle, TargetConfigPath: lifetimeTargetConfig, ConfirmedBackupSet: uuid.New(),
		}, nil)
		if kind, _ := application.FailureKindOf(err); kind != application.FailureSameObjectStoreBinding || !errors.Is(err, recovery.ErrInvalidTransfer) {
			t.Fatalf("%s: error = %v (kind %q); want %q", overlap.name, err, kind, application.FailureSameObjectStoreBinding)
		}
		fixture.assertEvents(overlap.name, []string{"acquire target-configuration"})
	}
}

// TestEveryCommandReportsAnExpiredDeadlineAsTimeout_Unit lets one step of each
// recovery command outlive the operation deadline and then fail with an error
// that names no deadline. The step's own classification would report a local
// configuration failure; every command reports timeout_elapsed instead, as
// Core 01 REQ-01-595 requires, and keeps the step's error.
func TestEveryCommandReportsAnExpiredDeadlineAsTimeout_Unit(t *testing.T) {
	const deadline = 20 * time.Millisecond
	assertTimeout := func(name string, err error) {
		t.Helper()
		if kind, ok := application.FailureKindOf(err); !ok || kind != application.FailureTimeoutElapsed || !errors.Is(err, errInjectedAcquisition) {
			t.Fatalf("%s after its deadline: error = %v (kind %q); want timeout_elapsed keeping the step error", name, err, kind)
		}
	}
	for _, operation := range append(liveRestoreOperations(), sourceOnlyOperations()...) {
		ctx, cancel := context.WithTimeout(context.Background(), deadline)
		fixture := newLifetimeFixture(t, nil)
		fixture.stall, fixture.stallUntil = "source-postgres", ctx
		_, err := operation.run(ctx, fixture.service())
		cancel()
		assertTimeout(operation.name, err)
	}

	// A restore bundle opens no source. Its recovery key load is the step.
	ctx, cancel := context.WithTimeout(context.Background(), deadline)
	defer cancel()
	service := newLifetimeFixture(t, nil).portableService()
	service.LoadRecoveryKey = func() (recovery.RecoveryEncryptionKey, error) {
		<-ctx.Done()
		return recovery.RecoveryEncryptionKey{}, errInjectedAcquisition
	}
	operation := portableRestoreOperation()
	_, err := operation.run(ctx, service)
	assertTimeout(operation.name, err)
}

func assertAcquisitionFailure(t *testing.T, operation lifetimeOperation, order []string, step acquisitionStep, wantKind application.FailureKind, injected error) {
	t.Helper()
	fixture := newLifetimeFixture(t, map[string]error{step.resource: injected})
	_, err := operation.run(context.Background(), fixture.service())
	label := fmt.Sprintf("%s with %s failing (%v)", operation.name, step.resource, injected)
	if !errors.Is(err, injected) || !strings.Contains(err.Error(), step.context) {
		t.Fatalf("%s: error = %v; want the injected failure wrapped as %q", label, err, step.context)
	}
	if kind, ok := application.FailureKindOf(err); !ok || kind != wantKind {
		t.Fatalf("%s: failure kind = %q; want %q", label, kind, wantKind)
	}
	var events, held []string
	for _, resource := range order {
		if resource == step.resource {
			events = append(events, "fail "+resource)
			break
		}
		events = append(events, "acquire "+resource)
		if !strings.HasSuffix(resource, "-configuration") {
			held = append(held, resource)
		}
	}
	for index := len(held) - 1; index >= 0; index-- {
		events = append(events, "release "+held[index])
	}
	fixture.assertEvents(label, events)
}

func acquired(order []string) []string {
	events := make([]string, 0, len(order))
	for _, resource := range order {
		events = append(events, "acquire "+resource)
	}
	return events
}

const (
	lifetimeSourceConfig = "/lifetime/source.toml"
	lifetimeTargetConfig = "/lifetime/target.toml"
)

type lifetimeFixture struct {
	// locked is the lock session of the operation in flight.
	locked          *lifetimeLockSession
	t               *testing.T
	failures        map[string]error
	events          []string
	released        map[string]int
	queryableSource bool
	// lockableSource lets the source pool take the operation lock.
	lockableSource bool
	// editTarget, when set, changes the loaded target deployment.
	editTarget func(*application.Deployment)
	// stall, when set, names an acquisition that waits until stallUntil is done
	// and then fails with errInjectedAcquisition.
	stall      string
	stallUntil context.Context
}

func newLifetimeFixture(t *testing.T, failures map[string]error) *lifetimeFixture {
	return &lifetimeFixture{t: t, failures: failures, released: map[string]int{}}
}

func (fixture *lifetimeFixture) service() application.Service {
	return application.Service{
		LoadDeployment: func(path string) (application.Deployment, error) {
			side := strings.TrimSuffix(filepath.Base(path), ".toml")
			if err := fixture.acquire(side + "-configuration"); err != nil {
				return application.Deployment{}, err
			}
			deployment := fixture.deployment(side)
			if side == "target" && fixture.editTarget != nil {
				fixture.editTarget(&deployment)
			}
			return deployment, nil
		},
		OpenTemporaryWork: func(string) (recovery.TemporaryWork, error) {
			return nil, fixture.unexpected("temporary-work")
		},
		OpenLockSession: func(_ context.Context, opened application.PostgresPool) (application.LockSession, error) {
			pool := opened.(*lifetimePool)
			if !pool.lockable {
				return nil, errors.New("unexpected lock session")
			}
			fixture.use(pool, "lock")
			fixture.locked = &lifetimeLockSession{pool: pool}
			return fixture.locked, nil
		},
	}
}

// portableService adds the portable-restore composition. Each part records an
// unexpected use, because these tests end before any of it is reached.
func (fixture *lifetimeFixture) portableService() application.Service {
	service := fixture.service()
	service.OpenTransferDirectory = func(string) (recovery.TransferDirectory, error) {
		return nil, fixture.unexpected("transfer-input")
	}
	service.NewPortableJournal = func(dbport.DB) (application.PortableRestoreJournal, error) {
		return nil, fixture.unexpected("portable-journal")
	}
	service.LoadRecoveryKey = func() (recovery.RecoveryEncryptionKey, error) {
		return recovery.RecoveryEncryptionKey{}, fixture.unexpected("recovery-key")
	}
	service.ReleaseIdentity = func() (string, error) {
		return "", fixture.unexpected("release-identity")
	}
	service.ProjectFailureEvidence = func(application.FailureKind) (string, string) { return "", "" }
	return service
}

func (fixture *lifetimeFixture) record(event string) {
	fixture.events = append(fixture.events, event)
}

func (fixture *lifetimeFixture) acquire(resource string) error {
	if resource == fixture.stall {
		<-fixture.stallUntil.Done()
		fixture.record("fail " + resource)
		return errInjectedAcquisition
	}
	if err := fixture.failures[resource]; err != nil {
		fixture.record("fail " + resource)
		return err
	}
	fixture.record("acquire " + resource)
	return nil
}

func (fixture *lifetimeFixture) release(resource string) {
	fixture.released[resource]++
	fixture.record("release " + resource)
}

// use records a use of a live handle and fails the test if it was already
// released.
//
// A handle that is not a pool is an operation lock, which runs on the session
// the fixture opened for it; the use is recorded under that session's pool.
func (fixture *lifetimeFixture) use(db dbport.DB, verb string) {
	pool, ok := db.(*lifetimePool)
	if !ok {
		if db == nil || fixture.locked == nil {
			fixture.t.Fatalf("%s received %T; want a recorded pool or an operation lock", verb, db)
		}
		if fixture.locked.ended {
			fixture.t.Fatalf("%s on the lock session after its end", verb)
		}
		pool = fixture.locked.pool
	}
	if fixture.released[pool.name] != 0 {
		fixture.t.Fatalf("%s %s after release", verb, pool.name)
	}
	fixture.record(verb + " " + pool.name)
}

func (fixture *lifetimeFixture) assertEvents(label string, want []string) {
	fixture.t.Helper()
	if !reflect.DeepEqual(fixture.events, want) {
		fixture.t.Fatalf("%s: events\n got %q\nwant %q", label, fixture.events, want)
	}
}

func (fixture *lifetimeFixture) deployment(side string) application.Deployment {
	root := func(kind string) recovery.RootBinding {
		return recovery.RootBinding{BindingKind: "filesystem_root", Path: "/lifetime/" + side + "/" + kind}
	}
	deployment := application.Deployment{
		DatabaseStorage:      root("database"),
		ObjectStorage:        root("objects"),
		ReferencePackStorage: root("reference-packs"),
		ExportOutputs:        root("exports"),
		BackupStorage:        root("backups"),
		PostgresSettings:     postgres.Settings{DSN: "postgres://lifetime@" + side + ".invalid:5432/cartulary"},
		ObjectSettings:       objectstore.Settings{BindingKind: "filesystem_root", RootPath: "/lifetime/" + side + "/objects"},
		OpenPostgres: func(context.Context) (application.PostgresPool, error) {
			if err := fixture.acquire(side + "-postgres"); err != nil {
				return nil, err
			}
			return &lifetimePool{name: side + "-postgres", fixture: fixture, queryable: side == "source" && fixture.queryableSource, lockable: side == "source" && fixture.lockableSource}, nil
		},
		OpenObjectStore: func(context.Context) (objectstore.Store, error) {
			if err := fixture.acquire(side + "-objects"); err != nil {
				return nil, err
			}
			return &lifetimeObjectStore{name: side + "-objects", fixture: fixture}, nil
		},
		OpenReferencePacks: func() (recovery.ReferencePackStorage, error) {
			return nil, fixture.unexpected(side + "-reference-packs")
		},
		OpenExportOutputs: func() (recovery.RootObjectStorage, error) {
			return nil, fixture.unexpected(side + "-exports")
		},
	}
	if side == "source" {
		deployment.OpenBackup = func(context.Context) (recovery.BackupStorage, error) {
			if err := fixture.acquire("source-backups"); err != nil {
				return nil, err
			}
			return &lifetimeBackupStorage{name: "source-backups", fixture: fixture}, nil
		}
	}
	return deployment
}

func (fixture *lifetimeFixture) unexpected(resource string) error {
	fixture.record("unexpected " + resource)
	return errors.New("unexpected acquisition of " + resource)
}

type lifetimePool struct {
	name      string
	fixture   *lifetimeFixture
	queryable bool
	lockable  bool
}

func (pool *lifetimePool) Close() {
	pool.fixture.release(pool.name)
}

func (*lifetimePool) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errors.New("unexpected Exec")
}

func (pool *lifetimePool) Query(context.Context, string, ...any) (pgx.Rows, error) {
	if !pool.queryable {
		return nil, errors.New("unexpected Query")
	}
	pool.fixture.use(pool, "query")
	return emptyRows{}, nil
}

func (*lifetimePool) QueryRow(context.Context, string, ...any) pgx.Row {
	return lifetimeRow{}
}

func (*lifetimePool) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	return nil, errors.New("unexpected BeginTx")
}

// lifetimeLockSession grants the operation lock and accepts its session
// statements. A query is answered by its pool, which records the use.
type lifetimeLockSession struct {
	pool  *lifetimePool
	ended bool
}

func (*lifetimeLockSession) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (session *lifetimeLockSession) Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error) {
	return session.pool.Query(ctx, sql, arguments...)
}

func (session *lifetimeLockSession) QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row {
	if strings.Contains(sql, "pg_try_advisory_lock") {
		return grantedLockRow{}
	}
	return session.pool.QueryRow(ctx, sql, arguments...)
}

func (*lifetimeLockSession) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	return nil, errors.New("unexpected BeginTx")
}

func (session *lifetimeLockSession) Ended() bool                              { return session.ended }
func (*lifetimeLockSession) HoldIdentity(context.Context, uuid.UUID) error    { return nil }
func (*lifetimeLockSession) ReleaseIdentity(context.Context, uuid.UUID) error { return nil }
func (session *lifetimeLockSession) End()                                     { session.ended = true }

type grantedLockRow struct{}

func (grantedLockRow) Scan(destination ...any) error {
	*destination[0].(*bool) = true
	return nil
}

type lifetimeRow struct{}

func (lifetimeRow) Scan(...any) error {
	return errors.New("unexpected Scan")
}

type emptyRows struct{}

func (emptyRows) Close()                                       {}
func (emptyRows) Err() error                                   { return nil }
func (emptyRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (emptyRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (emptyRows) Next() bool                                   { return false }
func (emptyRows) Scan(...any) error                            { return errors.New("unexpected Scan") }
func (emptyRows) Values() ([]any, error)                       { return nil, errors.New("unexpected Values") }
func (emptyRows) RawValues() [][]byte                          { return nil }
func (emptyRows) Conn() *pgx.Conn                              { return nil }
func (emptyRows) TypeMap() *pgtype.Map                         { return nil }

type lifetimeObjectStore struct {
	name    string
	fixture *lifetimeFixture
}

func (*lifetimeObjectStore) UploadTarget(context.Context, string, time.Time) (objectstore.UploadTarget, error) {
	return objectstore.UploadTarget{}, errors.New("unexpected UploadTarget")
}

func (*lifetimeObjectStore) CompleteUploadTarget(context.Context, string, io.Reader, string) error {
	return errors.New("unexpected CompleteUploadTarget")
}

func (*lifetimeObjectStore) PutObject(context.Context, string, io.Reader, int64, string) error {
	return errors.New("unexpected PutObject")
}

func (*lifetimeObjectStore) ReadObject(context.Context, string, objectstore.ReadOptions) (io.ReadCloser, objectstore.ObjectInfo, error) {
	return nil, objectstore.ObjectInfo{}, errors.New("unexpected ReadObject")
}

func (*lifetimeObjectStore) StatObject(context.Context, string) (objectstore.ObjectInfo, error) {
	return objectstore.ObjectInfo{}, errors.New("unexpected StatObject")
}

func (*lifetimeObjectStore) ListObjects(context.Context, string) ([]objectstore.ObjectInfo, error) {
	return nil, errors.New("unexpected ListObjects")
}

func (*lifetimeObjectStore) DeleteObject(context.Context, string) error {
	return errors.New("unexpected DeleteObject")
}

func (store *lifetimeObjectStore) Close() error {
	store.fixture.release(store.name)
	return nil
}

type lifetimeBackupStorage struct {
	name    string
	fixture *lifetimeFixture
}

func (*lifetimeBackupStorage) WriteArtifact(context.Context, string, []byte, string) (recovery.BackupArtifactProof, error) {
	return recovery.BackupArtifactProof{}, errors.New("unexpected WriteArtifact")
}

func (*lifetimeBackupStorage) ReadArtifact(context.Context, string, int64) ([]byte, error) {
	return nil, errors.New("unexpected ReadArtifact")
}

func (storage *lifetimeBackupStorage) Close() error {
	storage.fixture.release(storage.name)
	return nil
}

type lifetimeJournal struct {
	fixture *lifetimeFixture
	pool    dbport.DB
	// prior is the evidence the operation identity already holds.
	prior application.RecoveryOperationEvidence
}

// AppendAdmission decides against the prior evidence as the journal does: it
// records an admission, or a refusal that writes nothing.
func (journal lifetimeJournal) AppendAdmission(_ context.Context, _ application.RecoveryAdmissionRecord, rule application.AdmissionRule) (application.RecoveryOperationEvidence, error) {
	if rule.Refuses(journal.prior) {
		journal.fixture.use(journal.pool, "journal-refusal")
		return journal.prior, application.ErrOperationIdentityUsed
	}
	journal.fixture.use(journal.pool, "journal-admission")
	return journal.prior, nil
}

func (journal lifetimeJournal) AppendCompletion(_ context.Context, record application.RecoveryCompletionRecord) error {
	journal.fixture.use(journal.pool, "journal-completion")
	last := len(journal.fixture.events) - 1
	journal.fixture.events[last] += " " + string(record.Result)
	return nil
}

func (journal lifetimeJournal) FindEvidence(context.Context, uuid.UUID, application.Operation, *string) (application.RecoveryOperationEvidence, error) {
	journal.fixture.use(journal.pool, "journal-lookup")
	return journal.prior, nil
}

var (
	errInjectedAcquisition = errors.New("injected acquisition failure")
	errInjectedDeadline    = fmt.Errorf("injected acquisition timeout: %w", context.DeadlineExceeded)
	errInjectedCoverage    = errors.New("injected state coverage failure")
)
