package harnessruntime

import (
	"context"
	"fmt"
	"maps"
	"sync"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/harnesssession"
	"github.com/JochiRaider/cartulary/internal/testutil/runcontext"
)

func (e *graphEngine) send(m engineMessage) error {
	m.At = e.ports.Now()
	m.Ack = make(chan error, 1)
	e.mailbox <- m
	return <-m.Ack
}
func (e *graphEngine) workerPhase(u unit, name string, operation func() error) error {
	id := fmt.Sprintf("phase:%d", e.phaseSequence.Add(1))
	err := e.send(engineMessage{ID: u.ID, Event: "phase_started", Extra: map[string]any{"interval_id": id, "phase": name}})
	// Lifecycle cleanup must still execute after a required publication failed.
	operationError := operation()
	outcome := "completed"
	if operationError != nil {
		outcome = "failed"
		if e.ctx.Err() != nil {
			outcome = "cancelled"
		}
	}
	publicationError := e.send(engineMessage{ID: u.ID, Event: "phase_finished", Extra: map[string]any{"interval_id": id, "phase": name, "phase_outcome": outcome}})
	if operationError != nil {
		return operationError
	}
	if err != nil {
		return err
	}
	return publicationError
}
func (e *graphEngine) work(u unit, c cacheResult, granted *hostLease) {
	admittedAt := e.ports.Now()
	r := unitResult{Status: "failed", Cache: c}
	// A unit the ledger already admitted carries its lease; otherwise it is
	// the graph's only candidate and waits in host admission below. The
	// scheduler releases the lease with the terminal event.
	host := granted
	var settled error
	defer func() {
		e.mailbox <- engineMessage{ID: u.ID, At: e.ports.Now(), Result: &r, Lease: host, Settled: settled}
	}()
	activity := func(name, reason string) { _ = e.send(engineMessage{ID: u.ID, Activity: name, WaitReason: reason}) }
	setFailure := func(err error) {
		if r.Failure == nil {
			r.Failure = failureOf(err)
			r.Status = "failed"
			if r.Failure.Class == "interrupted" {
				r.Status = "cancelled"
			}
			r.ExitCode = failureExitCode(r.Failure, r.Signal)
		}
	}
	cleanup := func(operation, lease string, err error) {
		record := cleanupRecord{Operation: operation, UnitID: u.ID, LeaseID: lease, Outcome: "completed", Cause: err}
		if err != nil {
			record.Outcome = "failed"
			record.Failure = cleanupFailureOf(err)
			record.Failure.Lifecycle = "cleanup_finalizers"
			r.Cleanup = append(r.Cleanup, record.Failure)
			setFailure(record.Failure)
		}
		_ = e.send(engineMessage{ID: u.ID, Cleanup: &record})
	}
	quiet := u.quiet()
	if quiet && e.ports.Pause != nil {
		if err := e.ports.Pause(e.ctx); err != nil {
			setFailure(err)
			return
		}
		if e.ports.Resume != nil {
			defer e.ports.Resume()
		}
	}
	var err error
	if host == nil {
		activity("waiting", "host_admission")
		err = e.workerPhase(u, "host_admission", func() error {
			if e.ports.Admit == nil {
				return nil
			}
			var err error
			host, err = e.ports.Admit(e.ctx, u)
			return err
		})
	}
	// Finalizers receive independent deadlines even when the work was
	// cancelled. Settlement runs here, under the lease and before evidence
	// write, so its failure is the unit's; the scheduler records it with the
	// ledger release.
	settle := sync.OnceFunc(func() {
		if host == nil || host.Settle == nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if settled = host.Settle(ctx); settled != nil {
			f := cleanupFailureOf(settled)
			r.Cleanup = append(r.Cleanup, f)
			setFailure(f)
		}
	})
	defer settle()
	if err != nil {
		setFailure(err)
		return
	}
	var lease *fixtureLease
	finishFixture := func() {
		if lease == nil || lease.Release == nil {
			return
		}
		owned := lease
		lease = nil
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		err := e.workerPhase(u, "fixture_release", func() error {
			var err error
			r.RetainedFixture, err = owned.Release(ctx, e.ctx.Err() == nil && (u.Fixture != "browser_stack" || r.Status == "passed"))
			return err
		})
		cleanup("fixture_release", owned.ID, err)
		extra := map[string]any{"fixture_lease_id": owned.ID}
		if err != nil {
			maps.Copy(extra, failureFields(failureOf(err)))
		}
		_ = e.send(engineMessage{ID: u.ID, Event: "fixture_released", Extra: extra})
	}
	defer finishFixture()
	if u.Fixture != "none" || u.Renderer != "none" && u.Renderer != "" {
		activity("preparing", "fixture_acquisition")
		err = e.workerPhase(u, "fixture_acquire", func() error {
			if e.ports.Fixtures == nil {
				return failed("harness", "fixture_error")
			}
			var err error
			lease, err = e.ports.Fixtures.Acquire(e.ctx, fixtureRequest{PostgresIsolation: u.PostgresIsolation, Services: u.Services, UnitID: u.ID, Owner: u.Owner, Capability: u.Fixture, Affinity: fixtureAffinity(u), Environment: maps.Clone(u.Command.Environment)})
			return err
		})
		if err != nil {
			// The unit never runs, so the runtime says why in its log: a
			// failure class alone does not name what the fixture refused.
			r.Stderr = fixtureFailureLine(u, err)
			setFailure(err)
			return
		}
		if lease == nil || lease.Release == nil {
			setFailure(failed("harness", "fixture_error"))
			return
		}
		_ = e.send(engineMessage{ID: u.ID, Event: "fixture_acquired", Extra: map[string]any{"fixture_lease_id": lease.ID}})
	}
	environment := map[string]string{}
	if host != nil {
		runcontext.Context{AdmissionLease: host.Token}.Apply(environment)
	}
	if lease != nil {
		maps.Copy(environment, lease.Environment)
	}
	// A unit with some valid items runs the rest alone. Its valid items are
	// replayed here, once the unit is admitted: a unit that a stop cancels
	// before it runs has no rows of its own. A refused replay leaves the unit
	// to run every item.
	run := u
	if c.Rows != nil {
		if e.workerPhase(u, "cache_lookup", func() error { return e.ports.Cache.Replay(e.ctx, u) }) != nil {
			c.Rows = nil
		} else {
			var ok bool
			if run, ok = u.only(c.Rows); !ok {
				setFailure(failed("harness", "scheduler_accounting_error"))
				return
			}
		}
	}
	activity("executing", "")
	err = e.workerPhase(u, "runner", func() error {
		if err := e.ctx.Err(); err != nil {
			return err
		}
		r = e.ports.Execute(e.ctx, executionRequest{Unit: run, Environment: environment, Host: host})
		r.Cache = c
		for _, secondary := range r.Cleanup {
			_ = e.send(engineMessage{ID: u.ID, Cleanup: &cleanupRecord{Operation: "runtime_close", UnitID: u.ID, Outcome: "failed", Cause: secondary, Failure: cleanupFailureOf(secondary)}})
		}
		if r.Status != "passed" && r.Status != "failed" && r.Status != "cancelled" {
			return failed("harness", "scheduler_accounting_error")
		}
		if r.Status != "passed" && r.Failure == nil {
			r.Failure = failed("unknown", "unknown_failure")
		}
		return nil
	})
	if err != nil {
		setFailure(err)
	}
	activity("finalizing", "")
	finishFixture()
	settle()
	r.AdmittedAt = admittedAt
	if e.ports.Terminal != nil {
		err = e.workerPhase(u, "evidence_write", func() error { return e.ports.Terminal(u, &r) })
		if err != nil {
			setFailure(failed("artifact", "artifact_error"))
		}
	}
	if recordable(r) && !r.RetainedFixture && e.ports.Cache != nil {
		err = e.workerPhase(u, "cache_publish", func() error { return e.ports.Cache.Store(e.ctx, u, r.Status == "passed") })
		if err != nil {
			setFailure(failed("artifact", "artifact_error"))
		}
	}
}

// fixtureFailureLine is the log line of a unit whose fixture could not be
// acquired. It carries the failure's closed projection (stage, cause and
// errno), never the provider's own text, which may name private paths or
// process identities.
func fixtureFailureLine(u unit, err error) []byte {
	return fmt.Appendf(nil, "[FIXTURE] unit=%s capability=%s acquisition failed: %s\n", u.ID, u.Fixture, harnesssession.DescribeCleanupFailure(err))
}

// recordable reports whether a unit's items may be recorded (G126): it
// passed, or it failed only through its own rows' results (a row's
// assertion, or a Vitest file that failed to load) with no cleanup or
// evidence failure of its own. A cancelled or timed-out unit, and one whose
// runner, fixture, configuration or harness failed, records nothing. Each
// item's key asserts that its result does not depend on the unit's other
// items, so a sibling row's failure leaves it standing; the cache records
// only the items whose rows all passed, and proves each item's closure first.
//
// A failure's class does not show that rows caused it: any process exit the
// harness cannot otherwise classify is an assertion failure. So the cache,
// told the unit did not pass, checks its rows itself (nativeCache.Store): a
// row-less item, such as an operation, is the unit, and records only when
// the unit passed.
func recordable(r unitResult) bool {
	if r.Status == "passed" {
		return true
	}
	if r.Status != "failed" || r.Failure == nil || len(r.Cleanup) != 0 || len(r.MissingOutputs) != 0 {
		return false
	}
	switch r.Failure.Class + "/" + r.Failure.Reason {
	case "product/test_assertion_failure", "infra/preflight_error":
		return true
	}
	return false
}
