package s3service

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/s3contract"
	"github.com/JochiRaider/cartulary/internal/testutil/s3test"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
	"github.com/JochiRaider/cartulary/internal/testutil/testcontainersx"
	dockercontainer "github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	testcontainers "github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
)

// The lanes under test fail the way a real client does. A client with no
// binding fails before it sends anything, so these failures cost no
// connection: under an expired deadline it reports a readiness timeout, under
// a cancelled context a cancellation, and otherwise a rejected capability,
// since it has no verified TLS to speak. clientFailure requires the failure to
// be the kind a test is about.
func clientFailure(t testing.TB, err error, phase string, outcome string) error {
	t.Helper()
	diagnostic, present := s3test.ReadinessDiagnosticFromError(err)
	if !present || diagnostic.Phase != phase || diagnostic.Outcome != outcome {
		t.Fatalf("the client did not report %s/%s: present=%t diagnostic=%#v err=%v", phase, outcome, present, diagnostic, err)
	}
	return err
}

func expiredContext(t testing.TB) context.Context {
	t.Helper()
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	t.Cleanup(cancel)
	return ctx
}

func cancelledContext(t testing.TB) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func TestObjectStoreStartupMappingDeadline(t *testing.T) {
	strategy := portWaitStrategy()
	if timeout := strategy.Timeout(); timeout == nil || *timeout != portMappingTimeout {
		t.Fatalf("unexpected port mapping timeout: got %v want %v", timeout, portMappingTimeout)
	}
}

// TestSeaweedFSS3AllowedOriginsDefaultAdmitsNoBrowserOrigin pins that the
// harness-owned object store admits no browser origin: browsers upload only
// through the application's same-origin object-upload capability.
func TestSeaweedFSS3AllowedOriginsDefaultAdmitsNoBrowserOrigin(t *testing.T) {
	t.Setenv("OBJECT_STORE_CORS_ALLOWED_ORIGINS", "")
	t.Setenv("OBJECT_STORE_CORS_ORIGIN", "")

	if got := allowedOrigins(nil); got != "https://browser-cors-disabled.invalid" {
		t.Fatalf("default SeaweedFS S3 allowed origins = %q, want only the reserved no-browser origin", got)
	}
}

func TestOwnedObjectStoreAppliesContainerConfiguration(t *testing.T) {
	t.Run("settlement_and_borrower_lifetime", checkOwnedStoreSettlement)
	ops := stubOwnedObjectStoreStartup(t)
	t.Setenv("OBJECT_STORE_CORS_ALLOWED_ORIGINS", "")
	t.Setenv("OBJECT_STORE_CORS_ORIGIN", "")

	var gotLabels map[string]string
	var gotCommand []string
	var gotRequest testcontainers.ContainerRequest
	ops.container = func(ctx context.Context, req testcontainers.GenericContainerRequest) (testcontainers.Container, error) {
		gotLabels = req.Labels
		gotCommand = append([]string(nil), req.Cmd...)
		gotRequest = req.ContainerRequest
		return fakeObjectStoreContainer{
			host: "127.0.0.1",
			port: network.MustParsePort("8333/tcp"),
		}, nil
	}
	ops.ready = func(context.Context, *s3test.Harness) error { return nil }

	labels := map[string]string{"cartulary.test": "suite"}
	owner, err := start(context.Background(), Options{Labels: labels}, ops)
	if err != nil {
		t.Fatalf("start labeled object store: %v", err)
	}
	t.Cleanup(func() {
		if err := owner.Close(context.Background()); err != nil {
			t.Error(err)
		}
	})
	if gotLabels["cartulary.test"] != "suite" {
		t.Fatalf("container labels not applied: %#v", gotLabels)
	}
	var peers []string
	for _, argument := range gotCommand {
		if strings.HasPrefix(argument, "-master.peers=") {
			peers = append(peers, argument)
		}
	}
	if !reflect.DeepEqual(peers, []string{"-master.peers=none"}) {
		t.Fatalf("disposable object store must declare exactly one standalone master: %v", gotCommand)
	}

	// The whole request, stated here apart from the contract it is taken
	// from: a change to either is a change to what a client observes.
	if gotRequest.Image != "docker.io/chrislusf/seaweedfs:4.48@sha256:4e61d15fd35994cb1e43e1e553dff106794841fd9a99ade2fc8c8bfce4d7872d" ||
		!reflect.DeepEqual(gotRequest.ExposedPorts, []string{"8333/tcp"}) {
		t.Fatalf("image and port = %q %q", gotRequest.Image, gotRequest.ExposedPorts)
	}
	if want := []string{
		"server", "-master.peers=none", "-dir=/data", "-s3", "-s3.port=8333",
		"-s3.allowedOrigins=https://browser-cors-disabled.invalid", "-s3.port.iceberg=0", "-webdav=false",
		"-s3.port.https=0", "-s3.cert.file=/etc/cartulary-s3-tls/server.pem", "-s3.key.file=/etc/cartulary-s3-tls/server.key",
	}; !reflect.DeepEqual(gotCommand, want) {
		t.Fatalf("command = %q, want %q", gotCommand, want)
	}
	if want := map[string]string{"AWS_ACCESS_KEY_ID": "cartulary-local", "AWS_SECRET_ACCESS_KEY": "cartulary-disposable-local-secret-32"}; !reflect.DeepEqual(gotRequest.Env, want) {
		t.Fatalf("environment = %q, want %q", gotRequest.Env, want)
	}
	if want := []string{"/bin/sh", "-ec", "chown seaweed:seaweed /etc/cartulary-s3-tls/server.pem /etc/cartulary-s3-tls/server.key; exec /entrypoint.sh \"$@\"", "--"}; !reflect.DeepEqual(gotRequest.Entrypoint, want) {
		t.Fatalf("entrypoint = %q, want %q", gotRequest.Entrypoint, want)
	}
	var mounted []string
	for _, file := range gotRequest.Files {
		mounted = append(mounted, filepath.Base(file.HostFilePath)+" -> "+file.ContainerFilePath)
	}
	if want := []string{"server.pem -> /etc/cartulary-s3-tls/server.pem", "server.key -> /etc/cartulary-s3-tls/server.key"}; !reflect.DeepEqual(mounted, want) {
		t.Fatalf("mounted identity = %q, want %q", mounted, want)
	}
	if timeout := gotRequest.WaitingFor; timeout == nil {
		t.Fatal("the request waits for no port mapping")
	}
}

func TestOwnedObjectStoreReadinessTimeoutIsTerminalForTheStartedLane(t *testing.T) {
	ops := stubOwnedObjectStoreStartup(t)

	starts := 0
	contacts := 0
	terminations := 0
	readinessChecks := 0
	var stops []time.Duration
	var events []testcontainersx.StartEvent
	ops.container = func(ctx context.Context, req testcontainers.GenericContainerRequest) (testcontainers.Container, error) {
		starts++
		return fakeObjectStoreContainer{
			host: "127.0.0.1",
			port: network.MustParsePort("8333/tcp"),
			terminate: func(context.Context) error {
				terminations++
				return nil
			},
			stopped: func(allowance time.Duration) { stops = append(stops, allowance) },
		}, nil
	}
	ops.contact = func(context.Context, *s3test.Harness) error {
		contacts++
		return nil
	}
	expiry := clientFailure(t, (&s3test.Harness{}).WaitReady(expiredContext(t)), "initial_lane", "deadline_expired")
	ops.ready = func(ctx context.Context, harness *s3test.Harness) error {
		readinessChecks++
		return expiry
	}

	_, err := start(context.Background(), Options{
		Observer: func(event testcontainersx.StartEvent) {
			events = append(events, event)
		},
	}, ops)
	if err == nil {
		t.Fatal("expected terminal readiness failure")
	}
	if starts != 1 || contacts != 1 {
		t.Fatalf("expected one container lane with one first contact, got %d/%d", starts, contacts)
	}
	if readinessChecks != 1 {
		t.Fatalf("expected one readiness controller, got %d", readinessChecks)
	}
	if terminations != 1 {
		t.Fatalf("expected terminal lane to be cleaned once, got %d", terminations)
	}
	if !reflect.DeepEqual(stops, []time.Duration{0}) {
		t.Fatalf("a lane that failed before publication waits for no graceful stop, got %v", stops)
	}
	if observedObjectStoreRetry(events) {
		t.Fatalf("readiness expiry must not schedule a replacement lane, got %#v", events)
	}
	// The lane's removal is reported beside the client's own evidence, which
	// stays as the client reported it.
	reported, _ := s3test.ReadinessDiagnosticFromError(expiry)
	diagnostic, ok := ReadinessDiagnosticFromError(err)
	if !ok || diagnostic.LaneCleanupOutcome != "completed" || diagnostic.Outcome != "deadline_expired" ||
		diagnostic.CleanupOutcome != reported.CleanupOutcome || diagnostic.StoreContact != reported.StoreContact {
		t.Fatalf("owned readiness cleanup diagnostic = %#v present=%t, client reported %#v", diagnostic, ok, reported)
	}
}

// A container whose endpoint accepts no connection within the bound has not
// started. It is abandoned and replaced once; the readiness window and its
// rule against replacement begin only at first contact.
func TestOwnedObjectStoreReplacesAContainerThatAcceptsNoConnection(t *testing.T) {
	noContact := func() error {
		return clientFailure(t, (&s3test.Harness{}).WaitFirstContact(expiredContext(t)), "first_contact", "deadline_expired")
	}
	const header = "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n"
	const listener = "   0: 00000000:208D 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 31234 1 0000000000000000 100 0 0 10 0\n"
	type observation struct {
		starts, contacts, readinessChecks, terminations, settlements int
		stops                                                        []time.Duration
		events                                                       []testcontainersx.StartEvent
	}
	startLane := func(t *testing.T, table string, terminateErr error, contact func(attempt int) error) (*Store, *observation, error) {
		t.Helper()
		ops := stubOwnedObjectStoreStartup(t)
		seen := &observation{}
		ops.container = func(context.Context, testcontainers.GenericContainerRequest) (testcontainers.Container, error) {
			seen.starts++
			return fakeObjectStoreContainer{
				host: "127.0.0.1",
				port: network.MustParsePort("8333/tcp"),
				exec: func(context.Context, []string) (int, io.Reader, error) { return 0, strings.NewReader(table), nil },
				terminate: func(context.Context) error {
					seen.terminations++
					return terminateErr
				},
				stopped: func(allowance time.Duration) { seen.stops = append(seen.stops, allowance) },
			}, nil
		}
		ops.contact = func(context.Context, *s3test.Harness) error {
			seen.contacts++
			return contact(seen.contacts)
		}
		ops.ready = func(context.Context, *s3test.Harness) error {
			seen.readinessChecks++
			return nil
		}
		owner, err := start(context.Background(), Options{
			Observer: func(event testcontainersx.StartEvent) { seen.events = append(seen.events, event) },
			Settled: func(*Store) error {
				seen.settlements++
				return nil
			},
		}, ops)
		return owner, seen, err
	}

	t.Run("replaced_once", func(t *testing.T) {
		owner, seen, err := startLane(t, header, nil, func(attempt int) error {
			if attempt == 1 {
				return noContact()
			}
			return nil
		})
		if err != nil {
			t.Fatalf("start after one container without contact: %v", err)
		}
		if seen.starts != 2 || seen.contacts != 2 || seen.readinessChecks != 1 {
			t.Fatalf("containers/contacts/readiness = %d/%d/%d, want 2/2/1", seen.starts, seen.contacts, seen.readinessChecks)
		}
		if seen.terminations != 1 || seen.settlements != 1 || !reflect.DeepEqual(seen.stops, []time.Duration{0}) {
			t.Fatalf("the abandoned container was not settled once without a graceful stop: terminations=%d settlements=%d stops=%v", seen.terminations, seen.settlements, seen.stops)
		}
		if !observedObjectStoreRetry(seen.events) {
			t.Fatalf("no contact did not use the declared startup retry: %#v", seen.events)
		}
		reported := ""
		for _, event := range seen.events {
			if event.Type == testcontainersx.StartEventAttemptEnd && event.Attempt == 1 {
				reported, _ = ReadinessDiagnosticText(event.Err)
			}
		}
		for _, required := range []string{"phase=first_contact", "outcome=deadline_expired", "contact=never", "listener=absent", "container=running", "lane_cleanup=completed"} {
			if !strings.Contains(reported, required) {
				t.Fatalf("the replacement's reason omitted %q: %q", required, reported)
			}
		}
		if err := owner.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(seen.stops, []time.Duration{0, 10 * time.Second}) {
			t.Fatalf("a published store keeps its graceful stop, got %v", seen.stops)
		}
	})

	t.Run("never_started", func(t *testing.T) {
		owner, seen, err := startLane(t, header+listener, nil, func(int) error { return noContact() })
		var failure *testcontainersx.StartFailure
		if owner != nil || !errors.As(err, &failure) || failure.AttemptsStarted != 2 || failure.MaxAttempts != 2 {
			t.Fatalf("two containers without contact must fail startup after 2/2 attempts: owner=%v err=%v", owner, err)
		}
		if seen.starts != 2 || seen.readinessChecks != 0 || seen.terminations != 2 || seen.settlements != 2 {
			t.Fatalf("containers/readiness/terminations/settlements = %d/%d/%d/%d, want 2/0/2/2", seen.starts, seen.readinessChecks, seen.terminations, seen.settlements)
		}
		diagnostic, present := ReadinessDiagnosticFromError(err)
		if !present || diagnostic.Phase != "first_contact" || diagnostic.Outcome != "deadline_expired" ||
			diagnostic.StoreContact != "never" || diagnostic.StoreListener != "present" ||
			diagnostic.CleanupOutcome != "not_needed" || diagnostic.LaneCleanupOutcome != "completed" {
			t.Fatalf("startup without contact lost its evidence: present=%t diagnostic=%#v", present, diagnostic)
		}
	})

	t.Run("terminal_failure_is_not_replaced", func(t *testing.T) {
		// A cause that reads like a Docker transport fault would be retried on
		// its own. The client's failure forbids it.
		for outcome, ctx := range map[string]context.Context{"capability_rejected": t.Context(), "cancelled": cancelledContext(t)} {
			terminal := clientFailure(t, (&s3test.Harness{}).WaitFirstContact(ctx), "first_contact", outcome)
			_, seen, err := startLane(t, header, nil, func(int) error {
				return errors.Join(terminal, errors.New("docker.sock connection refused"))
			})
			if err == nil || seen.starts != 1 || seen.readinessChecks != 0 || observedObjectStoreRetry(seen.events) {
				t.Fatalf("%s before contact replaced the container: starts=%d err=%v", outcome, seen.starts, err)
			}
		}
	})

	t.Run("unsettled_container_is_not_replaced", func(t *testing.T) {
		cleanupErr := errors.New("termination failed")
		partial, seen, err := startLane(t, header, cleanupErr, func(int) error { return noContact() })
		if partial == nil || !errors.Is(err, cleanupErr) || seen.starts != 1 {
			t.Fatalf("an unsettled container must end startup with its owner: partial=%v starts=%d err=%v", partial, seen.starts, err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(partial.tlsDirectory) })
		if diagnostic, present := ReadinessDiagnosticFromError(err); !present || diagnostic.LaneCleanupOutcome != "failed" || diagnostic.CleanupOutcome != "not_needed" {
			t.Fatalf("lane cleanup failure was not kept apart from probe cleanup: present=%t diagnostic=%#v", present, diagnostic)
		}
	})
}

// The listener fact is read from the kernel's socket table inside the
// container, so it needs no client in the image.
func TestOwnedStoreListenerReadsTheSocketTable(t *testing.T) {
	const header = "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n"
	const listener4 = "   0: 00000000:208D 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 31234 1 0000000000000000 100 0 0 10 0\n"
	const listener6 = "   0: 00000000000000000000000000000000:208d 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 31235 1 0000000000000000 100 0 0 10 0\n"
	const established = "   1: 0100007F:208D 0100007F:C3A2 01 00000000:00000000 00:00000000 00000000  1000        0 31236 1 0000000000000000 20 4 30 10 -1\n"
	const otherListener = "   2: 00000000:2328 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 31237 1 0000000000000000 100 0 0 10 0\n"
	for name, test := range map[string]struct{ table, want string }{
		"ipv4_listener":        {header + otherListener + listener4, "present"},
		"ipv6_listener":        {header + header + listener6, "present"},
		"other_port_only":      {header + otherListener, "absent"},
		"connection_only":      {header + established, "absent"},
		"empty_table":          {header, "absent"},
		"no_table":             {"", "unavailable"},
		"not_a_table":          {"cat: can't open '/proc/net/tcp': Permission denied\n", "unavailable"},
		"listener_without_row": {listener4, "unavailable"},
	} {
		if got := listenerInSocketTable(strings.NewReader(test.table), s3contract.ListenPort()); got != test.want {
			t.Errorf("%s: listener = %q, want %q", name, got, test.want)
		}
	}
	for name, container := range map[string]fakeObjectStoreContainer{
		"exec_failed": {exec: func(context.Context, []string) (int, io.Reader, error) { return 0, nil, errors.New("exec failed") }},
		"command_failed": {exec: func(context.Context, []string) (int, io.Reader, error) {
			return 126, strings.NewReader(header + listener4), nil
		}},
		"exec_unanswered": {},
	} {
		if got := storeListener(t.Context(), container); got != "unavailable" {
			t.Errorf("%s: listener = %q, want unavailable", name, got)
		}
	}
	// A container too stuck to run the command costs the bound, not the
	// failure path: the container library waits for output without a deadline.
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	stuck := fakeObjectStoreContainer{exec: func(context.Context, []string) (int, io.Reader, error) {
		<-release
		return 0, strings.NewReader(header + listener4), nil
	}}
	bounded, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if got := storeListener(bounded, stuck); got != "unavailable" {
		t.Errorf("stuck container: listener = %q, want unavailable", got)
	}
	read := fakeObjectStoreContainer{exec: func(_ context.Context, command []string) (int, io.Reader, error) {
		if len(command) != 3 || command[0] != "/bin/sh" || !strings.Contains(command[2], "/proc/net/tcp") {
			t.Errorf("the listener fact ran an unexpected command: %q", command)
		}
		return 0, strings.NewReader(header + listener4), nil
	}}
	if got := storeListener(t.Context(), read); got != "present" {
		t.Errorf("listener = %q, want present", got)
	}
}

func TestOwnedObjectStoreCleanupFailureRemainsSecondaryTypedEvidence(t *testing.T) {
	ops := stubOwnedObjectStoreStartup(t)

	const rawCleanupIdentity = "container b56c88f3a1b0 via unix:///var/run/docker.sock"
	cleanupErr := errors.New(rawCleanupIdentity)
	terminations := 0
	ops.container = func(context.Context, testcontainers.GenericContainerRequest) (testcontainers.Container, error) {
		return fakeObjectStoreContainer{
			host: "127.0.0.1",
			port: network.MustParsePort("8333/tcp"),
			terminate: func(context.Context) error {
				terminations++
				return cleanupErr
			},
		}, nil
	}
	expiry := clientFailure(t, (&s3test.Harness{}).WaitReady(expiredContext(t)), "initial_lane", "deadline_expired")
	ops.ready = func(context.Context, *s3test.Harness) error { return expiry }

	partial, err := start(context.Background(), Options{}, ops)
	if err == nil || partial == nil {
		t.Fatal("expected terminal readiness failure")
	}
	t.Cleanup(func() { _ = os.RemoveAll(partial.tlsDirectory) })
	for range 2 {
		if !errors.Is(partial.Close(t.Context()), cleanupErr) {
			t.Fatal("partial cleanup receipt lost")
		}
	}
	if terminations != 1 {
		t.Fatal("partial startup cleanup retried", terminations)
	}
	if !errors.Is(err, cleanupErr) {
		t.Fatalf("secondary cleanup error was not preserved internally: %v", err)
	}
	diagnostic, present := ReadinessDiagnosticFromError(err)
	if !present || diagnostic.Outcome != "deadline_expired" || diagnostic.LaneCleanupOutcome != "failed" || diagnostic.CleanupOutcome != "not_needed" {
		t.Fatalf("cleanup failure replaced or failed to update readiness evidence: present=%t diagnostic=%#v", present, diagnostic)
	}
	message, present := ReadinessDiagnosticText(err)
	if !present {
		t.Fatal("expected bounded readiness diagnostic text")
	}
	for _, forbidden := range []string{rawCleanupIdentity, "docker.sock", "b56c88f3a1b0"} {
		if strings.Contains(message, forbidden) {
			t.Fatalf("bounded readiness diagnostic retained %q: %q", forbidden, message)
		}
	}
	// The message is the client's own, followed by the lane's facts.
	reported, _ := s3test.ReadinessDiagnosticText(expiry)
	for _, required := range []string{"phase=initial_lane", "stage=list", "outcome=deadline_expired", "cleanup=not_needed"} {
		if !strings.Contains(reported, required) {
			t.Fatalf("the client's diagnostic omitted %q: %q", required, reported)
		}
	}
	if want := reported + " listener=unavailable container=running lane_cleanup=failed"; message != want {
		t.Fatalf("bounded readiness diagnostic = %q, want %q", message, want)
	}
}

func TestOwnedObjectStoreRetriesOnlyPreReadinessStartupAndUsesFreshReadinessContext(t *testing.T) {
	ops := stubOwnedObjectStoreStartup(t)

	starts := 0
	readinessChecks := 0
	var events []testcontainersx.StartEvent
	ops.container = func(ctx context.Context, req testcontainers.GenericContainerRequest) (testcontainers.Container, error) {
		starts++
		if starts == 1 {
			return nil, errors.New("docker.sock connection reset by peer")
		}
		return fakeObjectStoreContainer{
			host: "127.0.0.1",
			port: network.MustParsePort("8333/tcp"),
		}, nil
	}
	ops.ready = func(ctx context.Context, harness *s3test.Harness) error {
		readinessChecks++
		if _, hasDeadline := ctx.Deadline(); hasDeadline {
			t.Fatal("readiness reused the bounded startup-attempt context")
		}
		return nil
	}

	owner, err := start(context.Background(), Options{
		AttemptTimeout: time.Minute,
		Observer: func(event testcontainersx.StartEvent) {
			events = append(events, event)
		},
	}, ops)
	if err != nil {
		t.Fatalf("start object store after transient pre-readiness failure: %v", err)
	}
	t.Cleanup(func() {
		if err := owner.Close(context.Background()); err != nil {
			t.Error(err)
		}
	})
	if starts != 2 || readinessChecks != 1 {
		t.Fatalf("startup/readiness phase counts = %d/%d, want 2/1", starts, readinessChecks)
	}
	if !observedObjectStoreRetry(events) {
		t.Fatalf("pre-readiness Docker failure did not use declared retry: %#v", events)
	}
}

func TestOwnedObjectStoreDoesNotRetryAuthenticationReadinessFailure(t *testing.T) {
	ops := stubOwnedObjectStoreStartup(t)

	starts := 0
	terminations := 0
	ops.container = func(ctx context.Context, req testcontainers.GenericContainerRequest) (testcontainers.Container, error) {
		starts++
		return fakeObjectStoreContainer{
			host: "127.0.0.1",
			port: network.MustParsePort("8333/tcp"),
			terminate: func(context.Context) error {
				terminations++
				return nil
			},
		}, nil
	}
	rejection := clientFailure(t, (&s3test.Harness{}).WaitReady(t.Context()), "initial_lane", "capability_rejected")
	ops.ready = func(ctx context.Context, harness *s3test.Harness) error { return rejection }

	_, err := start(context.Background(), Options{}, ops)
	if err == nil {
		t.Fatal("expected authentication readiness failure")
	}
	if starts != 1 {
		t.Fatalf("expected no retry for auth failure, got %d starts", starts)
	}
	if terminations != 1 {
		t.Fatalf("expected failed auth attempt to terminate its container once, got %d", terminations)
	}

	diagnostic, ok := ReadinessDiagnosticFromError(err)
	if !ok || diagnostic.Outcome != "capability_rejected" || diagnostic.AttemptCount != 1 {
		t.Fatalf("unexpected capability readiness diagnostic: %#v present=%t", diagnostic, ok)
	}
}

func observedObjectStoreRetry(events []testcontainersx.StartEvent) bool {
	sawRetryableAttempt := false
	sawRetryScheduled := false
	for _, event := range events {
		if event.Type == testcontainersx.StartEventAttemptEnd && event.Attempt == 1 && event.Retryable && event.Status == "fail" {
			sawRetryableAttempt = true
		}
		if event.Type == testcontainersx.StartEventRetryScheduled && event.Attempt == 1 {
			sawRetryScheduled = true
		}
	}
	return sawRetryableAttempt && sawRetryScheduled
}

func stubOwnedObjectStoreStartup(t testing.TB) startupOperations {
	t.Helper()
	t.Setenv(suiteservices.HarnessServiceDependenciesEnv, "object_store")
	ops := defaultStartupOperations()
	// No test of this file starts a container: each supplies its own.
	ops.container = func(context.Context, testcontainers.GenericContainerRequest) (testcontainers.Container, error) {
		t.Fatal("the test did not supply a container")
		return nil, nil
	}
	ops.preflight = func(context.Context) (string, error) { return "unix:///var/run/docker.sock", nil }
	ops.sleep = func(context.Context, time.Duration) error { return nil }
	ops.contact = func(context.Context, *s3test.Harness) error { return nil }
	return ops
}

type fakeObjectStoreContainer struct {
	testcontainers.Container
	host      string
	port      network.Port
	state     *dockercontainer.State
	stateErr  error
	terminate func(context.Context) error
	stopped   func(time.Duration)
	start     func(context.Context) error
	exec      func(context.Context, []string) (int, io.Reader, error)
}

func (c fakeObjectStoreContainer) Exec(ctx context.Context, command []string, _ ...tcexec.ProcessOption) (int, io.Reader, error) {
	if c.exec == nil {
		return 0, nil, errors.New("exec is not available")
	}
	return c.exec(ctx, command)
}

func (c fakeObjectStoreContainer) Start(ctx context.Context) error {
	if c.start != nil {
		return c.start(ctx)
	}
	return nil
}

func (c fakeObjectStoreContainer) Host(context.Context) (string, error) {
	return c.host, nil
}

func (c fakeObjectStoreContainer) MappedPort(context.Context, string) (network.Port, error) {
	return c.port, nil
}

func (c fakeObjectStoreContainer) State(context.Context) (*dockercontainer.State, error) {
	if c.stateErr != nil {
		return nil, c.stateErr
	}
	if c.state != nil {
		return c.state, nil
	}
	return &dockercontainer.State{Status: dockercontainer.StateRunning, Running: true}, nil
}

func (c fakeObjectStoreContainer) Terminate(ctx context.Context, opts ...testcontainers.TerminateOption) error {
	if c.stopped != nil {
		c.stopped(*testcontainers.NewTerminateOptions(ctx, opts...).StopTimeout())
	}
	if c.terminate == nil {
		return nil
	}
	return c.terminate(ctx)
}

func checkOwnedStoreSettlement(t *testing.T) {
	for _, stage := range []string{"before", "publication", "cancelled_acquisition", "success"} {
		t.Run(stage, func(t *testing.T) {
			ops := stubOwnedObjectStoreStartup(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			cause := errors.New("publication failure")
			var order []string
			var owner *Store
			ops.container = func(_ context.Context, req testcontainers.GenericContainerRequest) (testcontainers.Container, error) {
				order = append(order, "acquire")
				if req.Started {
					t.Fatal("physical identity must be published before start")
				}
				for _, file := range req.Files {
					if file.FileMode != 0o600 {
						t.Fatal("private identity permissions", file.FileMode)
					}
				}
				if stage == "cancelled_acquisition" {
					cancel()
				}
				return fakeObjectStoreContainer{host: "127.0.0.1", port: network.MustParsePort("8333/tcp"),
					start:     func(context.Context) error { order = append(order, "start"); return nil },
					terminate: func(context.Context) error { order = append(order, "terminate"); return nil },
				}, nil
			}
			ops.contact = func(_ context.Context, h *s3test.Harness) error {
				if h.Endpoint != "127.0.0.1:8333" || !h.Secure || h.RootCertificatePath() == "" {
					t.Fatal("first contact lacks verified mapped endpoint")
				}
				order = append(order, "contact")
				return nil
			}
			ops.ready = func(_ context.Context, h *s3test.Harness) error {
				if h.Endpoint != "127.0.0.1:8333" || !h.Secure || h.RootCertificatePath() == "" {
					t.Fatal("readiness lacks verified mapped endpoint")
				}
				order = append(order, "ready")
				return nil
			}
			result, err := start(ctx, Options{
				BeforeAcquire: func(o *Store) error {
					owner = o
					order = append(order, "before")
					if stage == "before" {
						return cause
					}
					return nil
				},
				Acquired: func(o *Store) error {
					order = append(order, "publish")
					if o.Container == nil {
						t.Fatal("missing partial owner")
					}
					if stage == "publication" {
						return cause
					}
					return nil
				},
				Settled: func(*Store) error { order = append(order, "settle"); return nil },
			}, ops)
			if stage == "success" {
				if err != nil || result == nil {
					t.Fatal("owned start", err)
				}
				if err := result.Client.Close(t.Context()); err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(result.tlsDirectory); err != nil {
					t.Fatal("borrower close altered owner", err)
				}
				if !reflect.DeepEqual(order, []string{"before", "acquire", "publish", "start", "contact", "ready"}) {
					t.Fatal("borrower terminated owner or startup order changed", order)
				}
				for range 2 {
					if err := result.Close(t.Context()); err != nil {
						t.Fatal(err)
					}
				}
				if !reflect.DeepEqual(order, []string{"before", "acquire", "publish", "start", "contact", "ready", "terminate"}) {
					t.Fatal("physical close repeated", order)
				}
			} else {
				if err == nil || result != nil {
					t.Fatal("failed acquisition published owner", result, err)
				}
				expected := []string{"before"}
				if stage != "before" {
					expected = append(expected, "acquire", "publish", "terminate", "settle")
				}
				if !reflect.DeepEqual(order, expected) {
					t.Fatal("partial ownership ordering", order, expected)
				}
				if stage == "cancelled_acquisition" && !errors.Is(err, context.Canceled) {
					t.Fatal("lost caller cancellation", err)
				}
				if stage != "cancelled_acquisition" && !errors.Is(err, cause) {
					t.Fatal("lost publication cause", err)
				}
			}
			if owner == nil {
				t.Fatal("missing owner intent")
			}
			if _, err := os.Stat(owner.tlsDirectory); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("settled TLS identity remains", err)
			}
		})
	}
}
