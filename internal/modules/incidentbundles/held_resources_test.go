package incidentbundles

import (
	"context"
	"errors"
	"testing"
	"time"
)

// testHeldReleaseTimeout proves release bounds cleanup: it runs outside the
// attempt's cancellation, a release that blocks ends at the timeout with the
// context's error, and the releases held before it are still called.
func testHeldReleaseTimeout(t *testing.T) {
	var held heldResources
	var earlierRan bool
	held.hold("earlier", func(ctx context.Context) error {
		earlierRan = true
		return nil
	})
	held.hold("blocking", func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})
	attempt, cancel := context.WithCancel(t.Context())
	cancel()
	started := time.Now()
	err := held.release(attempt, 20*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("release of a blocking resource = %v, want the timeout", err)
	}
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Fatalf("release ran %s past a 20ms timeout", elapsed)
	}
	if !earlierRan || len(held.held) != 0 {
		t.Fatalf("earlier release ran=%v, still held=%d", earlierRan, len(held.held))
	}
}
