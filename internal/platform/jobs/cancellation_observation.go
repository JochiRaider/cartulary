package jobs

import (
	"context"
	"time"
)

// cancellationObservationInterval is how often ObserveCancellation reads the
// execution's state.
const cancellationObservationInterval = 250 * time.Millisecond

// ObserveCancellation interrupts an attempt's uncommitted work when the job's
// cancellation is requested or the attempt no longer holds its execution.
// Until stop is called it reads the execution every interval, each read
// bounded by the manager's attempt-operation timeout, and cancels the work
// with ErrCancellationRequested, ErrExecutionLost or the read's own error.
// Observation grants no commit authority: a terminal write still validates
// the execution under the Jobs transaction lock. stop returns once
// observation has ended.
func (m *Manager) ObserveCancellation(ctx context.Context, execution Execution, cancelWork context.CancelCauseFunc) (stop func()) {
	observationCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(cancellationObservationInterval)
		defer ticker.Stop()
		for {
			readCtx, cancelRead := context.WithTimeout(observationCtx, m.policy.AttemptOperationTimeout)
			job, err := m.ObserveExecution(readCtx, execution)
			cancelRead()
			if observationCtx.Err() != nil {
				return
			}
			switch {
			case err != nil:
				cancelWork(err)
				return
			case job.Status == StatusCancelRequested:
				cancelWork(ErrCancellationRequested)
				return
			case job.Status != StatusRunning:
				cancelWork(ErrExecutionLost)
				return
			}
			select {
			case <-observationCtx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return func() { cancel(); <-done }
}
