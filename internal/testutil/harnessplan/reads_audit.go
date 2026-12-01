package harnessplan

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// What a reads directive adds to keys (G97). The read boundary proves a key
// is not too narrow: a unit that reads what its key leaves out is refused.
// Nothing proves a key is not too wide. The reads audit asks that of one
// declaration at a time: it plans again with one path of one directive left
// out and compares the closures. A path that changes no closure is
// redundant. One that changes some is a candidate: only running those units
// inside the narrower boundary tells whether anything still reads it.

// Findings of the planning half of the audit.
const (
	// FindingUnobeyed is a directive no closure follows. The code that
	// carries it runs only in units that are not confined, or in units keyed
	// on the whole snapshot, which hold every file whatever is declared.
	FindingUnobeyed = "unobeyed"
	// FindingRedundant is a path that changes no closure when left out:
	// every file it names is held for another reason.
	FindingRedundant = "redundant"
	// FindingCandidate is a path some closure holds files only because of.
	FindingCandidate = "candidate"
)

// DirectiveEffect is what one path of one reads directive adds to a plan's
// keys.
type DirectiveEffect struct {
	Directive
	// Files is how many snapshot files the path names.
	Files   int    `json:"files"`
	Finding string `json:"finding"`
	// Units are the confined units whose closure loses a file when the path
	// is left out, Rows the rows they run, and EstimatedWorkMS their
	// estimated work.
	Units           int   `json:"units"`
	Rows            int   `json:"rows"`
	EstimatedWorkMS int64 `json:"estimated_work_ms"`
	// Added is how many closure members the path alone accounts for, summed
	// over those units: a file held by three units counts three times.
	Added int `json:"added"`
	// Unconfined are the units outside the read boundary whose closure the
	// path would widen: their results are never reused, so no key holds it,
	// and an audit run cannot say whether they read it.
	Unconfined int `json:"unconfined"`
	// RowIDs are the rows of those units, which an audit run selects.
	RowIDs []string `json:"-"`
}

// planningState is what a plan's closures were computed from, kept so the
// reads audit can compute them again with a directive left out.
type planningState struct {
	root    string
	in      *Inputs
	context CacheContext
	memoize bool
}

// without is a planner over the same snapshot that leaves one directive path
// out. It shares what does not depend on directives: the file scans, the Go
// command's answers and the snapshot's encoded entries.
func (p *cachePlanner) without(directive Directive) *cachePlanner {
	return &cachePlanner{root: p.root, in: p.in, source: p.source, context: p.context, closures: map[string]closure{}, itemClosures: map[string]closure{}, entries: p.entries,
		runners: map[string]runnerClosure{}, modules: map[string]moduleSet{}, workspaces: p.workspaces, scans: p.scans, packages: p.packages,
		suppressed: map[Directive]bool{directive: true}}
}

// directives lists every path of every reads directive in the snapshot's Go,
// JavaScript and TypeScript files, in file order.
func (p *cachePlanner) directives() ([]Directive, error) {
	var found []Directive
	for _, input := range p.source {
		if input.Kind != "file" || !strings.HasSuffix(input.Path, ".go") && !nodeModule(input.Path) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(p.root, filepath.FromSlash(input.Path)))
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %v", ErrPlan, input.Path, err)
		}
		if !bytes.Contains(data, []byte("//cartulary:reads")) {
			continue
		}
		for _, match := range readsDirective.FindAllStringSubmatch(string(data), -1) {
			for _, read := range strings.Fields(match[1]) {
				if directive := (Directive{File: input.Path, Path: read}); !slices.Contains(found, directive) {
					found = append(found, directive)
				}
			}
		}
	}
	return found, nil
}

// widens reports whether the path a variant planner leaves out would be in
// the closure of a unit that has none: a Go or Vitest unit whose result is
// never reused. Its closure is composed as a confined unit's would be.
func (p *cachePlanner) widens(variant *cachePlanner, unit *Unit, file int) bool {
	if len(unit.RowBindings) == 0 {
		return false
	}
	runner := unit.RowBindings[0].Runner
	index := slices.IndexFunc(p.in.Cache.Profiles, func(c CacheProfile) bool {
		return c.DependencyStrategy == "unit_aware" && slices.Contains(c.RunnerTypes, runner)
	})
	if index < 0 {
		return false
	}
	profile := &p.in.Cache.Profiles[index]
	base, err := p.unitClosure(profile, unit)
	if err != nil {
		return false
	}
	if position := sort.SearchInts(base.indices, file); position == len(base.indices) || base.indices[position] != file {
		return false
	}
	narrowed, err := variant.unitClosure(profile, unit)
	return err == nil && narrowed.digest != base.digest
}

// ReadsEffects reports, for every path of every reads directive in the
// plan's source snapshot, what leaving it out does to the closures of the
// plan's confined units. It plans; it runs nothing. The plan must have been
// prepared in this process.
func (plan *Plan) ReadsEffects() ([]DirectiveEffect, error) {
	state := plan.planning
	if state == nil {
		return nil, fmt.Errorf("%w: the reads audit needs a plan prepared in this process", ErrPlan)
	}
	// The comparison starts from the plan with every directive followed.
	context := state.context
	context.Suppressed = nil
	p := newCachePlanner(state.root, state.in, plan.SourceInputs, context, state.memoize)
	defer p.save()
	p.obeyed = map[Directive]bool{}
	units := plan.Graph.Sorted()
	facts, base, err := p.facts(plan.Graph)
	if err != nil {
		return nil, err
	}
	declared, err := p.directives()
	if err != nil {
		return nil, err
	}
	effects := make([]DirectiveEffect, 0, len(declared))
	for _, directive := range declared {
		effect := DirectiveEffect{Directive: directive, Finding: FindingUnobeyed, RowIDs: []string{}}
		named := p.newMembers(0)
		if safeRelative(directive.Path) {
			p.under(directive.Path, named, reached)
		}
		effect.Files = named.size()
		file, held := p.index(directive.File)
		if !p.obeyed[directive] || !held {
			effects = append(effects, effect)
			continue
		}
		effect.Finding = FindingRedundant
		variant := p.without(directive)
		for i, fact := range facts {
			if !fact.Eligible {
				if p.widens(variant, units[i], file) {
					effect.Unconfined++
				}
				continue
			}
			// Only a unit whose closure holds the file that carries the
			// directive can follow it.
			closure := base.inputs[*fact.DependencyDigest]
			if position := sort.SearchInts(closure, file); position == len(closure) || closure[position] != file {
				continue
			}
			narrowed, without, err := variant.fact(units[i])
			if err != nil {
				return nil, err
			}
			if !narrowed.Eligible || *narrowed.DependencyDigest == *fact.DependencyDigest {
				continue
			}
			effect.Finding = FindingCandidate
			effect.Units++
			effect.EstimatedWorkMS += units[i].EstimatedWorkMS
			effect.Added += len(closure) - len(without.indices)
			for _, binding := range units[i].RowBindings {
				effect.RowIDs = append(effect.RowIDs, binding.RowID)
			}
		}
		effect.RowIDs = dedupe(effect.RowIDs)
		effect.Rows = len(effect.RowIDs)
		effects = append(effects, effect)
	}
	return effects, nil
}
