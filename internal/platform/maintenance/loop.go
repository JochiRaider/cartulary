// Package maintenance runs an owner's periodic upkeep once the server serves.
package maintenance

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Ticker supplies a cadence: a channel that ticks at the interval and a
// function that stops it.
type Ticker func(time.Duration) (<-chan time.Time, func())

// SystemTicker is the production cadence, a time.Ticker.
func SystemTicker(interval time.Duration) (<-chan time.Time, func()) {
	ticker := time.NewTicker(interval)
	return ticker.C, ticker.Stop
}

// LoopOptions names one periodic task.
type LoopOptions struct {
	Interval time.Duration
	// Run performs one pass and reports its own outcome. A failed pass is not
	// loss of the component; the next tick runs it again.
	Run func(context.Context)
	// Lost reports a loop that panicked or returned without being closed.
	Lost   func()
	Ticker Ticker
}

// Loop runs one task on a fixed cadence after the serving gate opens. Runs
// never overlap: a tick that arrives during a run is held as at most one
// pending tick. A panic, or a return that Close did not ask for, is loss of
// the component.
type Loop struct {
	interval time.Duration
	run      func(context.Context)
	lost     func()
	ticker   Ticker

	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
	closed bool
}

func NewLoop(options LoopOptions) (*Loop, error) {
	if options.Interval <= 0 || options.Run == nil || options.Lost == nil || options.Ticker == nil {
		return nil, errors.New("maintenance: incomplete loop options")
	}
	return &Loop{interval: options.Interval, run: options.Run, lost: options.Lost, ticker: options.Ticker}, nil
}

// Interval reports the loop's cadence.
func (l *Loop) Interval() time.Duration { return l.interval }

// Start installs the loop. No run starts before the serving gate opens.
// Starting a started loop does nothing; a closed loop does not restart.
func (l *Loop) Start(ctx context.Context, serving <-chan struct{}) error {
	if serving == nil {
		return errors.New("maintenance: serving gate is required")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return errors.New("maintenance: loop closed")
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

func (l *Loop) loop(ctx context.Context, done chan<- struct{}, serving <-chan struct{}) {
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

// stop closes the loop and cancels its active run without waiting for it.
func (l *Loop) stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = true
	if l.cancel != nil {
		l.cancel()
	}
}

func (l *Loop) join(ctx context.Context) error {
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

// Group starts and closes an owner's loops together.
type Group []*Loop

// Start installs every loop behind the serving gate.
func (g Group) Start(ctx context.Context, serving <-chan struct{}) error {
	for _, loop := range g {
		if err := loop.Start(ctx, serving); err != nil {
			return err
		}
	}
	return nil
}

// Close cancels every active run, then joins every loop.
func (g Group) Close(ctx context.Context) error {
	for _, loop := range g {
		loop.stop()
	}
	var result error
	for _, loop := range g {
		result = errors.Join(result, loop.join(ctx))
	}
	return result
}
