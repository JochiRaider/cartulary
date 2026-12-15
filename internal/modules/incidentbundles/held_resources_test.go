package incidentbundles

import (
	"context"
	"errors"
	"testing"
	"time"
)

// testHeldReleaseTimeout proves release bounds cleanup: it runs outside the
// attempt's cancellation, a release that blocks ends at the timeout, and the
// releases held before it are still called.
func testHeldReleaseTimeout(t *testing.T) {
	var held heldResources
	var earlierRan bool
	held.hold("earlier", func(ctx context.Context) error {
		earlierRan = true
		return nil
	})
	var blocked error
	held.hold("blocking", func(ctx context.Context) error {
		<-ctx.Done()
		blocked = ctx.Err()
		return blocked
	})
	attempt, cancel := context.WithCancel(t.Context())
	cancel()
	started := time.Now()
	held.release(attempt, 20*time.Millisecond)
	if !errors.Is(blocked, context.DeadlineExceeded) {
		t.Fatalf("a blocking release ended with %v, want the timeout", blocked)
	}
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Fatalf("release ran %s past a 20ms timeout", elapsed)
	}
	if !earlierRan || len(held.held) != 0 {
		t.Fatalf("earlier release ran=%v, still held=%d", earlierRan, len(held.held))
	}
}
