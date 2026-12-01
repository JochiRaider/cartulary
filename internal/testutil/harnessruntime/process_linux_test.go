//go:build linux

package harnessruntime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/harnessadmission"
	"github.com/JochiRaider/cartulary/internal/testutil/harnesslocal"
	"github.com/JochiRaider/cartulary/internal/testutil/harnesssession"
	"golang.org/x/sys/unix"
)

// startRuntimeProcessFixture owns cancellation and joining independently of whether
// the caller consumes the result or fails during readiness assertions.
func startRuntimeProcessFixture(t *testing.T, runner *processRunner, request executionRequest) (context.CancelFunc, <-chan unitResult) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan unitResult, 1)
	settled := make(chan struct{})
	t.Cleanup(func() {
		cancel()
		select {
		case <-settled:
		case <-time.After(5 * time.Second):
			t.Error("process fixture did not settle after cancellation")
		}
	})
	go func() {
		defer close(settled)
		result <- runner.Execute(ctx, request)
	}()
	return cancel, result
}

func TestRuntimeProcessLifecycle(t *testing.T) {
	if mode := os.Getenv("CARTULARY_NESTED_TEST_HELPER"); mode != "" {
		ctx, finish, err := joinNested(context.Background(), os.Getenv(nestedContextKey))
		if err != nil {
			os.Exit(21)
		}
		defer finish(mode != "unresolved")
		if err := os.WriteFile("ready", []byte("ready"), 0600); err != nil {
			os.Exit(22)
		}
		<-ctx.Done()
		if mode == "stalled" {
			time.Sleep(time.Minute)
			return
		}
		if mode == "abrupt" {
			os.Exit(23)
		}
		// A finalizer longer than ordinary grace must survive parent cancellation.
		time.Sleep(200 * time.Millisecond)
		if err := os.WriteFile("settled", []byte("settled"), 0600); err != nil {
			os.Exit(24)
		}
		return
	}
	t.Run("nested lifecycle settles before wrapper termination", func(t *testing.T) {
		for _, mode := range []string{"normal", "watchdog", "unresolved", "abrupt", "stalled"} {
			t.Run(mode, func(t *testing.T) {
				binary, err := os.Executable()
				if err != nil {
					t.Fatal(err)
				}
				root := t.TempDir()
				p := processRunner{Root: root, Environment: map[string]string{"PATH": "/usr/bin:/bin", "CARTULARY_NESTED_TEST_HELPER": mode}, KillGrace: 20 * time.Millisecond, NestedSettlement: time.Second}
				u := engineUnit("test:nested", 1)
				u.TimeoutMS = 10000
				if mode == "watchdog" {
					u.TimeoutMS = 1000
				}
				u.Command = command{Executable: binary, Args: []string{"-test.run=^TestRuntimeProcessLifecycle$"}, Environment: map[string]string{}}
				cancel, result := startRuntimeProcessFixture(t, &p, executionRequest{Unit: u})
				deadline := time.After(5 * time.Second)
				for {
					if _, err := os.Stat(filepath.Join(root, "ready")); err == nil {
						break
					}
					select {
					case r := <-result:
						t.Fatalf("child failed before registration: %+v stderr=%s", r, r.Stderr)
					case <-deadline:
						t.Fatal("child registration stalled")
					case <-time.After(10 * time.Millisecond):
					}
				}
				if mode != "watchdog" {
					cancel()
				}
				select {
				case r := <-result:
					wantStatus, wantReason := "cancelled", "cancelled_or_interrupted"
					if mode == "watchdog" {
						wantStatus, wantReason = "failed", "timeout_failure"
					}
					if r.Status != wantStatus || r.Failure.Reason != wantReason {
						t.Fatalf("primary lost: %+v", r)
					}
					if mode == "normal" || mode == "watchdog" {
						if _, err := os.Stat(filepath.Join(root, "settled")); err != nil || len(r.Cleanup) != 0 {
							t.Fatalf("finalizer interrupted: %+v, %v", r, err)
						}
					} else if len(r.Cleanup) == 0 {
						t.Fatal("unacknowledged child settlement passed")
					}
				case <-time.After(5 * time.Second):
					t.Fatal("nested cancellation exceeded bound")
				}
			})
		}
	})
	t.Run("a JavaScript row runner takes its rows from the plan", func(t *testing.T) {
		root := t.TempDir()
		// The stand-in Node binary records its arguments and standard input.
		node := filepath.Join(root, "node")
		if err := os.WriteFile(node, []byte("#!/bin/sh\nprintf '%s' \"$*\" > \"$FAKE_ARGUMENTS\"\ncat > \"$FAKE_INPUT\"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		p := processRunner{Root: root, Environment: map[string]string{"PATH": "/usr/bin:/bin", "NODE_BIN": node}, KillGrace: 50 * time.Millisecond}
		run := func(t *testing.T, rows ...rowBinding) (arguments, input string) {
			t.Helper()
			scratch := t.TempDir()
			u := engineUnit("vitest:unit", 1)
			u.Rows = rows
			u.Command = command{Executable: "node", Args: []string{"tools/runner-cli.mjs"},
				Environment: map[string]string{"FAKE_ARGUMENTS": filepath.Join(scratch, "arguments"), "FAKE_INPUT": filepath.Join(scratch, "input")}}
			if r := p.Execute(context.Background(), executionRequest{Unit: u}); r.Status != "passed" {
				t.Fatalf("result %+v stderr=%s", r, r.Stderr)
			}
			recorded, err := os.ReadFile(filepath.Join(scratch, "arguments"))
			if err != nil {
				t.Fatal(err)
			}
			received, err := os.ReadFile(filepath.Join(scratch, "input"))
			if err != nil {
				t.Fatal(err)
			}
			return string(recorded), string(received)
		}
		// The unit's bindings are the runner's standard input, as the plan
		// states them; its command names no row.
		arguments, input := run(t,
			rowBinding{ID: "web.fixture.unit.a", Runner: "vitest", Selectors: []string{"scope one", "scope two"}, ProjectID: "browser-unit", File: "apps/web/src/a.test.ts"},
			rowBinding{ID: "web.fixture.unit.b", Runner: "vitest", Selectors: []string{"scope three"}, ProjectID: "browser-unit", File: "apps/web/src/b.test.ts"})
		want := `{"rows":[{"row_id":"web.fixture.unit.a","runner":"vitest","selectors":["scope one","scope two"],"project_id":"browser-unit","file":"apps/web/src/a.test.ts"},` +
			`{"row_id":"web.fixture.unit.b","runner":"vitest","selectors":["scope three"],"project_id":"browser-unit","file":"apps/web/src/b.test.ts"}]}`
		if arguments != "tools/runner-cli.mjs" || input != want {
			t.Fatalf("arguments %q\ninput %s\nwant  %s", arguments, input, want)
		}
		if _, input := run(t, rowBinding{ID: "harness.fixture.static.a", Runner: "shell", Selectors: []string{"harness.fixture_check"}}); input != `{"rows":[{"row_id":"harness.fixture.static.a","runner":"shell","selectors":["harness.fixture_check"]}]}` {
			t.Fatalf("shell input %s", input)
		}
		// A browser group takes its Playwright bindings the same way
		// (TH-HARNESS-REQ-807); a binding without a selection and a unit
		// without rows are handed nothing.
		if _, input := run(t, rowBinding{ID: "web.fixture.e2e.a", Runner: "playwright", Selectors: []string{"suite › case"}, ProjectID: "chromium", File: "apps/web/e2e/a.spec.ts", ScenarioIDs: []string{"scenario-a"}}); input != `{"rows":[{"row_id":"web.fixture.e2e.a","runner":"playwright","selectors":["suite › case"],"project_id":"chromium","file":"apps/web/e2e/a.spec.ts","scenario_ids":["scenario-a"]}]}` {
			t.Fatalf("a browser group received %q", input)
		}
		if _, input := run(t, rowBinding{ID: "web.fixture.e2e.a", Runner: "playwright"}); input != "" {
			t.Fatalf("a binding without a selection received %q", input)
		}
		if _, input := run(t); input != "" {
			t.Fatalf("a unit without rows received %q", input)
		}
	})
	t.Run("nested registration ownership fencing and multiple graphs", func(t *testing.T) {
		s, err := newNestedScope()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := s.close(); err != nil {
				t.Errorf("close nested fixture scope: %v", err)
			}
		})
		proof, err := harnesssession.CaptureProcess(os.Getpid())
		if err != nil {
			t.Fatal(err)
		}
		s.bind(proof)
		first, finishFirst, err := joinNested(context.Background(), s.environment())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { finishFirst(false) })
		second, finishSecond, err := joinNested(context.Background(), s.environment())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { finishSecond(false) })
		drained := s.cancel()
		for _, child := range []context.Context{first, second} {
			select {
			case <-child.Done():
			case <-time.After(time.Second):
				t.Fatal("cancellation not delivered")
			}
		}
		if _, finish, err := joinNested(context.Background(), s.environment()); err == nil {
			finish(true)
			t.Fatal("late registration admitted")
		}
		finishFirst(true)
		select {
		case <-drained:
			t.Fatal("settled before all children returned")
		default:
		}
		finishSecond(true)
		select {
		case <-drained:
		case <-time.After(time.Second):
			t.Fatal("settlement not acknowledged")
		}
		if err := s.close(); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("nested foreign identity and malformed authority fail closed", func(t *testing.T) {
		for _, mode := range []string{"foreign_launch", "foreign_owner", "duplicate", "unknown"} {
			t.Run(mode, func(t *testing.T) {
				s, err := newNestedScope()
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if err := s.close(); err != nil {
						t.Errorf("close nested fixture scope: %v", err)
					}
				})
				proof, _ := harnesssession.CaptureProcess(os.Getpid())
				if mode == "foreign_launch" {
					proof.Start = "0"
				}
				s.bind(proof)
				binding := s.context
				if mode == "foreign_owner" {
					binding.Owner.Start = "0"
				}
				data, _ := json.Marshal(binding)
				value := string(data)
				version := fmt.Sprintf(`"version":%d`, nestedContextVersion)
				if (mode == "duplicate" || mode == "unknown") && !strings.Contains(value, version) {
					t.Fatalf("the context %s does not carry %s", value, version)
				}
				if mode == "duplicate" {
					value = strings.Replace(value, version, version+","+version, 1)
				}
				if mode == "unknown" {
					value = strings.Replace(value, version, version+`,"unknown":1`, 1)
				}
				if _, finish, err := joinNested(context.Background(), value); err == nil {
					finish(true)
					t.Fatal("invalid registration admitted")
				}
			})
		}
		// A graph of another build names another handshake and fails closed.
		t.Run("another version", func(t *testing.T) {
			s, err := newNestedScope()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := s.close(); err != nil {
					t.Errorf("close nested fixture scope: %v", err)
				}
			})
			proof, _ := harnesssession.CaptureProcess(os.Getpid())
			s.bind(proof)
			binding := s.context
			binding.Version--
			data, _ := json.Marshal(binding)
			if _, finish, err := joinNested(context.Background(), string(data)); err == nil {
				finish(true)
				t.Fatal("a context of another version was admitted")
			}
		})
	})
	t.Run("a nested graph is registered only once it has said hello", func(t *testing.T) {
		scope := func(t *testing.T) *nestedScope {
			t.Helper()
			s, err := newNestedScope()
			if err != nil {
				t.Fatal(err)
			}
			proof, err := harnesssession.CaptureProcess(os.Getpid())
			if err != nil {
				t.Fatal(err)
			}
			s.bind(proof)
			return s
		}
		dial := func(t *testing.T, s *nestedScope) *net.UnixConn {
			t.Helper()
			connection, err := net.Dial("unix", s.context.Endpoint)
			if err != nil {
				t.Fatal(err)
			}
			return connection.(*net.UnixConn)
		}
		// registered waits until the scope holds exactly n registered graphs
		// and none that is still shaking hands.
		registered := func(t *testing.T, s *nestedScope, n int) {
			t.Helper()
			deadline := time.Now().Add(5 * time.Second)
			for {
				s.mu.Lock()
				peers, pending := len(s.peers), len(s.pending)
				s.mu.Unlock()
				if peers == n && pending == 0 {
					return
				}
				if time.Now().After(deadline) {
					t.Fatalf("the scope holds %d registered and %d pending graphs, want %d and 0", peers, pending, n)
				}
				time.Sleep(time.Millisecond)
			}
		}

		t.Run("a peer that leaves without a hello registers nothing and leaves no error", func(t *testing.T) {
			s := scope(t)
			for range 16 {
				dial(t, s).Close()
			}
			registered(t, s, 0)
			// The scope is drained as soon as it is cancelled: nothing is
			// registered, whatever connected and left.
			select {
			case <-s.cancel():
			case <-time.After(time.Second):
				t.Fatal("a scope with no registered graph is not drained")
			}
			if err := s.close(); err != nil {
				t.Fatalf("close = %v", err)
			}
		})

		t.Run("a peer that says something else registers nothing", func(t *testing.T) {
			s := scope(t)
			c := dial(t, s)
			defer c.Close()
			if _, err := c.Write([]byte{nestedSettled}); err != nil {
				t.Fatal(err)
			}
			registered(t, s, 0)
			if err := s.close(); err != nil {
				t.Fatalf("close = %v", err)
			}
		})

		t.Run("a silent peer does not hold up another's registration", func(t *testing.T) {
			s := scope(t)
			silent := dial(t, s)
			defer silent.Close()
			started := time.Now()
			_, finish, err := joinNested(context.Background(), s.environment())
			if err != nil {
				t.Fatal(err)
			}
			if elapsed := time.Since(started); elapsed > nestedHandshakeBudget/2 {
				t.Fatalf("registration beside a silent peer took %v", elapsed)
			}
			finish(true)
			silent.Close()
			registered(t, s, 0)
			if err := s.close(); err != nil {
				t.Fatalf("close = %v", err)
			}
		})

		t.Run("a registered graph that leaves without settling fails the scope", func(t *testing.T) {
			s := scope(t)
			c := dial(t, s)
			var answer [1]byte
			if _, err := c.Write([]byte{nestedHello}); err != nil {
				t.Fatal(err)
			}
			if _, err := io.ReadFull(c, answer[:]); err != nil || answer[0] != nestedRegistered {
				t.Fatalf("answer = %v, %v", answer, err)
			}
			registered(t, s, 1)
			c.Close()
			registered(t, s, 0)
			if err := s.close(); err == nil {
				t.Fatal("a registered graph died and the scope closed clean")
			}
		})

		t.Run("a registered graph that reports itself unsettled fails the scope", func(t *testing.T) {
			s := scope(t)
			_, finish, err := joinNested(context.Background(), s.environment())
			if err != nil {
				t.Fatal(err)
			}
			finish(false)
			registered(t, s, 0)
			if err := s.close(); err == nil {
				t.Fatal("an unsettled graph and the scope closed clean")
			}
		})

		t.Run("a hello after cancellation is answered with cancellation and registers nothing", func(t *testing.T) {
			s := scope(t)
			// The peer is authenticated and pending when the scope is
			// cancelled; registration does not cross cancellation.
			c := dial(t, s)
			defer c.Close()
			drained := s.cancel()
			select {
			case <-drained:
			case <-time.After(time.Second):
				t.Fatal("a pending peer kept the scope from draining")
			}
			var answer [1]byte
			if _, err := c.Write([]byte{nestedHello}); err != nil {
				t.Fatal(err)
			}
			if _, err := io.ReadFull(c, answer[:]); err != nil || answer[0] != nestedCancelled {
				t.Fatalf("answer = %v, %v", answer, err)
			}
			registered(t, s, 0)
			if err := s.close(); err != nil {
				t.Fatalf("close = %v", err)
			}
		})
	})
	p := processRunner{Root: t.TempDir(), Environment: map[string]string{"PATH": "/usr/bin:/bin"}, KillGrace: 50 * time.Millisecond}
	t.Run("host binding failure retains stage and successful child exit", func(t *testing.T) {
		u := engineUnit("test:process", 1)
		u.Command = command{Executable: "/bin/sh", Args: []string{"-c", "printf child-output >&2; exit 0"}, Environment: map[string]string{}}
		host := &hostLease{Token: "private-token", Bind: func(pid int) error {
			for {
				var info unix.Siginfo
				err := unix.Waitid(unix.P_PID, pid, &info, unix.WEXITED|unix.WNOWAIT, nil)
				if err == unix.EINTR {
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				return errors.Join(errors.New("private-path-and-token"), harnessadmission.ErrConflict)
			}
		}}
		r := p.Execute(context.Background(), executionRequest{Unit: u, Host: host})
		if r.Status != "failed" || r.Failure == nil || r.Failure.Class != "infra" || r.Failure.Reason != "resource_conflict" || r.ExitCode != 0 || len(r.Cleanup) != 0 {
			t.Fatalf("failure or settlement changed: %+v", r)
		}
		if string(r.Stderr) != "child-output\n[RUNTIME-EXECUTION] stage=host_bind cause=admission_conflict\n" {
			t.Fatalf("missing or unsafe diagnostic: %q", r.Stderr)
		}
	})
	t.Run("execution diagnostics retain closed values only", func(t *testing.T) {
		for _, c := range []struct {
			err   error
			cause string
		}{
			{context.Canceled, "cancelled"}, {context.DeadlineExceeded, "deadline_exceeded"},
			{os.ErrPermission, "permission_denied"}, {os.ErrNotExist, "identity_unavailable"},
			{unix.EBADF, "descriptor_closed"}, {errors.New("private-path-and-token"), "unknown"},
		} {
			want := "[RUNTIME-EXECUTION] stage=workspace_inherit cause=" + c.cause + "\n"
			if got := string(executionDiagnostic("workspace_inherit", c.err)); got != want {
				t.Fatalf("diagnostic: %q", got)
			}
		}
		if got := string(executionDiagnostic("private-stage", errors.New("private-error"))); got != "[RUNTIME-EXECUTION] stage=unknown cause=unknown\n" {
			t.Fatalf("unsafe diagnostic: %q", got)
		}
	})
	for _, c := range []struct {
		name, script, status, reason string
		timeout                      int64
	}{{"pass", "printf done", "passed", "", 1000}, {"assertion", "exit 10", "failed", "test_assertion_failure", 1000}, {"cleanup", "exit 12", "failed", "cleanup_error", 1000}, {"marker", "printf 'failure_class=infra failure_reason=resource_conflict'; exit 2", "failed", "resource_conflict", 1000}, {"deadline", "trap '' TERM; sleep 30", "failed", "timeout_failure", 20}} {
		t.Run(c.name, func(t *testing.T) {
			u := engineUnit("test:process", 1)
			u.Command = command{Executable: "/bin/sh", Args: []string{"-c", c.script}, Environment: map[string]string{}}
			u.TimeoutMS = c.timeout
			start := time.Now()
			r := p.Execute(context.Background(), executionRequest{Unit: u})
			if r.Status != c.status || c.reason != "" && (r.Failure == nil || r.Failure.Reason != c.reason) {
				t.Fatalf("%+v", r)
			}
			if time.Since(start) > time.Second {
				t.Fatal("process group did not drain within fixture bound")
			}
		})
	}
	t.Run("spawn_failure", func(t *testing.T) {
		u := engineUnit("test:process", 1)
		u.Command.Executable = "/does/not/exist"
		r := p.Execute(context.Background(), executionRequest{Unit: u})
		if r.Failure.Reason != "service_start_error" {
			t.Fatal(r)
		}
	})
	t.Run("lingering_group", func(t *testing.T) {
		u := engineUnit("test:process", 1)
		u.Command = command{Executable: "/bin/sh", Args: []string{"-c", "sleep 30 & printf '%s' $!"}, Environment: map[string]string{}}
		r := p.Execute(context.Background(), executionRequest{Unit: u})
		if r.Status != "passed" {
			t.Fatal(r)
		}
		pid, err := strconv.Atoi(string(r.Stdout))
		if err != nil {
			t.Fatal(err)
		}
		if proof, err := harnessadmission.Identity(pid); err == nil {
			if alive, err := harnessadmission.Alive(proof); err != nil || alive {
				t.Fatalf("lingering child %d alive=%v error=%v", pid, alive, err)
			}
		}
	})
	t.Run("cancel_before_spawn", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		u := engineUnit("test:process", 1)
		r := p.Execute(ctx, executionRequest{Unit: u})
		if r.Status != "cancelled" {
			t.Fatal(r)
		}
	})
	t.Run("bounded_tail", func(t *testing.T) {
		tail := boundedTail{limit: 8}
		tail.Write([]byte("012345"))
		tail.Write([]byte("6789"))
		if string(tail.bytes) != "23456789" {
			t.Fatal(string(tail.bytes))
		}
		tail.Write([]byte("abcdefghijkl"))
		if string(tail.bytes) != "efghijkl" {
			t.Fatal(string(tail.bytes))
		}
	})
}
func TestRuntimePrivateFailureScope(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	directory, err := harnesslocal.OpenDirectory(root, true)
	if err != nil {
		t.Fatal(err)
	}
	defer directory.Close()
	u := engineUnit("test:scope", 1)
	u.Command.Environment["CARTULARY_TEST_TARGET"] = "test-slice"
	commands := map[string]string{"test-slice": "cartulary.harness.command.test_slice.v1"}
	environment := map[string]string{"CARTULARY_TEST_RUN_ID": "fixture"}
	for _, kind := range []string{"valid", "foreign", "duplicate", "incomplete", "conflict", "inconsistent", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			identity, err := freshLaunch(u, environment, commands)
			if err != nil {
				t.Fatal(err)
			}
			scope, err := createFailureScope(directory, identity)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := scope.Close(); err != nil {
					t.Error(err)
				}
			}()
			s := scope.(*privateFailureScope)
			if s.Read() != nil {
				t.Fatal("empty channel failed")
			}
			record := map[string]any{}
			for k, v := range s.expected {
				record[k] = v
			}
			record["failure_class"] = "infra"
			record["failure_reason"] = "resource_conflict"
			if kind == "foreign" {
				record["run_id"] = "other"
			}
			if kind == "inconsistent" {
				record["failure_class"] = "product"
			}
			data, _ := json.Marshal(record)
			if kind == "duplicate" {
				data = []byte(strings.Replace(string(data), `"failure_class":"infra"`, `"failure_class":"infra","failure_class":"infra"`, 1))
			}
			file := filepath.Join(root, "detail", s.name, "failure.json")
			switch kind {
			case "incomplete":
				err = os.Mkdir(filepath.Join(root, "detail", s.name, "writer"), 0700)
			case "symlink":
				err = os.Symlink("/dev/null", file)
			default:
				err = harnesslocal.PublishNew(file, data)
			}
			if err != nil {
				t.Fatal(err)
			}
			if kind == "conflict" {
				if err := os.WriteFile(filepath.Join(root, "detail", s.name, "conflict"), nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			f := s.Read()
			if f == nil {
				t.Fatal("missing failure")
			}
			expected := "scheduler_accounting_error"
			if kind == "valid" {
				expected = "resource_conflict"
			}
			if f.Reason != expected {
				t.Fatal(f)
			}
		})
	}
	first, _ := freshLaunch(u, environment, commands)
	bytes, _ := json.Marshal(first)
	environment[launchContextKey] = string(bytes)
	second, _ := freshLaunch(u, environment, commands)
	if first["invocation_id"] == second["invocation_id"] || second["parent_invocation_id"] != first["invocation_id"] {
		t.Fatal("launch identity reused")
	}
	environment["CARTULARY_TEST_RUN_ID"] = "other"
	third, _ := freshLaunch(u, environment, commands)
	if third["parent_invocation_id"] != nil {
		t.Fatal("foreign launch inherited")
	}
}
func TestRuntimeHostAdmission(t *testing.T) {
	root := filepath.Join(t.TempDir(), "host")
	capacities := map[string]int64{"cpu": 1, "process": 2, "io": 1, "memory_mb": 100, "browser_stack": 1}
	admit := nativeAdmission(capacities, nil, root, nil)
	u := engineUnit("a", 1)
	release := func(lease *hostLease) {
		if lease == nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := lease.Release(ctx); err != nil {
			t.Errorf("release fixture host lease: %v", err)
		}
	}
	own := func(lease *hostLease) {
		t.Cleanup(func() { release(lease) })
	}
	lease, err := admit(context.Background(), u)
	own(lease)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	unexpected, err := admit(ctx, u)
	own(unexpected)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("host wait lost cancellation or overbooked", err)
	}
	short := u
	short.TimeoutMS = 30
	queued, done := context.WithTimeout(t.Context(), 2*time.Second)
	defer done()
	type outcome struct {
		lease *hostLease
		err   error
	}
	var acquired outcome
	settled := make(chan struct{})
	t.Cleanup(func() {
		done()
		select {
		case <-settled:
			release(acquired.lease)
		case <-time.After(5 * time.Second):
			t.Error("queued fixture admission did not settle")
		}
	})
	go func() {
		defer close(settled)
		acquired.lease, acquired.err = admit(queued, short)
	}()
	select {
	case <-settled:
		t.Fatalf("capacity waiting consumed the execution watchdog: %v", acquired.err)
	case <-time.After(3 * time.Duration(short.TimeoutMS) * time.Millisecond):
	}
	if err := lease.Release(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-settled:
	case <-queued.Done():
		t.Fatal("queued fixture admission did not complete", queued.Err())
	}
	if acquired.err != nil || acquired.lease == nil {
		t.Fatal("healthy queued work did not acquire released capacity", acquired.err)
	}
	if err := acquired.lease.Release(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := lease.Release(context.Background()); err != nil {
		t.Fatal(err)
	}
	lease, err = admit(context.Background(), u)
	own(lease)
	if err != nil {
		t.Fatal("cancelled request retained capacity", err)
	}
	// A nested compiler receives the admitted unit budget even if ambient,
	// fixture and command inputs all try to supply the whole-host budget.
	p := processRunner{Root: t.TempDir(), Environment: map[string]string{"PATH": "/usr/bin:/bin", "CARTULARY_UNIT_CPU_TOKENS": "19"}}
	u.Command = command{Executable: "/bin/sh", Args: []string{"-c", `printf '%s:%s' "$CARTULARY_HOST_ADMISSION_LEASE" "$CARTULARY_UNIT_CPU_TOKENS"`}, Environment: map[string]string{"CARTULARY_HOST_ADMISSION_LEASE": "command-override", "CARTULARY_UNIT_CPU_TOKENS": "37"}}
	r := p.Execute(context.Background(), executionRequest{Unit: u, Host: lease, Environment: map[string]string{"CARTULARY_HOST_ADMISSION_LEASE": "fixture-override", "CARTULARY_UNIT_CPU_TOKENS": "23"}})
	if r.Status != "passed" || string(r.Stdout) != lease.Token+":1" {
		t.Fatal("admitted unit lease and CPU budget were not authoritative")
	}
	if err := lease.Release(context.Background()); err != nil {
		t.Fatal(err)
	}
}
