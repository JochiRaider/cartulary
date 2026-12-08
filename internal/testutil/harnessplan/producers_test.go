package harnessplan

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestOperationsWaitForTheirProducers(t *testing.T) {
	execution := func(kind string, prerequisites ...string) json.RawMessage {
		data, _ := json.Marshal(map[string]any{"type": kind, "prerequisites": prerequisites})
		return data
	}
	owner := Owner{Operations: map[string]Operation{
		"harness.frontend_install": {Execution: execution("artifact_binding", "$(FRONTEND_INSTALL_RECEIPT)")},
		"harness.bootstrap":        {Execution: execution("installation", "$(FRONTEND_INSTALL_RECEIPT)")},
		"harness.lint":             {Execution: execution("step_command", "$(NODE_BIN)", "$(FRONTEND_INSTALL_RECEIPT)")},
		"harness.wrapper":          {Execution: execution("step_command", "$(NODE_BIN)")},
	}}
	compile := func(units ...*Unit) error {
		c := &compiler{in: &Inputs{Owner: owner}, units: map[string]*Unit{}}
		for _, unit := range units {
			c.units[unit.ID] = unit
		}
		return c.waitForProducers()
	}
	producer := &Unit{ID: "operation:harness.frontend_install"}
	// A user waits for the producer directly or through another unit; an
	// installation and the producer itself make their own artifacts.
	if err := compile(producer, &Unit{ID: "operation:harness.lint", Needs: []string{"operation:harness.frontend_install"}}); err != nil {
		t.Fatal(err)
	}
	if err := compile(producer, &Unit{ID: "operation:harness.wrapper", Needs: []string{"operation:harness.frontend_install"}},
		&Unit{ID: "operation:harness.lint", Needs: []string{"operation:harness.wrapper"}}, &Unit{ID: "operation:harness.bootstrap"}); err != nil {
		t.Fatal(err)
	}
	err := compile(producer, &Unit{ID: "operation:harness.lint"})
	if !errors.Is(err, ErrInput) || !strings.Contains(err.Error(), "operation harness.lint uses $(FRONTEND_INSTALL_RECEIPT) but does not wait for its producer harness.frontend_install") {
		t.Fatalf("an operation that does not wait for its producer: %v", err)
	}
}

// A unit whose closure reaches a generated directory waits for an operation
// that publishes it, whatever its execution names (REQ-362): the reference-pack
// check compiled the server, which embeds the web assets, while their
// publisher rewrote them.
func TestUnitsWaitForTheGeneratedDirectoriesTheyRead(t *testing.T) {
	execution := func(kind string, prerequisites ...string) json.RawMessage {
		data, _ := json.Marshal(map[string]any{"type": kind, "prerequisites": prerequisites})
		return data
	}
	in := &Inputs{Owner: Owner{Operations: map[string]Operation{
		"harness.embedded_web_assets": {Execution: execution("artifact_binding", "$(EMBEDDED_ASSETS)")},
		"harness.toolchain":           {Execution: execution("step_command")},
		"harness.check":               {Execution: execution("step_command", "$(NODE_BIN)")},
	}}}
	digest := "sha256:closure"
	found := closures{generated: map[string][]string{digest: {"web/generated"}}, publishers: map[string]string{"web/generated": "EMBEDDED_ASSETS"}}
	check := func(found closures, units ...*Unit) error {
		graph := &Graph{Units: map[string]*Unit{}}
		for _, unit := range units {
			graph.Units[unit.ID] = unit
		}
		facts := []CacheFact{{UnitID: "operation:harness.check", Eligible: true, DependencyDigest: &digest}}
		return waitForGenerated(in, graph, facts, found)
	}
	publisher := &Unit{ID: "operation:harness.embedded_web_assets"}
	// The reader waits for the publisher directly or through another unit.
	if err := check(found, publisher, &Unit{ID: "operation:harness.check", Needs: []string{"operation:harness.embedded_web_assets"}}); err != nil {
		t.Fatal(err)
	}
	if err := check(found, publisher, &Unit{ID: "operation:harness.toolchain", Needs: []string{"operation:harness.embedded_web_assets"}},
		&Unit{ID: "operation:harness.check", Needs: []string{"operation:harness.toolchain"}}); err != nil {
		t.Fatal(err)
	}
	// A reader that does not wait fails planning, though its execution names
	// no artifact of the publisher's.
	err := check(found, publisher, &Unit{ID: "operation:harness.toolchain"}, &Unit{ID: "operation:harness.check", Needs: []string{"operation:harness.toolchain"}})
	if !errors.Is(err, ErrInput) || !strings.Contains(err.Error(), "unit operation:harness.check reads the generated directory web/generated but does not wait for its publisher harness.embedded_web_assets") {
		t.Fatalf("a reader that does not wait for the publisher: %v", err)
	}
	// So does a directory no operation publishes.
	unpublished := closures{generated: found.generated, publishers: map[string]string{"web/generated": "ELSEWHERE"}}
	err = check(unpublished, publisher, &Unit{ID: "operation:harness.check", Needs: []string{"operation:harness.embedded_web_assets"}})
	if !errors.Is(err, ErrInput) || !strings.Contains(err.Error(), "reads the generated directory web/generated, which no operation publishes") {
		t.Fatalf("an unpublished directory: %v", err)
	}
	// A closure without generated directories asks nothing.
	if err := check(closures{}, &Unit{ID: "operation:harness.check"}); err != nil {
		t.Fatal(err)
	}
}
