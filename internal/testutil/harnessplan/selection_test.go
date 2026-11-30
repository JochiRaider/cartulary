package harnessplan

import (
	"errors"
	"slices"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

func TestCommandSelection(t *testing.T) {
	inputs, err := Load(checkout.Root(t))
	if err != nil {
		t.Fatal(err)
	}
	selection := func(command, suite string) Selection {
		t.Helper()
		entry, _ := inputs.TaskSurface.target(command)
		resolved, err := inputs.TaskSurface.resolveInputs(entry, map[string]string{"SUITE": suite, makeInputSources: "SUITE=cli"})
		if err != nil {
			t.Fatal(err)
		}
		chosen, err := inputs.commandSelection(entry, resolved)
		if err != nil {
			t.Fatal(err)
		}
		return chosen
	}
	explicitOnly := func(selection Selection) int {
		count := 0
		for _, id := range selection.Rows {
			if inputs.row(id).AggregatePlacement == "explicit_only" {
				count++
			}
		}
		return count
	}

	t.Run("an explicit selection runs its explicit-only rows", func(t *testing.T) {
		if visual := selection("browser-e2e", "visual"); explicitOnly(visual) == 0 {
			t.Fatalf("the visual suite selects %d rows and none is explicit-only", len(visual.Rows))
		}
	})

	t.Run("any other selection drops explicit-only rows", func(t *testing.T) {
		if integration := selection("test-slice", "backend-integration"); len(integration.Rows) == 0 || explicitOnly(integration) != 0 {
			t.Fatalf("backend integration selects %d rows, %d explicit-only", len(integration.Rows), explicitOnly(integration))
		}
	})

	t.Run("the beyond-check suite selects the reusable work ci runs beyond check", func(t *testing.T) {
		options := Options{CPUTokens: 19, GoEnvironment: testGoEnvironment}
		compile := func(selection Selection) *Graph {
			t.Helper()
			graph, err := Compile(inputs, selection, options)
			if err != nil {
				t.Fatal(err)
			}
			return graph
		}
		aggregate := func(name string) *Graph {
			t.Helper()
			selection, err := inputs.aggregateSelection(name)
			if err != nil {
				t.Fatal(err)
			}
			return compile(selection)
		}
		// A unit is known by its rows, or by its own name when it binds none:
		// rows pack into different units under different selections.
		names := func(unit *Unit) []string {
			if len(unit.RowBindings) == 0 {
				return []string{unit.ID}
			}
			var rows []string
			for _, binding := range unit.RowBindings {
				rows = append(rows, binding.RowID)
			}
			return rows
		}
		held := func(graph *Graph) map[string]bool {
			all := map[string]bool{}
			for _, unit := range graph.Sorted() {
				for _, name := range names(unit) {
					all[name] = true
				}
			}
			return all
		}
		chosen := selection("test-slice", "beyond-check")
		if len(chosen.Rows)+len(chosen.Targets) != 0 {
			t.Fatalf("the suite names %d rows and %d operations before it is settled", len(chosen.Rows), len(chosen.Targets))
		}
		settled, err := inputs.settle(chosen, options)
		if err != nil {
			t.Fatal(err)
		}
		// Host capacity packs rows differently and selects the same work.
		narrow, err := inputs.settle(chosen, Options{CPUTokens: 2, GoEnvironment: testGoEnvironment})
		if err != nil || !slices.Equal(narrow.Rows, settled.Rows) || !slices.Equal(narrow.Targets, settled.Targets) {
			t.Fatalf("the suite's members depend on the host's capacity: %v", err)
		}
		check, ci, slice := held(aggregate("check")), aggregate("ci"), held(compile(settled))
		beyond := 0
		for _, unit := range ci.Sorted() {
			if unit.CachePolicy == "none" {
				continue
			}
			for _, name := range names(unit) {
				if check[name] {
					continue
				}
				beyond++
				if !slice[name] {
					t.Errorf("ci runs %s confined, check does not, and the slice leaves it out", name)
				}
			}
		}
		if beyond == 0 {
			t.Fatal("ci runs nothing reusable beyond check, so the case proves nothing")
		}
		for _, row := range settled.Rows {
			if check[row] || inputs.row(row).AggregatePlacement == "explicit_only" {
				t.Errorf("the slice selects %s, which check holds or no aggregate runs", row)
			}
		}
		for _, operation := range settled.Targets {
			if check["operation:"+operation] {
				t.Errorf("the slice selects %s, which check runs", operation)
			}
		}
		// The release inventory is reached only through an unreusable unit
		// of ci, which no list of ci's own rows and roots would hold.
		if !slices.Contains(settled.Targets, "harness.release_inventory_artifacts") {
			t.Errorf("the slice selects %v, without the release inventory", settled.Targets)
		}
	})

	t.Run("a derived suite has no service-only scope", func(t *testing.T) {
		entry, _ := inputs.TaskSurface.target("test-slice")
		resolved, err := inputs.TaskSurface.resolveInputs(entry, map[string]string{"SUITE": "beyond-check", "SCOPE": "services", makeInputSources: "SUITE=cli SCOPE=cli"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := inputs.commandSelection(entry, resolved); !errors.Is(err, ErrSelection) {
			t.Fatalf("commandSelection = %v, want ErrSelection", err)
		}
	})

	t.Run("a difference names an aggregate above the one it leaves out", func(t *testing.T) {
		for _, difference := range []AggregateDifference{{Aggregate: "check", Beyond: "ci"}, {Aggregate: "ci", Beyond: "ci"}, {Aggregate: "ci", Beyond: "release-check"}} {
			model, err := Load(checkout.Root(t))
			if err != nil {
				t.Fatal(err)
			}
			model.Owner.AggregateDifferences["harness.suite_beyond_check"] = difference
			if err := model.validate(); !errors.Is(err, ErrInput) {
				t.Errorf("validate(%+v) = %v, want ErrInput", difference, err)
			}
		}
		model, err := Load(checkout.Root(t))
		if err != nil {
			t.Fatal(err)
		}
		model.Owner.AggregateDifferences["harness.suite_backend_unit"] = AggregateDifference{Aggregate: "ci", Beyond: "check"}
		if err := model.validate(); !errors.Is(err, ErrInput) {
			t.Errorf("validate = %v for a difference named as a target, want ErrInput", err)
		}
	})

	t.Run("an unknown explicit selection is rejected", func(t *testing.T) {
		model, err := Load(checkout.Root(t))
		if err != nil {
			t.Fatal(err)
		}
		model.Owner.ExplicitSelections = append(model.Owner.ExplicitSelections, "harness.missing")
		if err := model.validate(); !errors.Is(err, ErrInput) {
			t.Fatalf("validate = %v, want ErrInput", err)
		}
	})
}
