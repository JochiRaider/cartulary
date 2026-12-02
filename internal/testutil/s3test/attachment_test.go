package s3test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
)

func TestStartSharedUsesAttachEnvWithoutStartingOwnedHarness(t *testing.T) {
	t.Run("bound_admission", checkBoundAttachment)
	t.Setenv(suiteservices.HarnessServiceDependenciesEnv, "object_store")
	admission := &sharedAdmission{}

	t.Setenv(suiteservices.S3EndpointEnv, "127.0.0.1:9000")
	t.Setenv(suiteservices.S3AccessKeyEnv, "suite-access")
	t.Setenv(suiteservices.S3SecretKeyEnv, "suite-secret")
	t.Setenv(suiteservices.S3SecureEnv, "true")
	t.Setenv(suiteservices.S3ProbeBucketEnv, "ct-suite-readiness-probe")
	t.Setenv("SSL_CERT_FILE", filepath.Join(t.TempDir(), "fixture-root.pem"))

	verifyCalls := 0
	admission.verify = func(ctx context.Context, harness *Harness) error {
		verifyCalls++
		if harness.Endpoint != "127.0.0.1:9000" {
			t.Fatalf("unexpected attach endpoint: %q", harness.Endpoint)
		}
		if harness.probeBucket != "ct-suite-readiness-probe" {
			t.Fatalf("unexpected broker probe bucket: %q", harness.probeBucket)
		}
		return nil
	}

	harness, err := admission.start(context.Background())
	if err != nil {
		t.Fatalf("start attached harness: %v", err)
	}
	if verifyCalls != 1 {
		t.Fatalf("expected one attach verification call, got %d", verifyCalls)
	}
	if !harness.attached {
		t.Fatal("expected attached harness")
	}
	if !harness.Secure {
		t.Fatal("expected attach secure flag to honor the environment")
	}
}

func TestStartSharedRejectsMissingAttachment(t *testing.T) {
	t.Run("incomplete_and_independent_bindings", checkIncompleteAttachment)
	t.Setenv(suiteservices.HarnessServiceDependenciesEnv, "object_store")
	admission := &sharedAdmission{}
	for _, name := range []string{suiteservices.S3EndpointEnv, suiteservices.S3AccessKeyEnv, suiteservices.S3SecretKeyEnv, suiteservices.S3SecureEnv} {
		t.Setenv(name, "")
	}
	harness, err := admission.start(t.Context())
	if err == nil || harness != nil || admission.harness != nil {
		t.Fatal("missing attachment must fail without publishing a harness", harness, err)
	}
}

func attachmentTestEnvironment(t *testing.T) map[string]string {
	t.Helper()
	env := map[string]string{
		suiteservices.HarnessServiceDependenciesEnv: "object_store",
		suiteservices.S3EndpointEnv:                 "127.0.0.1:9000",
		suiteservices.S3AccessKeyEnv:                "fixture-access",
		suiteservices.S3SecretKeyEnv:                "fixture-secret",
		suiteservices.S3SecureEnv:                   "true",
		suiteservices.S3ProbeBucketEnv:              "ct-suite-probe",
		suiteservices.SuiteIDEnv:                    "attachment-tests",
		suiteservices.TargetEnv:                     "test-slice",
		"SSL_CERT_FILE":                             filepath.Join(t.TempDir(), "fixture-root.pem"),
		"CARTULARY_TEST_RESULTS_DIR":                t.TempDir(),
		"CARTULARY_TEST_RUN_ID":                     "attachment-tests",
	}
	for key, value := range env {
		t.Setenv(key, value)
	}
	return env
}

func checkBoundAttachment(t *testing.T) {
	t.Run("changed_binding", func(t *testing.T) {
		for _, key := range []string{
			suiteservices.S3EndpointEnv, suiteservices.S3AccessKeyEnv, suiteservices.S3SecretKeyEnv,
			suiteservices.S3SecureEnv, suiteservices.S3ProbeBucketEnv, "SSL_CERT_FILE",
			suiteservices.HarnessServiceDependenciesEnv, suiteservices.SuiteIDEnv, suiteservices.TargetEnv,
			suiteservices.SuiteRuntimeRootEnv, suiteservices.SuiteRuntimeLeaseIDEnv, suiteservices.SuiteRuntimeRunIDEnv,
			suiteservices.CallModeEnv, suiteservices.LifecycleModeEnv, suiteservices.PersistentBorrowerEnv,
			"CARTULARY_TEST_RESULTS_DIR", "CARTULARY_TEST_RUN_ID",
		} {
			t.Run(key, func(t *testing.T) {
				attachmentTestEnvironment(t)
				calls := 0
				admission := &sharedAdmission{verify: func(context.Context, *Harness) error { calls++; return nil }}
				first, err := admission.start(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				again, err := admission.start(t.Context())
				if err != nil || again != first {
					t.Fatal("same binding not reused", err)
				}
				t.Setenv(key, "changed")
				if got, err := admission.start(t.Context()); err == nil || got != nil {
					t.Fatal("changed binding reused cached admission")
				}
				if calls != 1 {
					t.Fatal("changed binding caused new admission", calls)
				}
			})
		}
	})
	t.Run("terminal_failure", func(t *testing.T) {
		attachmentTestEnvironment(t)
		failure := errors.New("terminal readiness failure")
		calls := 0
		admission := &sharedAdmission{verify: func(context.Context, *Harness) error { calls++; return failure }}
		for range 2 {
			h, err := admission.start(t.Context())
			if h != nil || !errors.Is(err, failure) {
				t.Fatal("lost terminal failure", err)
			}
		}
		if calls != 1 {
			t.Fatal("terminal admission retried", calls)
		}
	})
	t.Run("cancelled_waiter", func(t *testing.T) {
		attachmentTestEnvironment(t)
		entered, release := make(chan struct{}), make(chan struct{})
		admission := &sharedAdmission{verify: func(ctx context.Context, _ *Harness) error { close(entered); <-release; return ctx.Err() }}
		first := make(chan error, 1)
		go func() { _, err := admission.start(t.Context()); first <- err }()
		<-entered
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		waiting := &observedWaitContext{Context: ctx, observed: make(chan struct{})}
		waiter := make(chan error, 1)
		go func() { _, err := admission.start(waiting); waiter <- err }()
		select {
		case <-waiting.observed:
		case <-time.After(time.Second):
			t.Error("waiter did not reach cancellable admission waiting")
		}
		cancel()
		select {
		case err := <-waiter:
			if !errors.Is(err, context.Canceled) {
				t.Error("waiter cancellation lost", err)
			}
		case <-time.After(time.Second):
			t.Error("cancelled waiter blocked behind another admission")
		}
		close(release)
		if err := <-first; err != nil {
			t.Fatal("waiter cancelled another caller's admission", err)
		}
	})
	t.Run("publication_failure", func(t *testing.T) {
		attachmentTestEnvironment(t)
		path := filepath.Join(t.TempDir(), "not-a-directory")
		if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("CARTULARY_TEST_RESULTS_DIR", path)
		calls := 0
		admission := &sharedAdmission{verify: func(context.Context, *Harness) error { calls++; return nil }}
		for range 2 {
			if h, err := admission.start(t.Context()); h != nil || err == nil {
				t.Fatal("unpublished admission reported success")
			}
		}
		if calls != 1 {
			t.Fatal("publication failure was retried", calls)
		}
	})
	t.Run("saved_dependencies_and_destination", func(t *testing.T) {
		original := attachmentTestEnvironment(t)
		original[suiteservices.S3EndpointEnv] = "invalid endpoint"
		t.Setenv(suiteservices.S3EndpointEnv, original[suiteservices.S3EndpointEnv])
		admission := &sharedAdmission{verify: func(context.Context, *Harness) error { return nil }}
		h, err := admission.start(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv(suiteservices.HarnessServiceDependenciesEnv, "postgres")
		t.Setenv("CARTULARY_TEST_RESULTS_DIR", t.TempDir())
		_, err = h.BootstrapBucket(t.Context(), "saved")
		var dependencyErr *suiteservices.ServiceDependencyError
		if err == nil || errors.As(err, &dependencyErr) {
			t.Fatal("operation reread ambient dependency inputs", err)
		}
		ledger, ok, err := suiteservices.CurrentResourceLedger(original)
		if err != nil || !ok || len(ledger.Buckets) != 1 {
			t.Fatal("reservation redirected from saved destination", ok, err)
		}
	})
}

// Done is observed only once the admission path reaches its wait select, after
// the early cancellation check. This keeps the cancellation witness deterministic.
type observedWaitContext struct {
	context.Context
	observed chan struct{}
	once     sync.Once
}

func (c *observedWaitContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.observed) })
	return c.Context.Done()
}

func checkIncompleteAttachment(t *testing.T) {
	for _, key := range []string{suiteservices.S3EndpointEnv, suiteservices.S3AccessKeyEnv, suiteservices.S3SecretKeyEnv, suiteservices.S3SecureEnv, suiteservices.S3ProbeBucketEnv, "SSL_CERT_FILE"} {
		t.Run(key, func(t *testing.T) {
			env := attachmentTestEnvironment(t)
			delete(env, key)
			admission := &sharedAdmission{verify: func(context.Context, *Harness) error { t.Fatal("incomplete binding reached readiness"); return nil }}
			if h, err := admission.startWithInputs(t.Context(), env); h != nil || err == nil {
				t.Fatal("incomplete binding admitted")
			}
		})
	}
	for _, declaration := range []string{"", "postgres", "unknown", "object_store,object_store", "postgres,object_store"} {
		t.Run("dependency/"+declaration, func(t *testing.T) {
			env := attachmentTestEnvironment(t)
			env[suiteservices.HarnessServiceDependenciesEnv] = declaration
			admission := &sharedAdmission{verify: func(context.Context, *Harness) error { t.Fatal("invalid declaration reached readiness"); return nil }}
			_, err := admission.startWithInputs(t.Context(), env)
			var dependencyErr *suiteservices.ServiceDependencyError
			if !errors.As(err, &dependencyErr) {
				t.Fatal("invalid dependency binding accepted", err)
			}
		})
	}
	t.Run("independent_copied_bindings", func(t *testing.T) {
		first := attachmentTestEnvironment(t)
		second := make(map[string]string)
		for k, v := range first {
			second[k] = v
		}
		second[suiteservices.S3EndpointEnv] = "127.0.0.1:9001"
		a, b := &sharedAdmission{verify: func(context.Context, *Harness) error { return nil }}, &sharedAdmission{verify: func(context.Context, *Harness) error { return nil }}
		h1, err := a.startWithInputs(t.Context(), first)
		if err != nil {
			t.Fatal(err)
		}
		h2, err := b.startWithInputs(t.Context(), second)
		if err != nil {
			t.Fatal(err)
		}
		first[suiteservices.S3EndpointEnv] = "mutated"
		second[suiteservices.S3EndpointEnv] = "mutated"
		t.Setenv(suiteservices.S3EndpointEnv, "ambient-conflict")
		if h1.Endpoint != "127.0.0.1:9000" || h2.Endpoint != "127.0.0.1:9001" || h1.binding.inputs[suiteservices.S3EndpointEnv] != h1.Endpoint {
			t.Fatal("binding retained mutable or ambient inputs")
		}
		recovered, err := harnessFromBinding(h1.binding)
		if err != nil || recovered.Endpoint != h1.Endpoint || recovered.binding.inputs["CARTULARY_TEST_RESULTS_DIR"] != h1.binding.inputs["CARTULARY_TEST_RESULTS_DIR"] {
			t.Fatal("recovery binding changed", err)
		}
	})
}

func TestCreateBucketRejectsOmittedServiceBeforeClientAcquisition(t *testing.T) {
	t.Setenv(suiteservices.HarnessServiceDependenciesEnv, "postgres")

	err := (&Harness{binding: bindFixture(processFixtureInputs()), Endpoint: "invalid endpoint"}).CreateBucket(context.Background(), "guarded")
	var dependencyErr *suiteservices.ServiceDependencyError
	if !errors.As(err, &dependencyErr) || dependencyErr.Service != "object_store" || dependencyErr.Reason != "omitted" {
		t.Fatalf("unexpected dependency error: %#v", err)
	}
}

// Open binds a client to the store a binding names and stops there. The
// binding wins over what the process inherited, the inputs the binding does
// not name stay the process's, and nothing is admitted or recorded. A client
// opened with no probe namespace proves readiness in a namespace of its own,
// as the owner of a store that is not published yet must.
func TestOpenBindsAStoreWithoutAdmittingIt(t *testing.T) {
	env := attachmentTestEnvironment(t)
	root := filepath.Join(t.TempDir(), "owner-root.pem")
	owner := map[string]string{
		suiteservices.S3EndpointEnv:    "127.0.0.1:9100",
		suiteservices.S3AccessKeyEnv:   "owner-access",
		suiteservices.S3SecretKeyEnv:   "owner-secret",
		suiteservices.S3SecureEnv:      "true",
		suiteservices.S3ProbeBucketEnv: "",
		"SSL_CERT_FILE":                root,
	}
	client, err := Open(owner)
	if err != nil {
		t.Fatal(err)
	}
	if client.Endpoint != "127.0.0.1:9100" || client.AccessKey != "owner-access" || client.SecretKey != "owner-secret" || !client.Secure || client.RootCertificatePath() != root {
		t.Fatalf("the binding did not win over the inherited one: %#v", client)
	}
	if client.probeBucket != "" {
		t.Fatalf("the client adopted the inherited probe namespace %q", client.probeBucket)
	}
	if client.binding.inputs[suiteservices.SuiteIDEnv] != env[suiteservices.SuiteIDEnv] || client.binding.inputs["CARTULARY_TEST_RESULTS_DIR"] != env["CARTULARY_TEST_RESULTS_DIR"] {
		t.Fatal("the client lost the process inputs its binding does not name")
	}
	if entries, err := os.ReadDir(env["CARTULARY_TEST_RESULTS_DIR"]); err != nil || len(entries) != 0 {
		t.Fatalf("opening a client recorded an admission: entries=%d err=%v", len(entries), err)
	}

	store := newFakeReadinessClient()
	client.ops = readinessOperations(store)
	if err := client.WaitReady(t.Context()); err != nil {
		t.Fatal(err)
	}
	if store.callCount("create_namespace") != 1 || store.callCount("delete_namespace") != 1 {
		t.Fatalf("a client without a probe namespace must prove readiness in its own: %#v", store.calls)
	}
	store.assertNoProbeResidue(t)

	inherited, err := Open(nil)
	if err != nil || inherited.Endpoint != env[suiteservices.S3EndpointEnv] || inherited.probeBucket != env[suiteservices.S3ProbeBucketEnv] {
		t.Fatalf("a client opened with no binding must take the process's: client=%#v err=%v", inherited, err)
	}
	for name, value := range map[string]string{suiteservices.S3EndpointEnv: "", suiteservices.S3SecureEnv: "false", "SSL_CERT_FILE": ""} {
		if refused, err := Open(map[string]string{name: value}); err == nil || refused != nil {
			t.Fatalf("a binding with %s=%q opened a client", name, value)
		}
	}
}
