package s3service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/s3test"
	dockercontainer "github.com/moby/moby/api/types/container"
)

// A lane's facts are laid over the client's diagnostic and follow the client's
// message; nothing the client reported changes. A client failure outside a
// lane, and an error that is no readiness failure, come back as the client
// package reports them.
func TestReadinessDiagnosticLaysLaneFactsOverTheClientDiagnostic(t *testing.T) {
	noContact := clientFailure(t, (&s3test.Harness{}).WaitFirstContact(expiredContext(t)), "first_contact", "deadline_expired")
	reported, _ := s3test.ReadinessDiagnosticFromError(noContact)
	reportedText, _ := s3test.ReadinessDiagnosticText(noContact)

	t.Run("outside_a_lane", func(t *testing.T) {
		wrapped := fmt.Errorf("admit probe namespace: %w", noContact)
		if got, present := ReadinessDiagnosticFromError(wrapped); !present || !reflect.DeepEqual(got, reported) {
			t.Fatalf("diagnostic = %#v present=%t, want the client's %#v", got, present, reported)
		}
		if got, present := ReadinessDiagnosticText(wrapped); !present || got != reportedText {
			t.Fatalf("text = %q present=%t, want the client's %q", got, present, reportedText)
		}
	})

	t.Run("not_a_readiness_failure", func(t *testing.T) {
		plain := errors.New("container create failed")
		if inLane(plain) != plain || inLane(nil) != nil {
			t.Fatal("an error that is no readiness failure was marked as a lane's")
		}
		if _, present := ReadinessDiagnosticFromError(plain); present {
			t.Fatal("an error that is no readiness failure has a diagnostic")
		}
		if _, present := ReadinessDiagnosticText(plain); present {
			t.Fatal("an error that is no readiness failure has a diagnostic text")
		}
		if isRetryableStartupFailure(plain) {
			t.Fatal("an error that is no readiness failure was admitted to the readiness retry")
		}
	})

	t.Run("before_any_fact", func(t *testing.T) {
		lane := inLane(noContact)
		if got, present := ReadinessDiagnosticFromError(lane); !present || !reflect.DeepEqual(got, reported) {
			t.Fatalf("diagnostic = %#v present=%t, want the client's %#v", got, present, reported)
		}
		if lane.Error() != noContact.Error() || !errors.Is(lane, context.DeadlineExceeded) {
			t.Fatalf("a lane without facts changed the client's failure: %q", lane)
		}
	})

	t.Run("with_lane_facts", func(t *testing.T) {
		const table = "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n" +
			"   0: 00000000:208D 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 31234 1 0000000000000000 100 0 0 10 0\n"
		store := &Store{Container: fakeObjectStoreContainer{
			state: &dockercontainer.State{Status: dockercontainer.StateExited, ExitCode: 137, OOMKilled: true, Health: &dockercontainer.Health{Status: dockercontainer.Unhealthy}},
			exec:  func(context.Context, []string) (int, io.Reader, error) { return 0, strings.NewReader(table), nil },
		}}
		lane := inLane(noContact)
		failure := fmt.Errorf("wait for object-store first contact: %w", lane)
		observeLane(failure, store)
		recordLaneCleanup(failure, nil)

		exitCode, oomKilled := 137, true
		want := reported
		want.StoreListener, want.ContainerState, want.HealthState = "present", "exited", "unhealthy"
		want.ExitCode, want.OOMKilled, want.LaneCleanupOutcome = &exitCode, &oomKilled, "completed"
		if got, present := ReadinessDiagnosticFromError(failure); !present || !reflect.DeepEqual(got, want) {
			t.Fatalf("diagnostic = %#v present=%t, want %#v", got, present, want)
		}
		wantText := reportedText + " listener=present container=exited lane_cleanup=completed"
		if got, present := ReadinessDiagnosticText(failure); !present || got != wantText {
			t.Fatalf("text = %q present=%t, want %q", got, present, wantText)
		}
		if got := lane.Error(); got != wantText {
			t.Fatalf("message = %q, want %q", got, wantText)
		}
		if after, _ := s3test.ReadinessDiagnosticFromError(noContact); !reflect.DeepEqual(after, reported) {
			t.Fatalf("recording lane facts changed what the client reports: %#v", after)
		}

		recordLaneCleanup(failure, errors.New("termination failed"))
		if got, _ := ReadinessDiagnosticFromError(failure); got.LaneCleanupOutcome != "failed" || got.CleanupOutcome != reported.CleanupOutcome {
			t.Fatalf("a failed lane cleanup was not kept apart from the probe's: %#v", got)
		}
	})

	// Only the failure the client marks replaceable reaches the startup retry.
	t.Run("startup_retry", func(t *testing.T) {
		if !isRetryableStartupFailure(fmt.Errorf("attempt: %w", inLane(noContact))) {
			t.Fatal("a container that accepted no connection must be replaceable")
		}
		for outcome, ctx := range map[string]context.Context{"capability_rejected": t.Context(), "cancelled": cancelledContext(t)} {
			terminal := clientFailure(t, (&s3test.Harness{}).WaitFirstContact(ctx), "first_contact", outcome)
			if isRetryableStartupFailure(inLane(terminal)) {
				t.Fatalf("%s before contact must end startup without a replacement", outcome)
			}
		}
		started := clientFailure(t, (&s3test.Harness{}).WaitReady(expiredContext(t)), "initial_lane", "deadline_expired")
		if isRetryableStartupFailure(inLane(started)) {
			t.Fatal("a started lane's readiness expiry must not be replaced")
		}
	})
}
