package reference_data

import (
	"context"
	"errors"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/maintenance"
)

const (
	// collectionTimeout bounds one collection sweep, at the start of a process
	// and on each periodic tick.
	collectionTimeout = 30 * time.Second
	// collectionInterval is the collection cadence once serving starts.
	collectionInterval = time.Minute
	// integrityScanInterval is the integrity-scan cadence once serving starts.
	integrityScanInterval = time.Hour
)

// MaintenanceOptions names what Reference Pack upkeep needs beyond the
// runtime.
type MaintenanceOptions struct {
	// Storage is the runtime's storage seen through its collection port.
	Storage CollectionStorage
	// Workspaces reconciles abandoned scratch before each collection sweep.
	Workspaces WorkspaceReconciler
	// ComponentLost reports a maintenance loop that panicked or returned
	// without being closed.
	ComponentLost func()
}

// Maintenance is the serving runtime's private Reference Pack upkeep: object
// and index-generation collection, and the integrity scan. Each runs in its own loop. A failed run
// reports its own operation result and is retried at the next tick; it is not
// loss of the component and does not change readiness.
type Maintenance struct {
	collector *objectCollector
	loops     maintenance.Group
}

// Maintenance builds the runtime's upkeep. The caller runs SweepObjects once
// before serving, prepares the loops with the serving gate and closes them
// before the dependencies the runtime borrows.
func (r *Runtime) Maintenance(options MaintenanceOptions) (*Maintenance, error) {
	if options.ComponentLost == nil {
		return nil, errors.New("reference pack: incomplete maintenance dependencies")
	}
	collector, err := newObjectCollector(r.operations.pool, options.Storage, options.Workspaces, r.operations.observer)
	if err != nil {
		return nil, err
	}
	m := &Maintenance{collector: collector}
	collection, err := m.collectionLoop(options.ComponentLost, maintenance.SystemTicker)
	if err != nil {
		return nil, err
	}
	integrity, err := maintenance.NewLoop(maintenance.LoopOptions{
		Interval: integrityScanInterval,
		Run:      func(ctx context.Context) { _ = r.integrity.scanRetainedVersions(ctx) },
		Lost:     options.ComponentLost,
		Ticker:   maintenance.SystemTicker,
	})
	if err != nil {
		return nil, err
	}
	m.loops = maintenance.Group{collection, integrity}
	return m, nil
}

func (m *Maintenance) collectionLoop(lost func(), ticker maintenance.Ticker) (*maintenance.Loop, error) {
	return maintenance.NewLoop(maintenance.LoopOptions{
		Interval: collectionInterval,
		Run:      func(ctx context.Context) { _ = m.collector.servingSweep(ctx) },
		Lost:     lost,
		Ticker:   ticker,
	})
}

// Prepare installs the loops. None runs before the serving gate opens.
func (m *Maintenance) Prepare(ctx context.Context, serving <-chan struct{}) error {
	return m.loops.Start(ctx, serving)
}

// Close cancels active runs and joins every loop.
func (m *Maintenance) Close(ctx context.Context) error {
	return m.loops.Close(ctx)
}
