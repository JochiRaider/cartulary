package maintenance

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

// fakeTicker is a cadence the test drives: each tick is a send on ticks.
type fakeTicker struct {
	ticks    chan time.Time
	interval atomic.Int64
	started  chan struct{}
	stopped  atomic.Bool
}

func newFakeTicker() *fakeTicker {
	return &fakeTicker{ticks: make(chan time.Time), started: make(chan struct{})}
}

func (f *fakeTicker) ticker(interval time.Duration) (<-chan time.Time, func()) {
	f.interval.Store(int64(interval))
	close(f.started)
	return f.ticks, func() { f.stopped.Store(true) }
}

const testWait = 5 * time.Second

func waitFor(t *testing.T, signal <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(testWait):
		t.Fatalf("timed out waiting for %s", what)
	}
}

// TestLoopRunsAfterServingAndReportsLoss_Unit holds the maintenance loop's
// contract: no run before the serving gate opens, runs one per tick, Close
// cancels the active run and joins it, and a panic or an unasked return is
// reported as loss of the component.
func TestLoopRunsAfterServingAndReportsLoss_Unit(t *testing.T) {
	t.Run("construction requires every option", func(t *testing.T) {
		complete := LoopOptions{Interval: time.Minute, Run: func(context.Context) {}, Lost: func() {}, Ticker: SystemTicker}
		for name, mutate := range map[string]func(*LoopOptions){
			"zero interval":     func(options *LoopOptions) { options.Interval = 0 },
			"negative interval": func(options *LoopOptions) { options.Interval = -time.Second },
			"no run":            func(options *LoopOptions) { options.Run = nil },
			"no lost":           func(options *LoopOptions) { options.Lost = nil },
			"no ticker":         func(options *LoopOptions) { options.Ticker = nil },
		} {
			options := complete
			mutate(&options)
			if _, err := NewLoop(options); err == nil {
				t.Fatalf("%s: NewLoop succeeded", name)
			}
		}
		loop, err := NewLoop(complete)
		if err != nil || loop.Interval() != time.Minute {
			t.Fatalf("NewLoop(complete) = %v, %v", loop, err)
		}
		if err := loop.Start(context.Background(), nil); err == nil {
			t.Fatal("Start without a serving gate succeeded")
		}
	})

	t.Run("runs once per tick after the serving gate opens, then closes without loss", func(t *testing.T) {
		ticker := newFakeTicker()
		runs := make(chan struct{})
		var lost atomic.Int32
		loop, err := NewLoop(LoopOptions{Interval: time.Minute, Run: func(context.Context) { runs <- struct{}{} }, Lost: func() { lost.Add(1) }, Ticker: ticker.ticker})
		if err != nil {
			t.Fatal(err)
		}
		serving := make(chan struct{})
		group := Group{loop}
		if err := group.Start(context.Background(), serving); err != nil {
			t.Fatal(err)
		}
		if err := loop.Start(context.Background(), serving); err != nil {
			t.Fatalf("a second Start = %v, want nil", err)
		}
		select {
		case <-ticker.started:
			t.Fatal("the cadence started before the serving gate opened")
		case <-time.After(20 * time.Millisecond):
		}
		close(serving)
		waitFor(t, ticker.started, "the cadence")
		if got := time.Duration(ticker.interval.Load()); got != time.Minute {
			t.Fatalf("cadence interval = %s, want 1m", got)
		}
		for range 2 {
			ticker.ticks <- time.Now()
			waitFor(t, runs, "a run")
		}
		if err := group.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
		if lost.Load() != 0 || !ticker.stopped.Load() {
			t.Fatalf("after Close: lost %d times, cadence stopped %v", lost.Load(), ticker.stopped.Load())
		}
		if err := loop.Start(context.Background(), serving); err == nil {
			t.Fatal("a closed loop restarted")
		}
	})

	t.Run("Close cancels the active run and joins it", func(t *testing.T) {
		ticker := newFakeTicker()
		running, ended := make(chan struct{}), make(chan struct{})
		var lost atomic.Int32
		loop, err := NewLoop(LoopOptions{Interval: time.Minute, Lost: func() { lost.Add(1) }, Ticker: ticker.ticker, Run: func(ctx context.Context) {
			close(running)
			<-ctx.Done()
			close(ended)
		}})
		if err != nil {
			t.Fatal(err)
		}
		serving := make(chan struct{})
		close(serving)
		group := Group{loop}
		if err := group.Start(context.Background(), serving); err != nil {
			t.Fatal(err)
		}
		waitFor(t, ticker.started, "the cadence")
		ticker.ticks <- time.Now()
		waitFor(t, running, "the run")
		closeCtx, cancel := context.WithTimeout(context.Background(), testWait)
		defer cancel()
		if err := group.Close(closeCtx); err != nil {
			t.Fatal(err)
		}
		waitFor(t, ended, "the cancelled run")
		if lost.Load() != 0 {
			t.Fatalf("a closed loop reported loss %d times", lost.Load())
		}
	})

	t.Run("Close before the serving gate opens runs nothing and reports no loss", func(t *testing.T) {
		ticker := newFakeTicker()
		var lost, runs atomic.Int32
		loop, err := NewLoop(LoopOptions{Interval: time.Minute, Run: func(context.Context) { runs.Add(1) }, Lost: func() { lost.Add(1) }, Ticker: ticker.ticker})
		if err != nil {
			t.Fatal(err)
		}
		group := Group{loop}
		if err := group.Start(context.Background(), make(chan struct{})); err != nil {
			t.Fatal(err)
		}
		if err := group.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
		select {
		case <-ticker.started:
			t.Fatal("the cadence started though the gate never opened")
		default:
		}
		if lost.Load() != 0 || runs.Load() != 0 {
			t.Fatalf("lost %d, runs %d; want 0, 0", lost.Load(), runs.Load())
		}
	})

	for _, loss := range []struct {
		name  string
		run   func(context.Context)
		close bool
	}{
		{name: "a panicking run is loss of the component", run: func(context.Context) { panic("maintenance test panic") }},
		{name: "a cadence that ends unasked is loss of the component", run: func(context.Context) {}, close: true},
	} {
		t.Run(loss.name, func(t *testing.T) {
			ticker := newFakeTicker()
			lost := make(chan struct{})
			var reports atomic.Int32
			loop, err := NewLoop(LoopOptions{Interval: time.Minute, Run: loss.run, Ticker: ticker.ticker, Lost: func() {
				if reports.Add(1) == 1 {
					close(lost)
				}
			}})
			if err != nil {
				t.Fatal(err)
			}
			serving := make(chan struct{})
			close(serving)
			if err := loop.Start(context.Background(), serving); err != nil {
				t.Fatal(err)
			}
			waitFor(t, ticker.started, "the cadence")
			if loss.close {
				close(ticker.ticks)
			} else {
				ticker.ticks <- time.Now()
			}
			waitFor(t, lost, "the loss report")
			joinCtx, cancel := context.WithTimeout(context.Background(), testWait)
			defer cancel()
			if err := (Group{loop}).Close(joinCtx); err != nil {
				t.Fatal(err)
			}
			if reports.Load() != 1 || !ticker.stopped.Load() {
				t.Fatalf("loss reported %d times, cadence stopped %v; want 1, true", reports.Load(), ticker.stopped.Load())
			}
		})
	}

	t.Run("a join that outlasts its context returns the context error", func(t *testing.T) {
		ticker := newFakeTicker()
		running, release := make(chan struct{}), make(chan struct{})
		loop, err := NewLoop(LoopOptions{Interval: time.Minute, Lost: func() {}, Ticker: ticker.ticker, Run: func(context.Context) {
			close(running)
			<-release
		}})
		if err != nil {
			t.Fatal(err)
		}
		serving := make(chan struct{})
		close(serving)
		if err := loop.Start(context.Background(), serving); err != nil {
			t.Fatal(err)
		}
		waitFor(t, ticker.started, "the cadence")
		ticker.ticks <- time.Now()
		waitFor(t, running, "the run")
		joinCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		if err := (Group{loop}).Close(joinCtx); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Close with a run that ignores cancellation = %v, want DeadlineExceeded", err)
		}
		close(release)
		if err := (Group{loop}).Close(context.Background()); err != nil {
			t.Fatal(err)
		}
	})
}
