package harnessplan

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// artifactProducers reads every operation's execution and names, for each
// artifact binding, the artifact_binding operations whose prerequisites
// produce it, in ID order.
func (in *Inputs) artifactProducers() (map[string]operationExecution, map[string][]string, error) {
	executions := map[string]operationExecution{}
	producers := map[string][]string{}
	for _, id := range slices.Sorted(maps.Keys(in.Owner.Operations)) {
		var e operationExecution
		if err := json.Unmarshal(in.Owner.Operations[id].Execution, &e); err != nil {
			return nil, nil, fmt.Errorf("%w: operation %s execution: %v", ErrInput, id, err)
		}
		executions[id] = e
		if e.Type == "artifact_binding" {
			for _, binding := range e.Prerequisites {
				producers[binding] = append(producers[binding], id)
			}
		}
	}
	return executions, producers, nil
}

// needsAncestry returns, for a unit, every unit it waits for directly or
// through its needs.
func needsAncestry(units map[string]*Unit) func(id string) map[string]bool {
	ancestors := map[string]map[string]bool{}
	var walk func(id string) map[string]bool
	walk = func(id string) map[string]bool {
		if known, ok := ancestors[id]; ok {
			return known
		}
		set := map[string]bool{}
		ancestors[id] = set
		if unit := units[id]; unit != nil {
			for _, need := range unit.Needs {
				set[need] = true
				for ancestor := range walk(need) {
					set[ancestor] = true
				}
			}
		}
		return set
	}
	return walk
}

// waitForProducers checks that every operation unit waits, directly or
// through its needs, for the unit that produces each artifact its execution
// names (P6-5). The command entry produces only the harness runtime it
// launches; the graph alone produces everything its units use, so an
// operation that names an artifact without waiting for its producer would
// run before the artifact exists.
func (c *compiler) waitForProducers() error {
	executions, producers, err := c.in.artifactProducers()
	if err != nil {
		return err
	}
	waits := needsAncestry(c.units)
	for _, unitID := range slices.Sorted(maps.Keys(c.units)) {
		id, ok := cutOperation(unitID)
		if !ok || executions[id].Type == "artifact_binding" || executions[id].Type == "installation" {
			continue
		}
		ancestors := waits(unitID)
		for _, binding := range executions[id].Prerequisites {
			candidates := producers[binding]
			if len(candidates) == 0 || slices.Contains(candidates, id) {
				continue
			}
			if !slices.ContainsFunc(candidates, func(producer string) bool { return ancestors["operation:"+producer] }) {
				return fmt.Errorf("%w: operation %s uses %s but does not wait for its producer %s", ErrInput, id, binding, strings.Join(candidates, " or "))
			}
		}
	}
	return nil
}

// waitForGenerated checks that every unit whose closure reaches a generated
// directory waits, directly or through its needs, for an operation that
// publishes it (REQ-362). No source snapshot holds a generated directory: the
// run's publisher writes it, so a unit that starts first reads what an earlier
// run left there, or a directory the publisher is rewriting. The closure, not
// the execution, says what a unit reads: a unit reaches a directory through a
// Go package it compiles although its execution names no artifact. A
// directory no operation publishes fails as well.
func waitForGenerated(in *Inputs, graph *Graph, facts []CacheFact, found closures) error {
	_, producers, err := in.artifactProducers()
	if err != nil {
		return err
	}
	waits := needsAncestry(graph.Units)
	for _, fact := range facts {
		if !fact.Eligible {
			continue
		}
		id, operation := cutOperation(fact.UnitID)
		for _, directory := range found.generated[*fact.DependencyDigest] {
			candidates := producers["$("+found.publishers[directory]+")"]
			if len(candidates) == 0 {
				return fmt.Errorf("%w: unit %s reads the generated directory %s, which no operation publishes", ErrInput, fact.UnitID, directory)
			}
			ancestors := waits(fact.UnitID)
			if !slices.ContainsFunc(candidates, func(producer string) bool {
				return operation && producer == id || ancestors["operation:"+producer]
			}) {
				return fmt.Errorf("%w: unit %s reads the generated directory %s but does not wait for its publisher %s", ErrInput, fact.UnitID, directory, strings.Join(candidates, " or "))
			}
		}
	}
	return nil
}
