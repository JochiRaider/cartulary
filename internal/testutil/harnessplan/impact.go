package harnessplan

import (
	"cmp"
	"path"
	"slices"
	"sort"
	"strings"
)

// ImpactSchema identifies a cache-impact report.
const ImpactSchema = "cartulary.harness_cache_impact.v2"

const (
	// impactUnitLimit bounds the units a change-set lists, heaviest first.
	impactUnitLimit = 8
	// impactPathLimit bounds the changed paths named for a listed unit.
	impactPathLimit = 3
	// impactRootLimit bounds the top-level directories named for a change-set.
	impactRootLimit = 16
	// impactOriginLimit bounds the origins a change-set lists, heaviest first.
	impactOriginLimit = 8
)

// ChangeSet is a named set of repository-relative paths.
type ChangeSet struct {
	Label string
	Paths []string
}

// ImpactReport says, for each change-set, which cache-eligible units of one
// plan would miss and how much estimated work they hold. It comes from the
// plan's dependency closures alone: nothing is executed and no cache record is
// read. A change-set is applied to the plan as it stands, so a path the
// source snapshot does not hold (documentation, a deleted or an ignored file)
// invalidates nothing and is counted as outside.
type ImpactReport struct {
	SchemaID       string            `json:"schema_id"`
	Target         string            `json:"target"`
	GraphDigest    string            `json:"graph_digest"`
	Units          int               `json:"units"`
	EligibleUnits  int               `json:"eligible_units"`
	EligibleWorkMS int64             `json:"eligible_work_ms"`
	ChangeSets     []ChangeSetImpact `json:"change_sets"`
	Summary        ImpactSummary     `json:"summary"`
}

// ChangeSetImpact is one change-set's effect on the plan's eligible units.
type ChangeSetImpact struct {
	Label string `json:"label"`
	Paths int    `json:"paths"`
	// OutsidePaths counts changed paths the source snapshot does not hold.
	OutsidePaths int `json:"outside_paths"`
	// Roots are the top-level directories or files the change-set touches.
	Roots []string `json:"roots"`
	// Class is "none", "some" or "all" of the eligible units.
	Class             string `json:"class"`
	InvalidatedUnits  int    `json:"invalidated_units"`
	InvalidatedWorkMS int64  `json:"invalidated_work_ms"`
	// Units are the heaviest invalidated units, at most impactUnitLimit.
	Units []ImpactUnit `json:"units"`
	// Origins say why the invalidated units hold the changed paths: for each
	// origin, the units that hold a changed path through it and their
	// estimated work. A unit that holds changed paths through several
	// origins is counted under each. At most impactOriginLimit, heaviest
	// first; OriginsOmitted counts the rest.
	Origins        []ImpactOrigin `json:"origins"`
	OriginsOmitted int            `json:"origins_omitted"`
}

// ImpactOrigin is one reason invalidated units hold changed paths.
type ImpactOrigin struct {
	Origin
	Units           int   `json:"units"`
	EstimatedWorkMS int64 `json:"estimated_work_ms"`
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

// ImpactSummary is the distribution over a report's change-sets. The median
// and 90th percentile are nearest-rank values of the invalidated work.
type ImpactSummary struct {
	ChangeSets              int   `json:"change_sets"`
	None                    int   `json:"none"`
	Some                    int   `json:"some"`
	All                     int   `json:"all"`
	MedianInvalidatedWorkMS int64 `json:"median_invalidated_work_ms"`
	P90InvalidatedWorkMS    int64 `json:"p90_invalidated_work_ms"`
}

// Impact reports what each change-set invalidates in plan, compiled for
// target.
func (plan *Plan) Impact(target string, sets []ChangeSet) ImpactReport {
	units := plan.Graph.Sorted()
	work := make(map[string]*Unit, len(units))
	for _, unit := range units {
		work[unit.ID] = unit
	}
	report := ImpactReport{SchemaID: ImpactSchema, Target: target, GraphDigest: plan.Graph.Digest, Units: len(units), ChangeSets: []ChangeSetImpact{}}
	// readers holds, for each source index, the eligible units whose closure
	// contains it.
	var eligible, digests []string
	readers := map[int][]int{}
	for _, fact := range plan.Cache {
		if !fact.Eligible || fact.DependencyDigest == nil {
			continue
		}
		ordinal := len(eligible)
		eligible, digests = append(eligible, fact.UnitID), append(digests, *fact.DependencyDigest)
		if unit := work[fact.UnitID]; unit != nil {
			report.EligibleWorkMS += unit.EstimatedWorkMS
		}
		for _, index := range plan.CacheInputs[*fact.DependencyDigest] {
			readers[index] = append(readers[index], ordinal)
		}
	}
	report.EligibleUnits = len(eligible)
	var invalidated []int64
	for _, set := range sets {
		impact := plan.changeSetImpact(set, eligible, digests, readers, work)
		switch impact.Class {
		case "none":
			report.Summary.None++
		case "all":
			report.Summary.All++
		default:
			report.Summary.Some++
		}
		invalidated = append(invalidated, impact.InvalidatedWorkMS)
		report.ChangeSets = append(report.ChangeSets, impact)
	}
	report.Summary.ChangeSets = len(sets)
	slices.Sort(invalidated)
	report.Summary.MedianInvalidatedWorkMS = nearestRank(invalidated, 50)
	report.Summary.P90InvalidatedWorkMS = nearestRank(invalidated, 90)
	return report
}

func (plan *Plan) changeSetImpact(set ChangeSet, eligible, digests []string, readers map[int][]int, work map[string]*Unit) ChangeSetImpact {
	impact := ChangeSetImpact{Label: set.Label, Roots: []string{}, Units: []ImpactUnit{}, Origins: []ImpactOrigin{}}
	changed := map[int][]ImpactPath{}
	// through holds, for each origin, the units that hold a changed path
	// because of it.
	through := map[Origin]map[int]bool{}
	roots := map[string]bool{}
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
			for _, ordinal := range readers[index] {
				origin := plan.originOf(digests[ordinal], index)
				if through[origin] == nil {
					through[origin] = map[int]bool{}
				}
				through[origin][ordinal] = true
				if paths := changed[ordinal]; len(paths) < impactPathLimit {
					changed[ordinal] = append(paths, ImpactPath{Path: plan.SourceInputs[index].Path, Origin: origin})
				}
			}
		}
	}
	for origin, units := range through {
		entry := ImpactOrigin{Origin: origin, Units: len(units)}
		for ordinal := range units {
			if planned := work[eligible[ordinal]]; planned != nil {
				entry.EstimatedWorkMS += planned.EstimatedWorkMS
			}
		}
		impact.Origins = append(impact.Origins, entry)
	}
	slices.SortFunc(impact.Origins, func(a, b ImpactOrigin) int {
		return cmp.Or(cmp.Compare(b.EstimatedWorkMS, a.EstimatedWorkMS), cmp.Compare(b.Units, a.Units),
			strings.Compare(a.Kind, b.Kind), strings.Compare(a.Path, b.Path), strings.Compare(a.File, b.File))
	})
	if len(impact.Origins) > impactOriginLimit {
		impact.OriginsOmitted = len(impact.Origins) - impactOriginLimit
		impact.Origins = impact.Origins[:impactOriginLimit]
	}
	impact.Roots = slicesKeys(roots)
	slices.Sort(impact.Roots)
	if len(impact.Roots) > impactRootLimit {
		impact.Roots = impact.Roots[:impactRootLimit]
	}
	for ordinal, paths := range changed {
		unit := ImpactUnit{UnitID: eligible[ordinal], Paths: paths}
		if planned := work[unit.UnitID]; planned != nil {
			unit.EstimatedWorkMS, unit.Rows = planned.EstimatedWorkMS, len(planned.RowBindings)
			for _, binding := range planned.RowBindings {
				if unit.FirstRow == "" || binding.RowID < unit.FirstRow {
					unit.FirstRow = binding.RowID
				}
			}
		}
		impact.InvalidatedWorkMS += unit.EstimatedWorkMS
		impact.Units = append(impact.Units, unit)
	}
	impact.InvalidatedUnits = len(impact.Units)
	slices.SortFunc(impact.Units, func(a, b ImpactUnit) int {
		if a.EstimatedWorkMS != b.EstimatedWorkMS {
			if a.EstimatedWorkMS > b.EstimatedWorkMS {
				return -1
			}
			return 1
		}
		return strings.Compare(a.UnitID, b.UnitID)
	})
	if len(impact.Units) > impactUnitLimit {
		impact.Units = impact.Units[:impactUnitLimit]
	}
	switch {
	case impact.InvalidatedUnits == 0:
		impact.Class = "none"
	case impact.InvalidatedUnits == len(eligible):
		impact.Class = "all"
	default:
		impact.Class = "some"
	}
	return impact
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
	source := plan.SourceInputs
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
