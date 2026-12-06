package reference_data

import (
	"context"
	"errors"
	"sync"
	"time"
)

const (
	// collectionTimeout bounds one collection sweep, before serving and on
	// each periodic tick.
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
// collection and the integrity scan. Each runs in its own loop. A failed run
// reports its own operation result and is retried at the next tick; it is not
// loss of the component and does not change readiness.
type Maintenance struct {
	collector *ObjectCollector
	loops     []*maintenanceLoop
}

// Maintenance builds the runtime's upkeep. The caller sweeps once before
// serving, prepares the loops with the serving gate and closes them before the
// dependencies the runtime borrows.
func (r *Runtime) Maintenance(options MaintenanceOptions) (*Maintenance, error) {
	if options.ComponentLost == nil {
		return nil, errors.New("reference pack: incomplete maintenance dependencies")
	}
	collector, err := NewObjectCollector(r.operations.pool, options.Storage, options.Workspaces, r.operations.observer)
	if err != nil {
		return nil, err
	}
	m := &Maintenance{collector: collector}
	m.loops = []*maintenanceLoop{
		m.collectionLoop(options.ComponentLost),
		newMaintenanceLoop(integrityScanInterval, func(ctx context.Context) { _ = r.integrity.scanRetainedVersions(ctx) }, options.ComponentLost),
	}
	return m, nil
}

func (m *Maintenance) collectionLoop(lost func()) *maintenanceLoop {
	return newMaintenanceLoop(collectionInterval, func(ctx context.Context) { _ = m.Sweep(ctx) }, lost)
}

// Sweep runs one collection sweep within its budget. The serving runtime calls
// it once before readiness, where a failure fails startup.
func (m *Maintenance) Sweep(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, collectionTimeout)
	defer cancel()
	return m.collector.Sweep(ctx)
}

// Prepare installs the loops. None runs before the serving gate opens.
func (m *Maintenance) Prepare(ctx context.Context, serving <-chan struct{}) error {
	for _, loop := range m.loops {
		if err := loop.start(ctx, serving); err != nil {
			return err
		}
	}
	return nil
}

// Close cancels active runs and joins every loop.
func (m *Maintenance) Close(ctx context.Context) error {
	var result error
	for _, loop := range m.loops {
		loop.cancelRun()
	}
	for _, loop := range m.loops {
		result = errors.Join(result, loop.join(ctx))
	}
	return result
}

// maintenanceLoop runs one task on a fixed cadence after the serving gate
// opens. Runs never overlap: a tick that arrives during a run is held as at
// most one pending tick. The task reports its own outcome. A panic, or a
// return that Close did not ask for, is loss of the component.
type maintenanceLoop struct {
	interval time.Duration
	run      func(context.Context)
	lost     func()
	ticker   func(time.Duration) (<-chan time.Time, func())

	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
	closed bool
}

func newMaintenanceLoop(interval time.Duration, run func(context.Context), lost func()) *maintenanceLoop {
	return &maintenanceLoop{interval: interval, run: run, lost: lost, ticker: func(interval time.Duration) (<-chan time.Time, func()) {
		ticker := time.NewTicker(interval)
		return ticker.C, ticker.Stop
	}}
}

func (l *maintenanceLoop) start(ctx context.Context, serving <-chan struct{}) error {
	if serving == nil {
		return errors.New("reference pack: maintenance serving gate is required")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return errors.New("reference pack: maintenance closed")
	}
	if l.done != nil {
		return nil
	}
	run, cancel := context.WithCancel(ctx)
	l.cancel = cancel
	l.done = make(chan struct{})
	go l.loop(run, l.done, serving)
	return nil
}

func (l *maintenanceLoop) loop(ctx context.Context, done chan<- struct{}, serving <-chan struct{}) {
	asked := false
	defer close(done)
	defer func() {
		if recovered := recover(); recovered != nil || !asked {
			l.lost()
		}
	}()
	select {
	case <-ctx.Done():
		asked = true
		return
	case <-serving:
	}
	if ctx.Err() != nil {
		asked = true
		return
	}
	ticks, stop := l.ticker(l.interval)
	defer stop()
	for {
		select {
		case <-ctx.Done():
			asked = true
			return
		case _, open := <-ticks:
			if !open {
				return
			}
			if ctx.Err() != nil {
				asked = true
				return
			}
			l.run(ctx)
		}
	}
}

func (l *maintenanceLoop) cancelRun() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = true
	if l.cancel != nil {
		l.cancel()
	}
}

func (l *maintenanceLoop) join(ctx context.Context) error {
	l.mu.Lock()
	done := l.done
	l.mu.Unlock()
	if done == nil {
		return nil
	}
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
