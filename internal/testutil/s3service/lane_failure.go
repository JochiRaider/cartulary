package s3service

import (
	"errors"

	"github.com/JochiRaider/cartulary/internal/testutil/s3test"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
	"github.com/JochiRaider/cartulary/internal/testutil/testcontainersx"
)

// laneReadinessError is a client readiness failure of a lane this package
// started, with the facts only the lane's owner can read: whether the store's
// port had a listener, what state its container was in, and whether the failed
// lane was removed. The client reports what it saw from outside the container
// and knows none of these. The lane's cleanup is kept apart from the cleanup
// of the client's probe, so neither is read as the other.
type laneReadinessError struct {
	// cause is the failure the client returned.
	cause              error
	laneCleanupOutcome string
	storeListener      string
	containerState     string
	healthState        string
	exitCode           *int
	oomKilled          *bool
}

// inLane marks a client readiness failure as one of an owned lane, so the
// lane's facts can be recorded beside it. Any other error, and none, is
// returned as it came.
func inLane(err error) error {
	if _, present := s3test.ReadinessDiagnosticFromError(err); !present {
		return err
	}
	return &laneReadinessError{cause: err}
}

func (e *laneReadinessError) Error() string {
	if message, present := e.text(); present {
		return message
	}
	return "object-store readiness failed"
}

func (e *laneReadinessError) Unwrap() error { return e.cause }

// text is the client's bounded message followed by the lane facts that were
// recorded. The client rebuilds its message from normalized fields, so
// whatever else the cause wraps stays out of it.
func (e *laneReadinessError) text() (string, bool) {
	message, present := s3test.ReadinessDiagnosticText(e.cause)
	if !present {
		return "", false
	}
	for _, fact := range []struct{ name, value string }{
		{"listener", e.storeListener},
		{"container", e.containerState},
		{"lane_cleanup", e.laneCleanupOutcome},
	} {
		if fact.value != "" {
			message += " " + fact.name + "=" + fact.value
		}
	}
	return message, true
}

// recordLaneCleanup records whether the failed lane's container was
// terminated and settled. The probe's own cleanup outcome stays as the client
// reported it: a lane that never created a probe object has none to clean.
func recordLaneCleanup(err error, cleanupErr error) {
	var failure *laneReadinessError
	if !errors.As(err, &failure) {
		return
	}
	failure.laneCleanupOutcome = "completed"
	if cleanupErr != nil {
		failure.laneCleanupOutcome = "failed"
	}
}

// isRetryableStartupFailure admits one readiness failure to the startup
// retry: the one the client marks replaceable, which is no contact within the
// first-contact bound. Readiness polling after first contact is the terminal
// phase of a started lane and never reaches here.
func isRetryableStartupFailure(err error) bool {
	var failure *laneReadinessError
	if !errors.As(err, &failure) {
		return false
	}
	var disposition testcontainersx.StartupDisposition
	return errors.As(failure.cause, &disposition) && !disposition.RetryForbidden()
}

// ReadinessDiagnosticFromError returns the diagnostic of a readiness failure:
// what the client reported, with the facts of the lane it failed in laid over
// it. A client failure outside an owned lane, such as one of the probe
// namespace's admission, has no lane facts and is returned as the client
// reported it.
func ReadinessDiagnosticFromError(err error) (suiteservices.ObjectStoreReadinessDiagnostic, bool) {
	var failure *laneReadinessError
	if !errors.As(err, &failure) {
		return s3test.ReadinessDiagnosticFromError(err)
	}
	diagnostic, present := s3test.ReadinessDiagnosticFromError(failure.cause)
	if !present {
		return suiteservices.ObjectStoreReadinessDiagnostic{}, false
	}
	diagnostic.LaneCleanupOutcome = failure.laneCleanupOutcome
	diagnostic.ContainerState = failure.containerState
	diagnostic.HealthState = failure.healthState
	diagnostic.StoreListener = failure.storeListener
	diagnostic.ExitCode = failure.exitCode
	diagnostic.OOMKilled = failure.oomKilled
	return diagnostic, true
}

// ReadinessDiagnosticText returns the complete bounded public diagnostic for
// a readiness failure: the client's text, which is rebuilt from normalized
// fields and so carries no Docker endpoint or container identity, followed by
// the lane facts that were recorded.
func ReadinessDiagnosticText(err error) (string, bool) {
	var failure *laneReadinessError
	if !errors.As(err, &failure) {
		return s3test.ReadinessDiagnosticText(err)
	}
	return failure.text()
}
