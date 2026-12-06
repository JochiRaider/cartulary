package reference_data

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// NewTestCollectionMaintenance runs the collector under the production
// collection loop with the scheduler seam: ticks arrive on the given channel.
// Production always uses one minute.
func NewTestCollectionMaintenance(t testing.TB, db dbport.DB, storage CollectionStorage, workspaces WorkspaceReconciler, observer OperationObserver, ticks <-chan time.Time, lost func()) *Maintenance {
	t.Helper()
	c, err := NewObjectCollector(db, storage, workspaces, observer)
	if err != nil {
		t.Fatal(err)
	}
	m := &Maintenance{collector: c}
	loop := m.collectionLoop(lost)
	loop.ticker = func(interval time.Duration) (<-chan time.Time, func()) {
		if interval != time.Minute {
			t.Error("production maintenance cadence changed", interval)
		}
		return ticks, func() {}
	}
	m.loops = []*maintenanceLoop{loop}
	return m
}

type collectorScratchFunc func(context.Context) error

func (f collectorScratchFunc) ReconcileWorkspaces(ctx context.Context) error { return f(ctx) }

type collectorPublishedFunc struct {
	ArtifactStorage
	run func(context.Context) error
}

func (s collectorPublishedFunc) WithPublishedCollection(ctx context.Context, _ func(PublishedObjects) error) error {
	return s.run(ctx)
}

func TestObjectCollectorLifecycle_Unit(t *testing.T) {
	notLost := func(t *testing.T) func() {
		return func() { t.Error("maintenance reported component loss") }
	}
	published := func(run func(context.Context) error) collectorPublishedFunc {
		return collectorPublishedFunc{run: run}
	}
	t.Run("separate phases aggregate failures within one budget", func(t *testing.T) {
		scratchErr, publishedErr := errors.New("scratch"), errors.New("published")
		order := ""
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		deadline, _ := ctx.Deadline()
		c, err := NewObjectCollector(new(pgxpool.Pool), published(func(ctx context.Context) error {
			order += "published"
			if got, _ := ctx.Deadline(); got != deadline {
				t.Error("phase budget reset")
			}
			return publishedErr
		}), collectorScratchFunc(func(context.Context) error { order += "scratch,"; return scratchErr }), nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Sweep(ctx); !errors.Is(err, scratchErr) || !errors.Is(err, publishedErr) || order != "scratch,published" {
			t.Fatal(order, err)
		}
		order = ""
		c.workspaces = collectorScratchFunc(func(context.Context) error { cancel(); return scratchErr })
		if err := c.Sweep(ctx); !errors.Is(err, context.Canceled) || !errors.Is(err, scratchErr) || order != "" {
			t.Fatal("published phase ran after budget", order, err)
		}
	})
	t.Run("serving gate serial work and joined shutdown", func(t *testing.T) {
		ticks := make(chan time.Time, 2)
		entered, interrupted, release := make(chan struct{}, 2), make(chan struct{}), make(chan struct{})
		m := NewTestCollectionMaintenance(t, new(pgxpool.Pool), published(func(context.Context) error { t.Error("published collection after shutdown"); return nil }), collectorScratchFunc(func(ctx context.Context) error {
			deadline, ok := ctx.Deadline()
			if !ok || time.Until(deadline) > 30*time.Second {
				t.Error("missing shared sweep budget")
			}
			entered <- struct{}{}
			<-ctx.Done()
			close(interrupted)
			<-release
			return ctx.Err()
		}), nil, ticks, notLost(t))
		serving := make(chan struct{})
		// The loop's only tick source is requested after the serving gate, so
		// no sweep can start before serving.
		m.loops[0].ticker = func(interval time.Duration) (<-chan time.Time, func()) {
			if interval != time.Minute {
				t.Error("production maintenance cadence changed", interval)
			}
			select {
			case <-serving:
			default:
				t.Error("maintenance ticker requested before serving")
			}
			return ticks, func() {}
		}
		if err := m.Prepare(t.Context(), serving); err != nil {
			t.Fatal(err)
		}
		ticks <- time.Now()
		close(serving)
		select {
		case <-entered:
		case <-time.After(time.Second):
			t.Fatal("maintenance did not start")
		}
		ticks <- time.Now()
		closed := make(chan error, 1)
		go func() { closed <- m.Close(context.Background()) }()
		<-interrupted
		select {
		case <-closed:
			t.Fatal("shutdown returned with owned work")
		default:
		}
		close(release)
		if err := <-closed; err != nil {
			t.Fatal(err)
		}
		// Close joined the loop; any overlapping or later sweep would have signaled.
		select {
		case <-entered:
			t.Fatal("overlapping or later sweep started")
		default:
		}
		if err := m.Prepare(t.Context(), serving); err == nil {
			t.Fatal("closed maintenance restarted")
		}
	})
	// A failed sweep is the sweep's own observation. The loop keeps its
	// cadence, runs the next sweep and reports no loss.
	t.Run("a failed sweep is retried at the next tick", func(t *testing.T) {
		ticks := make(chan time.Time)
		swept := make(chan struct{})
		failure := errors.New("scratch")
		m := NewTestCollectionMaintenance(t, new(pgxpool.Pool), published(func(context.Context) error { return nil }), collectorScratchFunc(func(context.Context) error {
			swept <- struct{}{}
			return failure
		}), nil, ticks, notLost(t))
		serving := make(chan struct{})
		close(serving)
		if err := m.Prepare(t.Context(), serving); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			ticks <- time.Now()
			select {
			case <-swept:
			case <-time.After(time.Second):
				t.Fatal("sweep after a failure did not run")
			}
		}
		if err := m.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
	})
	// A panic in a run, or a tick source that ends, leaves the loop dead. Each
	// is reported once as component loss, and the loop is still joinable.
	for name, lose := range map[string]func(ticks chan time.Time){
		"a panicking sweep is component loss":           func(ticks chan time.Time) { ticks <- time.Now() },
		"a loop that returns unasked is component loss": func(ticks chan time.Time) { close(ticks) },
	} {
		t.Run(name, func(t *testing.T) {
			ticks := make(chan time.Time)
			lost := make(chan struct{}, 2)
			m := NewTestCollectionMaintenance(t, new(pgxpool.Pool), published(func(context.Context) error { return nil }), collectorScratchFunc(func(context.Context) error {
				panic("sweep defect")
			}), nil, ticks, func() { lost <- struct{}{} })
			serving := make(chan struct{})
			close(serving)
			if err := m.Prepare(t.Context(), serving); err != nil {
				t.Fatal(err)
			}
			lose(ticks)
			select {
			case <-lost:
			case <-time.After(time.Second):
				t.Fatal("dead maintenance loop was not reported")
			}
			if err := m.Close(context.Background()); err != nil {
				t.Fatal(err)
			}
			select {
			case <-lost:
				t.Fatal("component loss reported twice")
			default:
			}
		})
	}
	// Shutdown before the serving gate opens is not loss.
	t.Run("close before serving reports no loss", func(t *testing.T) {
		m := NewTestCollectionMaintenance(t, new(pgxpool.Pool), published(func(context.Context) error { return nil }), collectorScratchFunc(func(context.Context) error {
			t.Error("sweep before serving")
			return nil
		}), nil, make(chan time.Time), notLost(t))
		if err := m.Prepare(t.Context(), make(chan struct{})); err != nil {
			t.Fatal(err)
		}
		if err := m.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
	})
}
