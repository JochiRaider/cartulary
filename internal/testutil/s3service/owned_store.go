// Package s3service starts and owns the test object store: its container, the
// TLS identities the store serves and lends the browser proxy, and the binding
// a suite publishes for it. It takes the image, the server command and the
// store's identity from s3contract. A store is ready when a client round-trip
// succeeds, so this package opens the store's client with s3test.Open and
// waits through it. The client package never imports this one, so a test that
// only attaches links no container runtime.
package s3service

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/s3contract"
	"github.com/JochiRaider/cartulary/internal/testutil/s3test"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
	"github.com/JochiRaider/cartulary/internal/testutil/testcontainersx"
	testcontainers "github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/wait"
)

const portMappingTimeout = 30 * time.Second

// Store is the physical service owner. Client grants borrowed operations
// without giving borrowers container termination or access to private TLS keys.
type Store struct {
	Container testcontainers.Container
	// Client is the owner's client of the store. A store has none until its
	// container has published an endpoint.
	Client       *s3test.Harness
	endpoint     string
	tlsDirectory string
	closeOnce    sync.Once
	closeErr     error
}

type Options struct {
	Labels         map[string]string
	Observer       testcontainersx.StartObserver
	AttemptTimeout time.Duration
	BeforeAcquire  func(*Store) error
	Settled        func(*Store) error
	Acquired       func(*Store) error
}

type startupOperations struct {
	container func(context.Context, testcontainers.GenericContainerRequest) (testcontainers.Container, error)
	// contact ends a startup attempt: the container has started when its
	// endpoint first accepts a connection. ready is the readiness window of the
	// started lane, which no replacement follows.
	contact   func(context.Context, *s3test.Harness) error
	ready     func(context.Context, *s3test.Harness) error
	preflight func(context.Context) (string, error)
	sleep     func(context.Context, time.Duration) error
}

func defaultStartupOperations() startupOperations {
	return startupOperations{
		container: testcontainersx.GenericContainer,
		contact:   func(ctx context.Context, h *s3test.Harness) error { return h.WaitFirstContact(ctx) },
		ready:     func(ctx context.Context, h *s3test.Harness) error { return h.WaitReady(ctx) },
	}
}

func Start(ctx context.Context, options Options) (*Store, error) {
	return start(ctx, options, defaultStartupOperations())
}

func (s *Store) Close(ctx context.Context) error {
	return s.closeWith(ctx)
}

// Abandon closes a lane that failed before it was published. Nothing in it is
// worth a graceful stop, and a store that never answered may not honor one
// within the cleanup bound, which would leave the container unsettled.
func (s *Store) Abandon(ctx context.Context) error {
	return s.closeWith(ctx, testcontainers.StopTimeout(0))
}

func (s *Store) closeWith(ctx context.Context, options ...testcontainers.TerminateOption) error {
	if s == nil {
		return nil
	}
	s.closeOnce.Do(func() {
		s.closeErr = s.Client.Close(ctx)
		if s.Container != nil {
			s.closeErr = errors.Join(s.closeErr, s.Container.Terminate(ctx, options...))
		}
		if s.closeErr == nil && s.tlsDirectory != "" {
			s.closeErr = os.RemoveAll(s.tlsDirectory)
		}
	})
	return s.closeErr
}

// storeInputKeys are the process inputs a store's owner acts on: the service
// declaration it is admitted under, and what names the suite's private runtime
// directory, where the store's TLS identities are written.
var storeInputKeys = [...]string{
	suiteservices.HarnessServiceDependenciesEnv, suiteservices.SuiteIDEnv, suiteservices.TargetEnv,
	suiteservices.SuiteRuntimeRootEnv, suiteservices.SuiteRuntimeLeaseIDEnv, suiteservices.SuiteRuntimeRunIDEnv,
	suiteservices.CallModeEnv, suiteservices.LifecycleModeEnv, suiteservices.PersistentBorrowerEnv,
	"CARTULARY_TEST_RESULTS_DIR", "CARTULARY_TEST_RUN_ID",
}

// processInputs snapshots the owner process's inputs. A start reads the
// process environment here, once, and every attempt acts on this snapshot.
func processInputs() map[string]string {
	inputs := make(map[string]string)
	for _, key := range storeInputKeys {
		if value, ok := os.LookupEnv(key); ok {
			inputs[key] = value
		}
	}
	return inputs
}

func start(ctx context.Context, options Options, ops startupOperations) (*Store, error) {
	inputs := processInputs()
	if err := suiteservices.CheckServiceDependencies(inputs, "object_store"); err != nil {
		return nil, err
	}
	req := testcontainers.ContainerRequest{
		Image:        s3contract.Image(),
		ExposedPorts: []string{s3contract.Port()},
		Cmd:          s3contract.ServerCommand(allowedOrigins(nil)),
		Env:          s3contract.ServerEnvironment(),
		WaitingFor:   portWaitStrategy(),
	}
	if len(options.Labels) > 0 {
		req.Labels = cloneLabels(options.Labels)
	}

	store, err := testcontainersx.StartWithRetry(ctx, testcontainersx.StartConfig{
		Service:        "object-store testcontainer",
		Image:          s3contract.Image(),
		MaxAttempts:    testcontainersx.DefaultMaxAttempts,
		AttemptTimeout: options.AttemptTimeout,
		RetryBackoff:   testcontainersx.DefaultRetryBackoff,
		Preflight:      ops.preflight,
		Retryable:      isRetryableStartupFailure,
		Sleep:          ops.sleep,
		Observer:       options.Observer,
	}, func(ctx context.Context) (*Store, error) {
		return startAttempt(ctx, req, options, ops, inputs)
	})
	if err != nil {
		return store, err
	}
	if err := inLane(ops.ready(ctx, store.Client)); err != nil {
		observeLane(err, store)
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		cleanupErr := store.Abandon(cleanupCtx)
		cancel()
		if cleanupErr == nil && store.Container != nil && options.Settled != nil {
			cleanupErr = options.Settled(store)
		}
		recordLaneCleanup(err, cleanupErr)
		if cleanupErr != nil {
			return store, &unsettledStartup{errors.Join(err, cleanupErr)}
		}
		return nil, fmt.Errorf("wait for object-store readiness: %w", err)
	}
	return store, nil
}

// allowedOrigins is the browser origins a store is started with: what its
// owner's environment names, or none at all.
func allowedOrigins(inputs map[string]string) string {
	if origins := strings.TrimSpace(suiteservices.LookupEnvValue(inputs, "OBJECT_STORE_CORS_ALLOWED_ORIGINS")); origins != "" {
		return origins
	}
	if origins := strings.TrimSpace(suiteservices.LookupEnvValue(inputs, "OBJECT_STORE_CORS_ORIGIN")); origins != "" {
		return origins
	}
	return s3contract.NoBrowserOrigin()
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

// Only an unresolved attempt carries a partial handle. Its ordinary cleanup
// receipt is memoized, and cannot authorize a replacement physical generation.
type unsettledStartup struct{ error }

func (e *unsettledStartup) Unwrap() error        { return e.error }
func (e *unsettledStartup) RetryForbidden() bool { return true }

func startAttempt(ctx context.Context, req testcontainers.ContainerRequest, options Options, ops startupOperations, inputs map[string]string) (partial *Store, retErr error) {
	req, directory, err := prepareTLS(req, inputs)
	if err != nil {
		return nil, err
	}
	store := &Store{tlsDirectory: directory}
	intentRecorded, providerCalled := false, false
	defer func() {
		if retErr == nil {
			return
		}
		// The container's facts are read while it still exists.
		observeLane(retErr, store)
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		cleanupErr := store.Abandon(cleanupCtx)
		cancel()
		if cleanupErr == nil && (store.Container != nil || (intentRecorded && !providerCalled)) && options.Settled != nil {
			cleanupErr = options.Settled(store)
		}
		recordLaneCleanup(retErr, cleanupErr)
		partial = nil
		if cleanupErr != nil {
			partial = store
			retErr = &unsettledStartup{errors.Join(retErr, cleanupErr)}
		}
	}()
	if options.BeforeAcquire != nil {
		if err := options.BeforeAcquire(store); err != nil {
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
	container, err := ops.container(createCtx, testcontainers.GenericContainerRequest{ContainerRequest: req, Started: false})
	finishCreate()
	store.Container = container
	if container != nil && options.Acquired != nil {
		if publicationErr := options.Acquired(store); publicationErr != nil {
			return nil, errors.Join(err, publicationErr)
		}
	}
	if err != nil {
		return nil, err
	}
	if container == nil {
		return nil, errors.New("object-store provider returned no container")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := container.Start(ctx); err != nil {
		return nil, err
	}
	host, err := container.Host(ctx)
	if err != nil {
		return nil, fmt.Errorf("resolve object-store host: %w", err)
	}
	port, err := container.MappedPort(ctx, s3contract.Port())
	if err != nil {
		return nil, fmt.Errorf("resolve object-store mapped port: %w", err)
	}
	store.endpoint = host + ":" + port.Port()
	// The owner's client is bound like any other: by the connection this
	// store publishes.
	store.Client, err = s3test.Open(store.ownerConnection())
	if err != nil {
		return nil, fmt.Errorf("open object-store client: %w", err)
	}
	if err := inLane(ops.contact(ctx, store.Client)); err != nil {
		return nil, fmt.Errorf("wait for object-store first contact: %w", err)
	}
	return store, nil
}

func portWaitStrategy() *wait.HostPortStrategy {
	return wait.ForMappedPort(s3contract.Port()).WithStartupTimeout(portMappingTimeout)
}

// observeLane records, beside a client readiness failure of this lane, the
// facts only the lane's owner can read: whether the store's port had a
// listener and what state the container was in.
func observeLane(err error, store *Store) {
	var failure *laneReadinessError
	if !errors.As(err, &failure) || store == nil || store.Container == nil {
		return
	}
	// Each fact has its own bound, so a container too stuck to answer one
	// question does not cost the other its answer.
	listenerCtx, cancelListener := context.WithTimeout(context.Background(), inspectionTimeout)
	failure.storeListener = storeListener(listenerCtx, store.Container)
	cancelListener()
	inspectCtx, cancel := context.WithTimeout(context.Background(), inspectionTimeout)
	defer cancel()
	state, inspectErr := store.Container.State(inspectCtx)
	if inspectErr != nil || state == nil {
		failure.containerState = "unavailable"
		failure.healthState = "unavailable"
		return
	}
	failure.containerState = string(state.Status)
	if failure.containerState == "" {
		failure.containerState = "unavailable"
	}
	failure.healthState = "none"
	if state.Health != nil {
		failure.healthState = string(state.Health.Status)
	}
	exitCode := state.ExitCode
	oomKilled := state.OOMKilled
	failure.exitCode = &exitCode
	failure.oomKilled = &oomKilled
}

const inspectionTimeout = 2 * time.Second

// storeListener reports whether a socket listens on the store's port inside
// the container. With the contact fact it tells a store that never listened
// from a published port that did not reach it. It reads the kernel's socket
// table, so it needs no client in the image and opens no connection of its
// own.
//
// The container library waits for the command's output without a deadline, and
// the container asked may be the one that is stuck. The read therefore runs
// beside the bound: when the bound ends first the fact is unavailable, and the
// read ends when the abandoned container is removed.
func storeListener(ctx context.Context, container testcontainers.Container) string {
	answer := make(chan string, 1)
	go func() {
		code, output, err := container.Exec(ctx, []string{"/bin/sh", "-c", "cat /proc/net/tcp /proc/net/tcp6 2>/dev/null; true"}, tcexec.Multiplexed())
		if err != nil || code != 0 || output == nil {
			answer <- "unavailable"
			return
		}
		answer <- listenerInSocketTable(io.LimitReader(output, 1<<20), s3contract.ListenPort())
	}()
	select {
	case listener := <-answer:
		return listener
	case <-ctx.Done():
		return "unavailable"
	}
}

// listenerInSocketTable reads /proc/net/tcp and /proc/net/tcp6 text. A row is
// a listener on port when its local address ends with the port and its state
// is TCP_LISTEN. Text without a table header is not a socket table.
func listenerInSocketTable(table io.Reader, port int) string {
	suffix := fmt.Sprintf(":%04X", port)
	headers, listening := 0, false
	scanner := bufio.NewScanner(table)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			continue
		}
		if fields[0] == "sl" {
			headers++
			continue
		}
		if strings.HasSuffix(strings.ToUpper(fields[1]), suffix) && strings.EqualFold(fields[3], "0A") {
			listening = true
		}
	}
	switch {
	case scanner.Err() != nil || headers == 0:
		return "unavailable"
	case listening:
		return "present"
	default:
		return "absent"
	}
}

func (s *Store) ContainerID() string {
	if s == nil || s.Container == nil {
		return ""
	}
	return s.Container.GetContainerID()
}
