// Package pgservice starts and owns test PostgreSQL clusters: a cluster's
// container, its per-generation credentials, the seed image generations start
// from and the one template a cluster prepares. It takes the image, the
// cluster configuration and every statement from pgcontract. A client reaches
// a cluster only through the binding the cluster publishes, which it passes
// to pgtest.Attach. This package calls the client package to open a purpose
// handle; the client package never imports it, so a test that only attaches
// links no container runtime.
package pgservice

import (
	"context"
	"errors"
	"fmt"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/pgcontract"
	"github.com/JochiRaider/cartulary/internal/testutil/pgschema"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
	"github.com/JochiRaider/cartulary/internal/testutil/testcontainersx"
	"github.com/jackc/pgx/v5/pgconn"
	dockercontainer "github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
	testcontainers "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"maps"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// These bound a physical acquisition: the whole start with its retries, one
// attempt, the port mapping, one readiness probe and the pause between two.
const (
	postgresStartupTimeout        = 180 * time.Second
	postgresStartupAttemptTimeout = 35 * time.Second
	postgresPortMappingTimeout    = 15 * time.Second
	postgresHealthPollInterval    = 250 * time.Millisecond
	postgresClientAttemptTimeout  = 5 * time.Second
)

// Cluster is the sole authority for a physical PostgreSQL lifetime. It
// holds its own state: the endpoint and generation it was admitted with, where
// its events go, the one template it prepares and whether it failed for good.
// A client learns of the cluster only from Binding.
type Cluster struct {
	Container          testcontainers.Container
	Host               string
	Port               string
	User               string
	tlsDirectory       string
	closeOnce          sync.Once
	closeErr           error
	readinessProbes    atomic.Int64
	readinessConnected func(context.Context)
	readinessFailed    func(error)
	// readinessTrace observes the readiness probes of one acquisition attempt;
	// it is nil outside that attempt.
	readinessTrace *endpointTrace

	ready  atomic.Bool
	closed atomic.Bool
	// failed is terminal: a template step that could not be settled leaves the
	// generation unusable, and recovery requires a fresh physical owner.
	failed atomic.Bool

	adminDSN    string
	dsnTemplate string
	generation  string
	// inputs is the owner process's environment as it was at acquisition.
	inputs     map[string]string
	schemaHash string
	suiteID    string
	// events publishes the cluster's fixture events. When nil they go to the
	// suite journal the inputs name.
	events func(suiteservices.Event) error

	operations    startupOperations
	templateOps   *templateOperations
	preparationMu sync.Mutex
	preparation   *templateAttempt
	templateMu    sync.Mutex
	template      templateLedger
	// seedTemplate names the migrated template a seeded generation adopts and
	// seals in place of creating and migrating one; empty for a fresh cluster.
	seedTemplate string
}

type startupOperations struct {
	source func(context.Context) (clusterSource, func(), error)
	// identity mints each physical generation's identity before its container
	// exists; initialize returns the identity the running server reports. ping
	// is one readiness probe on a handle of its own, which the attempt's trace
	// observes when one is installed.
	identity   func() (string, error)
	start      func(context.Context, testcontainers.GenericContainerRequest, testcontainersx.CreateObserver) (testcontainers.Container, error)
	wait       func(context.Context, *Cluster) error
	initialize func(context.Context, string) (string, error)
	ping       func(context.Context, string, *endpointTrace, func(context.Context)) error
	preflight  func(context.Context) (string, error)
	sleep      func(context.Context, time.Duration) error
	logs       func(context.Context, testcontainers.Container) ([]postgresLogChunk, bool, error)
}

// defaultStartupOperations start seeded generations. The seed build already
// initialized cluster prerequisites, so initialization verifies identity only.
func defaultStartupOperations() startupOperations {
	return startupOperations{source: resolveSeed, identity: newGenerationIdentity, start: testcontainersx.GenericContainerObserved, wait: func(ctx context.Context, owner *Cluster) error { return owner.WaitReady(ctx) }, initialize: serverGeneration, ping: probeCluster, logs: readPostgresStartupLogs}
}

// seedBuilderOperations provision the fresh cluster a seed is committed from,
// through the same readiness, TLS and initialization path as any generation.
func seedBuilderOperations(name string) startupOperations {
	ops := defaultStartupOperations()
	ops.source = func(context.Context) (clusterSource, func(), error) {
		return clusterSource{image: pgcontract.Image(), name: name}, func() {}, nil
	}
	ops.initialize = initializeCluster
	return ops
}

// Start acquires a physical lifetime. On unresolved startup settlement it
// returns the partial owner together with the initiating and cleanup failures.
func Start(ctx context.Context, options Options) (*Cluster, error) {
	return startOwned(ctx, options, defaultStartupOperations())
}

func (h *Cluster) AdminDSN() string {
	if h == nil {
		return ""
	}
	return h.adminDSN
}
func (h *Cluster) DSNTemplate() string {
	if h == nil {
		return ""
	}
	return h.dsnTemplate
}
func (h *Cluster) Generation() string {
	if h == nil {
		return ""
	}
	return h.generation
}

// clusterInputKeys are the process inputs a cluster's owner acts on: the
// service declaration it is admitted under, and what names the suite's
// journal and the run's execution observations.
var clusterInputKeys = [...]string{
	suiteservices.HarnessServiceDependenciesEnv,
	suiteservices.SuiteIDEnv, suiteservices.TargetEnv,
	suiteservices.SuiteRuntimeRootEnv, suiteservices.SuiteRuntimeLeaseIDEnv, suiteservices.SuiteRuntimeRunIDEnv,
	"CARTULARY_HARNESS_EXECUTION_ENABLED", "CARTULARY_HARNESS_LAUNCH_CONTEXT", "CARTULARY_HARNESS_ALLOCATION_REF",
	"CARTULARY_TEST_RESULTS_DIR", "CARTULARY_TEST_RUN_ID",
}

// processInputs snapshots the owner process's inputs. A cluster reads the
// process environment here, once, and acts on this snapshot for its lifetime.
func processInputs() map[string]string {
	inputs := make(map[string]string)
	for _, key := range clusterInputKeys {
		if value, ok := os.LookupEnv(key); ok {
			inputs[key] = value
		}
	}
	return inputs
}

// environment is the cluster's inputs in the form the suite services read.
func (h *Cluster) environment() map[string]string {
	if h.inputs == nil {
		return map[string]string{}
	}
	return h.inputs
}

// bindingEnvironment is the only Go writer of the binding names. The two
// digests are this build's own: a client compares them with its build's
// before it attaches.
func bindingEnvironment(adminDSN, dsnTemplate, template, schemaHash, generation string) map[string]string {
	return map[string]string{
		suiteservices.PGAdminDSNEnv:           adminDSN,
		suiteservices.PGDSNTemplateEnv:        dsnTemplate,
		suiteservices.PGTemplateDBEnv:         template,
		suiteservices.PGSchemaHashEnv:         schemaHash,
		suiteservices.PGGenerationEnv:         generation,
		suiteservices.PGProvisioningDigestEnv: pgcontract.ProvisioningDigest(),
		suiteservices.PGTemplateDigestEnv:     pgcontract.TemplateDigest(schemaHash),
	}
}

// Binding returns what a client attaches to this cluster with: the seven
// binding names and their values. Only an admitted, open cluster whose
// template is prepared has a binding. A client adds the allocation it works
// in before it attaches.
func (h *Cluster) Binding() (map[string]string, error) {
	if h == nil || !h.ready.Load() {
		return nil, errors.New("postgres binding requires an admitted physical owner")
	}
	if err := h.admit(); err != nil {
		return nil, err
	}
	template := h.publishedTemplate()
	if template == "" {
		return nil, errors.New("postgres binding requires a prepared template")
	}
	return bindingEnvironment(h.adminDSN, h.dsnTemplate, template, h.schemaHash, h.generation), nil
}

// NoBinding returns the binding names as a suite without a PostgreSQL cluster
// publishes them: no endpoint, template, schema or generation. Laid over an
// environment, it keeps a binding that environment inherited from reaching a
// client.
func NoBinding() map[string]string {
	return bindingEnvironment("", "", "", "", "")
}

// admit refuses work on a closed or terminally failed cluster.
func (h *Cluster) admit() error {
	if h.closed.Load() {
		return errors.New("postgres owner is closed")
	}
	if h.failed.Load() {
		return errClusterFailed
	}
	return nil
}

// errClusterFailed refuses further template work after a step that could not
// be settled.
var errClusterFailed = errors.New("postgres cluster generation is quarantined after fixture settlement failure")

func startOwned(ctx context.Context, options Options, ops startupOperations) (*Cluster, error) {
	inputs := processInputs()
	if err := suiteservices.CheckServiceDependencies(inputs, "postgres"); err != nil {
		return nil, err
	}
	if ctx == nil {
		return nil, errors.New("postgres acquisition requires a context")
	}
	ctx, cancel := context.WithTimeout(ctx, postgresStartupTimeout)
	defer cancel()
	source, release, err := ops.source(ctx)
	if err != nil {
		return nil, fmt.Errorf("prepare postgres seed: %w", err)
	}
	// The seed stays pinned until a created container references it.
	defer release()
	req := postgresContainerRequest(source, options.MemoryDataBytes)
	if len(options.Labels) > 0 {
		req.Labels = cloneLabels(options.Labels)
	}

	harness, err := testcontainersx.StartWithRetry(ctx, testcontainersx.StartConfig{
		Service:        "postgres testcontainer",
		Image:          source.image,
		MaxAttempts:    3,
		AttemptTimeout: postgresStartupAttemptTimeout,
		RetryBackoff:   500 * time.Millisecond,
		Preflight:      ops.preflight,
		Retryable:      isRetryablePostgresStartupFailure,
		Sleep:          ops.sleep,
		Observer:       options.Observer,
	}, func(ctx context.Context) (*Cluster, error) {
		return startOwnedAttempt(ctx, req, source, options, ops, inputs)
	})
	return harness, err
}

func cloneLabels(labels map[string]string) map[string]string {
	if len(labels) == 0 {
		return nil
	}
	cloned := make(map[string]string, len(labels))
	for key, value := range labels {
		cloned[key] = value
	}
	return cloned
}

// postgresContainerRequest is the shared physical shape. A seed builder runs
// initdb into a data directory outside every declared volume so it can be
// committed. A seeded generation either mounts a new anonymous volume over the
// seed path, which Docker fills from the image when the container is created,
// or, given a memory budget, keeps its data directory in a tmpfs of that size,
// into which its entrypoint copies the seed (TH-HARNESS-REQ-804). Durability
// settings are the same on either medium.
func postgresContainerRequest(source clusterSource, memoryDataBytes int64) testcontainers.ContainerRequest {
	req := testcontainers.ContainerRequest{
		Image:        source.image,
		Name:         source.name,
		ExposedPorts: []string{"5432/tcp"},
		Env:          map[string]string{"PGDATA": pgcontract.SeedDataDirectory()},
		WaitingFor:   postgresPortWaitStrategy(),
	}
	if source.seeded && memoryDataBytes > 0 {
		req.Env["PGDATA"] = pgcontract.MemoryDataDirectory()
		req.HostConfigModifier = func(host *dockercontainer.HostConfig) {
			host.Tmpfs = map[string]string{memoryDataRoot(): fmt.Sprintf("size=%d,mode=0755", memoryDataBytes)}
		}
		return req
	}
	if source.seeded {
		req.ConfigModifier = func(config *dockercontainer.Config) {
			config.Volumes = map[string]struct{}{pgcontract.SeedVolumeRoot(): {}}
		}
		return req
	}
	maps.Copy(req.Env, pgcontract.InitdbEnvironment())
	return req
}

func startOwnedAttempt(ctx context.Context, req testcontainers.ContainerRequest, source clusterSource, options Options, ops startupOperations, inputs map[string]string) (partial *Cluster, retErr error) {
	diagnostic := newStartupDiagnostic(ctx)
	diagnostic.logs = ops.logs
	stage := "container_start"
	identity, err := ops.identity()
	if err != nil {
		return nil, err
	}
	// The identity is a server setting, not data-directory state, so every
	// generation copied from one seed remains distinguishable.
	req, tlsDirectory, err := preparePostgresTLS(req, identity, !source.seeded)
	if err != nil {
		return nil, err
	}
	harness := &Cluster{User: pgcontract.AdminLogin(), tlsDirectory: tlsDirectory, operations: ops, inputs: inputs, schemaHash: pgschema.MustHash(), suiteID: suiteservices.SuiteID(inputs), events: options.Events}
	intentRecorded, providerCalled := false, false
	defer func() {
		if retErr == nil {
			diagnostic.advance(stage)
			diagnostic.Stage, diagnostic.Outcome, diagnostic.CleanupOutcome = stage, "ready", "not_needed"
			diagnostic.ElapsedMS = time.Since(diagnostic.start).Milliseconds()
			diagnostic.ProbeCount = int(harness.readinessProbes.Load())
			if options.Readiness != nil {
				options.Readiness(diagnostic.PostgresReadinessDiagnostic)
			}
			return
		}
		diagnostic.finish(stage, retErr)
		diagnostic.observeContainer(harness.Container)
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		// No ready binding or borrower exists. Do not spend the removal budget
		// waiting for graceful shutdown of an unpublished failed allocation.
		cleanupErr := harness.closeOwned(cleanupCtx, testcontainers.StopTimeout(0))
		cancel()
		if cleanupErr == nil && (harness.Container != nil || (intentRecorded && !providerCalled)) && options.Settled != nil {
			cleanupErr = options.Settled(harness)
		}
		diagnostic.CleanupOutcome = "completed"
		partial = nil
		if cleanupErr != nil {
			diagnostic.CleanupOutcome = "unresolved"
			partial = harness
		}
		retErr = &postgresStartupFailure{primary: retErr, cleanup: cleanupErr, diagnostic: diagnostic}
	}()
	if options.BeforeAcquire != nil {
		if err := options.BeforeAcquire(harness); err != nil {
			return nil, err
		}
	}
	intentRecorded = options.BeforeAcquire != nil
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	providerCalled = true
	createCtx, finishCreate := context.WithCancel(ctx)
	if options.BeforeAcquire != nil {
		if deadline, ok := ctx.Deadline(); ok {
			finishCreate()
			createCtx, finishCreate = context.WithDeadline(context.WithoutCancel(ctx), deadline)
		}
	}
	container, err := ops.start(createCtx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          false,
	}, diagnostic.publicationObserver(req.ExposedPorts))
	finishCreate()
	harness.Container = container
	if container != nil && options.Acquired != nil {
		if publicationErr := options.Acquired(harness); publicationErr != nil {
			return nil, errors.Join(err, publicationErr)
		}
	}
	if err != nil {
		return nil, err
	}
	if container == nil {
		return nil, errors.New("postgres provider returned no container")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := container.Start(ctx); err != nil {
		return nil, err
	}
	diagnostic.advance(stage)
	stage = "endpoint_resolution"
	endpointCtx, cancelEndpoint := context.WithTimeout(ctx, postgresPortMappingTimeout)
	defer cancelEndpoint()
	host, err := container.Host(endpointCtx)
	if err != nil {
		return nil, fmt.Errorf("resolve postgres host: %w", err)
	}

	port, err := container.MappedPort(endpointCtx, "5432/tcp")
	if err != nil {
		return nil, fmt.Errorf("resolve postgres mapped port: %w", err)
	}
	diagnostic.endpoint.selectEndpoint(endpointCtx, container, host, port.Port())
	cancelEndpoint()

	harness.Host, harness.Port = host, port.Port()
	harness.adminDSN = certificateDSN(host, port.Port(), pgcontract.AdminDatabase(), harness.User, tlsDirectory)
	harness.dsnTemplate = strings.ReplaceAll(certificateDSN(host, port.Port(), "{database}", harness.User, tlsDirectory), "%7Bdatabase%7D", "{database}")
	diagnostic.advance(stage)
	stage = "sql_connectivity"
	harness.readinessConnected = func(probeCtx context.Context) {
		if stage == "sql_connectivity" {
			ms := time.Since(diagnostic.start).Milliseconds()
			diagnostic.FirstSQLConnectionMS = &ms
			diagnostic.advance(stage)
			stage = "security_capability"
			diagnostic.phaseContext = probeCtx
		}
	}
	harness.readinessFailed = diagnostic.recordProbeFailure
	harness.readinessTrace = diagnostic.endpoint
	defer func() { harness.readinessConnected = nil; harness.readinessFailed = nil; harness.readinessTrace = nil }()
	if err := ops.wait(ctx, harness); err != nil {
		return nil, &postgresGenerationFailure{fmt.Errorf("wait for postgres readiness: %w", err)}
	}
	diagnostic.advance(stage)
	stage = "generation_initialization"
	harness.generation, err = ops.initialize(ctx, harness.AdminDSN())
	if err != nil {
		return nil, &postgresGenerationFailure{fmt.Errorf("initialize postgres generation: %w", err)}
	}
	if harness.generation != identity {
		return nil, &postgresGenerationFailure{errors.New("initialize postgres generation: server reports a different generation identity")}
	}
	if source.seeded {
		harness.seedTemplate = pgcontract.SeedTemplateName()
	}
	harness.ready.Store(true)
	return harness, nil
}

func postgresPortWaitStrategy() *wait.HostPortStrategy {
	return wait.ForMappedPort("5432/tcp").WithStartupTimeout(postgresPortMappingTimeout)
}

// WaitReady consumes the caller's bounded acquisition budget. Port publication
// does not mean bootstrap has finished, so it must not start another deadline.
func (h *Cluster) WaitReady(ctx context.Context) error {
	if ctx == nil {
		return &postgresReadinessError{LastErr: errors.New("postgres readiness requires a bounded context")}
	}
	if err := ctx.Err(); err != nil {
		return &postgresReadinessError{LastErr: err, DeadlineExpired: errors.Is(err, context.DeadlineExceeded)}
	}
	if _, bounded := ctx.Deadline(); !bounded {
		return &postgresReadinessError{LastErr: errors.New("postgres readiness requires a bounded context")}
	}

	ticker := time.NewTicker(postgresHealthPollInterval)
	defer ticker.Stop()

	attempts := 0
	var lastErr error
	for {
		if err := ctx.Err(); err != nil {
			return &postgresReadinessError{Attempts: attempts, LastErr: errors.Join(lastErr, err), DeadlineExpired: errors.Is(err, context.DeadlineExceeded)}
		}
		attempts++
		h.readinessProbes.Store(int64(attempts))
		attemptCtx, attemptCancel := context.WithTimeout(ctx, postgresClientAttemptTimeout)
		err := h.operations.ping(attemptCtx, h.AdminDSN(), h.readinessTrace, h.readinessConnected)
		attemptCancel()
		if err == nil {
			return nil
		}
		if h.readinessFailed != nil {
			h.readinessFailed(err)
		}
		if isNonRetryablePostgresReadinessError(err) {
			return &postgresReadinessError{Attempts: attempts, LastErr: err}
		}

		lastErr = err
		select {
		case <-ctx.Done():
			if lastErr == nil {
				lastErr = ctx.Err()
			}
			return &postgresReadinessError{
				Attempts:        attempts,
				LastErr:         errors.Join(lastErr, ctx.Err()),
				DeadlineExpired: errors.Is(ctx.Err(), context.DeadlineExceeded),
			}
		case <-ticker.C:
		}
	}
}

func (h *Cluster) Close(ctx context.Context) error {
	if h == nil {
		return nil
	}

	return h.closeOwned(ctx)
}

func (h *Cluster) closeOwned(ctx context.Context, options ...testcontainers.TerminateOption) error {
	h.closeOnce.Do(func() {
		h.closed.Store(true)
		if h.Container != nil {
			h.closeErr = h.Container.Terminate(ctx, options...)
		}
		if h.closeErr == nil && h.tlsDirectory != "" {
			h.closeErr = os.RemoveAll(h.tlsDirectory)
		}
	})
	return h.closeErr
}

func (h *Cluster) ContainerID() string {
	if h == nil || h.Container == nil {
		return ""
	}
	return h.Container.GetContainerID()
}

type Options struct {
	Labels        map[string]string
	Observer      testcontainersx.StartObserver
	BeforeAcquire func(*Cluster) error
	Settled       func(*Cluster) error
	// Acquired publishes private cleanup authority before starting the container.
	// It must not publish a ready binding.
	Acquired  func(*Cluster) error
	Readiness func(suiteservices.PostgresReadinessDiagnostic)
	// Events publishes fixture lifecycle facts in the physical owner's suite.
	Events func(suiteservices.Event) error
	// MemoryDataBytes, when positive, keeps a seeded generation's data
	// directory in a memory-backed filesystem of this size instead of a disk
	// volume. Seed builders and direct owners leave it zero.
	MemoryDataBytes int64
}

// memoryPeakFile is the container's own cgroup v2 high-water mark, which
// charges the memory-backed data directory together with server memory.
const memoryPeakFile = "/sys/fs/cgroup/memory.peak"

// ContainerMemoryPeakBytes reads a generation container's peak memory use. Its
// owner observes it before removal; the cgroup ends with the container.
func ContainerMemoryPeakBytes(ctx context.Context, containerID string) (int64, error) {
	cli, err := testcontainers.NewDockerClientWithOpts(ctx)
	if err != nil {
		return 0, fmt.Errorf("read postgres memory peak: %w", err)
	}
	defer cli.Close()
	process, err := cli.ExecCreate(ctx, containerID, client.ExecCreateOptions{Cmd: []string{"cat", memoryPeakFile}, AttachStdout: true})
	if err != nil {
		return 0, fmt.Errorf("read postgres memory peak: %w", err)
	}
	stream, err := cli.ExecAttach(ctx, process.ID, client.ExecAttachOptions{})
	if err != nil {
		return 0, fmt.Errorf("read postgres memory peak: %w", err)
	}
	defer stream.Close()
	if deadline, ok := ctx.Deadline(); ok {
		if err := stream.Conn.SetReadDeadline(deadline); err != nil {
			return 0, fmt.Errorf("read postgres memory peak: %w", err)
		}
	}
	data, truncated, err := readPostgresLogFrames(stream.Reader)
	if err != nil || truncated {
		return 0, fmt.Errorf("read postgres memory peak: unreadable output")
	}
	peak, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil || peak <= 0 {
		return 0, fmt.Errorf("read postgres memory peak: value %q", strings.TrimSpace(string(data)))
	}
	return peak, nil
}

type postgresReadinessError struct {
	Attempts        int
	LastErr         error
	DeadlineExpired bool
}

func (e *postgresReadinessError) Error() string {
	if e == nil {
		return ""
	}
	if e.LastErr == nil {
		return "postgres did not become ready"
	}
	return fmt.Sprintf("postgres did not become ready: %v", e.LastErr)
}

func (e *postgresReadinessError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.LastErr
}

type postgresGenerationFailure struct{ error }

func (e *postgresGenerationFailure) Unwrap() error { return e.error }

func isRetryablePostgresStartupFailure(err error) bool {
	var startup *postgresStartupFailure
	if errors.As(err, &startup) {
		if startup.RetryForbidden() {
			return false
		}
		err = startup.primary
	}
	var generation *postgresGenerationFailure
	if errors.As(err, &generation) {
		return false
	}
	var readinessErr *postgresReadinessError
	if errors.As(err, &readinessErr) {
		return false
	}

	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "context deadline exceeded") &&
		(strings.Contains(lower, "5432") ||
			strings.Contains(lower, "mapped port") ||
			strings.Contains(lower, "listening port") ||
			strings.Contains(lower, "port wait") ||
			strings.Contains(lower, "wait until ready"))
}

func isNonRetryablePostgresReadinessError(err error) bool {
	if err == nil {
		return false
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "28P01", "28000", "3D000", "42501":
			return true
		}
	}

	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "password authentication failed") ||
		strings.Contains(lower, "authentication failed") ||
		strings.Contains(lower, "role") && strings.Contains(lower, "does not exist") ||
		strings.Contains(lower, "database") && strings.Contains(lower, "does not exist") ||
		strings.Contains(lower, "no pg_hba.conf entry") ||
		strings.Contains(lower, "invalid connection") ||
		strings.Contains(lower, postgres.ReasonServerVersionMismatch) ||
		strings.Contains(lower, postgres.ReasonDataChecksumsDisabled) ||
		strings.Contains(lower, postgres.ReasonLZ4CompressionUnsupported) ||
		strings.Contains(lower, postgres.ReasonDatabaseCollationMismatch) ||
		strings.Contains(lower, postgres.ReasonAdmissionFailed)
}
