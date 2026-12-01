package harnessplan

import (
	"cmp"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnesscacheimpact"
	"path"
	"slices"
	"sort"
	"strings"
)

// ImpactSchema identifies a cache-impact report.
const ImpactSchema = harnesscacheimpact.ID

const (
	// impactUnitLimit bounds the units a change-set lists, heaviest first.
	impactUnitLimit = 8
	// impactPathLimit bounds the changed paths named for a listed unit.
	impactPathLimit = 3
	// impactRootLimit bounds the top-level directories named for a change-set.
	impactRootLimit = 16
	// impactOriginLimit bounds the origins a change-set lists, heaviest first.
	impactOriginLimit = 8
	// impactDriverLimit bounds the drivers a summary lists, heaviest first.
	impactDriverLimit = 20
)

// The classes of a change-set (G112): whether it touches source a product
// owner holds for itself.
const (
	ClassNone    = "none"
	ClassHarness = "harness"
	ClassProduct = "product"
)

// ownedOrigins are the origins through which a unit holds source its owner
// owns, as the owner declares it: the packages its rows select, its
// workspaces, the fixture roots its rows declare, and the module and package
// manager manifests that pin what it builds from. Reading a file is not
// owning it, nor is importing code others select: a reads directive, an
// imported package or repository module, a row runner, service helpers, a
// registered root, the whole snapshot and a binary the unit runs are how a
// harness change reaches product units, and they confer no ownership
// (19.19).
var ownedOrigins = map[string]bool{
	OriginSelectedPackage: true, OriginWorkspace: true, OriginFixtureRoot: true, OriginModuleFiles: true, OriginPackageManager: true,
}

// ChangeSet is a named set of repository-relative paths.
type ChangeSet struct {
	Label string
	Paths []string
}

// ImpactReport says, for each change-set, which cache-eligible units of one
// plan would miss and how much estimated work they hold, whether it touches
// source a product owner owns, the longest unit it runs, and what each candidate kind would
// re-run if its results were reused. It comes from the plan's dependency
// closures and its impact analysis alone: nothing is executed and no cache
// record is read. A change-set is applied to the plan as it stands, so a
// path the source snapshot does not hold (documentation, a deleted or an
// ignored file) invalidates nothing and is counted as outside.
type ImpactReport struct {
	SchemaID       string `json:"schema_id"`
	Target         string `json:"target"`
	GraphDigest    string `json:"graph_digest"`
	Units          int    `json:"units"`
	EligibleUnits  int    `json:"eligible_units"`
	EligibleWorkMS int64  `json:"eligible_work_ms"`
	// AlwaysRun are the units whose results are never reused: every
	// change-set runs them.
	AlwaysRunUnits  int           `json:"always_run_units"`
	AlwaysRunWorkMS int64         `json:"always_run_work_ms"`
	LongestAlways   ImpactLongest `json:"longest_always_run"`
	// FreshUnits are the units that would still run on every change-set if
	// every candidate kind were reused: units of no candidate kind and
	// units with a fresh item. LongestFresh is the longest of them, a floor
	// no reuse of today's kinds can lower.
	FreshUnits   int           `json:"fresh_units"`
	FreshWorkMS  int64         `json:"fresh_work_ms"`
	LongestFresh ImpactLongest `json:"longest_fresh"`
	// Candidates are the candidate kinds' totals.
	Candidates []CandidateTotal `json:"candidates"`
	// Window is the window a report over the last product change-sets
	// read; nil for a working tree, a path list or a range.
	Window     *ImpactWindow     `json:"window"`
	ChangeSets []ChangeSetImpact `json:"change_sets"`
	Summary    ImpactSummary     `json:"summary"`
}

// ImpactLongest is the unit with the most estimated work among a set.
type ImpactLongest struct {
	UnitID          string `json:"unit_id"`
	EstimatedWorkMS int64  `json:"estimated_work_ms"`
}

// CandidateTotal is one candidate kind's size in the plan.
type CandidateTotal struct {
	Kind   string `json:"kind"`
	Units  int    `json:"units"`
	Items  int    `json:"items"`
	WorkMS int64  `json:"work_ms"`
	// FreshItems are items no change could spare: visual and measurement
	// cohorts, operations without declared inputs, and closures the planner
	// cannot follow.
	FreshItems int `json:"fresh_items"`
}

// ImpactWindow is the history a window report read: the first-parent
// commits back from HEAD that hold the last ProductChangeSets product
// change-sets, or every commit up to the limit.
type ImpactWindow struct {
	ProductChangeSets int  `json:"product_change_sets"`
	Commits           int  `json:"commits"`
	LimitReached      bool `json:"limit_reached"`
}

// ChangeSetImpact is one change-set's effect on the plan.
type ChangeSetImpact struct {
	Label string `json:"label"`
	Paths int    `json:"paths"`
	// OutsidePaths counts changed paths the source snapshot does not hold.
	OutsidePaths int `json:"outside_paths"`
	// Roots are the top-level directories or files the change-set touches.
	Roots []string `json:"roots"`
	// Class is "product" when the change-set touches a file a product-owned
	// eligible unit holds through an owned origin, "harness" when it reaches
	// units through any closure, eligible or candidate, but no such file, and
	// "none" when it reaches no unit.
	Class string `json:"class"`
	// Reach is "none", "some" or "all" of the eligible units.
	Reach             string `json:"reach"`
	InvalidatedUnits  int    `json:"invalidated_units"`
	InvalidatedWorkMS int64  `json:"invalidated_work_ms"`
	// Longest is the longest unit the change-set runs, invalidated or never
	// reused: a run's wall is at least its estimate.
	Longest ImpactLongest `json:"longest"`
	// Units are the heaviest invalidated units, at most impactUnitLimit.
	Units []ImpactUnit `json:"units"`
	// Origins say why the invalidated units hold the changed paths: for each
	// origin, the units that hold a changed path through it and their
	// estimated work. A unit that holds changed paths through several
	// origins is counted under each. Each origin also says what its leaving
	// the closures would spare: the units whose every changed path it alone
	// brought. At most impactOriginLimit, heaviest first; OriginsOmitted
	// counts the rest.
	Origins        []ImpactOrigin `json:"origins"`
	OriginsOmitted int            `json:"origins_omitted"`
	// origins are every origin of the change-set, for the summary's drivers.
	origins []ImpactOrigin
	// Candidates say, for each candidate kind, what the change-set would
	// re-run if the kind's items were reused, beside what it runs of the
	// same units today.
	Candidates []CandidateImpact `json:"candidates"`
}

// ImpactOrigin is one reason invalidated units hold changed paths.
type ImpactOrigin struct {
	Origin
	Units           int   `json:"units"`
	EstimatedWorkMS int64 `json:"estimated_work_ms"`
	// ExclusiveUnits and ExclusiveWorkMS are the invalidated units, and
	// their work, that hold changed paths through this origin alone: no
	// other contributor brings any of them.
	ExclusiveUnits  int   `json:"exclusive_units"`
	ExclusiveWorkMS int64 `json:"exclusive_work_ms"`
}

// ImpactPath is a changed path a unit's closure holds, with why it holds it.
type ImpactPath struct {
	Path   string `json:"path"`
	Origin Origin `json:"origin"`
}

// ImpactUnit is an invalidated unit with the first changed paths its closure
// holds. FirstRow names the first of the Rows catalog rows the unit runs and is
// empty for an operation.
type ImpactUnit struct {
	UnitID          string       `json:"unit_id"`
	Rows            int          `json:"rows"`
	FirstRow        string       `json:"first_row"`
	EstimatedWorkMS int64        `json:"estimated_work_ms"`
	Paths           []ImpactPath `json:"paths"`
}

// CandidateImpact is what one change-set re-runs of a candidate kind.
type CandidateImpact struct {
	Kind string `json:"kind"`
	// InvalidatedItems counts the items whose closure holds a changed
	// path; FreshItems the items that re-run on every change-set.
	InvalidatedItems int `json:"invalidated_items"`
	FreshItems       int `json:"fresh_items"`
	// InvalidatedUnits counts the units with an item that re-runs.
	InvalidatedUnits int `json:"invalidated_units"`
	// InvalidatedWorkMS is the work of the invalidated items with each
	// invalidated unit's overhead.
	InvalidatedWorkMS int64 `json:"invalidated_work_ms"`
	// CurrentWorkMS is what the change-set runs of the same units today:
	// the work of the items it re-runs of each eligible unit it invalidates
	// (G115), and the work of each unit whose result is never reused.
	CurrentWorkMS int64 `json:"current_work_ms"`
	// CurrentNarrowUnits counts the units of the kind the change-set
	// re-runs today whose key is narrower than the whole snapshot: those
	// for which reuse by item could change what runs.
	CurrentNarrowUnits int `json:"current_narrow_units"`
}

// ImpactSummary is the distribution over a report's change-sets. Medians
// and 90th percentiles are nearest-rank values.
type ImpactSummary struct {
	ChangeSets int `json:"change_sets"`
	// None, Harness and Product count the change-sets of each class.
	None    int `json:"none"`
	Harness int `json:"harness"`
	Product int `json:"product"`
	// ReachNone, ReachSome and ReachAll count the change-sets by reach.
	ReachNone               int   `json:"reach_none"`
	ReachSome               int   `json:"reach_some"`
	ReachAll                int   `json:"reach_all"`
	MedianInvalidatedWorkMS int64 `json:"median_invalidated_work_ms"`
	P90InvalidatedWorkMS    int64 `json:"p90_invalidated_work_ms"`
	// ProductDistribution is the same distribution over product
	// change-sets alone: the everyday metric (D88).
	ProductDistribution ImpactDistribution `json:"product_distribution"`
	Candidates          []CandidateSummary `json:"candidates"`
	// Drivers are what the product change-sets re-run, by origin (G125):
	// for each origin, the product change-sets that re-run work through it,
	// that work, and the work it alone brings, which its leaving every
	// closure would spare. At most impactDriverLimit, by exclusive work and
	// then by work; DriversOmitted counts the rest. A Go row is keyed on its
	// package's closure, so what a change re-runs of Go work is decided by
	// the packages it reaches; the drivers name them.
	Drivers        []ImpactDriver `json:"drivers"`
	DriversOmitted int            `json:"drivers_omitted"`
}

// ImpactDriver is one origin's share of what a report's product change-sets
// re-run.
type ImpactDriver struct {
	Origin
	ChangeSets      int   `json:"change_sets"`
	WorkMS          int64 `json:"work_ms"`
	ExclusiveWorkMS int64 `json:"exclusive_work_ms"`
}

// ImpactDistribution is the invalidated work and longest unit over a class
// of change-sets.
type ImpactDistribution struct {
	ChangeSets              int   `json:"change_sets"`
	MedianInvalidatedWorkMS int64 `json:"median_invalidated_work_ms"`
	P90InvalidatedWorkMS    int64 `json:"p90_invalidated_work_ms"`
	MedianLongestMS         int64 `json:"median_longest_ms"`
	P90LongestMS            int64 `json:"p90_longest_ms"`
}

// CandidateSummary says what a candidate kind would spare over a report's
// change-sets.
type CandidateSummary struct {
	Kind string `json:"kind"`
	// Affected counts the change-sets that re-run a narrowly keyed unit of
	// the kind today: those where reuse by item could differ.
	Affected int `json:"affected"`
	// MeanRerunPermille and MedianRerunPermille are, over the affected
	// change-sets, the kind's re-run work as thousandths of today's.
	MeanRerunPermille   int64 `json:"mean_rerun_permille"`
	MedianRerunPermille int64 `json:"median_rerun_permille"`
	// ReusingAll counts the change-sets that would re-run none of the
	// kind's items that could be reused, and ProductReusingAll the product
	// ones among them.
	ReusingAll        int `json:"reusing_all"`
	ProductReusingAll int `json:"product_reusing_all"`
}

// impactIndex is a plan's closures arranged to answer change-sets.
type impactIndex struct {
	plan     *Plan
	analysis *ImpactAnalysis
	work     map[string]*Unit
	// eligible are the eligible units in plan order, with their dependency
	// digests; readers holds, for each source index, the eligible units
	// whose closure contains it.
	eligible, digests []string
	readers           map[int][]int
	// keyed are, for each eligible unit by ordinal, its items' IDs; holders
	// holds, for each source index, the eligible units whose items' closures
	// contain it, with the positions of those items. A unit re-runs only the
	// items a change reaches (G115).
	keyed, itemDigests [][]string
	holders            map[int][]itemRef
	// shares are, for each eligible unit by ordinal, the work of each of its
	// items and of its runner's overhead, when the analysis gives them.
	shares map[int]itemShares
	// items are the candidate items in analysis order; itemReaders holds,
	// for each source index, the items whose closure contains it.
	items       []candidateRef
	itemReaders map[int][]int
	always      []*Unit
	isEligible  map[string]bool
	// narrow are the eligible units keyed on less than the whole snapshot.
	narrow map[string]bool
}

// itemRef is one item of an eligible unit, by the unit's ordinal and the
// item's position among its items.
type itemRef struct {
	unit, item int
}

// itemShares is an eligible unit's estimated work by item, after its
// runner's overhead.
type itemShares struct {
	overhead int64
	items    []int64
}

// candidateRef is one candidate item with its unit's position.
type candidateRef struct {
	unit int
	item CandidateItem
}

// Impact reports what each change-set invalidates in plan, compiled for
// target. analysis may be nil: the report then has no candidates, classes
// come from units' owners, and an origin's exclusive cost counts only the
// first contributor of each path.
func (plan *Plan) Impact(target string, sets []ChangeSet, analysis *ImpactAnalysis) ImpactReport {
	index := plan.impactIndex(analysis)
	report := index.header(target)
	for _, set := range sets {
		report.ChangeSets = append(report.ChangeSets, index.changeSet(set))
	}
	report.Summary = index.summarize(report.ChangeSets)
	return report
}

func (plan *Plan) impactIndex(analysis *ImpactAnalysis) *impactIndex {
	units := plan.Graph.Sorted()
	index := &impactIndex{plan: plan, analysis: analysis, work: make(map[string]*Unit, len(units)), readers: map[int][]int{}, itemReaders: map[int][]int{}, holders: map[int][]itemRef{}}
	for _, unit := range units {
		index.work[unit.ID] = unit
	}
	eligible := map[string]bool{}
	index.isEligible, index.narrow = eligible, map[string]bool{}
	for _, fact := range plan.Cache {
		if !fact.Eligible || fact.DependencyDigest == nil {
			continue
		}
		eligible[fact.UnitID] = true
		index.narrow[fact.UnitID] = len(plan.CacheInputs[*fact.DependencyDigest]) < len(plan.SourceInputs)
		ordinal := len(index.eligible)
		index.eligible, index.digests = append(index.eligible, fact.UnitID), append(index.digests, *fact.DependencyDigest)
		for _, source := range plan.CacheInputs[*fact.DependencyDigest] {
			index.readers[source] = append(index.readers[source], ordinal)
		}
		items := fact.Items
		if len(items) == 0 {
			items = []CacheItem{{ItemID: fact.UnitID, DependencyDigest: *fact.DependencyDigest}}
		}
		ids, digests := make([]string, len(items)), make([]string, len(items))
		for position, item := range items {
			ids[position], digests[position] = item.ItemID, item.DependencyDigest
			for _, source := range plan.CacheInputs[item.DependencyDigest] {
				index.holders[source] = append(index.holders[source], itemRef{unit: ordinal, item: position})
			}
		}
		index.keyed, index.itemDigests = append(index.keyed, ids), append(index.itemDigests, digests)
	}
	for _, unit := range units {
		if !eligible[unit.ID] {
			index.always = append(index.always, unit)
		}
	}
	if analysis != nil {
		index.shares = map[int]itemShares{}
		ordinals := map[string]int{}
		for ordinal, id := range index.eligible {
			ordinals[id] = ordinal
		}
		for _, candidate := range analysis.Candidates {
			ordinal, ok := ordinals[candidate.UnitID]
			if !ok || candidate.Kind != CandidateGoRows && candidate.Kind != CandidateVitestFiles {
				continue
			}
			work := map[string]int64{}
			for _, item := range candidate.Items {
				work[item.ID] = item.WorkMS
			}
			shares := itemShares{overhead: candidate.OverheadMS, items: make([]int64, len(index.keyed[ordinal]))}
			for position, id := range index.keyed[ordinal] {
				shares.items[position] = work[id]
			}
			index.shares[ordinal] = shares
		}
		for position, candidate := range analysis.Candidates {
			for _, item := range candidate.Items {
				ordinal := len(index.items)
				index.items = append(index.items, candidateRef{unit: position, item: item})
				for _, source := range analysis.CandidateInputs[item.Closure] {
					index.itemReaders[source] = append(index.itemReaders[source], ordinal)
				}
			}
		}
	}
	return index
}

func (x *impactIndex) header(target string) ImpactReport {
	report := ImpactReport{SchemaID: ImpactSchema, Target: target, GraphDigest: x.plan.Graph.Digest, Units: len(x.work),
		EligibleUnits: len(x.eligible), ChangeSets: []ChangeSetImpact{}, Candidates: []CandidateTotal{}}
	for _, id := range x.eligible {
		if unit := x.work[id]; unit != nil {
			report.EligibleWorkMS += unit.EstimatedWorkMS
		}
	}
	report.AlwaysRunUnits = len(x.always)
	for _, unit := range x.always {
		report.AlwaysRunWorkMS += unit.EstimatedWorkMS
		report.LongestAlways = longer(report.LongestAlways, unit)
	}
	if x.analysis != nil {
		reusable := map[string]bool{}
		for _, candidate := range x.analysis.Candidates {
			if !slices.ContainsFunc(candidate.Items, func(item CandidateItem) bool { return item.Fresh != "" }) {
				reusable[candidate.UnitID] = true
			}
		}
		for _, unit := range x.always {
			if !reusable[unit.ID] {
				report.FreshUnits++
				report.FreshWorkMS += unit.EstimatedWorkMS
				report.LongestFresh = longer(report.LongestFresh, unit)
			}
		}
		for _, kind := range CandidateKinds {
			total := CandidateTotal{Kind: kind}
			for _, candidate := range x.analysis.Candidates {
				if candidate.Kind != kind {
					continue
				}
				total.Units++
				total.WorkMS += candidate.OverheadMS
				for _, item := range candidate.Items {
					total.Items++
					total.WorkMS += item.WorkMS
					if item.Fresh != "" {
						total.FreshItems++
					}
				}
			}
			report.Candidates = append(report.Candidates, total)
		}
	}
	return report
}

// longer is the longer of a recorded longest unit and another unit; ties go
// to the smaller unit ID.
func longer(current ImpactLongest, unit *Unit) ImpactLongest {
	if unit.EstimatedWorkMS > current.EstimatedWorkMS || unit.EstimatedWorkMS == current.EstimatedWorkMS && (current.UnitID == "" || unit.ID < current.UnitID) {
		return ImpactLongest{UnitID: unit.ID, EstimatedWorkMS: unit.EstimatedWorkMS}
	}
	return current
}

// product reports whether a product owner owns a unit.
func (x *impactIndex) product(unitID string) bool {
	if x.analysis != nil {
		return x.analysis.Product[unitID]
	}
	unit := x.work[unitID]
	return unit != nil && unit.OwnerID != "" && unit.OwnerID != "harness" && !strings.HasPrefix(unit.OwnerID, "harness.")
}

// contributors are every origin through which the eligible closure named
// by digest holds the snapshot entry at index.
func (x *impactIndex) contributors(digest string, index int) []Origin {
	first := x.plan.originOf(digest, index)
	if x.analysis == nil {
		return []Origin{first}
	}
	return append([]Origin{first}, x.analysis.Contributors[digest][index]...)
}

func (x *impactIndex) changeSet(set ChangeSet) ChangeSetImpact {
	plan := x.plan
	impact := ChangeSetImpact{Label: set.Label, Roots: []string{}, Units: []ImpactUnit{}, Origins: []ImpactOrigin{}, Candidates: []CandidateImpact{}}
	changed := map[int][]ImpactPath{}
	// through holds, for each origin, the units that hold a changed path
	// because of it; sole holds, for each unit, the one origin that alone
	// brought every changed path it holds, or none.
	through := map[Origin]map[int]bool{}
	type soleOrigin struct {
		origin Origin
		only   bool
	}
	sole := map[int]*soleOrigin{}
	roots := map[string]bool{}
	invalidatedItems := map[int]bool{}
	// rerun holds, for each eligible unit by ordinal, the positions of its
	// items whose closures hold a changed path.
	rerun := map[int]map[int]bool{}
	// today are the eligible units the change-set invalidates, with the work
	// they re-run; reached adds the units whose candidate items it
	// invalidates.
	today, reached := map[string]int64{}, map[string]bool{}
	// owned says the change-set touches source a product owner holds.
	owned := false
	for _, changedPath := range cleanPaths(set.Paths) {
		impact.Paths++
		root, _, _ := strings.Cut(changedPath, "/")
		roots[root] = true
		indices := plan.sourceIndices(changedPath)
		if len(indices) == 0 {
			impact.OutsidePaths++
			continue
		}
		for _, index := range indices {
			// Whether a change touches source a product owner owns is read
			// from the units' own closures: a Vitest unit's owner owns its
			// workspace, whatever each file reaches of it.
			for _, ordinal := range x.readers[index] {
				if !owned && x.product(x.eligible[ordinal]) && owns(x.contributors(x.digests[ordinal], index)) {
					owned = true
				}
			}
			// What a change re-runs, and why, is read from the items'
			// closures (G115).
			for _, held := range x.holders[index] {
				ordinal, digest := held.unit, x.itemDigests[held.unit][held.item]
				if rerun[ordinal] == nil {
					rerun[ordinal] = map[int]bool{}
				}
				rerun[ordinal][held.item] = true
				origin := plan.originOf(digest, index)
				if through[origin] == nil {
					through[origin] = map[int]bool{}
				}
				through[origin][ordinal] = true
				if !slices.ContainsFunc(changed[ordinal], func(entry ImpactPath) bool { return entry.Path == plan.SourceInputs[index].Path }) {
					if paths := changed[ordinal]; len(paths) < impactPathLimit {
						changed[ordinal] = append(paths, ImpactPath{Path: plan.SourceInputs[index].Path, Origin: origin})
					} else if paths == nil {
						changed[ordinal] = []ImpactPath{}
					}
				}
				contributors := x.contributors(digest, index)
				entry := sole[ordinal]
				switch {
				case entry == nil:
					sole[ordinal] = &soleOrigin{origin: contributors[0], only: len(contributors) == 1}
				case entry.only && (len(contributors) != 1 || contributors[0] != entry.origin):
					entry.only = false
				}
			}
			for _, ordinal := range x.itemReaders[index] {
				invalidatedItems[ordinal] = true
			}
		}
	}
	for origin, units := range through {
		entry := ImpactOrigin{Origin: origin, Units: len(units)}
		for ordinal := range units {
			work := x.rerunWork(ordinal, rerun[ordinal])
			entry.EstimatedWorkMS += work
			if only := sole[ordinal]; only != nil && only.only && only.origin == origin {
				entry.ExclusiveUnits++
				entry.ExclusiveWorkMS += work
			}
		}
		impact.Origins = append(impact.Origins, entry)
	}
	slices.SortFunc(impact.Origins, func(a, b ImpactOrigin) int {
		return cmp.Or(cmp.Compare(b.EstimatedWorkMS, a.EstimatedWorkMS), cmp.Compare(b.Units, a.Units),
			strings.Compare(a.Kind, b.Kind), strings.Compare(a.Path, b.Path), strings.Compare(a.File, b.File))
	})
	impact.origins = slices.Clone(impact.Origins)
	if len(impact.Origins) > impactOriginLimit {
		impact.OriginsOmitted = len(impact.Origins) - impactOriginLimit
		impact.Origins = impact.Origins[:impactOriginLimit]
	}
	impact.Roots = slicesKeys(roots)
	slices.Sort(impact.Roots)
	if len(impact.Roots) > impactRootLimit {
		impact.Roots = impact.Roots[:impactRootLimit]
	}
	for _, unit := range x.always {
		impact.Longest = longer(impact.Longest, unit)
	}
	for ordinal, paths := range changed {
		unit := ImpactUnit{UnitID: x.eligible[ordinal], Paths: paths}
		reached[unit.UnitID] = true
		if planned := x.work[unit.UnitID]; planned != nil {
			unit.EstimatedWorkMS, unit.Rows = x.rerunWork(ordinal, rerun[ordinal]), len(planned.RowBindings)
			for _, binding := range planned.RowBindings {
				if unit.FirstRow == "" || binding.RowID < unit.FirstRow {
					unit.FirstRow = binding.RowID
				}
			}
			impact.Longest = longer(impact.Longest, planned)
		}
		today[unit.UnitID] = unit.EstimatedWorkMS
		impact.InvalidatedWorkMS += unit.EstimatedWorkMS
		impact.Units = append(impact.Units, unit)
	}
	impact.InvalidatedUnits = len(impact.Units)
	slices.SortFunc(impact.Units, func(a, b ImpactUnit) int {
		return cmp.Or(cmp.Compare(b.EstimatedWorkMS, a.EstimatedWorkMS), strings.Compare(a.UnitID, b.UnitID))
	})
	if len(impact.Units) > impactUnitLimit {
		impact.Units = impact.Units[:impactUnitLimit]
	}
	switch {
	case impact.InvalidatedUnits == 0:
		impact.Reach = "none"
	case impact.InvalidatedUnits == len(x.eligible):
		impact.Reach = "all"
	default:
		impact.Reach = "some"
	}
	if x.analysis != nil {
		for ordinal := range invalidatedItems {
			reached[x.analysis.Candidates[x.items[ordinal].unit].UnitID] = true
		}
		impact.Candidates = x.candidateImpacts(invalidatedItems, today)
	}
	switch {
	case owned:
		impact.Class = ClassProduct
	case len(reached) != 0:
		impact.Class = ClassHarness
	default:
		impact.Class = ClassNone
	}
	return impact
}

// rerunWork is the estimated work an eligible unit re-runs when the items at
// the given positions miss: all of it when every item does, and otherwise its
// runner's overhead with those items' shares of the rest, as the analysis's
// candidate items give them. Without them, the share is the items' count.
func (x *impactIndex) rerunWork(ordinal int, items map[int]bool) int64 {
	planned := x.work[x.eligible[ordinal]]
	if planned == nil || len(items) == 0 {
		return 0
	}
	ids := x.keyed[ordinal]
	if len(items) == len(ids) {
		return planned.EstimatedWorkMS
	}
	if shares, ok := x.shares[ordinal]; ok {
		work := shares.overhead
		for position := range items {
			work += shares.items[position]
		}
		return work
	}
	return planned.EstimatedWorkMS * int64(len(items)) / int64(len(ids))
}

// owns reports whether a file's contributors to a closure include an owned
// origin.
func owns(contributors []Origin) bool {
	return slices.ContainsFunc(contributors, func(origin Origin) bool { return ownedOrigins[origin.Kind] })
}

// candidateImpacts is what a change-set re-runs of each candidate kind,
// given the items whose closures hold a changed path and the eligible units
// it invalidates today. An item that is never reused always re-runs.
func (x *impactIndex) candidateImpacts(invalidated map[int]bool, today map[string]int64) []CandidateImpact {
	impacts := make([]CandidateImpact, len(CandidateKinds))
	byKind := map[string]*CandidateImpact{}
	for i, kind := range CandidateKinds {
		impacts[i].Kind = kind
		byKind[kind] = &impacts[i]
	}
	ordinal := 0
	for _, candidate := range x.analysis.Candidates {
		entry := byKind[candidate.Kind]
		var work int64
		items, fresh := 0, 0
		for _, item := range candidate.Items {
			switch {
			case item.Fresh != "":
				fresh++
				work += item.WorkMS
			case invalidated[ordinal]:
				items++
				work += item.WorkMS
			}
			ordinal++
		}
		entry.FreshItems += fresh
		if items+fresh != 0 {
			entry.InvalidatedItems += items
			entry.InvalidatedUnits++
			entry.InvalidatedWorkMS += work + candidate.OverheadMS
		}
		work, invalidatedToday := today[candidate.UnitID]
		if unit := x.work[candidate.UnitID]; unit != nil && !x.isEligible[candidate.UnitID] {
			entry.CurrentWorkMS += unit.EstimatedWorkMS
		} else if invalidatedToday {
			entry.CurrentWorkMS += work
		}
		if invalidatedToday && x.narrow[candidate.UnitID] {
			entry.CurrentNarrowUnits++
		}
	}
	return impacts
}

func (x *impactIndex) summarize(sets []ChangeSetImpact) ImpactSummary {
	summary := ImpactSummary{ChangeSets: len(sets), Candidates: []CandidateSummary{}, Drivers: []ImpactDriver{}}
	var invalidated, productWork, productLongest []int64
	drivers := map[Origin]*ImpactDriver{}
	for _, set := range sets {
		switch set.Class {
		case ClassNone:
			summary.None++
		case ClassHarness:
			summary.Harness++
		default:
			summary.Product++
			productWork = append(productWork, set.InvalidatedWorkMS)
			productLongest = append(productLongest, set.Longest.EstimatedWorkMS)
			for _, origin := range set.origins {
				driver := drivers[origin.Origin]
				if driver == nil {
					driver = &ImpactDriver{Origin: origin.Origin}
					drivers[origin.Origin] = driver
				}
				driver.ChangeSets++
				driver.WorkMS += origin.EstimatedWorkMS
				driver.ExclusiveWorkMS += origin.ExclusiveWorkMS
			}
		}
		switch set.Reach {
		case "none":
			summary.ReachNone++
		case "all":
			summary.ReachAll++
		default:
			summary.ReachSome++
		}
		invalidated = append(invalidated, set.InvalidatedWorkMS)
	}
	slices.Sort(invalidated)
	slices.Sort(productWork)
	slices.Sort(productLongest)
	summary.MedianInvalidatedWorkMS, summary.P90InvalidatedWorkMS = nearestRank(invalidated, 50), nearestRank(invalidated, 90)
	summary.ProductDistribution = ImpactDistribution{ChangeSets: len(productWork),
		MedianInvalidatedWorkMS: nearestRank(productWork, 50), P90InvalidatedWorkMS: nearestRank(productWork, 90),
		MedianLongestMS: nearestRank(productLongest, 50), P90LongestMS: nearestRank(productLongest, 90)}
	for _, driver := range drivers {
		summary.Drivers = append(summary.Drivers, *driver)
	}
	slices.SortFunc(summary.Drivers, func(a, b ImpactDriver) int {
		return cmp.Or(cmp.Compare(b.ExclusiveWorkMS, a.ExclusiveWorkMS), cmp.Compare(b.WorkMS, a.WorkMS),
			strings.Compare(a.Kind, b.Kind), strings.Compare(a.Path, b.Path), strings.Compare(a.File, b.File))
	})
	if len(summary.Drivers) > impactDriverLimit {
		summary.DriversOmitted = len(summary.Drivers) - impactDriverLimit
		summary.Drivers = summary.Drivers[:impactDriverLimit]
	}
	if x.analysis == nil {
		return summary
	}
	for position, kind := range CandidateKinds {
		entry := CandidateSummary{Kind: kind}
		var ratios []int64
		var total int64
		for _, set := range sets {
			impact := set.Candidates[position]
			if impact.InvalidatedItems == 0 {
				entry.ReusingAll++
				if set.Class == ClassProduct {
					entry.ProductReusingAll++
				}
			}
			if impact.CurrentNarrowUnits > 0 && impact.CurrentWorkMS > 0 {
				ratio := impact.InvalidatedWorkMS * 1000 / impact.CurrentWorkMS
				ratios = append(ratios, ratio)
				total += ratio
			}
		}
		entry.Affected = len(ratios)
		if len(ratios) != 0 {
			entry.MeanRerunPermille = total / int64(len(ratios))
			slices.Sort(ratios)
			entry.MedianRerunPermille = nearestRank(ratios, 50)
		}
		summary.Candidates = append(summary.Candidates, entry)
	}
	return summary
}

// originOf is why the closure named by digest holds the snapshot entry at
// index.
func (plan *Plan) originOf(digest string, index int) Origin {
	closure, origins := plan.CacheInputs[digest], plan.CacheOrigins[digest]
	position := sort.SearchInts(closure, index)
	if position == len(closure) || closure[position] != index {
		return Origin{}
	}
	for _, run := range origins.Runs {
		if position < run[1] {
			return origins.Origins[run[0]]
		}
		position -= run[1]
	}
	return Origin{}
}

// sourceIndices returns the snapshot entries a changed path names: the file
// itself, or everything beneath it when it is a directory.
func (plan *Plan) sourceIndices(changed string) []int {
	return sourceIndices(plan.SourceInputs, changed)
}

func sourceIndices(source []SourceInput, changed string) []int {
	start := sort.Search(len(source), func(i int) bool { return source[i].Path >= changed })
	if start < len(source) && source[start].Path == changed {
		return []int{start}
	}
	prefix := changed + "/"
	start = sort.Search(len(source), func(i int) bool { return source[i].Path >= prefix })
	var indices []int
	for i := start; i < len(source) && strings.HasPrefix(source[i].Path, prefix); i++ {
		indices = append(indices, i)
	}
	return indices
}

// cleanPaths normalizes changed paths to unique repository-relative form and
// drops the ones that name nothing inside the repository.
func cleanPaths(paths []string) []string {
	var cleaned []string
	for _, entry := range paths {
		entry = path.Clean(strings.TrimSpace(strings.ReplaceAll(entry, "\\", "/")))
		if entry == "." || entry == ".." || strings.HasPrefix(entry, "../") || strings.HasPrefix(entry, "/") {
			continue
		}
		cleaned = append(cleaned, entry)
	}
	return dedupe(cleaned)
}

// nearestRank returns the nearest-rank percentile of sorted values.
func nearestRank(sorted []int64, percentile int) int64 {
	if len(sorted) == 0 {
		return 0
	}
	rank := (percentile*len(sorted) + 99) / 100
	return sorted[max(rank, 1)-1]
}
