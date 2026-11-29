//go:build linux

package harnessadmission

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"golang.org/x/sys/unix"
)

func testQuantities(cpu float64) Quantities {
	q := Quantities{}
	for _, key := range resources {
		q[key] = 0
	}
	q["cpu"] = cpu
	return q
}
func request(t *testing.T, root, token string, claim, capacity float64) Request {
	t.Helper()
	owner, err := Identity(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	return Request{Root: root, Operation: "admit", Token: strings.Repeat(token, 32), Owner: owner, Mode: "shared", Claims: testQuantities(claim), Capacities: testQuantities(capacity)}
}
func apply(t *testing.T, r Request, expected bool) {
	t.Helper()
	value, err := Transact(context.Background(), r)
	if err != nil || value != expected {
		t.Fatalf("operation %s token %s: %v %v, expected %v", r.Operation, r.Token, value, err, expected)
	}
}
func TestAdmissionWeightedTree(t *testing.T) {
	t.Run("exact_release_retains_replacements_and_rejects_stale_sets", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		owner := request(t, root, "a", 1, 4)
		owner.Capacities["memory_mb"] = 1024
		first := Resident{Token: strings.Repeat("b", 32), Reference: filepath.Join(root, "first.json"), Claims: testQuantities(0), Capacities: owner.Capacities}
		first.Claims["memory_mb"] = 300
		second := first
		second.Token = strings.Repeat("c", 32)
		second.Reference = filepath.Join(root, "second.json")
		owner.Residents = []Resident{first, second}
		apply(t, owner, true)
		apply(t, Request{Root: root, Operation: "release", Token: owner.Token}, false)
		pending := request(t, root, "d", 1, 4)
		pending.Capacities = owner.Capacities
		pending.Claims["memory_mb"] = 500
		pending.Residents = []Resident{first}
		apply(t, pending, false)
		query := Request{Root: root, Operation: "retirement_required", Token: pending.Token, Residents: []Resident{first}, retirementDiagnostic: &RetirementDecision{}}
		apply(t, query, false)
		if query.retirementDiagnostic.Before["memory_mb"] != 76 || query.retirementDiagnostic.After["memory_mb"] != 76 {
			t.Fatal(query.retirementDiagnostic)
		}
		query.Residents = []Resident{second}
		apply(t, query, true)
		if len(query.retirementDiagnostic.After) != 0 {
			t.Fatal(query.retirementDiagnostic)
		}
		stale := second
		stale.Token = strings.Repeat("e", 32)
		for _, residents := range [][]Resident{nil, {stale}, {second, second}} {
			query.Residents = residents
			if _, err := Transact(t.Context(), query); !errors.Is(err, ErrConflict) {
				t.Fatal("invalid set accepted", err)
			}
		}
		query.Residents = []Resident{second}
		query.Claims = second.Claims
		if _, err := Transact(t.Context(), query); !errors.Is(err, ErrConflict) {
			t.Fatal("quantity query accepted", err)
		}
		if err := ReleaseResident(t.Context(), root, second); err != nil {
			t.Fatal(err)
		}
		query.Claims = nil
		if _, err := Transact(t.Context(), query); !errors.Is(err, ErrConflict) {
			t.Fatal("settled generation accepted", err)
		}
		apply(t, pending, true)
	})
	t.Run("ancestor_envelope_masks_apparent_retirement_savings", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		parent := request(t, root, "a", 1, 4)
		parent.Claims["memory_mb"] = 800
		parent.Capacities["memory_mb"] = 1200
		apply(t, parent, true)
		child := request(t, root, "b", 1, 4)
		child.Parent = &parent.Token
		child.Capacities = parent.Capacities
		nested := Resident{Token: strings.Repeat("c", 32), Reference: filepath.Join(root, "nested.json"), Claims: testQuantities(0), Capacities: parent.Capacities, Parent: &parent.Token}
		nested.Claims["memory_mb"] = 200
		child.Residents = []Resident{nested}
		apply(t, child, true)
		unrelated := request(t, root, "d", 1, 4)
		unrelated.Capacities = parent.Capacities
		outside := Resident{Token: strings.Repeat("e", 32), Reference: filepath.Join(root, "outside.json"), Claims: testQuantities(0), Capacities: parent.Capacities}
		outside.Claims["memory_mb"] = 300
		unrelated.Residents = []Resident{outside}
		apply(t, unrelated, true)
		apply(t, Request{Root: root, Operation: "release", Token: child.Token}, false)
		apply(t, Request{Root: root, Operation: "release", Token: unrelated.Token}, false)
		pending := request(t, root, "f", 1, 4)
		pending.Parent = &parent.Token
		pending.Capacities = testQuantities(4)
		pending.Capacities["memory_mb"] = 1000
		pending.diagnostic = &Decision{}
		apply(t, pending, false)
		if pending.diagnostic.PersistentDeficits["memory_mb"] != 100 {
			t.Fatal(pending.diagnostic)
		}
		// The parent envelope masks all released memory; overlap alone is not relief.
		apply(t, Request{Root: root, Operation: "retirement_required", Token: pending.Token, Residents: []Resident{nested}}, false)
	})
	t.Run("diagnostic_facts_come_from_admission_and_do_not_disclose_capabilities", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		holder := request(t, root, "a", 2, 2)
		holder.Capacities["memory_mb"] = 512
		apply(t, holder, true)
		candidate := request(t, root, "b", 1, 2)
		candidate.Capacities = holder.Capacities
		var records []Observation
		clock := float64(0)
		ctx := WithObservation(t.Context(), "unit", func() float64 { clock++; return clock }, func(o Observation) { records = append(records, o) })
		granted, err := observedTransaction(ctx, candidate)
		if err != nil || granted || len(records) != 1 {
			t.Fatal(granted, err, records)
		}
		d := records[0].Decision
		if d == nil || d.Deficits["cpu"] != 1 || len(d.PersistentDeficits) != 0 || len(d.Holders) != 1 || d.QueuePosition != 1 {
			t.Fatalf("wrong transient facts: %+v", d)
		}
		encoded, _ := json.Marshal(records)
		if strings.Contains(string(encoded), holder.Token) || strings.Contains(string(encoded), root) {
			t.Fatal("private identity leaked")
		}
		apply(t, Request{Root: root, Operation: "release", Token: holder.Token}, false)
		granted, err = observedTransaction(ctx, candidate)
		if err != nil || !granted || !records[1].Decision.Granted || len(records[1].Decision.Deficits) != 0 {
			t.Fatal(granted, err, records)
		}
		end := Phase(ctx, "admission_wait")
		end()
		refs := []Resident{{Token: holder.Token}}
		Retirement(ctx, refs, "capacity_pressure")(errors.New("private recovery path"))
		if records[2].DurationMS != 1 || records[3].Outcome != "unresolved" || records[3].DurationMS != 1 {
			t.Fatal(records)
		}
		apply(t, Request{Root: root, Operation: "release", Token: candidate.Token}, false)
	})
	t.Run("independent_retirement_invalidates_broad_snapshot_not_scoped_cleanup", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		initial := request(t, root, "a", 1, 2)
		initial.Capacities["memory_mb"] = 512
		first := Resident{Token: strings.Repeat("b", 32), Reference: filepath.Join(root, "first.json"), Claims: testQuantities(0), Capacities: initial.Capacities}
		first.Claims["memory_mb"] = 80
		second := first
		second.Token, second.Reference = strings.Repeat("c", 32), filepath.Join(root, "second.json")
		initial.Residents = []Resident{first, second}
		apply(t, initial, true)
		apply(t, Request{Root: root, Operation: "release", Token: initial.Token}, false)
		// Capture both exact identities, then settle an independent allocation before
		// cleanup admission. This is the interleaving a whole-invocation scan admits.
		stale := request(t, root, "d", 1, 2)
		stale.Capacities, stale.Mode, stale.Residents = initial.Capacities, "drain", []Resident{first, second}
		if err := ReleaseResident(t.Context(), root, second); err != nil {
			t.Fatal(err)
		}
		if _, err := Transact(t.Context(), stale); !errors.Is(err, ErrConflict) {
			t.Fatal("vanished identity accepted", err)
		}
		scoped := stale
		scoped.Token, scoped.Residents = strings.Repeat("e", 32), []Resident{first}
		apply(t, scoped, true)
		if err := ReleaseResident(t.Context(), root, first); err != nil {
			t.Fatal(err)
		}
		apply(t, Request{Root: root, Operation: "release", Token: scoped.Token}, false)
	})

	t.Run("prepared_waiter_keeps_priority_and_refreshes_only_pending_residents", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		holder := request(t, root, "a", 2, 4)
		holder.Capacities["memory_mb"] = 512
		apply(t, holder, true)
		later := request(t, root, "b", 1, 4)
		later.Capacities = holder.Capacities
		old := Resident{Token: strings.Repeat("c", 32), Reference: filepath.Join(root, "old.json"), Claims: testQuantities(0), Capacities: holder.Capacities}
		old.Claims["memory_mb"] = 80
		fresh := old
		fresh.Token, fresh.Reference = strings.Repeat("d", 32), filepath.Join(root, "fresh.json")
		preparations, misses := 0, 0
		var pendingToken string
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()
		lease, err := AcquireWithPreparedResidents(ctx, root, testQuantities(3), holder.Capacities, nil, false, func(context.Context) ([]Resident, error) {
			preparations++
			if preparations == 1 {
				return []Resident{old}, nil
			}
			return []Resident{fresh}, nil
		}, func(_ context.Context, pending *Lease) (bool, error) {
			misses++
			pendingToken = pending.Token
			apply(t, later, false) // A fitting new arrival cannot overtake us.
			apply(t, Request{Root: root, Operation: "release", Token: holder.Token}, false)
			apply(t, later, true) // Both fit after the release, so admitting it cannot delay us.
			return true, nil
		})
		if err != nil || lease == nil || lease.Token != pendingToken || preparations != 2 || misses != 1 {
			t.Fatal("pending preparation lost identity or failed to refresh", lease, preparations, misses, err)
		}
		apply(t, Request{Root: root, Operation: "resident_granted", Token: old.Token, Reference: old.Reference}, false)
		apply(t, Request{Root: root, Operation: "resident_granted", Token: fresh.Token, Reference: fresh.Reference}, true)
		changed := request(t, root, "e", 3, 4)
		changed.Token, changed.Capacities, changed.Residents = lease.Token, holder.Capacities, []Resident{old}
		if _, err := Transact(t.Context(), changed); !errors.Is(err, ErrConflict) {
			t.Fatal("granted resident identity changed", err)
		}
		apply(t, later, true) // Only the granted request consumes active capacity.
		if err := errors.Join(lease.Release(t.Context()), ReleaseResident(t.Context(), root, fresh)); err != nil {
			t.Fatal(err)
		}
		apply(t, Request{Root: root, Operation: "release", Token: later.Token}, false)
	})
	t.Run("impossible_startup_rejects_instead_of_waiting_on_parent", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		parent := request(t, root, "a", 1, 4)
		parent.Capacities["memory_mb"] = 1024
		parent.Claims["memory_mb"] = 800
		apply(t, parent, true)
		child := request(t, root, "b", 1, 4)
		child.Parent = &parent.Token
		child.Capacities = parent.Capacities
		resident := Resident{Token: strings.Repeat("c", 32), Reference: filepath.Join(root, "resident.json"), Claims: testQuantities(0), Capacities: child.Capacities}
		resident.Claims["memory_mb"] = 256
		child.Residents = []Resident{resident}
		if _, err := Transact(t.Context(), child); !errors.Is(err, ErrConflict) {
			t.Fatal("startup waited on enclosing reservation", err)
		}
		child.Parent = nil
		child.Claims["memory_mb"] = 800
		if _, err := Transact(t.Context(), child); !errors.Is(err, ErrConflict) {
			t.Fatal("impossible startup and residency accepted", err)
		}
	})

	t.Run("multiple_clusters_retain_volume_capability_and_add_memory", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		first := request(t, root, "a", 1, 4)
		first.Capacities["memory_mb"], first.Capacities["volume"] = 1024, 1
		for _, token := range []string{"b", "c"} {
			resident := Resident{Token: strings.Repeat(token, 32), Reference: filepath.Join(root, token+".json"), Claims: testQuantities(0), Capacities: first.Capacities}
			resident.Claims["memory_mb"], resident.Claims["volume"] = 256, 1
			first.Residents = append(first.Residents, resident)
		}
		apply(t, first, true)
		work := request(t, root, "d", 1, 4)
		work.Capacities = first.Capacities
		work.Claims["memory_mb"], work.Claims["volume"] = 600, 1
		work.diagnostic = &Decision{}
		apply(t, work, false)
		if work.diagnostic.Deficits["memory_mb"] != 88 || work.diagnostic.PersistentDeficits["memory_mb"] != 88 || work.diagnostic.Deficits["volume"] != 0 || len(work.diagnostic.Residents) != 2 {
			t.Fatalf("resident decision facts: %+v", work.diagnostic)
		}
		evaluation := &RetirementDecision{}
		apply(t, Request{Root: root, Operation: "retirement_required", Token: work.Token, Residents: []Resident{first.Residents[0]}, retirementDiagnostic: evaluation}, true)
		if evaluation.Before["volume"] != 0 || evaluation.After["volume"] != 0 || evaluation.Before["memory_mb"] != 88 || evaluation.After["memory_mb"] != 0 {
			t.Fatal("capability resource became additive", evaluation)
		}
		if err := ReleaseResident(t.Context(), root, first.Residents[0]); err != nil {
			t.Fatal(err)
		}
		apply(t, work, true)
		unavailable := request(t, filepath.Join(t.TempDir(), "admission"), "e", 1, 4)
		unavailable.Claims["volume"] = 1
		if _, err := Transact(t.Context(), unavailable); !errors.Is(err, ErrConflict) {
			t.Fatal("unproven volume admitted", err)
		}
	})

	for _, nested := range []bool{false, true} {
		t.Run("transient_pressure_preserves_waiter_priority_"+strconv.FormatBool(nested), func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "admission")
			holder := request(t, root, "a", 2, 4)
			apply(t, holder, true)
			parent := request(t, root, "b", 1, 4)
			if nested {
				apply(t, parent, true)
			}
			older := request(t, root, "c", 3, 4)
			if nested {
				older.Parent = &parent.Token
			}
			apply(t, older, false)
			later := request(t, root, "d", 1, 4)
			later.diagnostic = &Decision{}
			apply(t, later, false) // Fits now, but must not starve the older request.
			if len(later.diagnostic.Deficits) != 0 || len(later.diagnostic.PriorityBlockers) != 1 || len(later.diagnostic.ExclusiveBlockers) != 0 {
				t.Fatalf("priority confused with capacity: %+v", later.diagnostic)
			}
			apply(t, Request{Root: root, Operation: "release", Token: holder.Token}, false)
			apply(t, later, true) // Both now fit, so the bypass leaves the waiter's deficits unchanged.
			apply(t, older, true)
		})
	}
	t.Run("deficit_disjoint_backfill_never_delays_an_older_waiter", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		capacities := testQuantities(4)
		capacities["memory_mb"] = 1024
		shaped := func(token string, cpu, memory float64) Request {
			r := request(t, root, token, cpu, 4)
			r.Capacities = maps.Clone(capacities)
			r.Claims["memory_mb"] = memory
			return r
		}
		blockers := func(rs ...Request) []string {
			refs := []string{}
			for _, r := range rs {
				refs = append(refs, ObservationReference("request", r.Token))
			}
			slices.Sort(refs)
			return refs
		}
		holder := shaped("a", 1, 900)
		apply(t, holder, true)
		older := shaped("b", 1, 300) // Lacks 176 MiB until the holder drains.
		older.diagnostic = &Decision{}
		apply(t, older, false)
		if older.diagnostic.Deficits["memory_mb"] != 176 || len(older.diagnostic.PersistentDeficits) != 0 {
			t.Fatalf("waiter deficit: %+v", older.diagnostic)
		}
		// Draws only on CPU the waiter already has: admitted ahead of it.
		disjoint := shaped("c", 1, 0)
		disjoint.diagnostic = &Decision{}
		apply(t, disjoint, true)
		if len(disjoint.diagnostic.PriorityBlockers) != 0 {
			t.Fatalf("disjoint backfill reported a blocker: %+v", disjoint.diagnostic)
		}
		// Would deepen the waiter's memory deficit: held behind it.
		overlapping := shaped("d", 1, 100)
		overlapping.diagnostic = &Decision{}
		apply(t, overlapping, false)
		if len(overlapping.diagnostic.Deficits) != 0 || !slices.Equal(overlapping.diagnostic.PriorityBlockers, blockers(older)) {
			t.Fatalf("overlapping request was not held by priority alone: %+v", overlapping.diagnostic)
		}
		// Would create CPU deficits that neither older waiter has yet: held
		// behind both, including the overlapping request now queued ahead.
		creating := shaped("e", 2, 0)
		creating.diagnostic = &Decision{}
		apply(t, creating, false)
		if len(creating.diagnostic.Deficits) != 0 || !slices.Equal(creating.diagnostic.PriorityBlockers, blockers(older, overlapping)) {
			t.Fatalf("request creating a waiter deficit was admitted or misattributed: %+v", creating.diagnostic)
		}
		// Prospective resident allocations count as the bypasser's draw.
		resident := Resident{Token: strings.Repeat("7", 32), Reference: filepath.Join(root, "prospective.json"), Claims: testQuantities(0), Capacities: capacities}
		resident.Claims["memory_mb"] = 50
		residentBacked := shaped("f", 0, 0)
		residentBacked.Residents = []Resident{resident}
		residentBacked.diagnostic = &Decision{}
		apply(t, residentBacked, false)
		if !slices.Equal(residentBacked.diagnostic.PriorityBlockers, blockers(older, overlapping)) {
			t.Fatalf("prospective resident bypassed the waiter: %+v", residentBacked.diagnostic)
		}
		// Once the holder drains, the waiter is admitted first.
		apply(t, Request{Root: root, Operation: "release", Token: holder.Token}, false)
		apply(t, older, true)
		apply(t, overlapping, true)
	})
	t.Run("available_heavy_lane_precedes_older_ordinary_postgres_waiters", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		capacities := testQuantities(8)
		capacities["postgres"], capacities["postgres_heavy"] = 4, 1
		shaped := func(token string, postgres, heavy float64) Request {
			r := request(t, root, token, 1, 8)
			r.Capacities = maps.Clone(capacities)
			r.Claims["postgres"], r.Claims["postgres_heavy"] = postgres, heavy
			r.diagnostic = &Decision{}
			return r
		}
		first, second := shaped("a", 2, 0), shaped("b", 2, 0)
		apply(t, first, true)
		apply(t, second, true)
		older := shaped("c", 2, 0) // Ordinary PostgreSQL work, queued first.
		apply(t, older, false)
		heavy := shaped("d", 2, 1) // Its heavy lane is free; it lacks PostgreSQL lanes.
		apply(t, heavy, false)
		if heavy.diagnostic.QueuePosition != 1 || len(heavy.diagnostic.PriorityBlockers) != 0 || heavy.diagnostic.Deficits["postgres"] != 2 {
			t.Fatalf("available heavy lane queued behind ordinary work: %+v", heavy.diagnostic)
		}
		// Freed lanes go to the heavy request: the older ordinary waiter would
		// deepen its deficit, so it is held by priority alone.
		apply(t, Request{Root: root, Operation: "release", Token: first.Token}, false)
		apply(t, older, false)
		if len(older.diagnostic.Deficits) != 0 || !slices.Equal(older.diagnostic.PriorityBlockers, []string{ObservationReference("request", heavy.Token)}) {
			t.Fatalf("ordinary waiter took the heavy request's lanes: %+v", older.diagnostic)
		}
		apply(t, heavy, true)
		apply(t, Request{Root: root, Operation: "release", Token: second.Token}, false)
		apply(t, older, true)
	})
	t.Run("heavy_request_without_its_lane_keeps_arrival_order", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		capacities := testQuantities(8)
		capacities["postgres"], capacities["postgres_heavy"] = 6, 1
		shaped := func(token string, postgres, heavy float64) Request {
			r := request(t, root, token, 1, 8)
			r.Capacities = maps.Clone(capacities)
			r.Claims["postgres"], r.Claims["postgres_heavy"] = postgres, heavy
			r.diagnostic = &Decision{}
			return r
		}
		apply(t, shaped("a", 2, 1), true) // Holds the only heavy lane.
		apply(t, shaped("b", 3, 0), true)
		older := shaped("c", 2, 0)
		apply(t, older, false)
		waiting := shaped("d", 1, 1) // Its lane is taken, so it gains no precedence.
		apply(t, waiting, false)
		if waiting.diagnostic.QueuePosition != 2 || waiting.diagnostic.Deficits["postgres_heavy"] != 1 {
			t.Fatalf("heavy request without its lane jumped the queue: %+v", waiting.diagnostic)
		}
		apply(t, older, false)
		if older.diagnostic.QueuePosition != 1 {
			t.Fatalf("older ordinary waiter lost its place: %+v", older.diagnostic)
		}
	})
	t.Run("backfilled_branch_descendants_respect_the_bypassed_waiter", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		capacities := testQuantities(4)
		capacities["memory_mb"] = 1024
		shaped := func(token string, cpu, memory float64, parent *Request) Request {
			r := request(t, root, token, cpu, 4)
			r.Capacities = maps.Clone(capacities)
			r.Claims["memory_mb"] = memory
			if parent != nil {
				r.Parent = &parent.Token
			}
			return r
		}
		holder := shaped("a", 1, 900, nil)
		apply(t, holder, true)
		older := shaped("b", 1, 300, nil)
		apply(t, older, false)
		backfilled := shaped("c", 1, 0, nil)
		apply(t, backfilled, true)
		// A descendant may exceed its ancestor's claim; drawing memory the
		// waiter lacks would delay it, so the bypassed waiter still holds it.
		deepening := shaped("d", 0, 100, &backfilled)
		deepening.diagnostic = &Decision{}
		apply(t, deepening, false)
		if len(deepening.diagnostic.Deficits) != 0 || !slices.Equal(deepening.diagnostic.PriorityBlockers, []string{ObservationReference("request", older.Token)}) {
			t.Fatalf("backfilled descendant bypassed the waiter: %+v", deepening.diagnostic)
		}
		// Work within the ancestor's envelope leaves the waiter unchanged.
		within := shaped("e", 1, 0, &backfilled)
		apply(t, within, true)
		apply(t, Request{Root: root, Operation: "release", Token: holder.Token}, false)
		apply(t, older, true)
		apply(t, deepening, true)
	})
	t.Run("retirement_preserves_required_ancestor_claims", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		parent := request(t, root, "a", 1, 2)
		parent.Claims["memory_mb"] = 500
		parent.Capacities["memory_mb"] = 1024
		resident := Resident{Token: strings.Repeat("b", 32), Reference: filepath.Join(root, "retained.json"), Claims: testQuantities(0), Capacities: parent.Capacities}
		resident.Claims["memory_mb"] = 80
		parent.Residents = []Resident{resident}
		apply(t, parent, true)
		child := request(t, root, "c", 1, 2)
		child.Parent = &parent.Token
		child.Claims["memory_mb"] = 120
		child.Capacities["memory_mb"] = 512
		child.diagnostic = &Decision{}
		apply(t, child, false)
		if child.diagnostic.PersistentDeficits["memory_mb"] != 68 || len(child.diagnostic.Ancestors) != 1 || child.diagnostic.Ancestors[0].Claims["memory_mb"] != 500 {
			t.Fatalf("ancestor envelope omitted: %+v", child.diagnostic)
		}
		apply(t, Request{Root: root, Operation: "retirement_required", Token: child.Token, Residents: []Resident{resident}}, true)
		if err := ReleaseResident(t.Context(), root, resident); err != nil {
			t.Fatal(err)
		}
		apply(t, child, true)
		apply(t, Request{Root: root, Operation: "release", Token: child.Token}, false)
		apply(t, Request{Root: root, Operation: "release", Token: parent.Token}, false)
	})
	t.Run("retirement_distinguishes_transient_work_from_resident_pressure", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		owner := request(t, root, "a", 1, 2)
		owner.Capacities["memory_mb"] = 512
		owner.Capacities["port_lane"] = 16
		owner.Claims["memory_mb"] = 400
		resident := Resident{Token: strings.Repeat("b", 32), Reference: filepath.Join(root, "retained.json"), Claims: testQuantities(0), Capacities: owner.Capacities}
		resident.Claims["memory_mb"], resident.Claims["port_lane"] = 80, 14
		unrelated := Resident{Token: strings.Repeat("e", 32), Reference: filepath.Join(root, "unrelated.json"), Claims: testQuantities(0), Capacities: owner.Capacities}
		unrelated.Claims["memory_mb"] = 16
		owner.Residents = []Resident{resident, unrelated}
		apply(t, owner, true)
		pending := request(t, root, "c", 1, 2)
		pending.Capacities = owner.Capacities
		pending.Claims["memory_mb"] = 120
		apply(t, pending, false)
		query := Request{Root: root, Operation: "retirement_required", Token: pending.Token, Residents: []Resident{resident}}
		apply(t, query, false) // Completing the active work frees enough memory.
		apply(t, Request{Root: root, Operation: "release", Token: pending.Token}, false)
		pending.Token = strings.Repeat("d", 32)
		pending.Claims["port_lane"] = 3
		apply(t, pending, false)
		query.Token = pending.Token
		apply(t, query, true) // The physical port shortage survives active work.
		query.Residents = []Resident{unrelated}
		apply(t, query, false) // Retiring unrelated memory cannot free a port.
		apply(t, Request{Root: root, Operation: "resident_granted", Token: resident.Token, Reference: resident.Reference}, true)
		apply(t, Request{Root: root, Operation: "release", Token: owner.Token}, false)
		if err := ReleaseResident(t.Context(), root, resident); err != nil {
			t.Fatal(err)
		}
		query.Residents = []Resident{resident}
		if _, err := Transact(t.Context(), query); !errors.Is(err, ErrConflict) {
			t.Fatal("stale retirement identity accepted", err)
		}
		apply(t, pending, true)
		if _, err := (&Lease{root: root, Token: pending.Token}).NeedsRetirement(t.Context(), []Resident{resident}); !errors.Is(err, ErrConflict) {
			t.Fatal("granted activity used as a pending eviction decision", err)
		}
	})
	t.Run("resident_pressure_allows_fitting_consumers_but_preserves_exclusive_priority", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		owner := request(t, root, "a", 1, 2)
		owner.Capacities["port_lane"] = 16
		resident := Resident{Token: strings.Repeat("b", 32), Reference: filepath.Join(root, "retained.json"), Claims: testQuantities(0), Capacities: owner.Capacities}
		resident.Claims["port_lane"] = 14
		owner.Residents = []Resident{resident}
		apply(t, owner, true)
		apply(t, Request{Root: root, Operation: "release", Token: owner.Token}, false)
		probe := testQuantities(1)
		probe["port_lane"] = 3
		interrupted := errors.New("preparation interrupted")
		if lease, err := AcquireWithResidents(t.Context(), root, probe, owner.Capacities, nil, false, nil, func(context.Context, *Lease) (bool, error) { return false, interrupted }); !errors.Is(err, interrupted) || lease != nil {
			t.Fatal("interrupted queue retained an active lease", lease, err)
		}
		probeQuiet := request(t, root, "9", 1, 2)
		probeQuiet.Capacities = owner.Capacities
		probeQuiet.Mode = "exclusive"
		apply(t, probeQuiet, true) // Interrupted preparation left no queued reservation.
		apply(t, Request{Root: root, Operation: "release", Token: probeQuiet.Token}, false)
		large := request(t, root, "c", 1, 2)
		large.Capacities = owner.Capacities
		large.Claims["port_lane"] = 3
		apply(t, large, false)
		consumer := request(t, root, "d", 1, 2)
		consumer.Capacities = owner.Capacities
		consumer.Claims["port_lane"] = 1
		consumer.Residents = []Resident{resident}
		apply(t, consumer, true)
		quiet := request(t, root, "e", 1, 2)
		quiet.Capacities = owner.Capacities
		quiet.Mode = "exclusive"
		apply(t, quiet, false)
		later := request(t, root, "f", 0, 2)
		later.Capacities = owner.Capacities
		apply(t, later, false)
		if err := ReleaseResident(t.Context(), root, resident); err != nil {
			t.Fatal(err)
		}
		apply(t, Request{Root: root, Operation: "release", Token: consumer.Token}, false)
		apply(t, large, true)
		apply(t, Request{Root: root, Operation: "release", Token: large.Token}, false)
		apply(t, quiet, true)
		apply(t, later, false)
		apply(t, Request{Root: root, Operation: "release", Token: quiet.Token}, false)
		apply(t, later, true)
	})
	t.Run("dead_owner_retains_physical_capacity_and_allows_bounded_drain", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		process := exec.Command("/bin/sh", "-c", "read value")
		input, err := process.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := process.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { input.Close(); process.Process.Kill(); process.Wait() })
		parent := request(t, root, "a", 1, 2)
		parent.Owner, err = Identity(process.Process.Pid)
		if err != nil {
			t.Fatal(err)
		}
		parent.Capacities["memory_mb"] = 256
		parent.Capacities["process"] = 2
		apply(t, parent, true)
		work := request(t, root, "b", 1, 2)
		work.Parent = &parent.Token
		work.Capacities = parent.Capacities
		allocation := Resident{Token: strings.Repeat("c", 32), Reference: filepath.Join(root, "allocation.json"), Claims: testQuantities(0), Capacities: parent.Capacities, Parent: &parent.Token}
		allocation.Claims["memory_mb"] = 80
		work.Residents = []Resident{allocation}
		apply(t, work, true)
		apply(t, Request{Root: root, Operation: "release", Token: work.Token}, false)
		input.Close()
		process.Wait()
		contender := request(t, root, "d", 1, 2)
		contender.Capacities = parent.Capacities
		contender.Claims["memory_mb"] = 177
		apply(t, contender, false)
		drain := request(t, root, "e", 1, 2)
		drain.Capacities = parent.Capacities
		drain.Parent = &parent.Token
		drain.Mode = "drain"
		drain.Residents = []Resident{allocation}
		drain.Claims["memory_mb"] = 64
		drain.Claims["process"] = 1
		apply(t, drain, true) // The queued contender cannot obstruct cleanup.
		if err := ReleaseResident(t.Context(), root, allocation); err != nil {
			t.Fatal(err)
		}
		apply(t, Request{Root: root, Operation: "release", Token: drain.Token}, false)
		apply(t, contender, true)
	})
	t.Run("resident_ownership_is_atomic_durable_and_not_activity", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		first := request(t, root, "a", 1, 1)
		first.Capacities["memory_mb"] = 200
		allocation := Resident{Token: strings.Repeat("c", 32), Reference: filepath.Join(root, "owned-allocation.json"), Claims: testQuantities(0), Capacities: first.Capacities}
		allocation.Claims["memory_mb"] = 80
		first.Residents = []Resident{allocation}
		apply(t, first, true)
		second := request(t, root, "b", 1, 1)
		second.Capacities = first.Capacities
		second.Residents = first.Residents
		apply(t, second, false)
		apply(t, Request{Root: root, Operation: "release", Token: first.Token}, false)
		apply(t, second, true) // Reborrowing charges the physical allocation once.
		apply(t, Request{Root: root, Operation: "release", Token: second.Token}, false)
		quiet := request(t, root, "d", 1, 1)
		quiet.Capacities = first.Capacities
		quiet.Mode = "exclusive"
		quiet.Claims["memory_mb"] = 121
		apply(t, quiet, false) // Idle infrastructure remains resident.
		apply(t, Request{Root: root, Operation: "release", Token: quiet.Token}, false)
		quiet.Token = strings.Repeat("e", 32)
		quiet.Claims["memory_mb"] = 120
		apply(t, quiet, true) // Residents alone hold no activity fence.
		apply(t, Request{Root: root, Operation: "release", Token: quiet.Token}, false)
		if err := ReleaseResident(context.Background(), root, Resident{Token: allocation.Token, Reference: filepath.Join(root, "foreign"), Claims: allocation.Claims, Capacities: allocation.Capacities}); !errors.Is(err, ErrConflict) {
			t.Fatal("foreign release accepted", err)
		}
		for range 2 {
			if err := ReleaseResident(context.Background(), root, allocation); err != nil {
				t.Fatal(err)
			}
		}
		last := request(t, root, "f", 1, 1)
		last.Capacities = first.Capacities
		last.Claims["memory_mb"] = 200
		apply(t, last, true)
	})
	t.Run("terminal child binding retains exact proof and reservation", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		parent := request(t, root, "a", 1, 1)
		apply(t, parent, true)
		child := exec.Command("/bin/sh", "-c", "read value")
		input, err := child.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := child.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = input.Close(); _ = child.Process.Kill(); _ = child.Wait() })
		proof, err := Identity(child.Process.Pid)
		if err != nil {
			t.Fatal(err)
		}
		if live, err := Alive(proof); err != nil || !live {
			t.Fatalf("child was not live before the transition: %v", err)
		}
		// End the child after proof capture, but pin its identity until the bind
		// transaction completes. No sleep or probabilistic race is involved.
		if err := input.Close(); err != nil {
			t.Fatal(err)
		}
		for {
			var info unix.Siginfo
			err := unix.Waitid(unix.P_PID, child.Process.Pid, &info, unix.WEXITED|unix.WNOWAIT, nil)
			if err == unix.EINTR {
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			break
		}
		binding := Request{Root: root, Operation: "bind", Token: parent.Token, Guard: proof}
		apply(t, binding, true)
		apply(t, binding, true)
		for _, change := range []func(*Request){
			func(r *Request) { r.Guard.Start += "0" },
			func(r *Request) { r.Guard.Boot += "-foreign" },
			func(r *Request) { r.Token = strings.Repeat("f", 32) },
		} {
			invalid := binding
			change(&invalid)
			if _, err := Transact(context.Background(), invalid); !errors.Is(err, ErrConflict) {
				t.Fatalf("invalid terminal binding did not reject: %v", err)
			}
		}
		waiter := request(t, root, "b", 1, 1)
		apply(t, waiter, false)
		apply(t, Request{Root: root, Operation: "release", Token: parent.Token}, false)
		lease := &Lease{Token: parent.Token, root: root}
		if err := lease.Bind(child.Process.Pid); !errors.Is(err, ErrConflict) {
			t.Fatalf("terminal child bypassed released lease: %v", err)
		}
		apply(t, waiter, true)
	})
	t.Run("admitted descendants drain ahead of queued ancestor siblings", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		parent := request(t, root, "a", 2, 2)
		apply(t, parent, true)
		holder := request(t, root, "b", 2, 2)
		holder.Parent = &parent.Token
		apply(t, holder, true)
		waiter := request(t, root, "c", 1, 2)
		waiter.Parent = &parent.Token
		apply(t, waiter, false)
		child := request(t, root, "d", 2, 2)
		child.Parent = &holder.Token
		apply(t, child, true)
		queued := request(t, root, "e", 2, 2)
		queued.Parent = &holder.Token
		apply(t, queued, false)
		later := request(t, root, "f", 0, 2)
		later.Parent = &holder.Token
		apply(t, later, true) // Draws nothing, so it cannot delay the older sibling (deficit-disjoint backfill).
		grandchild := request(t, root, "1", 1, 2)
		grandchild.Parent = &child.Token
		apply(t, grandchild, true)
		apply(t, Request{Root: root, Operation: "release", Token: grandchild.Token}, false)
		apply(t, Request{Root: root, Operation: "release", Token: child.Token}, false)
		apply(t, queued, true)
		apply(t, later, true)
		apply(t, waiter, false) // The admitted holder still owns its reservation.
		apply(t, Request{Root: root, Operation: "release", Token: queued.Token}, false)
		apply(t, Request{Root: root, Operation: "release", Token: later.Token}, false)
		apply(t, Request{Root: root, Operation: "release", Token: holder.Token}, false)
		apply(t, waiter, true)
	})
	t.Run("independent admitted branches preserve credit and capacity", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		parent := request(t, root, "a", 2, 2)
		apply(t, parent, true)
		first := request(t, root, "b", 1, 2)
		first.Parent = &parent.Token
		apply(t, first, true)
		second := request(t, root, "c", 1, 2)
		second.Parent = &parent.Token
		apply(t, second, true)
		growing := request(t, root, "d", 2, 2)
		growing.Parent = &first.Token
		apply(t, growing, false)
		draining := request(t, root, "e", 1, 2)
		draining.Parent = &second.Token
		apply(t, draining, true)
		apply(t, growing, false)
		apply(t, Request{Root: root, Operation: "release", Token: draining.Token}, false)
		apply(t, Request{Root: root, Operation: "release", Token: second.Token}, false)
		apply(t, growing, true)
	})
	root := filepath.Join(t.TempDir(), "admission")
	parent := request(t, root, "a", 2, 2)
	apply(t, parent, true)
	first := request(t, root, "b", 1, 2)
	first.Parent = &parent.Token
	apply(t, first, true)
	second := request(t, root, "c", 1, 2)
	second.Parent = &parent.Token
	apply(t, second, true)
	third := request(t, root, "d", 1, 2)
	third.Parent = &parent.Token
	apply(t, third, false)
	// Parent credit is max(2, 1+1), not 2+1+1, and cannot be borrowed a third time.
	apply(t, Request{Root: root, Operation: "release", Token: first.Token}, false)
	apply(t, third, true)
	changed := third
	changed.Claims = testQuantities(0)
	if _, err := Transact(context.Background(), changed); err == nil {
		t.Fatal("conflicting token replay admitted")
	}
}
func TestAdmissionQuietOrdering(t *testing.T) {
	t.Run("bounded observation does not reorder workload or bypass quietness", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		holder := request(t, root, "a", 2, 3)
		apply(t, holder, true)
		waiter := request(t, root, "b", 2, 3)
		apply(t, waiter, false)
		later := request(t, root, "c", 1, 3) // Fits, but would deepen the waiter's deficit.
		apply(t, later, false)
		observer := request(t, root, "d", 0, 0)
		observer.Mode = "observation"
		apply(t, observer, true)
		apply(t, later, false)
		// Passive capacity values cannot lower the workload capacity ceiling.
		apply(t, Request{Root: root, Operation: "release", Token: holder.Token}, false)
		apply(t, waiter, true)
		apply(t, later, true)
		exclusive := request(t, root, "e", 0, 3)
		exclusive.Mode = "exclusive"
		apply(t, exclusive, false)
		next := request(t, root, "f", 0, 3)
		next.Mode = "observation"
		apply(t, next, false)
		apply(t, Request{Root: root, Operation: "release", Token: waiter.Token}, false)
		apply(t, Request{Root: root, Operation: "release", Token: later.Token}, false)
		apply(t, exclusive, false) // The admitted observation still owns its fence.
		apply(t, Request{Root: root, Operation: "release", Token: observer.Token}, false)
		apply(t, exclusive, true)
		apply(t, next, false)
		apply(t, Request{Root: root, Operation: "release", Token: exclusive.Token}, false)
		apply(t, next, true)
		for _, change := range []func(*Request){
			func(r *Request) { r.Claims = testQuantities(1) },
			func(r *Request) { r.Parent = &next.Token },
			func(r *Request) { r.Mode = "shared"; r.Parent = &next.Token },
			func(r *Request) { r.Operation = "bind"; r.Token = next.Token; r.Guard = next.Owner },
		} {
			invalid := request(t, root, "9", 0, 2)
			invalid.Mode = "observation"
			change(&invalid)
			if _, err := Transact(context.Background(), invalid); err == nil {
				t.Fatal("observation admitted workload, nesting or an inherited guard")
			}
		}
	})
	root := filepath.Join(t.TempDir(), "admission")
	first := request(t, root, "a", 0, 2)
	apply(t, first, true)
	quiet := request(t, root, "b", 0, 2)
	quiet.Mode = "exclusive"
	apply(t, quiet, false)
	later := request(t, root, "c", 0, 2)
	apply(t, later, false)
	apply(t, Request{Root: root, Operation: "release", Token: first.Token}, false)
	apply(t, quiet, true)
	apply(t, later, false)
	apply(t, Request{Root: root, Operation: "release", Token: quiet.Token}, false)
	apply(t, later, true)
}
func TestAdmissionStateRejection(t *testing.T) {
	root := filepath.Join(t.TempDir(), "admission")
	r := request(t, root, "a", 0, 2)
	apply(t, r, true)
	file := filepath.Join(root, "state.json")
	original, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{`{"sequence":0,"sequence":0,"leases":[]}`, `{"sequence":0,"leases":[],"extra":0}`, strings.Replace(string(original), `"granted":true`, `"granted":null`, 1), strings.Replace(string(original), `"cpu":0`, `"cpu":null`, 1), strings.Replace(string(original), `"guards":[]`, `"guards":null`, 1)} {
		if err := os.WriteFile(file, []byte(invalid), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Transact(context.Background(), r); err == nil {
			t.Fatalf("accepted invalid state: %s", invalid)
		}
	}
	if err := os.WriteFile(file, original, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Transact(ctx, r); err == nil {
		t.Fatal("ignored cancellation")
	}
	after, _ := os.ReadFile(file)
	if string(after) != string(original) {
		t.Fatal("cancelled transaction changed state")
	}
	ctx, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	if _, err := Transact(ctx, Request{Root: root, Operation: "release", Token: r.Token}); err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(r)
	if _, err := ReadRequest(data); err != nil {
		t.Fatal(err)
	}
	invalid := strings.Replace(string(data), `"cpu":0`, `"cpu":null`, 1)
	if _, err := ReadRequest([]byte(invalid)); err == nil {
		t.Fatal("invented zero for null request claim")
	}
}

// TH-HARNESS-REQ-381 and REQ-804: host admission charges every scheduler
// registry resource, so a graph-local lane such as postgres_heavy also bounds
// units held by other invocations sharing the admission root.
func TestAdmissionChargesEveryRegistryResource(t *testing.T) {
	root := filepath.Join(t.TempDir(), "admission")
	claims := Quantities{"cpu": 1, "postgres": 1, "postgres_heavy": 1}
	capacities := Quantities{"cpu": 8, "postgres": 4, "postgres_heavy": 1}
	first, err := Acquire(t.Context(), root, claims, capacities, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	waiting, cancel := context.WithTimeout(t.Context(), 400*time.Millisecond)
	defer cancel()
	if second, err := Acquire(waiting, root, claims, capacities, nil, false); err == nil {
		_ = second.Release(t.Context())
		_ = first.Release(t.Context())
		t.Fatal("a second postgres_heavy lease was admitted while the only lane was held")
	}
	if err := first.Release(t.Context()); err != nil {
		t.Fatal(err)
	}
	second, err := Acquire(t.Context(), root, claims, capacities, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := second.Release(t.Context()); err != nil {
		t.Fatal(err)
	}
	//cartulary:reads tools/scheduler_resource_registry.json
	data, err := os.ReadFile(checkout.Path(t, "tools", "scheduler_resource_registry.json"))
	if err != nil {
		t.Fatal(err)
	}
	var registry struct {
		Resources []struct {
			Name string `json:"name"`
		} `json:"resources"`
	}
	if err := json.Unmarshal(data, &registry); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, resource := range registry.Resources {
		names = append(names, resource.Name)
	}
	if strings.Join(names, ",") != strings.Join(Resources(), ",") {
		t.Fatalf("admission vocabulary %v differs from the scheduler registry %v", Resources(), names)
	}
}

// A waiter whose persistent deficit no live owner can relieve fails instead
// of holding its queue position forever; any live source of relief keeps it
// waiting.
func TestAdmissionFailsWhenNoLiveOwnerCanRelieve(t *testing.T) {
	full := func(q Quantities) Quantities {
		out := testQuantities(0)
		maps.Copy(out, q)
		return out
	}
	capacities, claims := full(Quantities{"cpu": 2, "postgres": 4}), full(Quantities{"postgres": 2})
	process := func(t *testing.T) (Proof, func()) {
		t.Helper()
		cmd := exec.Command("/bin/sh", "-c", "read value")
		input, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		var once sync.Once
		exit := func() { once.Do(func() { input.Close(); _ = cmd.Wait() }) }
		t.Cleanup(func() { _ = cmd.Process.Kill(); exit() })
		proof, err := Identity(cmd.Process.Pid)
		if err != nil {
			t.Fatal(err)
		}
		return proof, exit
	}
	// charge leaves one durable resident of three PostgreSQL lanes, first
	// charged by owner, after the granting lease is released.
	charge := func(t *testing.T, root string, owner Proof) Resident {
		t.Helper()
		resident := Resident{Token: strings.Repeat("c", 32), Reference: filepath.Join(root, "resident.json"), Claims: full(Quantities{"postgres": 3}), Capacities: capacities}
		apply(t, Request{Root: root, Operation: "admit", Token: strings.Repeat("a", 32), Owner: owner, Mode: "shared", Claims: full(nil), Capacities: capacities, Residents: []Resident{resident}}, true)
		apply(t, Request{Root: root, Operation: "release", Token: strings.Repeat("a", 32)}, false)
		return resident
	}
	waitBriefly := func(t *testing.T) context.Context {
		ctx, cancel := context.WithTimeout(t.Context(), 400*time.Millisecond)
		t.Cleanup(cancel)
		return ctx
	}
	t.Run("dead_owner_resident_fails_the_waiter_until_recovered", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		owner, exit := process(t)
		resident := charge(t, root, owner)
		exit()
		lease, err := AcquireWithResidents(t.Context(), root, claims, capacities, nil, true, nil, nil)
		var blocked *Unsatisfiable
		if lease != nil || !errors.Is(err, ErrUnsatisfiable) || !errors.As(err, &blocked) {
			t.Fatal("waited on capacity no live owner can release", lease, err)
		}
		if blocked.Deficits["postgres"] != 1 || !slices.Equal(blocked.Unowned, []string{resident.Reference}) || blocked.Owned != 0 {
			t.Fatal(blocked)
		}
		if err := ReleaseResident(t.Context(), root, resident); err != nil {
			t.Fatal(err)
		}
		lease, err = AcquireWithResidents(t.Context(), root, claims, capacities, nil, true, nil, nil)
		if err != nil {
			t.Fatal("recovered capacity not admitted", err)
		}
		if err := lease.Release(t.Context()); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("own_resident_fails_once_retirement_cannot_relieve", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "admission")
		self, err := Identity(os.Getpid())
		if err != nil {
			t.Fatal(err)
		}
		charge(t, root, self)
		rounds := 0
		_, err = AcquireWithResidents(t.Context(), root, claims, capacities, nil, false, nil, func(context.Context, *Lease) (bool, error) { rounds++; return false, nil })
		var blocked *Unsatisfiable
		if !errors.As(err, &blocked) || blocked.Owned != 1 || len(blocked.Unowned) != 0 || rounds != 1 {
			t.Fatal("own unrelievable resident did not fail after one retirement round", err, rounds)
		}
	})
	t.Run("live_relief_keeps_the_waiter_queued", func(t *testing.T) {
		for name, arrange := range map[string]func(t *testing.T, root string) Retire{
			"live_foreign_owner": func(t *testing.T, root string) Retire {
				owner, _ := process(t)
				charge(t, root, owner)
				return nil
			},
			"own_active_admission": func(t *testing.T, root string) Retire {
				owner, exit := process(t)
				charge(t, root, owner)
				exit()
				active, err := Acquire(t.Context(), root, full(Quantities{"cpu": 1}), capacities, nil, false)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = active.Release(context.Background()) })
				return nil
			},
			"relievable_retirement": func(t *testing.T, root string) Retire {
				owner, exit := process(t)
				charge(t, root, owner)
				exit()
				return func(context.Context, *Lease) (bool, error) { return true, nil }
			},
		} {
			t.Run(name, func(t *testing.T) {
				root := filepath.Join(t.TempDir(), "admission")
				retire := arrange(t, root)
				lease, err := AcquireWithResidents(waitBriefly(t), root, claims, capacities, nil, false, nil, retire)
				if lease != nil || !errors.Is(err, context.DeadlineExceeded) {
					t.Fatal("waiter with live relief did not stay queued", lease, err)
				}
			})
		}
	})
}
