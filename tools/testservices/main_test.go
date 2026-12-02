package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	dockercontainer "github.com/moby/moby/api/types/container"
	dockerclient "github.com/moby/moby/client"

	"github.com/JochiRaider/cartulary/internal/platform/harnessruntime"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"github.com/JochiRaider/cartulary/internal/testutil/pgcontract"
	"github.com/JochiRaider/cartulary/internal/testutil/pgservice"
	"github.com/JochiRaider/cartulary/internal/testutil/s3service"
	"github.com/JochiRaider/cartulary/internal/testutil/s3test"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices/leaseproof"

	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnesscleanupdiagnostic"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnesssuiteruntimeowner"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/testserviceslease"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
	"github.com/JochiRaider/cartulary/internal/testutil/testcontainersx"
)

func TestRunPassThroughModeStartsNoServices(t *testing.T) {
	receivedEnv := map[string]string{}
	recordedEvents := []suiteservices.Event{}
	deps := dependencies{
		startPostgres: func(context.Context, map[string]string) (postgresService, error) {
			t.Fatal("startPostgres must not run in pass-through mode")
			return postgresService{}, nil
		},
		startObjectStore: func(context.Context, map[string]string) (objectStoreService, error) {
			t.Fatal("startObjectStore must not run in pass-through mode")
			return objectStoreService{}, nil
		},
		startChild: func(argv []string, env map[string]string) (childProcess, error) {
			receivedEnv = cloneEnv(env)
			return fakeChild{}, nil
		},
		createTemplate: func(context.Context, postgresService, string) error { return nil },
		recordEvent: func(_ map[string]string, event suiteservices.Event) {
			recordedEvents = append(recordedEvents, event)
		},
		refreshSummary: func(map[string]string) {},
		suiteID: func() (string, error) {
			return "unused", nil
		},
		notifySignals: func(chan<- os.Signal, ...os.Signal) {},
		stopSignals:   func(chan<- os.Signal) {},
	}

	env := map[string]string{"CARTULARY_SENTINEL_VAR": "preserved"}
	authorizeSuiteEnv(env)

	status := run([]string{"run", "--", "ignored"}, env, deps)
	if status != 0 {
		t.Fatalf("unexpected exit status: got %d want 0", status)
	}
	if receivedEnv["CARTULARY_SENTINEL_VAR"] != "preserved" {
		t.Fatalf("expected child to inherit existing environment, got %#v", receivedEnv)
	}
	if len(recordedEvents) != 1 || recordedEvents[0].Type != suiteservices.EventWrapperPassThrough {
		t.Fatalf("expected one pass-through wrapper event, got %#v", recordedEvents)
	}
}

func TestStartSuiteIdentityRequiresExplicitPersistentProof(t *testing.T) {
	deps := defaultTestDependencies(t).dependencies
	deps.suiteID = func() (string, error) { return "ordinary-random-suite", nil }

	ordinary, err := startSuiteIdentity(map[string]string{}, deps)
	if err != nil || ordinary != "ordinary-random-suite" {
		t.Fatalf("ordinary suite identity = %q, %v", ordinary, err)
	}

	env := map[string]string{
		testServicesPersistentSessionEnv: "1",
		suiteservices.SuiteIDEnv:         "0123456789abcdef01234567",
		testServicesSessionExpiresAtEnv:  time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano),
	}
	persistent, err := startSuiteIdentity(env, deps)
	if err != nil || persistent != env[suiteservices.SuiteIDEnv] {
		t.Fatalf("persistent suite identity = %q, %v", persistent, err)
	}

	invalidID := cloneEnv(env)
	invalidID[suiteservices.SuiteIDEnv] = "caller-selected-name"
	if _, err := startSuiteIdentity(invalidID, deps); err == nil {
		t.Fatal("persistent suite identity accepted a non-hex session ID")
	}

	expired := cloneEnv(env)
	expired[testServicesSessionExpiresAtEnv] = time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)
	if _, err := startSuiteIdentity(expired, deps); err == nil {
		t.Fatal("persistent suite identity accepted an expired session")
	}
}

func TestTerminateSuitePublishesCanonicalCleanupAndIsIdempotent(t *testing.T) {
	t.Run("discarded diagnostic history", func(t *testing.T) {
		deps := defaultTestDependencies(t)
		env := cloneEnv(deps.env)
		env[suiteservices.SuiteIDEnv] = "suite-redaction"
		lease := leaseproof.Lease{SchemaID: testserviceslease.ID, LeaseID: "recovery-test", SuiteID: "suite-redaction", RunID: "wrapper-tests", ResultRoot: env["CARTULARY_TEST_RESULTS_DIR"], RunRoot: filepath.Join(env["CARTULARY_TEST_RESULTS_DIR"], "wrapper-tests"), OwnershipMode: "attach"}
		payload, err := json.Marshal(lease)
		if err != nil {
			t.Fatal(err)
		}
		leasePath := filepath.Join(t.TempDir(), "lease.json")
		if err := os.WriteFile(leasePath, payload, 0o600); err != nil {
			t.Fatal(err)
		}
		if status := runTerminateSuite([]string{"--lease", leasePath}, env, deps.dependencies); status != 0 {
			t.Fatalf("cleanup depended on discarded diagnostic history: %d", status)
		}
		events, err := suiteservices.ReadLifecycleEvents(env)
		if (err != nil && !os.IsNotExist(err)) || len(events) != 0 {
			t.Fatalf("cleanup fabricated lifecycle history: %v, %v", events, err)
		}
	})
	deps := defaultTestDependencies(t)
	env := cloneEnv(deps.env)
	env[suiteservices.SuiteIDEnv] = "suite-redaction"
	for _, event := range []string{suiteservices.LifecycleEventStartServices, suiteservices.LifecycleEventReadinessPassed} {
		if err := suiteservices.RecordLifecycleEvent(env, event, ""); err != nil {
			t.Fatal(err)
		}
	}
	// Attached services exercise terminal publication without owning a Docker
	// resource. Real owned-service termination uses the same publication path.
	lease := leaseproof.Lease{SchemaID: testserviceslease.ID, LeaseID: "cleanup-test", SuiteID: "suite-redaction", RunID: "wrapper-tests", ResultRoot: env["CARTULARY_TEST_RESULTS_DIR"], RunRoot: filepath.Join(env["CARTULARY_TEST_RESULTS_DIR"], "wrapper-tests"), OwnershipMode: "attach"}
	payload, err := json.Marshal(lease)
	if err != nil {
		t.Fatal(err)
	}
	leasePath := filepath.Join(t.TempDir(), "lease.json")
	if err := os.WriteFile(leasePath, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	for attempt := range 2 {
		if status := runTerminateSuite([]string{"--lease", leasePath}, env, deps.dependencies); status != 0 {
			t.Fatalf("termination %d failed: %d", attempt, status)
		}
		scope := loadScope(t, deps)
		if scope.Cleanup.Status != "succeeded" || scope.Cleanup.CompletedAt == "" {
			t.Fatalf("termination did not publish canonical cleanup: %#v", scope.Cleanup)
		}
	}
	events, err := suiteservices.ReadLifecycleEvents(env)
	if err != nil {
		t.Fatal(err)
	}
	terminals := 0
	for _, event := range events {
		if event.Event == suiteservices.LifecycleEventCleanupSucceeded {
			terminals++
		}
	}
	if terminals != 1 {
		t.Fatalf("expected one terminal lifecycle outcome, got %d", terminals)
	}
}

func TestRunSchedulesServiceReaperOnChildFailureAndPropagatesStatus(t *testing.T) {
	postgresClosed := 0
	objectStoreClosed := 0
	reaperLease := ""
	deps := defaultTestDependencies(t)
	deps.startPostgres = func(context.Context, map[string]string) (postgresService, error) {
		return postgresService{
			adminDSN:    "postgres://cartulary:cartulary@127.0.0.1:5432/postgres?sslmode=disable",
			host:        "127.0.0.1",
			port:        "5432",
			user:        "cartulary",
			containerID: "postgres-container",
			image:       "postgres:test",
			labels: map[string]string{
				leaseproof.LabelManaged: leaseproof.ManagedValue,
				leaseproof.LabelSuiteID: "suite-redaction",
				leaseproof.LabelRunID:   "wrapper-tests",
				leaseproof.LabelService: suiteservices.ServicePostgres,
			},
			close: func(context.Context) error {
				postgresClosed++
				return nil
			},
		}, nil
	}
	deps.startObjectStore = func(context.Context, map[string]string) (objectStoreService, error) {
		return objectStoreService{
			binding:     s3service.Binding{Endpoint: "127.0.0.1:9000", AccessKey: "object-store-access", SecretKey: "object-store-secret"},
			containerID: "object-store-container",
			image:       "object-store:test",
			labels: map[string]string{
				leaseproof.LabelManaged: leaseproof.ManagedValue,
				leaseproof.LabelSuiteID: "suite-redaction",
				leaseproof.LabelRunID:   "wrapper-tests",
				leaseproof.LabelService: suiteservices.ServiceObjectStore,
			},
			close: func(context.Context) error {
				objectStoreClosed++
				return nil
			},
		}, nil
	}
	deps.startReaper = func(leasePath string, env map[string]string) error {
		reaperLease = leasePath
		return nil
	}
	deps.startChild = func(argv []string, env map[string]string) (childProcess, error) {
		return startChildProcess([]string{"bash", "-lc", "exit 7"}, env)
	}

	status := run([]string{"run", "--", "ignored"}, deps.env, deps.dependencies)
	if status != 7 {
		t.Fatalf("unexpected exit status: got %d want 7", status)
	}
	if postgresClosed != 0 {
		t.Fatalf("postgres termination must be delegated to the reaper, got %d direct cleanup call(s)", postgresClosed)
	}
	if objectStoreClosed != 0 {
		t.Fatalf("object-store termination must be delegated to the reaper, got %d direct cleanup call(s)", objectStoreClosed)
	}
	if reaperLease == "" {
		t.Fatal("expected service reaper to be scheduled")
	}
	lease, err := readServiceLease(reaperLease)
	if err != nil {
		t.Fatalf("read reaper lease: %v", err)
	}
	if lease.SuiteID != "suite-redaction" || len(lease.Resources) != 2 {
		t.Fatalf("unexpected lease: %#v", lease)
	}
	if lease.LeaseID == "" || lease.RunRoot == "" || lease.OwnerPID == 0 || lease.CleanupState != "not_started" {
		t.Fatalf("lease missing cleanup-proof fields: %#v", lease)
	}
	if loadScope(t, deps).Failure != nil {
		t.Fatal("non-zero child exit after a successful start must not populate startup failure summary")
	}

	lifecycleEnv := cloneEnv(deps.env)
	lifecycleEnv[suiteservices.SuiteIDEnv] = "suite-redaction"
	state, ok, err := suiteservices.CurrentLifecycleState(lifecycleEnv)
	if err != nil || !ok {
		t.Fatalf("read delegated cleanup lifecycle state: state=%q ok=%t err=%v", state, ok, err)
	}
	if state != "cleaning" {
		t.Fatalf("delegated cleanup must remain cleaning until terminate-suite completes, got %q", state)
	}
	lifecycleRecords, err := suiteservices.ReadLifecycleEvents(lifecycleEnv)
	if err != nil {
		t.Fatalf("read delegated cleanup lifecycle events: %v", err)
	}
	cleanupStarts := 0
	cleanupTerminals := 0
	for _, record := range lifecycleRecords {
		if record.Event == suiteservices.LifecycleEventCleanupStarted {
			cleanupStarts++
		}
		if record.Event == suiteservices.LifecycleEventCleanupSucceeded || record.Event == suiteservices.LifecycleEventCleanupFailed {
			cleanupTerminals++
		}
	}
	if cleanupStarts != 1 || cleanupTerminals != 0 {
		t.Fatalf("delegated cleanup must emit one start and defer its terminal event, starts=%d terminals=%d records=%#v", cleanupStarts, cleanupTerminals, lifecycleRecords)
	}
	events := loadTestEvents(t, deps)
	requireTimingEvent(t, events, bucketSetup, "test-services wrapper setup")
	requireTimingEvent(t, events, bucketServiceWait, "test-services start postgres")
	requireTimingEvent(t, events, bucketMigration, "test-services prepare postgres template database")
	requireTimingEvent(t, events, bucketServiceWait, "test-services start object-store")
	requireTimingEvent(t, events, bucketTeardown, "test-services schedule service reaper")
}

func TestRunDelegatesServiceTerminationAfterChildSuccess(t *testing.T) {
	deps := defaultTestDependencies(t)
	closeCalled := make(chan string, 2)
	deps.startPostgres = func(context.Context, map[string]string) (postgresService, error) {
		return postgresService{
			adminDSN:    "postgres://cartulary:cartulary@127.0.0.1:5432/postgres?sslmode=disable",
			containerID: "postgres-container",
			image:       "postgres:test",
			labels: suiteServiceLabels(map[string]string{suiteservices.SuiteIDEnv: "suite-redaction", suiteservices.PGIsolationEnv: "exclusive", suiteservices.PGAllocationRefEnv: "testservices-unit-fixture",
				"CARTULARY_TEST_RUN_ID": "wrapper-tests"}, suiteservices.ServicePostgres),
			close: func(context.Context) error { closeCalled <- suiteservices.ServicePostgres; return nil },
		}, nil
	}
	deps.startObjectStore = func(context.Context, map[string]string) (objectStoreService, error) {
		return objectStoreService{
			binding:     s3service.Binding{Endpoint: "127.0.0.1:9000", AccessKey: "object-store-access", SecretKey: "object-store-secret"},
			containerID: "object-store-container",
			image:       "object-store:test",
			labels: suiteServiceLabels(map[string]string{suiteservices.SuiteIDEnv: "suite-redaction", suiteservices.PGIsolationEnv: "exclusive", suiteservices.PGAllocationRefEnv: "testservices-unit-fixture",
				"CARTULARY_TEST_RUN_ID": "wrapper-tests"}, suiteservices.ServiceObjectStore),
			close: func(context.Context) error { closeCalled <- suiteservices.ServiceObjectStore; return nil },
		}, nil
	}
	reaperCalls := 0
	reaperLease := ""
	deps.startReaper = func(leasePath string, _ map[string]string) error {
		reaperCalls++
		reaperLease = leasePath
		return nil
	}

	// Delegation is an ownership contract; journal latency does not prove termination.
	status := run([]string{"run", "--", "ignored"}, deps.env, deps.dependencies)
	if status != 0 {
		t.Fatalf("unexpected exit status: got %d want 0", status)
	}
	if reaperCalls != 1 {
		t.Fatalf("expected exactly one service reaper delegation, got %d", reaperCalls)
	}
	select {
	case service := <-closeCalled:
		t.Fatalf("service %s must be terminated by the reaper, not the successful wrapper", service)
	default:
	}
	lease, err := readServiceLease(reaperLease)
	if err != nil {
		t.Fatalf("read delegated service lease: %v", err)
	}
	if lease.LeaseID == "" || lease.SuiteID != "suite-redaction" || len(lease.Resources) != 2 || lease.CleanupState != "not_started" {
		t.Fatalf("unexpected delegated service lease: %#v", lease)
	}
	resources := make(map[string]string, len(lease.Resources))
	for _, resource := range lease.Resources {
		resources[resource.Service] = resource.ContainerID
	}
	if len(resources) != 2 || resources[suiteservices.ServicePostgres] != "postgres-container" || resources[suiteservices.ServiceObjectStore] != "object-store-container" {
		t.Fatalf("reaper must receive both exact service identities: %#v", resources)
	}
	lifecycleEnv := cloneEnv(deps.env)
	lifecycleEnv[suiteservices.SuiteIDEnv] = lease.SuiteID
	state, ok, err := suiteservices.CurrentLifecycleState(lifecycleEnv)
	if err != nil || !ok || state != "cleaning" {
		t.Fatalf("delegated cleanup must remain cleaning until its owner settles: state=%q ok=%t err=%v", state, ok, err)
	}
}

func TestRunStartsObjectStoreWhilePostgresTemplateIsPreparing(t *testing.T) {
	deps := defaultTestDependencies(t)
	objectStoreStarted := make(chan struct{})
	releaseObjectStore := make(chan struct{})
	childStarted := false
	preparedTemplate := ""

	deps.startPostgres = func(context.Context, map[string]string) (postgresService, error) {
		return postgresService{
			adminDSN: "postgres://cartulary:cartulary@127.0.0.1:5432/postgres?sslmode=disable",
			host:     "127.0.0.1",
			port:     "5432",
			user:     "cartulary",
			// The cluster publishes the template it was asked to prepare.
			binding: func() (map[string]string, error) {
				return map[string]string{suiteservices.PGTemplateDBEnv: preparedTemplate}, nil
			},
			close: func(context.Context) error { return nil },
		}, nil
	}
	deps.startObjectStore = func(ctx context.Context, _ map[string]string) (objectStoreService, error) {
		close(objectStoreStarted)
		select {
		case <-releaseObjectStore:
			return objectStoreService{
				binding: s3service.Binding{Endpoint: "127.0.0.1:9000", AccessKey: "object-store-access", SecretKey: "object-store-secret", ProbeBucket: "ct-suite-readiness-probe"},
				close:   func(context.Context) error { return nil },
			}, nil
		case <-ctx.Done():
			return objectStoreService{}, ctx.Err()
		}
	}
	deps.createTemplate = func(_ context.Context, _ postgresService, name string) error {
		preparedTemplate = name
		select {
		case <-objectStoreStarted:
			close(releaseObjectStore)
			return nil
		case <-time.After(time.Second):
			return errors.New("object-store did not start before postgres template preparation")
		}
	}
	deps.startChild = func(argv []string, env map[string]string) (childProcess, error) {
		childStarted = true
		if env[suiteservices.PGTemplateDBEnv] == "" {
			t.Fatal("child must receive the migrated template database name")
		}
		if env[suiteservices.S3EndpointEnv] != "127.0.0.1:9000" {
			t.Fatalf("child missing object-store endpoint: %#v", env)
		}
		if env[suiteservices.S3AccessKeyEnv] != "object-store-access" || env[suiteservices.S3SecretKeyEnv] != "object-store-secret" {
			t.Fatalf("child missing object-store credentials: %#v", env)
		}
		if env[suiteservices.S3ProbeBucketEnv] != "ct-suite-readiness-probe" {
			t.Fatalf("child missing broker object-store probe namespace: %#v", env)
		}
		return fakeChild{}, nil
	}

	status := run([]string{"run", "--", "ignored"}, deps.env, deps.dependencies)
	if status != 0 {
		t.Fatalf("unexpected exit status: got %d want 0", status)
	}
	if !childStarted {
		t.Fatal("expected child command to start after both services are ready")
	}

	events := loadTestEvents(t, deps)
	requireTimingEvent(t, events, bucketServiceWait, "test-services start postgres")
	requireTimingEvent(t, events, bucketServiceWait, "test-services start object-store")
	requireTimingEvent(t, events, bucketMigration, "test-services prepare postgres template database")
}

func TestSuiteServiceStartupUsesServiceSpecificAttemptTimeouts(t *testing.T) {
	for _, stage := range []string{stageStartupPreflight, stagePostgresStart, stageObjectStoreStart, stagePostgresTemplate, stageChildStart} {
		failure := failureSummary("", stage, "startup", context.Canceled)
		if failure.FailureClass != "interrupted" || failure.FailureReason != "cancelled_or_interrupted" {
			t.Fatal("startup cancellation misclassified", stage, failure)
		}
	}
	caller, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	postgresCalled := false
	var objectStoreAttemptTimeout time.Duration

	startPostgres := func(ctx context.Context, options pgservice.Options) (*pgservice.Cluster, error) {
		postgresCalled = true
		if ctx != caller {
			t.Fatal("suite composition replaced the PostgreSQL caller context")
		}
		return &pgservice.Cluster{
			Host: "127.0.0.1",
			Port: "5432",
			User: "cartulary",
		}, nil
	}
	startObjectStore := func(ctx context.Context, options s3service.Options) (*s3service.Store, error) {
		objectStoreAttemptTimeout = options.AttemptTimeout
		return &s3service.Store{Client: &s3test.Harness{
			Endpoint:  "127.0.0.1:9000",
			AccessKey: "object-store-access",
			SecretKey: "object-store-secret",
		}}, nil
	}
	bootstrapProbe := func(context.Context, *s3service.Store) (string, error) {
		return "ct-suite-readiness-probe", nil
	}

	env := map[string]string{suiteservices.SuiteIDEnv: "suite-attempt-timeouts"}
	if _, err := startPostgresServiceWith(caller, env, startPostgres); err != nil {
		t.Fatalf("start postgres service: %v", err)
	}
	if _, err := startObjectStoreServiceWith(context.Background(), env, startObjectStore, bootstrapProbe); err != nil {
		t.Fatalf("start object-store service: %v", err)
	}

	if !postgresCalled {
		t.Fatal("PostgreSQL acquisition owner was not called")
	}
	if objectStoreAttemptTimeout != 2*time.Minute {
		t.Fatalf("unexpected object-store attempt timeout: got %v want %v", objectStoreAttemptTimeout, 2*time.Minute)
	}

	resultRoot := t.TempDir()
	resultEnv := map[string]string{
		"CARTULARY_TEST_RESULTS_DIR": resultRoot,
		suiteservices.PGIsolationEnv: "exclusive", suiteservices.PGAllocationRefEnv: "testservices-unit-fixture",
		"CARTULARY_TEST_RUN_ID":  "run-start-result",
		suiteservices.SuiteIDEnv: "0123456789abcdef01234567",
		suiteservices.TargetEnv:  "test-slice",
	}
	if err := suiteservices.RecordEvent(resultEnv, suiteservices.Event{
		Type:    suiteservices.EventFailureRecorded,
		Service: suiteservices.ServiceObjectStore,
		Details: map[string]any{
			"failure_class":            suiteservices.FailureClassInfra,
			"failure_reason":           "service_readiness_timeout",
			"attempts_started":         1,
			"max_attempts":             2,
			"retryable":                false,
			"retry_blocked_by_context": false,
		},
	}); err != nil {
		t.Fatalf("record start-result failure: %v", err)
	}
	if err := suiteservices.RefreshSummary(resultEnv); err != nil {
		t.Fatalf("refresh start-result service scope: %v", err)
	}
	resultFile := filepath.Join(t.TempDir(), "start-result.json")
	if err := writeStartSuiteResult(resultFile, resultEnv, false, nil); err != nil {
		t.Fatalf("write failed start result: %v", err)
	}
	resultInfo, err := os.Lstat(resultFile)
	if err != nil || !resultInfo.Mode().IsRegular() || resultInfo.Mode().Perm() != 0o600 {
		t.Fatalf("start result mode/type: info=%v err=%v", resultInfo, err)
	}
	var result startSuiteResult
	resultBytes, err := os.ReadFile(resultFile)
	if err != nil {
		t.Fatalf("read start result: %v", err)
	}
	if err := json.Unmarshal(resultBytes, &result); err != nil {
		t.Fatalf("decode start result: %v", err)
	}
	if result.Status != "failed" || result.FailureClass == nil || *result.FailureClass != "infra" ||
		result.FailureReason == nil || *result.FailureReason != "service_readiness_timeout" ||
		result.ServiceScopeRef != "_shared/test-services/0123456789abcdef01234567/service-scope.json" {
		t.Fatalf("unexpected failed start result: %#v", result)
	}
	if exitCode := startSuiteFailureExitCode(resultEnv); exitCode != 3 {
		t.Fatalf("readiness timeout exit code = %d, want 3", exitCode)
	}
}

func TestObjectStoreReadinessClassificationUsesTypedOutcomeAndIndependentDeadline(t *testing.T) {
	harness := &s3test.Harness{
		Endpoint:  "127.0.0.1:1",
		AccessKey: "readiness-access",
		SecretKey: "readiness-secret",
	}
	deadlineCtx, cancelDeadline := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	deadlineErr := harness.WaitReady(deadlineCtx)
	cancelDeadline()
	rawCleanupErr := errors.New("stop container b56c88f3a1b0 through unix:///var/run/docker.sock: context deadline exceeded")
	deadlineErr = errors.Join(deadlineErr, rawCleanupErr)
	deadlineFailure := failureSummary(
		suiteservices.ServiceObjectStore,
		stageObjectStoreStart,
		"start suite object-store",
		deadlineErr,
	)
	if deadlineFailure.FailureClass != suiteservices.FailureClassInfra ||
		deadlineFailure.FailureReason != "service_readiness_timeout" ||
		deadlineFailure.ObjectStoreReadiness == nil ||
		deadlineFailure.ObjectStoreReadiness.Outcome != "deadline_expired" {
		t.Fatalf("unexpected deadline classification: %#v", deadlineFailure)
	}
	for _, forbidden := range []string{"docker.sock", "b56c88f3a1b0", rawCleanupErr.Error(), "127.0.0.1:1"} {
		if strings.Contains(deadlineFailure.Message, forbidden) {
			t.Fatalf("typed readiness failure message retained %q: %q", forbidden, deadlineFailure.Message)
		}
	}
	for _, required := range []string{"phase=initial_lane", "stage=list", "outcome=deadline_expired", "attempts=1", "cause_counts="} {
		if !strings.Contains(deadlineFailure.Message, required) {
			t.Fatalf("typed readiness failure message omitted %q: %q", required, deadlineFailure.Message)
		}
	}

	deps := defaultTestDependencies(t)
	deps.env[suiteservices.SuiteIDEnv] = "suite-redaction"
	recordFailureAndRefresh(deps.dependencies, deps.env, deadlineFailure)
	retained, err := os.ReadFile(summaryPath(deps))
	if err != nil {
		t.Fatalf("read retained readiness failure: %v", err)
	}
	for _, forbidden := range []string{"b56c88f3a1b0", rawCleanupErr.Error(), "127.0.0.1:1", "raw_error", "log_tail"} {
		if strings.Contains(string(retained), forbidden) {
			t.Fatalf("retained readiness failure contained %q: %s", forbidden, retained)
		}
	}
	retainedScope := decodeScope(t, retained)
	if retainedScope.Failure == nil || retainedScope.Failure.Message != deadlineFailure.Message {
		t.Fatalf("retained readiness failure was not bounded: %#v", retainedScope.Failure)
	}

	// Two containers that accepted no connection end startup. The failure keeps
	// its attempts and the first-contact evidence, and stays a readiness timeout.
	contactCtx, cancelContact := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	contactErr := harness.WaitFirstContact(contactCtx)
	cancelContact()
	contactFailure := failureSummary(
		suiteservices.ServiceObjectStore,
		stageObjectStoreStart,
		"start suite object-store",
		&testcontainersx.StartFailure{Operation: "start", Service: "object-store testcontainer", AttemptsStarted: 2, MaxAttempts: 2, Retryable: true, Cause: contactErr},
	)
	if contactFailure.FailureClass != suiteservices.FailureClassInfra ||
		contactFailure.FailureReason != "service_readiness_timeout" ||
		contactFailure.AttemptsStarted != 2 || contactFailure.MaxAttempts != 2 ||
		contactFailure.ObjectStoreReadiness == nil ||
		contactFailure.ObjectStoreReadiness.Phase != "first_contact" ||
		contactFailure.ObjectStoreReadiness.StoreContact != "never" ||
		!strings.Contains(contactFailure.Message, "phase=first_contact") || !strings.Contains(contactFailure.Message, "contact=never") {
		t.Fatalf("unexpected first-contact classification: %#v", contactFailure)
	}

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	canceledErr := harness.WaitReady(canceledCtx)
	canceledFailure := failureSummary(
		suiteservices.ServiceObjectStore,
		stageObjectStoreStart,
		"start suite object-store",
		canceledErr,
	)
	if canceledFailure.FailureClass != "interrupted" ||
		canceledFailure.FailureReason != "cancelled_or_interrupted" ||
		canceledFailure.ObjectStoreReadiness == nil ||
		canceledFailure.ObjectStoreReadiness.Outcome != "cancelled" {
		t.Fatalf("unexpected cancellation classification: %#v", canceledFailure)
	}

	starterObserved := false
	startResult := <-startObjectStoreAsync(context.Background(), dependencies{
		startObjectStore: func(ctx context.Context, env map[string]string) (objectStoreService, error) {
			starterObserved = true
			if _, hasDeadline := ctx.Deadline(); hasDeadline {
				return objectStoreService{}, errors.New("object-store suite wrapper imposed a deadline across startup and readiness")
			}
			return objectStoreService{}, nil
		},
	}, map[string]string{})
	if startResult.err != nil || !starterObserved {
		t.Fatalf("independent object-store startup context: observed=%t err=%v", starterObserved, startResult.err)
	}
}

func TestRunDisablesRyukOnlyForSuiteStartup(t *testing.T) {
	previous, hadPrevious := os.LookupEnv("TESTCONTAINERS_RYUK_DISABLED")
	_ = os.Unsetenv("TESTCONTAINERS_RYUK_DISABLED")
	defer func() {
		if hadPrevious {
			_ = os.Setenv("TESTCONTAINERS_RYUK_DISABLED", previous)
			return
		}
		_ = os.Unsetenv("TESTCONTAINERS_RYUK_DISABLED")
	}()

	deps := defaultTestDependencies(t)
	postgresSawRyukDisabled := false
	objectStoreSawRyukDisabled := false
	childSawRyukSetting := false
	deps.startPostgres = func(context.Context, map[string]string) (postgresService, error) {
		postgresSawRyukDisabled = os.Getenv("TESTCONTAINERS_RYUK_DISABLED") == "true"
		return postgresService{
			adminDSN:    "postgres://cartulary:cartulary@127.0.0.1:5432/postgres?sslmode=disable",
			containerID: "postgres-container",
			image:       "postgres:test",
			close:       func(context.Context) error { return nil },
		}, nil
	}
	deps.startObjectStore = func(context.Context, map[string]string) (objectStoreService, error) {
		objectStoreSawRyukDisabled = os.Getenv("TESTCONTAINERS_RYUK_DISABLED") == "true"
		return objectStoreService{
			binding:     s3service.Binding{Endpoint: "127.0.0.1:9000", AccessKey: "object-store-access", SecretKey: "object-store-secret"},
			containerID: "object-store-container",
			image:       "object-store:test",
			close:       func(context.Context) error { return nil },
		}, nil
	}
	deps.startChild = func(_ []string, env map[string]string) (childProcess, error) {
		_, childSawRyukSetting = env["TESTCONTAINERS_RYUK_DISABLED"]
		return fakeChild{}, nil
	}

	status := run([]string{"run", "--", "ignored"}, deps.env, deps.dependencies)
	if status != 0 {
		t.Fatalf("unexpected exit status: got %d want 0", status)
	}
	if !postgresSawRyukDisabled || !objectStoreSawRyukDisabled {
		t.Fatalf("suite service startup must disable Ryuk, postgres=%t object_store=%t", postgresSawRyukDisabled, objectStoreSawRyukDisabled)
	}
	if childSawRyukSetting {
		t.Fatal("child scheduler env must not receive a synthetic Ryuk override")
	}
	if _, ok := os.LookupEnv("TESTCONTAINERS_RYUK_DISABLED"); ok {
		t.Fatal("suite-owned Ryuk override must be restored after run")
	}

	scope := loadScope(t, deps)
	if !scope.Preflight.RyukDisabledForSuiteStartup || scope.Preflight.Status != "pass" {
		t.Fatalf("unexpected preflight summary: %#v", scope.Preflight)
	}
}

func TestRunFailsFastWhenSuitePreflightFails(t *testing.T) {
	deps := defaultTestDependencies(t)
	startedPostgres := false
	startedObjectStore := false
	startedChild := false
	deps.preflightSuite = func(context.Context, map[string]string) (suitePreflightResult, error) {
		return suitePreflightResult{
			DockerEndpoint: "unix:///var/run/docker.sock",
			DockerOK:       false,
		}, errors.New("ping docker endpoint unix:///var/run/docker.sock: connection refused")
	}
	deps.startPostgres = func(context.Context, map[string]string) (postgresService, error) {
		startedPostgres = true
		return postgresService{}, nil
	}
	deps.startObjectStore = func(context.Context, map[string]string) (objectStoreService, error) {
		startedObjectStore = true
		return objectStoreService{}, nil
	}
	deps.startChild = func([]string, map[string]string) (childProcess, error) {
		startedChild = true
		return fakeChild{}, nil
	}

	status := run([]string{"run", "--", "ignored"}, deps.env, deps.dependencies)
	if status != 1 {
		t.Fatalf("unexpected exit status: got %d want 1", status)
	}
	if startedPostgres || startedObjectStore || startedChild {
		t.Fatalf("preflight failure must stop before services or child, postgres=%t object_store=%t child=%t", startedPostgres, startedObjectStore, startedChild)
	}
	scope := loadScope(t, deps)
	retainedPreflight, err := os.ReadFile(summaryPath(deps))
	if err != nil {
		t.Fatalf("read retained preflight failure: %v", err)
	}
	for _, forbidden := range []string{"docker.sock", "unix://", "/containers/", "raw_error", "log_tail"} {
		if strings.Contains(string(retainedPreflight), forbidden) {
			t.Fatalf("retained preflight failure contained %q: %s", forbidden, retainedPreflight)
		}
	}
	if scope.Preflight.Status != "fail" {
		t.Fatalf("unexpected preflight summary: %#v", scope.Preflight)
	}
	if scope.Preflight.Message != "suite service preflight failed" || strings.Contains(scope.Preflight.Message, "docker.sock") {
		t.Fatalf("preflight summary retained raw endpoint details: %#v", scope.Preflight)
	}
	if scope.Preflight.FailureClass != suiteservices.FailureClassInfra || scope.Preflight.FailureReason != "preflight_error" {
		t.Fatalf("unexpected preflight failure fields: %#v", scope.Preflight)
	}
	if scope.Failure == nil || scope.Failure.Stage != stageStartupPreflight || scope.Failure.FailureClass != suiteservices.FailureClassInfra {
		t.Fatalf("unexpected preflight failure summary: %#v", scope.Failure)
	}
	if scope.Failure.FailureReason != "preflight_error" {
		t.Fatalf("unexpected preflight failure reason: %#v", scope.Failure)
	}
	if scope.Cleanup.Status != "startup_failed" {
		t.Fatalf("unexpected cleanup status: %#v", scope.Cleanup)
	}
	requireLifecycleFailure(t, deps, suiteservices.LifecycleEventStartupFailed, suiteservices.FailureClassInfra, "preflight_error")
	requireTimingEventStatus(t, loadTestEvents(t, deps), bucketSetup, "test-services suite startup preflight", "fail")
}

func TestRunCleansUpObjectStoreWhenPostgresStartupFails(t *testing.T) {
	deps := defaultTestDependencies(t)
	objectStoreClosed := 0
	childStarted := false

	deps.startPostgres = func(context.Context, map[string]string) (postgresService, error) {
		return postgresService{}, errors.New("postgres refused startup")
	}
	deps.startObjectStore = func(context.Context, map[string]string) (objectStoreService, error) {
		return objectStoreService{
			binding: s3service.Binding{Endpoint: "127.0.0.1:9000", AccessKey: "object-store-access", SecretKey: "object-store-secret"},
			close: func(context.Context) error {
				objectStoreClosed++
				return nil
			},
		}, nil
	}
	deps.startChild = func([]string, map[string]string) (childProcess, error) {
		childStarted = true
		return fakeChild{}, nil
	}

	status := run([]string{"run", "--", "ignored"}, deps.env, deps.dependencies)
	if status != 1 {
		t.Fatalf("unexpected exit status: got %d want 1", status)
	}
	if childStarted {
		t.Fatal("child must not start when postgres startup fails")
	}
	if objectStoreClosed != 1 {
		t.Fatalf("expected object-store cleanup after postgres startup failure, got %d", objectStoreClosed)
	}

	scope := loadScope(t, deps)
	if scope.Failure == nil || scope.Failure.Service != suiteservices.ServicePostgres || scope.Failure.Stage != stagePostgresStart {
		t.Fatalf("unexpected startup failure summary: %#v", scope.Failure)
	}
	if scope.Failure.FailureClass != suiteservices.FailureClassInfra {
		t.Fatalf("unexpected startup failure class: got %q", scope.Failure.FailureClass)
	}
	if scope.Failure.FailureReason != "service_start_error" {
		t.Fatalf("unexpected startup failure reason: got %q", scope.Failure.FailureReason)
	}
	if scope.Cleanup.Status != "startup_failed" {
		t.Fatalf("unexpected cleanup status: %#v", scope.Cleanup)
	}
	requireLifecycleFailure(t, deps, suiteservices.LifecycleEventStartupFailed, suiteservices.FailureClassInfra, "service_start_error")
}

func TestRunRedactsCredentialsInDiagnostics(t *testing.T) {
	deps := defaultTestDependencies(t)
	deps.startPostgres = func(context.Context, map[string]string) (postgresService, error) {
		return postgresService{
			adminDSN: "postgres://cartulary:supersecret@127.0.0.1:5432/postgres?sslmode=disable",
			host:     "127.0.0.1",
			port:     "5432",
			user:     "cartulary",
			close:    func(context.Context) error { return nil },
		}, nil
	}
	deps.startObjectStore = func(context.Context, map[string]string) (objectStoreService, error) {
		return objectStoreService{
			binding: s3service.Binding{Endpoint: "127.0.0.1:9000", AccessKey: "access-secret", SecretKey: "object-store-secret"},
			close:   func(context.Context) error { return nil },
		}, nil
	}
	deps.startChild = func(argv []string, env map[string]string) (childProcess, error) {
		return fakeChild{}, nil
	}

	status := run([]string{"run", "--", "ignored"}, deps.env, deps.dependencies)
	if status != 0 {
		t.Fatalf("unexpected exit status: got %d want 0", status)
	}

	summaryPath := filepath.Join(
		deps.resultsDir,
		deps.env["CARTULARY_TEST_RUN_ID"],
		"_shared",
		"test-services",
		"suite-redaction",
		"service-scope.json",
	)
	raw, err := os.ReadFile(summaryPath)
	if err != nil {
		t.Fatalf("read diagnostics summary: %v", err)
	}
	if info, err := os.Stat(summaryPath); err != nil {
		t.Fatalf("stat diagnostics summary: %v", err)
	} else if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("diagnostics summary must be owner-only, got mode %v", info.Mode().Perm())
	}
	if info, err := os.Stat(filepath.Dir(summaryPath)); err != nil {
		t.Fatalf("stat diagnostics dir: %v", err)
	} else if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("diagnostics dir must be owner-only, got mode %v", info.Mode().Perm())
	}

	scope := decodeScope(t, raw)
	if scope.Failure != nil {
		t.Fatalf("successful run must omit failure summary, got %#v", scope.Failure)
	}

	for _, secret := range []string{"supersecret", "access-secret", "object-store-secret"} {
		if string(raw) == "" {
			t.Fatal("expected diagnostics summary output")
		}
		if contains := string(raw); contains != "" && stringContains(contains, secret) {
			t.Fatalf("diagnostics summary must redact %q, got %s", secret, raw)
		}
	}
}

func TestRunRecordsObjectStoreStartupFailureWithStructuredSummary(t *testing.T) {
	deps := defaultTestDependencies(t)
	childStarted := false
	deps.startPostgres = func(context.Context, map[string]string) (postgresService, error) {
		return postgresService{
			adminDSN: "postgres://cartulary:cartulary@127.0.0.1:5432/postgres?sslmode=disable",
			host:     "127.0.0.1",
			port:     "5432",
			user:     "cartulary",
			close:    func(context.Context) error { return nil },
		}, nil
	}
	deps.startObjectStore = func(context.Context, map[string]string) (objectStoreService, error) {
		return objectStoreService{}, &testcontainersx.StartFailure{
			Operation:             "start",
			Service:               "object-store testcontainer",
			Image:                 "docker.io/chrislusf/seaweedfs:4.48:4e61d15fd35994cb1e43e1e553dff106794841fd9a99ade2fc8c8bfce4d7872d",
			DockerEndpoint:        "unix:///var/run/docker.sock",
			AttemptsStarted:       1,
			MaxAttempts:           2,
			Retryable:             true,
			RetryBlockedByContext: true,
			Cause:                 errors.New("docker.sock connection refused password=object-store-secret access_key=access-secret"),
		}
	}
	deps.startChild = func([]string, map[string]string) (childProcess, error) {
		childStarted = true
		return fakeChild{}, nil
	}

	status := run([]string{"run", "--", "ignored"}, deps.env, deps.dependencies)
	if status != 1 {
		t.Fatalf("unexpected exit status: got %d want 1", status)
	}
	if childStarted {
		t.Fatal("child must not start when object-store startup fails")
	}

	scope := loadScope(t, deps)
	retainedStartup, err := os.ReadFile(summaryPath(deps))
	if err != nil {
		t.Fatalf("read retained startup failure: %v", err)
	}
	for _, forbidden := range []string{"docker.sock", "unix://", "/containers/", "object-store-secret", "access-secret", "raw_error", "log_tail"} {
		if strings.Contains(string(retainedStartup), forbidden) {
			t.Fatalf("retained startup failure contained %q: %s", forbidden, retainedStartup)
		}
	}
	if scope.Failure == nil {
		t.Fatal("expected startup failure summary")
	}
	if scope.Failure.FailureClass != suiteservices.FailureClassInfra {
		t.Fatalf("unexpected object-store failure class: got %q", scope.Failure.FailureClass)
	}
	if scope.Failure.FailureReason != "service_start_error" {
		t.Fatalf("unexpected object-store failure reason: got %q", scope.Failure.FailureReason)
	}
	if scope.Failure.Service != suiteservices.ServiceObjectStore {
		t.Fatalf("unexpected failure service: got %q", scope.Failure.Service)
	}
	if scope.Failure.Stage != stageObjectStoreStart {
		t.Fatalf("unexpected failure stage: got %q", scope.Failure.Stage)
	}
	if scope.Failure.Operation != "start" {
		t.Fatalf("unexpected failure operation: got %q", scope.Failure.Operation)
	}
	if !scope.Failure.Retryable {
		t.Fatal("expected retryable failure classification")
	}
	if !scope.Failure.RetryBlockedByContext {
		t.Fatal("expected retry-blocked-by-context classification")
	}
	if scope.Failure.AttemptsStarted != 1 || scope.Failure.MaxAttempts != 2 {
		t.Fatalf("unexpected attempts: got %#v", scope.Failure)
	}
	if scope.Failure.Message != "service container startup failed" {
		t.Fatalf("unexpected bounded startup failure message: %q", scope.Failure.Message)
	}
	for _, secret := range []string{"object-store-secret", "access-secret", "docker.sock", "connection refused"} {
		if strings.Contains(scope.Failure.Message, secret) {
			t.Fatalf("failure message must redact %q, got %q", secret, scope.Failure.Message)
		}
	}
	if scope.Cleanup.Status != "startup_failed" {
		t.Fatalf("unexpected cleanup status: got %#v", scope.Cleanup)
	}
	requireLifecycleFailure(t, deps, suiteservices.LifecycleEventStartupFailed, suiteservices.FailureClassInfra, "service_start_error")
}

func TestServiceStartupAttemptTimingSummarizesRetries(t *testing.T) {
	deps := defaultTestDependencies(t)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "suite-startup-attempts"
	activeEnv[suiteservices.TargetEnv] = "browser-e2e"

	start := time.Date(2026, 4, 24, 12, 0, 0, 0, time.UTC)
	recordServiceStartupAttempt(activeEnv, suiteservices.ServicePostgres, testcontainersx.StartEvent{
		Attempt:     1,
		MaxAttempts: 3,
		StartTime:   start,
		EndTime:     start.Add(20 * time.Millisecond),
		Duration:    20 * time.Millisecond,
		Status:      "fail",
		Retryable:   true,
		Err:         errors.New("wait for postgres readiness: postgres://cartulary:secret@127.0.0.1:5432/postgres password=secret"),
	})
	recordServiceStartupAttempt(activeEnv, suiteservices.ServicePostgres, testcontainersx.StartEvent{
		Attempt:     2,
		MaxAttempts: 3,
		StartTime:   start.Add(25 * time.Millisecond),
		EndTime:     start.Add(30 * time.Millisecond),
		Duration:    5 * time.Millisecond,
		Status:      "pass",
	})
	// A container that accepted no connection is replaced. Its attempt record
	// is the only place the reason survives a successful second attempt.
	expired, cancelExpired := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	noContact := (&s3test.Harness{Endpoint: "127.0.0.1:1", AccessKey: "attempt-access", SecretKey: "attempt-secret"}).WaitFirstContact(expired)
	cancelExpired()
	recordServiceStartupAttempt(activeEnv, suiteservices.ServiceObjectStore, testcontainersx.StartEvent{
		Attempt:     1,
		MaxAttempts: 2,
		StartTime:   start,
		EndTime:     start.Add(10 * time.Millisecond),
		Duration:    10 * time.Millisecond,
		Status:      "fail",
		Retryable:   true,
		Err:         fmt.Errorf("wait for object-store first contact through 127.0.0.1:1: %w", noContact),
	})
	recordServiceStartupAttempt(activeEnv, suiteservices.ServiceObjectStore, testcontainersx.StartEvent{
		Attempt:     2,
		MaxAttempts: 2,
		StartTime:   start.Add(15 * time.Millisecond),
		EndTime:     start.Add(25 * time.Millisecond),
		Duration:    10 * time.Millisecond,
		Status:      "pass",
	})
	deps.refreshSummary(activeEnv)

	scope, ok, err := suiteservices.Summarize(activeEnv)
	if err != nil {
		t.Fatalf("summarize startup attempts: %v", err)
	}
	if !ok {
		t.Fatal("expected startup attempt summary")
	}
	if scope.Postgres.Startup.AttemptCount != 2 || scope.Postgres.Startup.RetryCount != 1 {
		t.Fatalf("unexpected postgres startup summary: %#v", scope.Postgres.Startup)
	}
	if scope.Postgres.Startup.SlowestAttemptDurationMS != 20 {
		t.Fatalf("unexpected slowest postgres attempt: %#v", scope.Postgres.Startup)
	}
	if scope.Postgres.Startup.FinalAttempt != 2 || scope.Postgres.Startup.FinalStatus != "pass" {
		t.Fatalf("unexpected final postgres attempt: %#v", scope.Postgres.Startup)
	}
	if len(scope.Postgres.Startup.Attempts) != 2 || !scope.Postgres.Startup.Attempts[0].RetryScheduled {
		t.Fatalf("expected retry-scheduled first postgres attempt, got %#v", scope.Postgres.Startup.Attempts)
	}
	if strings.Contains(scope.Postgres.Startup.Attempts[0].Message, "secret@") || strings.Contains(scope.Postgres.Startup.Attempts[0].Message, "password=secret") {
		t.Fatalf("startup attempt message must be redacted, got %q", scope.Postgres.Startup.Attempts[0].Message)
	}
	if scope.ObjectStore.Startup.AttemptCount != 2 || scope.ObjectStore.Startup.RetryCount != 1 || scope.ObjectStore.Startup.FinalStatus != "pass" {
		t.Fatalf("unexpected object-store startup summary: %#v", scope.ObjectStore.Startup)
	}
	replaced := scope.ObjectStore.Startup.Attempts[0].Message
	if !strings.HasPrefix(replaced, "object-store readiness failed: phase=first_contact stage=list outcome=deadline_expired") ||
		!strings.Contains(replaced, "contact=never") || strings.Contains(replaced, "127.0.0.1:1") {
		t.Fatalf("a replaced container's attempt must keep only its bounded reason, got %q", replaced)
	}
	requireTimingEventStatus(t, loadTestEventsForEnv(t, activeEnv), bucketServiceWait, "test-services start postgres attempt 1", "fail")
	requireTimingEventStatus(t, loadTestEventsForEnv(t, activeEnv), bucketServiceWait, "test-services start postgres attempt 2", "pass")
}

func TestRunRecordsPostgresTemplateFailureWithStructuredSummary(t *testing.T) {
	deps := defaultTestDependencies(t)
	objectStoreClosed := 0
	deps.startPostgres = func(context.Context, map[string]string) (postgresService, error) {
		return postgresService{
			adminDSN: "postgres://cartulary:cartulary@127.0.0.1:5432/postgres?sslmode=disable",
			host:     "127.0.0.1",
			port:     "5432",
			user:     "cartulary",
			close:    func(context.Context) error { return nil },
		}, nil
	}
	deps.startObjectStore = func(context.Context, map[string]string) (objectStoreService, error) {
		return objectStoreService{
			binding: s3service.Binding{Endpoint: "127.0.0.1:9000", AccessKey: "access-secret", SecretKey: "object-store-secret"},
			close: func(context.Context) error {
				objectStoreClosed++
				return nil
			},
		}, nil
	}
	deps.createTemplate = func(context.Context, postgresService, string) error {
		return errors.New("open postgres admin handle: postgres://cartulary:supersecret@127.0.0.1:5432/postgres?sslmode=disable")
	}

	status := run([]string{"run", "--", "ignored"}, deps.env, deps.dependencies)
	if status != 1 {
		t.Fatalf("unexpected exit status: got %d want 1", status)
	}

	scope := loadScope(t, deps)
	if scope.Failure == nil {
		t.Fatal("expected template failure summary")
	}
	if scope.Failure.FailureClass != suiteservices.FailureClassHelper {
		t.Fatalf("unexpected template failure class: got %q", scope.Failure.FailureClass)
	}
	if scope.Failure.FailureReason != "fixture_error" {
		t.Fatalf("unexpected template failure reason: got %q", scope.Failure.FailureReason)
	}
	if scope.Failure.Service != suiteservices.ServicePostgres {
		t.Fatalf("unexpected failure service: got %q", scope.Failure.Service)
	}
	if scope.Failure.Stage != stagePostgresTemplate {
		t.Fatalf("unexpected failure stage: got %q", scope.Failure.Stage)
	}
	if scope.Failure.Operation != "prepare postgres template database" {
		t.Fatalf("unexpected failure operation: got %q", scope.Failure.Operation)
	}
	if strings.Contains(scope.Failure.Message, "supersecret") {
		t.Fatalf("failure message must be redacted, got %q", scope.Failure.Message)
	}
	if scope.Cleanup.Status != "startup_failed" {
		t.Fatalf("unexpected cleanup status: got %#v", scope.Cleanup)
	}
	if objectStoreClosed != 1 {
		t.Fatalf("expected object-store cleanup after template failure, got %d", objectStoreClosed)
	}
	requireLifecycleFailure(t, deps, suiteservices.LifecycleEventStartupFailed, suiteservices.FailureClassHelper, "fixture_error")
}

func TestRunRecordsChildStartFailureWithStructuredSummary(t *testing.T) {
	deps := defaultTestDependencies(t)
	reaperLease := ""
	deps.startPostgres = func(context.Context, map[string]string) (postgresService, error) {
		return postgresService{
			adminDSN: "postgres://cartulary:cartulary@127.0.0.1:5432/postgres?sslmode=disable",
			host:     "127.0.0.1",
			port:     "5432",
			user:     "cartulary",
			close:    func(context.Context) error { return nil },
		}, nil
	}
	deps.startObjectStore = func(context.Context, map[string]string) (objectStoreService, error) {
		return objectStoreService{
			binding: s3service.Binding{Endpoint: "127.0.0.1:9000", AccessKey: "object-store-access", SecretKey: "object-store-secret"},
			close:   func(context.Context) error { return nil },
		}, nil
	}
	deps.startChild = func([]string, map[string]string) (childProcess, error) {
		return nil, errors.New("exec child failed password=supersecret")
	}
	deps.startReaper = func(leasePath string, _ map[string]string) error {
		reaperLease = leasePath
		return nil
	}

	status := run([]string{"run", "--", "ignored"}, deps.env, deps.dependencies)
	if status != 1 {
		t.Fatalf("unexpected exit status: got %d want 1", status)
	}

	scope := loadScope(t, deps)
	if scope.Failure == nil {
		t.Fatal("expected child-start failure summary")
	}
	if scope.Failure.FailureClass != suiteservices.FailureClassHelper {
		t.Fatalf("unexpected child-start failure class: got %q", scope.Failure.FailureClass)
	}
	if scope.Failure.FailureReason != "child_target_failure" {
		t.Fatalf("unexpected child-start failure reason: got %q", scope.Failure.FailureReason)
	}
	if scope.Failure.Stage != stageChildStart {
		t.Fatalf("unexpected failure stage: got %q", scope.Failure.Stage)
	}
	if scope.Failure.Service != "" {
		t.Fatalf("child-start failure must not attribute a service, got %q", scope.Failure.Service)
	}
	if scope.Failure.Operation != "start child command" {
		t.Fatalf("unexpected failure operation: got %q", scope.Failure.Operation)
	}
	if strings.Contains(scope.Failure.Message, "supersecret") {
		t.Fatalf("failure message must be redacted, got %q", scope.Failure.Message)
	}
	if scope.Cleanup.Status != "" {
		t.Fatalf("delegated cleanup must not publish a terminal summary before the reaper completes: got %#v", scope.Cleanup)
	}
	if reaperLease == "" {
		t.Fatal("child-start failure must delegate owned-service cleanup to the reaper")
	}
}

func TestPrepareWebE2ERequiresActiveSuiteAndTemplate(t *testing.T) {
	deps := defaultTestDependencies(t)
	called := false
	deps.prepareWebE2E = func(context.Context, map[string]string) (webE2EFixture, error) {
		called = true
		return webE2EFixture{}, nil
	}

	status := run([]string{"prepare-web-e2e", "--env-file", filepath.Join(t.TempDir(), "env"), "--metadata-file", filepath.Join(t.TempDir(), "metadata.json")}, deps.env, deps.dependencies)
	if status != 1 {
		t.Fatalf("missing active suite must fail with status 1, got %d", status)
	}
	if called {
		t.Fatal("prepare must not run without an active suite")
	}

	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "suite-redaction"
	activeEnv[suiteservices.TargetEnv] = "browser-e2e-webserver-backed"
	status = run([]string{"prepare-web-e2e", "--env-file", filepath.Join(t.TempDir(), "env"), "--metadata-file", filepath.Join(t.TempDir(), "metadata.json")}, activeEnv, deps.dependencies)
	if status != 1 {
		t.Fatalf("missing postgres template must fail with status 1, got %d", status)
	}
	if called {
		t.Fatal("prepare must not run without a migrated template database")
	}
}

func TestWarmImagesUsesPinnedServiceImages(t *testing.T) {
	deps := defaultTestDependencies(t)
	var got []string
	deps.warmImages = func(_ context.Context, images []string) error {
		got = append(got, images...)
		return nil
	}

	status := run([]string{"warm-images"}, deps.env, deps.dependencies)
	if status != 0 {
		t.Fatalf("unexpected warm-images status: got %d want 0", status)
	}

	want := serviceImages()
	if len(got) != len(want) {
		t.Fatalf("unexpected image count: got %v want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("unexpected image at %d: got %q want %q", index, got[index], want[index])
		}
	}
}

func TestPrepareWebE2EWritesShellEnvAndMetadata(t *testing.T) {
	deps := defaultTestDependencies(t)
	envFile := filepath.Join(t.TempDir(), "browser.env")
	metadataFile := filepath.Join(t.TempDir(), "browser.json")
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "suite-redaction"
	activeEnv[suiteservices.TargetEnv] = "browser-e2e-webserver-backed"
	activeEnv[suiteservices.PGTemplateDBEnv] = "suite_template"

	deps.prepareWebE2E = func(_ context.Context, env map[string]string) (webE2EFixture, error) {
		if err := suiteservices.RecordEvent(env, suiteservices.Event{
			Type: suiteservices.EventPostgresDBCreated,
			Name: "ct_web",
			Kind: suiteservices.PostgresPreparationTemplateClone,
			Details: map[string]any{
				"preparation_strategy": suiteservices.PostgresPreparationTemplateClone,
				"template_database":    "suite_template",
				"target":               suiteservices.LookupEnvValue(env, suiteservices.TargetEnv),
			},
		}); err != nil {
			return webE2EFixture{}, err
		}
		if err := suiteservices.RecordEvent(env, suiteservices.Event{
			Type: suiteservices.EventPostgresTemplateUse,
			Name: "ct_web",
			Details: map[string]any{
				"template_database": "suite_template",
				"target":            suiteservices.LookupEnvValue(env, suiteservices.TargetEnv),
			},
		}); err != nil {
			return webE2EFixture{}, err
		}
		if err := suiteservices.RecordEvent(env, suiteservices.Event{
			Type: suiteservices.EventS3BucketCreated,
			Name: "ct-web",
			Details: map[string]any{
				"reuse_scope": suiteservices.FixtureReusePerTest,
				"target":      suiteservices.LookupEnvValue(env, suiteservices.TargetEnv),
			},
		}); err != nil {
			return webE2EFixture{}, err
		}
		return webE2EFixture{
			DatabaseName: "ct_web",
			DSN:          "postgres://cartulary:pa'ss@127.0.0.1:5432/ct_web?sslmode=disable",
			Bucket:       "ct-web",
			S3Endpoint:   "127.0.0.1:9000",
			S3AccessKey:  "access'key",
			S3SecretKey:  "secret",
			S3Secure:     true,
		}, nil
	}

	status := run([]string{"prepare-web-e2e", "--env-file", envFile, "--metadata-file", metadataFile}, activeEnv, deps.dependencies)
	if status != 0 {
		t.Fatalf("unexpected prepare status: got %d want 0", status)
	}

	envRaw, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatalf("read env file: %v", err)
	}
	envText := string(envRaw)
	for _, expected := range []string{
		`export CARTULARY_POSTGRES_POSTGRES_PRIMARY_RUNTIME_DSN='postgres://cartulary:pa'"'"'ss@127.0.0.1:5432/ct_web?sslmode=disable'`,
		`CARTULARY_POSTGRES_POSTGRES_PRIMARY_RECOVERY_DSN='postgres://cartulary:pa'"'"'ss@127.0.0.1:5432/ct_web?sslmode=disable'`,
		`export CARTULARY_S3_OBJECT_PRIMARY_ACCESS_KEY_ID='access'"'"'key'`,
		`export CARTULARY_S3_OBJECT_PRIMARY_BUCKET='ct-web'`,
		`export CARTULARY_S3_OBJECT_PRIMARY_SECURE='true'`,
	} {
		if !strings.Contains(envText, expected) {
			t.Fatalf("env file missing %q in:\n%s", expected, envText)
		}
	}
	recoveryCredential, err := os.ReadFile(filepath.Join(filepath.Dir(envFile), postgres.FilesystemRecoveryDSNFile))
	if err != nil {
		t.Fatalf("read Recovery credential file: %v", err)
	}
	if got, want := string(recoveryCredential), "postgres://cartulary:pa'ss@127.0.0.1:5432/ct_web?sslmode=disable\n"; got != want {
		t.Fatalf("unexpected Recovery credential file: got %q want %q", got, want)
	}

	metadata, err := readWebE2EMetadata(metadataFile)
	if err != nil {
		t.Fatalf("read metadata: %v", err)
	}
	if metadata.DatabaseName != "ct_web" || metadata.Bucket != "ct-web" {
		t.Fatalf("unexpected metadata: %#v", metadata)
	}

	scope, ok, err := suiteservices.Summarize(activeEnv)
	if err != nil {
		t.Fatalf("summarize browser fixture events: %v", err)
	}
	if !ok {
		t.Fatal("expected browser fixture suite summary")
	}
	if len(scope.Postgres.DatabasePreparations) != 1 {
		t.Fatalf("expected one browser database preparation, got %#v", scope.Postgres.DatabasePreparations)
	}
	preparation := scope.Postgres.DatabasePreparations[0]
	if preparation.Name != "ct_web" ||
		preparation.Strategy != suiteservices.PostgresPreparationTemplateClone ||
		preparation.TemplateDatabase != "suite_template" ||
		preparation.Target != "browser-e2e-webserver-backed" {
		t.Fatalf("unexpected browser database preparation: %#v", preparation)
	}
	if scope.ObjectStore.BucketCreateCount != 1 {
		t.Fatalf("expected browser fixture to create one isolated bucket, got %#v", scope.ObjectStore)
	}
	requireTimingEvent(t, loadTestEventsForEnv(t, activeEnv), bucketMigration, "test-services prepare browser e2e fixture")
}

func TestResetWebE2ERequiresActiveSuiteAndUsesOnlyPaths(t *testing.T) {
	deps := defaultTestDependencies(t)
	called := false
	deps.resetWebE2EDB = func(_ context.Context, credentialRoot string, bootstrapManifest string) (harnessruntime.DatabaseResetResult, error) {
		called = true
		if credentialRoot != "/runtime/credentials" || bootstrapManifest != "/config/bootstrap.json" {
			t.Fatalf("unexpected reset paths: credential_root=%q bootstrap_manifest=%q", credentialRoot, bootstrapManifest)
		}
		return harnessruntime.DatabaseResetResult{TransactionSettlement: "committed", MigrationMetadataPreserved: true, BootstrapAdminRestored: true}, nil
	}
	resultFile := filepath.Join(t.TempDir(), "database-reset.json")
	metadataFile := filepath.Join(t.TempDir(), "metadata.json")
	if err := writeWebE2EMetadata(metadataFile, webE2EMetadata{DatabaseName: "database", Bucket: "bucket"}); err != nil {
		t.Fatalf("write reset metadata: %v", err)
	}
	deps.resetWebE2EBucket = func(context.Context, webE2EMetadata, map[string]string) error { return nil }
	args := []string{"reset-web-e2e", "--credential-root", "/runtime/credentials", "--bootstrap-manifest", "/config/bootstrap.json", "--metadata-file", metadataFile, "--reset-id", "reset-001", "--result-file", resultFile}
	if status := run(args, deps.env, deps.dependencies); status != 1 {
		t.Fatalf("inactive suite reset status: got %d want 1", status)
	}
	if called {
		t.Fatal("reset must not run outside an active suite")
	}

	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "suite-redaction"
	if status := run(args, activeEnv, deps.dependencies); status != 0 {
		t.Fatalf("active suite reset status: got %d want 0", status)
	}
	if !called {
		t.Fatal("expected active suite reset")
	}
	primary := harnessruntime.NewDatabaseResetFailure("recovery_reset_bootstrap_failed", errors.New("secret bootstrap detail"))
	rollback := harnessruntime.NewDatabaseResetFailure("recovery_reset_rollback_failed", context.DeadlineExceeded)
	release := harnessruntime.NewDatabaseResetFailure("recovery_reset_target_release_failed", errors.New("secret release detail"))
	diagnostic := newDatabaseResetDiagnostic("reset-failed", harnessruntime.DatabaseResetResult{TransactionSettlement: "unknown", SettlementFailures: []*harnessruntime.DatabaseResetFailure{rollback, release}}, errors.Join(primary, rollback, release), time.Millisecond)
	if diagnostic.Stage != primary.Stage() || diagnostic.TransactionSettlement != "unknown" || len(diagnostic.SettlementFailures) != 2 || !diagnostic.SettlementFailures[0].TimedOut {
		t.Fatalf("lost failure ordering or settlement: %#v", diagnostic)
	}
	payload, err := json.Marshal(diagnostic)
	if err != nil || strings.Contains(string(payload), "secret") {
		t.Fatalf("unsafe diagnostic: %v", err)
	}
}

func TestRenewWebE2EIsRetired(t *testing.T) {
	deps := defaultTestDependencies(t)
	if status := run([]string{"renew-web-e2e"}, deps.env, deps.dependencies); status != 2 {
		t.Fatalf("retired renewal command status: got %d want 2", status)
	}
}

func TestCleanupWebE2ERetiresDatabaseAndClearsOwnedBucket(t *testing.T) {
	t.Run("bounded_cleanup_diagnostic", func(t *testing.T) {
		for _, test := range []struct {
			cause     error
			condition string
			errno     int
		}{
			{fmt.Errorf("private namespace: %w", context.DeadlineExceeded), "deadline", 0},
			{&os.PathError{Op: "read", Path: "private-credential-path", Err: syscall.EACCES}, "io", 13},
			{errors.New("private credential detail"), "internal", 0},
		} {
			var output strings.Builder
			writeBrowserCleanupFailure(&output, "browser_namespace", test.cause)
			var diagnostic map[string]any
			if json.Unmarshal([]byte(output.String()), &diagnostic) != nil || len(diagnostic) != 4 ||
				diagnostic["schema_id"] != harnesscleanupdiagnostic.ID || diagnostic["stage"] != "browser_namespace" ||
				diagnostic["cause"] != test.condition || diagnostic["errno"] != float64(test.errno) || strings.Contains(output.String(), "private") {
				t.Fatal("invalid public cleanup diagnostic", output.String())
			}
		}
	})
	deps := defaultTestDependencies(t)
	cleared := 0
	deps.cleanupWebE2EBucket = func(ctx context.Context, metadata webE2EMetadata, _ map[string]string) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("unbounded namespace settlement")
		}
		if metadata.Bucket != "ct-web" {
			t.Fatal("foreign bucket selected")
		}
		cleared++
		return nil
	}
	metadataFile := filepath.Join(t.TempDir(), "browser.json")
	if err := writeWebE2EMetadata(metadataFile, webE2EMetadata{DatabaseName: "ct_web", Bucket: "ct-web"}); err != nil {
		t.Fatalf("write metadata: %v", err)
	}
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "suite-web-e2e-cleanup"
	activeEnv[suiteservices.TargetEnv] = "browser-e2e-webserver-backed"

	// The caller states whether it stopped the fixture's browser processes.
	for _, args := range [][]string{{"--metadata-file", metadataFile}, {"--metadata-file", metadataFile, "--process-cleanup", "maybe"}} {
		if status := run(append([]string{"cleanup-web-e2e"}, args...), activeEnv, deps.dependencies); status != 2 {
			t.Fatalf("cleanup without a process-cleanup state: got %d want 2", status)
		}
	}
	status := run([]string{"cleanup-web-e2e", "--metadata-file", metadataFile, "--process-cleanup", "complete"}, activeEnv, deps.dependencies)
	if status != 0 {
		t.Fatalf("unexpected cleanup status: got %d want 0", status)
	}
	scope, ok, err := suiteservices.Summarize(activeEnv)
	if err != nil {
		t.Fatalf("summarize retired browser fixture: %v", err)
	}
	if !ok {
		t.Fatal("expected suite summary")
	}
	if scope.BrowserE2E.RetiredFixtureCount != 1 {
		t.Fatalf("expected one retired browser fixture, got %#v", scope.BrowserE2E)
	}
	ledger, found, err := suiteservices.CurrentResourceLedger(activeEnv)
	if err != nil || !found || len(ledger.BrowserFixtures) != 1 {
		t.Fatalf("expected one private-ledger browser fixture: found=%t err=%v ledger=%#v", found, err, ledger)
	}
	retired := ledger.BrowserFixtures[0]
	if retired.DatabaseName != "ct_web" || retired.Bucket != "ct-web" || retired.Target != "browser-e2e-webserver-backed" {
		t.Fatalf("unexpected retired browser fixture: %#v", retired)
	}
	if cleared != 1 {
		t.Fatal("independent object-store cleanup was deferred", cleared)
	}
	requireTimingEvent(t, loadTestEventsForEnv(t, activeEnv), bucketTeardown, "test-services retire browser e2e fixture")
}

func TestCleanupOwnedServicesReclaimsRetiredWebE2EFixturesOnce(t *testing.T) {
	deps := defaultTestDependencies(t)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "suite-web-e2e-cleanup"
	activeEnv[suiteservices.TargetEnv] = "browser-e2e-webserver-backed"
	for range 2 {
		recordWebE2EFixtureEvent(deps.dependencies, activeEnv, suiteservices.EventWebE2EFixtureRetired, webE2EMetadata{DatabaseName: "ct_web", Bucket: "ct-web"})
	}

	var (
		closedPG bool
		closedS3 bool
	)
	deps.cleanupWebE2EDB = func(context.Context, webE2EMetadata, map[string]string) error {
		t.Fatal("owned-stack teardown must not destructively drop browser fixture databases")
		return nil
	}
	deps.cleanupWebE2EBucket = func(context.Context, webE2EMetadata, map[string]string) error {
		t.Fatal("owned-stack teardown must not destructively clean browser fixture buckets")
		return nil
	}
	deps.detectWebE2ELeaks = func(ctx context.Context, fixtures []webE2EMetadata, env map[string]string) error {
		if len(fixtures) != 1 || fixtures[0].DatabaseName != "ct_web" || fixtures[0].Bucket != "ct-web" {
			t.Fatalf("expected one deduplicated leak-check fixture, got %#v", fixtures)
		}
		if env[suiteservices.PGAdminDSNEnv] != "postgres://suite/postgres" {
			t.Fatalf("leak check missing postgres admin dsn: %#v", env)
		}
		if env[suiteservices.S3EndpointEnv] != "127.0.0.1:9000" {
			t.Fatalf("leak check missing object-store endpoint: %#v", env)
		}
		return nil
	}

	cleanupOwnedServices(
		deps.dependencies,
		activeEnv,
		postgresService{
			adminDSN: "postgres://suite/postgres",
			close: func(context.Context) error {
				closedPG = true
				return nil
			},
		},
		objectStoreService{
			binding: s3service.Binding{Endpoint: "127.0.0.1:9000", AccessKey: "access", SecretKey: "secret"},
			close: func(context.Context) error {
				closedS3 = true
				return nil
			},
		},
		"",
		"succeeded",
		0,
	)

	if !closedPG || !closedS3 {
		t.Fatalf("expected suite services to close after browser fixture reclamation, postgres=%t object_store=%t", closedPG, closedS3)
	}
	scope, ok, err := suiteservices.Summarize(activeEnv)
	if err != nil {
		t.Fatalf("summarize reclaimed browser fixture: %v", err)
	}
	if !ok {
		t.Fatal("expected suite summary")
	}
	if scope.BrowserE2E.CleanedFixtureCount != 0 {
		t.Fatalf("owned-stack teardown must not record destructive cleanup, got %#v", scope.BrowserE2E)
	}
	if scope.BrowserE2E.ReclaimedFixtureCount != 1 {
		t.Fatalf("expected one reclaimed browser fixture, got %#v", scope.BrowserE2E)
	}
	foundReclaimStrategy := false
	for _, event := range loadTestEventsForEnv(t, activeEnv) {
		if event.Type == suiteservices.EventWebE2EFixtureReclaimed && event.Details["reclaim_strategy"] == webE2EReclaimStrategyOwnedStack {
			foundReclaimStrategy = true
		}
	}
	if !foundReclaimStrategy {
		t.Fatal("expected owned-stack reclaim strategy event")
	}
	requireTimingEventStatus(t, loadTestEventsForEnv(t, activeEnv), bucketTeardown, "test-services check browser e2e fixture leaks", "pass")
	requireTimingEventStatus(t, loadTestEventsForEnv(t, activeEnv), bucketTeardown, "test-services reclaim pooled browser fixtures by owned stack", "pass")
	requireTimingEventStatus(t, loadTestEventsForEnv(t, activeEnv), bucketTeardown, "test-services janitor stale browser fixtures", "pass")
	requireTimingEventStatus(t, loadTestEventsForEnv(t, activeEnv), bucketTeardown, "test-services terminate postgres", "pass")
	requireTimingEventStatus(t, loadTestEventsForEnv(t, activeEnv), bucketTeardown, "test-services terminate object-store", "pass")
}

func TestCleanupOwnedServicesTerminatesServicesConcurrently(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		lease := leaseproof.Lease{Resources: []leaseproof.LeaseResource{{Service: suiteservices.ServicePostgres}, {Service: suiteservices.ServiceObjectStore}}}
		started := make(chan struct{}, 2)
		results := terminateIndependentServices(ctx, lease, func(ctx context.Context, service leaseproof.LeaseResource) error {
			if ctx.Err() != nil {
				t.Error("cleanup started after its owner deadline")
			}
			if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > time.Second {
				t.Error("cleanup escaped owner deadline")
			}
			started <- struct{}{}
			if service.Service == suiteservices.ServicePostgres {
				<-ctx.Done()
				return ctx.Err()
			}
			return nil
		})
		failed, passed := 0, 0
		for _, result := range results {
			if result.err != nil {
				failed++
			} else {
				passed++
			}
		}
		if time.Since(results[0].start) > time.Second {
			t.Fatal("cleanup exceeded parent lifetime")
		}
		if len(started) != 2 || failed != 1 || passed != 1 {
			t.Fatal("independent service starvation", len(started), failed, passed)
		}
	})
	deps := defaultTestDependencies(t)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "suite-concurrent-service-cleanup"
	activeEnv[suiteservices.TargetEnv] = "check"

	postgresStarted := make(chan struct{})
	objectStoreStarted := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	waitCtx, cancelWaits := context.WithCancel(context.Background())
	t.Cleanup(func() {
		cancelWaits()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("concurrent cleanup worker did not settle")
		}
	})
	waitForRelease := func(peerStarted <-chan struct{}) error {
		select {
		case <-peerStarted:
		case <-waitCtx.Done():
			return waitCtx.Err()
		}
		select {
		case <-release:
			return nil
		case <-waitCtx.Done():
			return waitCtx.Err()
		}
	}

	go func() {
		defer close(done)
		cleanupOwnedServices(
			deps.dependencies,
			activeEnv,
			postgresService{
				close: func(context.Context) error {
					close(postgresStarted)
					return waitForRelease(objectStoreStarted)
				},
			},
			objectStoreService{
				close: func(context.Context) error {
					close(objectStoreStarted)
					return waitForRelease(postgresStarted)
				},
			},
			"",
			"succeeded",
			0,
		)
	}()

	select {
	case <-postgresStarted:
	case <-time.After(time.Second):
		t.Fatal("postgres cleanup did not start")
	}
	select {
	case <-objectStoreStarted:
	case <-time.After(time.Second):
		t.Fatal("object-store cleanup did not start concurrently with postgres")
	}
	close(release)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("cleanup did not finish after releasing concurrent service termination")
	}
}

func TestStaleWebE2EJanitorBoundsAndFiltersGeneratedFixtures(t *testing.T) {
	deps := defaultTestDependencies(t)
	staleEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(staleEnv)
	staleEnv[suiteservices.SuiteIDEnv] = "suite-stale-browser-fixtures"
	staleEnv[suiteservices.TargetEnv] = "browser-e2e-webserver-backed"

	for index := range staleFixtureMaxCandidates + 3 {
		metadata := webE2EMetadata{
			DatabaseName: fmt.Sprintf("ct_abcd1234_ef567890_%06d_web_e2e", index+1),
			Bucket:       fmt.Sprintf("ct-abcd1234-ef567890-%06d-web-e2e", index+1),
			Target:       "browser-e2e-webserver-backed",
		}
		recordWebE2EFixtureEvent(deps.dependencies, staleEnv, suiteservices.EventWebE2EFixtureRetired, metadata)
	}
	recordWebE2EFixtureEvent(deps.dependencies, staleEnv, suiteservices.EventWebE2EFixtureRetired, webE2EMetadata{
		DatabaseName: "not_cartulary",
		Bucket:       "not-cartulary",
		Target:       "browser-e2e-webserver-backed",
	})
	deps.refreshSummary(staleEnv)

	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "suite-active-browser-fixtures"
	activeEnv[suiteservices.TargetEnv] = "check"

	var (
		cleanedMu sync.Mutex
		cleaned   []webE2EMetadata
	)
	deps.cleanupWebE2EDB = func(_ context.Context, metadata webE2EMetadata, _ map[string]string) error {
		cleanedMu.Lock()
		defer cleanedMu.Unlock()
		cleaned = append(cleaned, metadata)
		return nil
	}
	deps.cleanupWebE2EBucket = func(context.Context, webE2EMetadata, map[string]string) error { return nil }

	if err := cleanupStaleWebE2EFixtures(context.Background(), deps.dependencies, activeEnv); err != nil {
		t.Fatalf("cleanup stale browser fixtures: %v", err)
	}
	if len(cleaned) != 0 {
		t.Fatalf("new physical suite cleaned sibling fixtures: %#v", cleaned)
	}
	// Cleanup may use the same generated names only through the owning suite.
	if err := cleanupStaleWebE2EFixtures(context.Background(), deps.dependencies, staleEnv); err != nil {
		t.Fatalf("cleanup current suite fixtures: %v", err)
	}
	if len(cleaned) != staleFixtureMaxCandidates {
		t.Fatalf("expected janitor to clean bounded generated fixtures, got %d want %d", len(cleaned), staleFixtureMaxCandidates)
	}
	for _, fixture := range cleaned {
		if !generatedWebE2EFixture(fixture) {
			t.Fatalf("janitor cleaned non-generated fixture: %#v", fixture)
		}
	}
	remaining, err := staleWebE2EFixtures(staleEnv)
	if err != nil || len(remaining) != 3 {
		t.Fatalf("cleanup must update its own ledger: remaining=%d err=%v", len(remaining), err)
	}
	events := loadTestEventsForEnv(t, staleEnv)
	requireTimingEventStatus(t, events, bucketTeardown, "test-services cleanup browser e2e fixture database", "pass")
	requireTimingEventStatus(t, events, bucketTeardown, "test-services cleanup browser e2e fixture bucket", "pass")
}

func TestPreviousSuiteContainerCleanupRequiresTerminalOwnershipProofRegardlessOfAge(t *testing.T) {
	deps := defaultTestDependencies(t)
	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "active-suite"

	completedEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(completedEnv)
	completedEnv[suiteservices.SuiteIDEnv] = "completed-suite"
	completedEnv["CARTULARY_TEST_RUN_ID"] = "completed-run"
	recordCleanupAndRefresh(deps.dependencies, completedEnv, "succeeded", 0)

	completedContainer := dockercontainer.Summary{
		ID:      "completed-container",
		Created: now.Add(-time.Minute).Unix(),
		Labels: map[string]string{
			leaseproof.LabelManaged: leaseproof.ManagedValue,
			leaseproof.LabelSuiteID: "completed-suite",
			leaseproof.LabelRunID:   "completed-run",
			leaseproof.LabelService: suiteservices.ServicePostgres,
		},
	}
	if !previousSuiteContainerCleanupEligible(activeEnv, completedContainer) {
		t.Fatal("container with completed suite cleanup should be eligible")
	}

	activeContainer := dockercontainer.Summary{
		ID:      "active-container",
		Created: now.Add(-time.Hour).Unix(),
		Labels: map[string]string{
			leaseproof.LabelManaged: leaseproof.ManagedValue,
			leaseproof.LabelSuiteID: "active-suite",
			leaseproof.LabelRunID:   "wrapper-tests",
			leaseproof.LabelService: suiteservices.ServicePostgres,
		},
	}
	if previousSuiteContainerCleanupEligible(activeEnv, activeContainer) {
		t.Fatal("current active suite container must not be eligible")
	}

	staleContainer := dockercontainer.Summary{
		ID:      "stale-container",
		Created: now.Add(-(10 * time.Minute) - time.Second).Unix(),
		Labels: map[string]string{
			leaseproof.LabelManaged: leaseproof.ManagedValue,
			leaseproof.LabelSuiteID: "stale-suite",
			leaseproof.LabelRunID:   "stale-run",
			leaseproof.LabelService: suiteservices.ServiceObjectStore,
		},
	}
	if previousSuiteContainerCleanupEligible(activeEnv, staleContainer) {
		t.Fatal("another run remains protected regardless of container age")
	}

	freshContainer := staleContainer
	freshContainer.ID = "fresh-container"
	freshContainer.Created = now.Add(-time.Minute).Unix()
	if previousSuiteContainerCleanupEligible(activeEnv, freshContainer) {
		t.Fatal("fresh previous suite without completed cleanup must not be eligible")
	}

	persistentContainer := staleContainer
	persistentContainer.ID = "persistent-container"
	persistentContainer.Labels = cloneEnv(staleContainer.Labels)
	persistentContainer.Labels[leaseproof.LabelSessionID] = "0123456789abcdef01234567"
	persistentContainer.Labels[leaseproof.LabelSessionExpiresAt] = now.Add(-time.Hour).Format(time.RFC3339Nano)
	if previousSuiteContainerCleanupEligible(activeEnv, persistentContainer) {
		t.Fatal("ordinary stale-suite cleanup must not own persistent session containers")
	}
}

func completedSuiteContainer(deps dependencies, env map[string]string, id string, now time.Time) dockercontainer.Summary {
	completed := cloneEnv(env)
	completed[suiteservices.SuiteIDEnv] = "stale-suite"
	completed["CARTULARY_TEST_RUN_ID"] = "stale-run"
	recordCleanupAndRefresh(deps, completed, "succeeded", 0)
	return dockercontainer.Summary{
		ID:      id,
		Created: now.Add(-(10 * time.Minute) - time.Second).Unix(),
		Labels: map[string]string{
			leaseproof.LabelManaged: leaseproof.ManagedValue,
			leaseproof.LabelSuiteID: "stale-suite",
			leaseproof.LabelRunID:   "stale-run",
			leaseproof.LabelService: suiteservices.ServicePostgres,
		},
	}
}

func TestCleanupPreviousSuiteServiceContainersRemovesEligibleContainer(t *testing.T) {
	deps := defaultTestDependencies(t)
	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "active-suite"
	cli := &fakeSuiteContainerClient{
		items: []dockercontainer.Summary{completedSuiteContainer(deps.dependencies, activeEnv, "removed-container", now)},
	}

	summary, err := cleanupPreviousSuiteServiceContainers(context.Background(), cli, activeEnv, now)
	if err != nil {
		t.Fatalf("remove eligible stale container: %v", err)
	}
	if summary.Scanned != 1 || summary.Removed != 1 || summary.Deferred != 0 {
		t.Fatalf("unexpected cleanup summary: %#v", summary)
	}
	if len(cli.removeIDs) != 1 || cli.removeIDs[0] != "removed-container" {
		t.Fatalf("expected one remove attempt, got %#v", cli.removeIDs)
	}
}

func TestCleanupPreviousSuiteServiceContainersAcceptsNotFound(t *testing.T) {
	deps := defaultTestDependencies(t)
	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "active-suite"
	cli := &fakeSuiteContainerClient{
		items: []dockercontainer.Summary{completedSuiteContainer(deps.dependencies, activeEnv, "gone-container", now)},
		removeErrs: map[string]error{
			"gone-container": errors.New("Error response from daemon: No such container: gone-container"),
		},
	}

	summary, err := cleanupPreviousSuiteServiceContainers(context.Background(), cli, activeEnv, now)
	if err != nil {
		t.Fatalf("not-found stale-container removal must not fail preflight: %v", err)
	}
	if summary.Scanned != 1 || summary.Removed != 1 || summary.Deferred != 0 {
		t.Fatalf("unexpected cleanup summary: %#v", summary)
	}
}

func TestCleanupPreviousSuiteServiceContainersAcceptsConcurrentRemoval(t *testing.T) {
	deps := defaultTestDependencies(t)
	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "active-suite"

	_ = completedSuiteContainer(deps.dependencies, activeEnv, "proof", now)
	cli := &fakeSuiteContainerClient{
		items: []dockercontainer.Summary{{
			ID:      "fc621a862739f3b8c8a8fe32207ce9e7c9e9543f677377d0eb10dcf4e806ffc3",
			Created: now.Add(-(10 * time.Minute) - time.Second).Unix(),
			Labels: map[string]string{
				leaseproof.LabelManaged: leaseproof.ManagedValue,
				leaseproof.LabelSuiteID: "stale-suite",
				leaseproof.LabelRunID:   "stale-run",
				leaseproof.LabelService: suiteservices.ServicePostgres,
			},
		}},
		removeErrs: map[string]error{
			"fc621a862739f3b8c8a8fe32207ce9e7c9e9543f677377d0eb10dcf4e806ffc3": errors.New("Error response from daemon: removal of container fc621a862739f3b8c8a8fe32207ce9e7c9e9543f677377d0eb10dcf4e806ffc3 is already in progress"),
		},
	}

	summary, err := cleanupPreviousSuiteServiceContainers(context.Background(), cli, activeEnv, now)
	if err != nil {
		t.Fatalf("concurrent stale-container removal must not fail preflight: %v", err)
	}
	if summary.Scanned != 1 || summary.Removed != 0 || summary.Deferred != 1 {
		t.Fatalf("unexpected cleanup summary: %#v", summary)
	}
	if len(cli.removeIDs) != 1 {
		t.Fatalf("expected one remove attempt, got %#v", cli.removeIDs)
	}
}

func TestCleanupPreviousSuiteServiceContainersTimeoutThenGone(t *testing.T) {
	deps := defaultTestDependencies(t)
	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "active-suite"
	cli := &fakeSuiteContainerClient{
		items: []dockercontainer.Summary{completedSuiteContainer(deps.dependencies, activeEnv, "timeout-gone", now)},
		removeErrs: map[string]error{
			"timeout-gone": context.DeadlineExceeded,
		},
		inspectErrs: map[string]error{
			"timeout-gone": errors.New("Error response from daemon: No such container: timeout-gone"),
		},
	}

	summary, err := cleanupPreviousSuiteServiceContainers(context.Background(), cli, activeEnv, now)
	if err != nil {
		t.Fatalf("timeout followed by not-found recheck must not fail preflight: %v", err)
	}
	if summary.Scanned != 1 || summary.Removed != 1 || summary.Deferred != 0 {
		t.Fatalf("unexpected cleanup summary: %#v", summary)
	}
	if len(cli.inspectIDs) != 1 || cli.inspectIDs[0] != "timeout-gone" {
		t.Fatalf("expected one inspect recheck, got %#v", cli.inspectIDs)
	}
}

func TestCleanupPreviousSuiteServiceContainersTimeoutThenRemovingOrDead(t *testing.T) {
	deps := defaultTestDependencies(t)
	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "active-suite"

	cases := []struct {
		name    string
		state   dockercontainer.State
		stateID string
	}{
		{
			name:    "removing",
			state:   dockercontainer.State{Status: dockercontainer.ContainerState("removing")},
			stateID: "timeout-removing",
		},
		{
			name:    "dead flag",
			state:   dockercontainer.State{Status: dockercontainer.ContainerState("exited"), Dead: true},
			stateID: "timeout-dead",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cli := &fakeSuiteContainerClient{
				items: []dockercontainer.Summary{completedSuiteContainer(deps.dependencies, activeEnv, tc.stateID, now)},
				removeErrs: map[string]error{
					tc.stateID: context.DeadlineExceeded,
				},
				inspectResults: map[string]dockerclient.ContainerInspectResult{
					tc.stateID: {Container: dockercontainer.InspectResponse{State: &tc.state}},
				},
			}

			summary, err := cleanupPreviousSuiteServiceContainers(context.Background(), cli, activeEnv, now)
			if err != nil {
				t.Fatalf("timeout followed by %s recheck must not fail preflight: %v", tc.name, err)
			}
			if summary.Scanned != 1 || summary.Removed != 0 || summary.Deferred != 1 {
				t.Fatalf("unexpected cleanup summary: %#v", summary)
			}
		})
	}
}

func TestCleanupPreviousSuiteServiceContainersTimeoutStillRunningFails(t *testing.T) {
	deps := defaultTestDependencies(t)
	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "active-suite"
	runningState := dockercontainer.State{Status: dockercontainer.ContainerState("running"), Running: true}
	cli := &fakeSuiteContainerClient{
		items: []dockercontainer.Summary{completedSuiteContainer(deps.dependencies, activeEnv, "timeout-running", now)},
		removeErrs: map[string]error{
			"timeout-running": context.DeadlineExceeded,
		},
		inspectResults: map[string]dockerclient.ContainerInspectResult{
			"timeout-running": {Container: dockercontainer.InspectResponse{State: &runningState}},
		},
	}

	summary, err := cleanupPreviousSuiteServiceContainers(context.Background(), cli, activeEnv, now)
	if err == nil {
		t.Fatal("expected timeout with still-running container to fail preflight")
	}
	if !strings.Contains(err.Error(), "state=running") {
		t.Fatalf("unexpected timeout recheck error: %v", err)
	}
	if summary.Scanned != 1 || summary.Removed != 0 || summary.Deferred != 0 {
		t.Fatalf("unexpected cleanup summary on fatal error: %#v", summary)
	}
}

func TestCleanupPreviousSuiteServiceContainersRequiresOwnershipProof(t *testing.T) {
	deps := defaultTestDependencies(t)
	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "active-suite"
	unproven := completedSuiteContainer(deps.dependencies, activeEnv, "unproven-container", now)
	delete(unproven.Labels, leaseproof.LabelSuiteID)
	cli := &fakeSuiteContainerClient{
		items: []dockercontainer.Summary{unproven},
	}

	summary, err := cleanupPreviousSuiteServiceContainers(context.Background(), cli, activeEnv, now)
	if err != nil {
		t.Fatalf("unproven stale-container candidate must be skipped: %v", err)
	}
	if summary.Scanned != 1 || summary.Removed != 0 || summary.Deferred != 0 {
		t.Fatalf("unexpected cleanup summary: %#v", summary)
	}
	if len(cli.removeIDs) != 0 || len(cli.inspectIDs) != 0 {
		t.Fatalf("unproven container must not be removed or inspected, remove=%#v inspect=%#v", cli.removeIDs, cli.inspectIDs)
	}
}

func TestCleanupPreviousSuiteServiceContainersReportsListFailure(t *testing.T) {
	deps := defaultTestDependencies(t)
	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "active-suite"
	cli := &fakeSuiteContainerClient{listErr: errors.New("docker unavailable")}

	summary, err := cleanupPreviousSuiteServiceContainers(context.Background(), cli, activeEnv, now)
	if err == nil {
		t.Fatal("expected Docker list failure to fail preflight")
	}
	if !strings.Contains(err.Error(), "list managed suite service containers") {
		t.Fatalf("unexpected list error: %v", err)
	}
	if summary.Scanned != 0 || summary.Removed != 0 || summary.Deferred != 0 {
		t.Fatalf("unexpected cleanup summary on list failure: %#v", summary)
	}
}

func TestCleanupPreviousSuiteServiceContainersSkipsCurrentSuite(t *testing.T) {
	deps := defaultTestDependencies(t)
	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "active-suite"

	cli := &fakeSuiteContainerClient{
		items: []dockercontainer.Summary{{
			ID:      "active-container",
			Created: now.Add(-(10 * time.Minute) - time.Hour).Unix(),
			Labels: map[string]string{
				leaseproof.LabelManaged: leaseproof.ManagedValue,
				leaseproof.LabelSuiteID: "active-suite",
				leaseproof.LabelRunID:   "wrapper-tests",
				leaseproof.LabelService: suiteservices.ServicePostgres,
			},
		}},
	}

	summary, err := cleanupPreviousSuiteServiceContainers(context.Background(), cli, activeEnv, now)
	if err != nil {
		t.Fatalf("cleanup current-suite container: %v", err)
	}
	if summary.Scanned != 1 || summary.Removed != 0 || summary.Deferred != 0 {
		t.Fatalf("unexpected cleanup summary: %#v", summary)
	}
	if len(cli.removeIDs) != 0 {
		t.Fatalf("current-suite container must not be removed, got %#v", cli.removeIDs)
	}
}

func TestCleanupPreviousSuiteServiceContainersReportsFatalRemove(t *testing.T) {
	deps := defaultTestDependencies(t)
	now := time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "active-suite"

	_ = completedSuiteContainer(deps.dependencies, activeEnv, "proof", now)
	cli := &fakeSuiteContainerClient{
		items: []dockercontainer.Summary{{
			ID:      "fatal-container",
			Created: now.Add(-(10 * time.Minute) - time.Second).Unix(),
			Labels: map[string]string{
				leaseproof.LabelManaged: leaseproof.ManagedValue,
				leaseproof.LabelSuiteID: "stale-suite",
				leaseproof.LabelRunID:   "stale-run",
				leaseproof.LabelService: suiteservices.ServicePostgres,
			},
		}},
		removeErrs: map[string]error{"fatal-container": errors.New("permission denied")},
	}

	summary, err := cleanupPreviousSuiteServiceContainers(context.Background(), cli, activeEnv, now)
	if err == nil {
		t.Fatal("expected fatal stale-container remove error")
	}
	if !strings.Contains(err.Error(), "remove stale suite service container fatal-contai") {
		t.Fatalf("unexpected fatal error: %v", err)
	}
	if summary.Scanned != 1 || summary.Removed != 0 || summary.Deferred != 0 {
		t.Fatalf("unexpected cleanup summary on fatal error: %#v", summary)
	}
}

func TestCleanupOwnedServicesFailsFastOnBrowserFixtureLeak(t *testing.T) {
	deps := defaultTestDependencies(t)
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "suite-web-e2e-cleanup-fail"
	activeEnv[suiteservices.TargetEnv] = "browser-e2e-webserver-backed"
	recordWebE2EFixtureEvent(deps.dependencies, activeEnv, suiteservices.EventWebE2EFixtureRetired, webE2EMetadata{DatabaseName: "ct_web", Bucket: "ct-web"})

	deps.detectWebE2ELeaks = func(context.Context, []webE2EMetadata, map[string]string) error {
		return errors.New("browser e2e fixture database \"ct_web\" has 1 active postgres connection")
	}
	deps.cleanupWebE2EDB = func(context.Context, webE2EMetadata, map[string]string) error {
		t.Fatal("leaked owned-stack fixtures must not fall through to destructive db cleanup")
		return nil
	}
	deps.cleanupWebE2EBucket = func(context.Context, webE2EMetadata, map[string]string) error {
		t.Fatal("leaked owned-stack fixtures must not fall through to destructive bucket cleanup")
		return nil
	}

	cleanupOwnedServices(deps.dependencies, activeEnv, postgresService{}, objectStoreService{}, "", "succeeded", 0)

	scope, ok, err := suiteservices.Summarize(activeEnv)
	if err != nil {
		t.Fatalf("summarize failed browser fixture cleanup: %v", err)
	}
	if !ok {
		t.Fatal("expected suite summary")
	}
	if scope.Cleanup.Status != "cleanup_failed" {
		t.Fatalf("expected cleanup_failed status, got %#v", scope.Cleanup)
	}
	if scope.BrowserE2E.ReclaimedFixtureCount != 0 {
		t.Fatalf("leaked fixture must not be reclaimed, got %#v", scope.BrowserE2E)
	}
	requireTimingEventStatus(t, loadTestEventsForEnv(t, activeEnv), bucketTeardown, "test-services check browser e2e fixture leaks", "fail")
}

func TestPrepareWebE2ECleansFixtureWhenEnvWriteFails(t *testing.T) {
	deps := defaultTestDependencies(t)
	envFile := t.TempDir()
	metadataFile := filepath.Join(t.TempDir(), "browser.json")
	activeEnv := cloneEnv(deps.env)
	authorizeSuiteEnv(activeEnv)
	activeEnv[suiteservices.SuiteIDEnv] = "suite-redaction"
	activeEnv[suiteservices.PGTemplateDBEnv] = "suite_template"

	deps.prepareWebE2E = func(context.Context, map[string]string) (webE2EFixture, error) {
		return webE2EFixture{
			DatabaseName: "ct_web",
			DSN:          "postgres://cartulary:cartulary@127.0.0.1:5432/ct_web?sslmode=disable",
			Bucket:       "ct-web",
		}, nil
	}
	cleanupDBCalls := 0
	cleanupBucketCalls := 0
	deps.cleanupWebE2EDB = func(ctx context.Context, metadata webE2EMetadata, env map[string]string) error {
		cleanupDBCalls++
		if metadata.DatabaseName != "ct_web" || metadata.Bucket != "ct-web" {
			t.Fatalf("database cleanup received unexpected metadata: %#v", metadata)
		}
		return nil
	}
	deps.cleanupWebE2EBucket = func(ctx context.Context, metadata webE2EMetadata, env map[string]string) error {
		cleanupBucketCalls++
		if metadata.DatabaseName != "ct_web" || metadata.Bucket != "ct-web" {
			t.Fatalf("bucket cleanup received unexpected metadata: %#v", metadata)
		}
		return nil
	}

	status := run([]string{"prepare-web-e2e", "--env-file", envFile, "--metadata-file", metadataFile}, activeEnv, deps.dependencies)
	if status != 1 {
		t.Fatalf("env write failure must return status 1, got %d", status)
	}
	if cleanupDBCalls != 1 || cleanupBucketCalls != 1 {
		t.Fatalf("expected database and bucket cleanup after env write failure, got db=%d bucket=%d", cleanupDBCalls, cleanupBucketCalls)
	}
}

type testDeps struct {
	dependencies
	env        map[string]string
	resultsDir string
}

func authorizeSuiteEnv(env map[string]string) {
	env[suiteservices.CallModeEnv] = "owned"
	if env[suiteservices.SuiteIDEnv] == "" {
		env[suiteservices.SuiteIDEnv] = "suite-authorized-test"
	}
	if env[suiteservices.SuiteRuntimeRootEnv] == "" {
		env[suiteservices.SuiteRuntimeRootEnv] = "/private/suite-runtime"
	}
	if env[suiteservices.SuiteRuntimeLeaseIDEnv] == "" {
		env[suiteservices.SuiteRuntimeLeaseIDEnv] = "00000000-0000-4000-8000-000000000001"
	}
	if env[suiteservices.SuiteRuntimeRunIDEnv] == "" {
		env[suiteservices.SuiteRuntimeRunIDEnv] = "wrapper-tests"
	}
}

func defaultTestDependencies(t testing.TB) testDeps {
	t.Helper()

	resultsDir := t.TempDir()
	runtimeRoot := t.TempDir()
	if err := os.Chmod(runtimeRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	repository := checkout.Root(t)
	owner := map[string]any{
		"schema_id":  harnesssuiteruntimeowner.ID,
		"repository": repository, "run_root": filepath.Join(resultsDir, "wrapper-tests"), "output_roots": []string{},
		"lease_id":   "00000000-0000-4000-8000-000000000001",
		"run_id":     "wrapper-tests",
		"owner_uid":  os.Getuid(),
		"created_at": "2026-08-14T00:00:00Z",
	}
	ownerBytes, err := json.Marshal(owner)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(runtimeRoot, "runtime-owner.json"), append(ownerBytes, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	serviceLeaseBytes, err := json.Marshal(map[string]any{
		"schema_id":      testserviceslease.ID,
		"lease_id":       "service-lease-test",
		"suite_id":       "suite-redaction",
		"run_id":         "wrapper-tests",
		"ownership_mode": "owned",
		"cleanup_state":  "not_started",
		"resources": []map[string]any{
			{"kind": "container", "service": suiteservices.ServicePostgres, "container_id": "postgres-test-container"},
			{"kind": "container", "service": suiteservices.ServiceObjectStore, "container_id": "object-store-test-container"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	privateServiceRoot := filepath.Join(runtimeRoot, "test-services", "suite-redaction")
	if err := os.MkdirAll(privateServiceRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(privateServiceRoot, "service-lease.json"), append(serviceLeaseBytes, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{
		"CARTULARY_TEST_RESULTS_DIR": resultsDir,
		suiteservices.PGIsolationEnv: "exclusive", suiteservices.PGAllocationRefEnv: "testservices-unit-fixture",
		"CARTULARY_TEST_RUN_ID":              "wrapper-tests",
		suiteservices.SuiteRuntimeRootEnv:    runtimeRoot,
		suiteservices.SuiteRuntimeLeaseIDEnv: "00000000-0000-4000-8000-000000000001",
		suiteservices.SuiteRuntimeRunIDEnv:   "wrapper-tests",
	}

	return testDeps{
		dependencies: dependencies{
			startPostgres: func(context.Context, map[string]string) (postgresService, error) {
				return postgresService{}, nil
			},
			startObjectStore: func(context.Context, map[string]string) (objectStoreService, error) {
				return objectStoreService{}, nil
			},
			startChild: func(argv []string, env map[string]string) (childProcess, error) {
				return fakeChild{}, nil
			},
			startReaper: func(string, map[string]string) error { return nil },
			preflightSuite: func(context.Context, map[string]string) (suitePreflightResult, error) {
				return suitePreflightResult{DockerEndpoint: "unix:///var/run/docker.sock", DockerOK: true, ReaperReady: true}, nil
			},
			createTemplate: func(context.Context, postgresService, string) error { return nil },
			prepareWebE2E:  func(context.Context, map[string]string) (webE2EFixture, error) { return webE2EFixture{}, nil },
			resetWebE2EDB: func(context.Context, string, string) (harnessruntime.DatabaseResetResult, error) {
				return harnessruntime.DatabaseResetResult{TransactionSettlement: "committed"}, nil
			},
			resetWebE2EBucket:     func(context.Context, webE2EMetadata, map[string]string) error { return nil },
			cleanupWebE2EDB:       func(context.Context, webE2EMetadata, map[string]string) error { return nil },
			cleanupWebE2EBucket:   func(context.Context, webE2EMetadata, map[string]string) error { return nil },
			cleanupWebE2ESessions: func(context.Context, map[string]string, string) error { return nil },
			detectWebE2ELeaks:     func(context.Context, []webE2EMetadata, map[string]string) error { return nil },
			recordEvent: func(env map[string]string, event suiteservices.Event) {
				_ = suiteservices.RecordEvent(env, event)
			},
			refreshSummary: func(env map[string]string) {
				_ = suiteservices.RefreshSummary(env)
			},
			suiteID: func() (string, error) {
				return "suite-redaction", nil
			},
			notifySignals: func(chan<- os.Signal, ...os.Signal) {},
			stopSignals:   func(chan<- os.Signal) {},
		},
		env:        env,
		resultsDir: resultsDir,
	}
}

type fakeChild struct{}

func (fakeChild) Wait() error            { return nil }
func (fakeChild) Signal(os.Signal) error { return nil }
func (fakeChild) Kill() error            { return nil }
func (fakeChild) PID() int               { return 4242 }

type fakeSuiteContainerClient struct {
	items          []dockercontainer.Summary
	listErr        error
	removeErrs     map[string]error
	removeIDs      []string
	inspectErrs    map[string]error
	inspectResults map[string]dockerclient.ContainerInspectResult
	inspectIDs     []string
}

func (c *fakeSuiteContainerClient) ContainerList(context.Context, dockerclient.ContainerListOptions) (dockerclient.ContainerListResult, error) {
	if c.listErr != nil {
		return dockerclient.ContainerListResult{}, c.listErr
	}
	return dockerclient.ContainerListResult{Items: c.items}, nil
}

func (c *fakeSuiteContainerClient) ContainerRemove(_ context.Context, containerID string, _ dockerclient.ContainerRemoveOptions) (dockerclient.ContainerRemoveResult, error) {
	c.removeIDs = append(c.removeIDs, containerID)
	if c.removeErrs != nil {
		if err := c.removeErrs[containerID]; err != nil {
			return dockerclient.ContainerRemoveResult{}, err
		}
	}
	return dockerclient.ContainerRemoveResult{}, nil
}

func (c *fakeSuiteContainerClient) ContainerInspect(_ context.Context, containerID string, _ dockerclient.ContainerInspectOptions) (dockerclient.ContainerInspectResult, error) {
	c.inspectIDs = append(c.inspectIDs, containerID)
	if c.inspectErrs != nil {
		if err := c.inspectErrs[containerID]; err != nil {
			return dockerclient.ContainerInspectResult{}, err
		}
	}
	if c.inspectResults != nil {
		if result, ok := c.inspectResults[containerID]; ok {
			return result, nil
		}
	}
	return dockerclient.ContainerInspectResult{}, errors.New("container inspect result not configured")
}

func stringContains(haystack string, needle string) bool {
	return strings.Contains(haystack, needle)
}

func loadTestEvents(t testing.TB, deps testDeps) []suiteservices.Event {
	t.Helper()
	env := cloneEnv(deps.env)
	env[suiteservices.SuiteIDEnv] = "suite-redaction"
	return loadTestEventsForEnv(t, env)
}

func requireLifecycleFailure(t testing.TB, deps testDeps, event string, failureClass string, failureReason string) {
	t.Helper()
	env := cloneEnv(deps.env)
	env[suiteservices.SuiteIDEnv] = "suite-redaction"
	records, err := suiteservices.ReadLifecycleEvents(env)
	if err != nil {
		t.Fatalf("read lifecycle events: %v", err)
	}
	for _, record := range records {
		if record.Event != event {
			continue
		}
		if record.FailureClass == nil || *record.FailureClass != failureClass {
			t.Fatalf("unexpected lifecycle failure class for %s: %#v", event, record)
		}
		if record.FailureReason == nil || *record.FailureReason != failureReason {
			t.Fatalf("unexpected lifecycle failure reason for %s: %#v", event, record)
		}
		return
	}
	t.Fatalf("missing lifecycle failure event %s in %#v", event, records)
}

func loadTestEventsForEnv(t testing.TB, env map[string]string) []suiteservices.Event {
	t.Helper()
	suiteDir, ok, err := suiteservices.ResolveSuiteArtifactDir(env)
	if err != nil {
		t.Fatalf("resolve suite artifact dir: %v", err)
	}
	if !ok {
		t.Fatal("expected suite artifact dir")
	}
	events, found, err := suiteservices.ReadJournalEvents(env)
	if err != nil {
		t.Fatalf("read suite service journals: %v", err)
	}
	if !found {
		t.Fatalf("suite service journals not found beneath %s", suiteDir)
	}
	return events
}

func requireTimingEvent(t testing.TB, events []suiteservices.Event, bucket string, label string) {
	t.Helper()
	requireTimingEventStatus(t, events, bucket, label, "")
}

func requireTimingEventStatus(t testing.TB, events []suiteservices.Event, bucket string, label string, status string) {
	t.Helper()
	for _, event := range events {
		if event.Type != suiteservices.EventTimingSpan {
			continue
		}
		if event.Details["bucket"] != bucket || event.Details["label"] != label {
			continue
		}
		if status != "" && event.Details["status"] != status {
			t.Fatalf("timing event %q status: got %#v want %q", label, event.Details["status"], status)
		}
		if event.Details["duration_ms"] == nil {
			t.Fatalf("timing event %q missing duration_ms: %#v", label, event)
		}
		return
	}
	t.Fatalf("missing timing event bucket=%s label=%q in %#v", bucket, label, events)
}

func loadScope(t testing.TB, deps testDeps) suiteservices.ServiceScope {
	t.Helper()

	raw, err := os.ReadFile(summaryPath(deps))
	if err != nil {
		t.Fatalf("read diagnostics summary: %v", err)
	}
	return decodeScope(t, raw)
}

func decodeScope(t testing.TB, raw []byte) suiteservices.ServiceScope {
	t.Helper()

	var scope suiteservices.ServiceScope
	if err := json.Unmarshal(raw, &scope); err != nil {
		t.Fatalf("decode diagnostics summary: %v", err)
	}
	return scope
}

func summaryPath(deps testDeps) string {
	return filepath.Join(
		deps.resultsDir,
		deps.env["CARTULARY_TEST_RUN_ID"],
		"_shared",
		"test-services",
		"suite-redaction",
		"service-scope.json",
	)
}

// Selected startup must not invoke unrequested services, including on failure.
func TestStartSuiteHonorsSelectedServices(t *testing.T) {
	for _, selected := range []string{"postgres", "object_store", "object_store,postgres", "", "postgres,object_store", "unknown", "postgres,postgres"} {
		t.Run(selected, func(t *testing.T) {
			deps := defaultTestDependencies(t)
			deps.env[suiteservices.HarnessServiceDependenciesEnv] = selected
			postgresCalls, objectCalls, templateCalls := 0, 0, 0
			fixtureObjectStoreBinding := s3service.Binding{
				Endpoint: "127.0.0.1:9000", AccessKey: "fixture-access", SecretKey: "fixture-secret", Secure: true,
				RootCertificatePath: "/private/s3/root.pem", ProxyCertificatePath: "/private/s3/proxy.pem", ProxyPrivateKeyPath: "/private/s3/proxy.key",
			}
			// The suite's own environment names a directory of authorities,
			// which a published store's authority replaces.
			deps.env["SSL_CERT_DIR"] = "/inherited/authorities"
			deps.startPostgres = func(context.Context, map[string]string) (postgresService, error) {
				postgresCalls++
				return postgresService{containerID: "fixture-postgres", image: "fixture", cleanupFiles: []string{"/private/pg/root.pem", "/private/pg/admin.pem", "/private/pg/admin.key"}, binding: func() (map[string]string, error) {
					return map[string]string{suiteservices.PGGenerationEnv: "12345"}, nil
				}}, nil
			}
			deps.startObjectStore = func(context.Context, map[string]string) (objectStoreService, error) {
				objectCalls++
				return objectStoreService{containerID: "fixture-object-store", image: "fixture", binding: fixtureObjectStoreBinding}, nil
			}
			deps.createTemplate = func(context.Context, postgresService, string) error { templateCalls++; return nil }
			dir := t.TempDir()
			code := run([]string{"start-suite", "--env-file", filepath.Join(dir, "env.json"), "--lease-file", filepath.Join(dir, "lease.json"), "--result-file", filepath.Join(dir, "result.json")}, deps.env, deps.dependencies)
			valid := selected == "postgres" || selected == "object_store" || selected == "object_store,postgres"
			if !valid {
				if code != 2 || postgresCalls != 0 || objectCalls != 0 || templateCalls != 0 {
					t.Fatalf("invalid selection acquired resources: exit=%d pg=%d s3=%d template=%d", code, postgresCalls, objectCalls, templateCalls)
				}
				return
			}
			if code != 0 {
				t.Fatalf("selected startup exit=%d", code)
			}
			wantPG, wantObject := 0, 0
			if strings.Contains(selected, "postgres") {
				wantPG = 1
			}
			if strings.Contains(selected, "object_store") {
				wantObject = 1
			}
			if postgresCalls != wantPG || templateCalls != wantPG || objectCalls != wantObject {
				t.Fatalf("wrong acquisition: pg=%d template=%d s3=%d", postgresCalls, templateCalls, objectCalls)
			}
			var startResult startSuiteResult
			data, err := os.ReadFile(filepath.Join(dir, "result.json"))
			if err != nil || json.Unmarshal(data, &startResult) != nil {
				t.Fatal("missing startup result", err)
			}
			expectedFiles := []string{}
			if wantPG == 1 {
				expectedFiles = append(expectedFiles, "/private/pg/root.pem", "/private/pg/admin.pem", "/private/pg/admin.key")
			}
			if wantObject == 1 {
				expectedFiles = append(expectedFiles, "/private/s3/root.pem")
			}
			slices.Sort(expectedFiles)
			if !slices.Equal(startResult.RecoveryFiles, expectedFiles) {
				t.Fatal("startup lost selected cleanup authority")
			}
			lease, err := readServiceLease(filepath.Join(dir, "lease.json"))
			if err != nil || len(lease.Resources) != wantPG+wantObject {
				t.Fatalf("lease does not reflect acquisition: %v %v", lease, err)
			}
			for _, resource := range lease.Resources {
				if !strings.Contains(selected, resource.Service) {
					t.Fatal("unselected resource in lease")
				}
			}
			// The suite publishes the cluster's binding. Without PostgreSQL it
			// publishes the binding names with no endpoint, which clears any
			// binding its environment inherited.
			published, err := readEnvJSON(filepath.Join(dir, "env.json"))
			if err != nil {
				t.Fatal(err)
			}
			wantGeneration := ""
			if wantPG == 1 {
				wantGeneration = "12345"
			}
			if published[suiteservices.PGGenerationEnv] != wantGeneration {
				t.Fatalf("published generation = %q, want %q", published[suiteservices.PGGenerationEnv], wantGeneration)
			}
			if wantPG == 0 {
				for _, name := range []string{suiteservices.PGAdminDSNEnv, suiteservices.PGDSNTemplateEnv, suiteservices.PGTemplateDBEnv, suiteservices.PGSchemaHashEnv, suiteservices.PGGenerationEnv} {
					if value, present := published[name]; !present || value != "" {
						t.Fatalf("suite without PostgreSQL published %s=%q present=%v", name, value, present)
					}
				}
				if published[suiteservices.PGProvisioningDigestEnv] != pgcontract.ProvisioningDigest() || published[suiteservices.PGTemplateDigestEnv] != pgcontract.TemplateDigest("") {
					t.Fatal("suite without PostgreSQL changed its published digests")
				}
			}
			// The suite publishes the store's binding the same way. Without an
			// object store it publishes the endpoint, the credentials and the
			// proxy identity with no value and the TLS flag as false, and
			// names no authority.
			wantObjectStore := map[string]string{
				suiteservices.S3EndpointEnv: "", suiteservices.S3AccessKeyEnv: "", suiteservices.S3SecretKeyEnv: "", suiteservices.S3SecureEnv: "false",
				"CARTULARY_S3TEST_PROXY_CERTIFICATE_PATH": "", "CARTULARY_S3TEST_PROXY_PRIVATE_KEY_PATH": "",
			}
			wantAuthorityDirectory := "/inherited/authorities"
			if wantObject == 1 {
				wantObjectStore = map[string]string{
					suiteservices.S3EndpointEnv: "127.0.0.1:9000", suiteservices.S3AccessKeyEnv: "fixture-access", suiteservices.S3SecretKeyEnv: "fixture-secret", suiteservices.S3SecureEnv: "true",
					"CARTULARY_S3TEST_PROXY_CERTIFICATE_PATH": "/private/s3/proxy.pem", "CARTULARY_S3TEST_PROXY_PRIVATE_KEY_PATH": "/private/s3/proxy.key",
					"SSL_CERT_FILE": "/private/s3/root.pem",
				}
				wantAuthorityDirectory = ""
			}
			for name, want := range wantObjectStore {
				if value, present := published[name]; !present || value != want {
					t.Fatalf("published %s=%q present=%v, want %q", name, value, present, want)
				}
			}
			if _, present := published["SSL_CERT_FILE"]; present != (wantObject == 1) {
				t.Fatalf("published certificate authority present=%v with %d object stores", present, wantObject)
			}
			if _, present := published[suiteservices.S3ProbeBucketEnv]; present {
				t.Fatal("a store without a probe namespace published one")
			}
			if published["SSL_CERT_DIR"] != wantAuthorityDirectory {
				t.Fatalf("published authority directory = %q, want %q", published["SSL_CERT_DIR"], wantAuthorityDirectory)
			}
		})
	}
}

// A broker generation keeps its data in memory and takes the data capacity its
// resident claim affords beyond the server budget, so every PostgreSQL profile
// of the topology covers that budget and holds no disk volume. A generation
// whose allocation names no capacity (a persistent session) takes the default,
// which the unit-generation claim covers (TH-HARNESS-REQ-804).
func TestPostgresResidentClaimsCoverMemoryData(t *testing.T) {
	//cartulary:reads tools/execution_topology_manifest.json
	raw, err := os.ReadFile(filepath.Join("..", "execution_topology_manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var topology struct {
		Claims map[string]map[string]int64 `json:"physical_resource_claims"`
	}
	if err := json.Unmarshal(raw, &topology); err != nil {
		t.Fatal(err)
	}
	unit := topology.Claims["postgres"]
	if pgcontract.GenerationDataBytes(unit["memory_mb"]) < pgcontract.GenerationMemoryDataBytes {
		t.Fatalf("postgres resident claims %d MB, below the %d MB default data capacity and server budget", unit["memory_mb"], (pgcontract.GenerationMemoryDataBytes+pgcontract.GenerationServerBytes)>>20)
	}
	for _, profile := range []string{"postgres", "postgres_shared", "postgres_browser_stack", "postgres_measurement"} {
		claim := topology.Claims[profile]
		if pgcontract.GenerationDataBytes(claim["memory_mb"]) <= 0 {
			t.Fatalf("%s claims %d MB, no more than the server budget", profile, claim["memory_mb"])
		}
		if _, ok := claim["volume"]; ok {
			t.Fatalf("memory-backed %s still claims a disk volume", profile)
		}
		for resource, quantity := range unit {
			if resource != "memory_mb" && claim[resource] != quantity {
				t.Fatalf("%s claims %s %d, unlike a unit generation", profile, resource, claim[resource])
			}
		}
	}
}

// A generation's footprint is observed before its container is removed, under
// the capacity its allocation named; a failed observation records nothing and
// never fails cleanup.
func TestRecordPostgresFootprintObservesBeforeRemoval(t *testing.T) {
	results := t.TempDir()
	env := map[string]string{"CARTULARY_TEST_RESULTS_DIR": results, "CARTULARY_TEST_RUN_ID": "footprint-run", suiteservices.SuiteIDEnv: "suite-a"}
	maps.Copy(env, suiteservices.PostgresAllocation{Isolation: "exclusive", Ref: "postgres:unit:go:a", DataBytes: 512 << 20}.Environment())
	file := filepath.Join(results, "footprint-run", "_shared", "test-services", "suite-a", suiteservices.PostgresFootprintFile)
	recordPostgresFootprint(context.Background(), env, "container", func(context.Context, string) (int64, error) { return 0, errors.New("exited") })
	if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a failed observation recorded a footprint: %v", err)
	}
	var observed string
	recordPostgresFootprint(context.Background(), env, "container", func(_ context.Context, id string) (int64, error) { observed = id; return 300 << 20, nil })
	data, err := os.ReadFile(file)
	if err != nil || observed != "container" {
		t.Fatalf("observed %q: %v", observed, err)
	}
	var footprint suiteservices.PostgresFootprint
	if err := json.Unmarshal(data, &footprint); err != nil || footprint.DataCapacityBytes != 512<<20 || footprint.MemoryPeakBytes != 300<<20 {
		t.Fatalf("footprint %+v: %v", footprint, err)
	}
	delete(env, suiteservices.PGDataBytesEnv)
	if got, err := generationDataBytes(env); err != nil || got != pgcontract.GenerationMemoryDataBytes {
		t.Fatalf("an unnamed capacity took %d: %v", got, err)
	}
}
