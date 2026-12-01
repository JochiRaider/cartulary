package harnessruntime

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/JochiRaider/cartulary/internal/testutil/harnessconfine"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessplan"
)

// readBoundary confines units to what their cache keys hold
// (TH-HARNESS-REQ-876). A unit it names starts through the harness binary's
// confine command, which applies the boundary and then becomes the unit, so
// the unit's process identity, environment and streams are unchanged.
type readBoundary struct {
	// launcher is the harness binary.
	launcher string
	root     string
	// units are the confined units; a closure indexes sources.
	units   map[string]harnessplan.UnitReads
	sources []string
	// roots are the registered output and cache roots and this run's results
	// root, relative to the checkout; a root may hold "*" segments.
	roots []string
	// snapshot holds the sources by path, built on the first refusal.
	snapshot     map[string]bool
	snapshotOnce sync.Once
	// below counts the sources beneath each directory, built on the first
	// item closure the boundary hands a runner.
	below     map[string]int
	belowOnce sync.Once
}

// fileReads is what a unit's runner holds each of its files to (G115): the
// paths a file may read inside the checkout are its own closure and the
// registered roots. Paths are relative to the checkout and sorted; a file's
// closure names its paths by position, and a directory stands for a closure
// that holds every source beneath it.
type fileReads struct {
	Roots []string         `json:"roots"`
	Paths []string         `json:"paths"`
	Files map[string][]int `json:"files"`
}

// fileReads are the closures of a confined unit's items keyed apart from it,
// for the files among them that the unit runs; nil when there are none.
func (b *readBoundary) fileReads(u unit) *fileReads {
	if b == nil {
		return nil
	}
	reads, ok := b.units[u.ID]
	if !ok || len(reads.Items) == 0 {
		return nil
	}
	b.belowOnce.Do(func() {
		b.below = map[string]int{}
		for _, source := range b.sources {
			for directory := path.Dir(source); directory != "."; directory = path.Dir(directory) {
				b.below[directory]++
			}
		}
	})
	result := &fileReads{Roots: b.resolvedRoots(), Files: map[string][]int{}}
	positions := map[string]int{}
	for _, binding := range u.Rows {
		indices, ok := reads.Items[binding.File]
		if !ok || result.Files[binding.File] != nil {
			continue
		}
		list := []int{}
		for _, granted := range b.collapse(indices) {
			position, known := positions[granted]
			if !known {
				position = len(result.Paths)
				positions[granted] = position
				result.Paths = append(result.Paths, granted)
			}
			list = append(list, position)
		}
		result.Files[binding.File] = list
	}
	if len(result.Files) == 0 {
		return nil
	}
	return result
}

// collapse names a closure's sources by the fewest paths: a directory whose
// every source the closure holds stands for them all. Nothing beneath a
// named path is named again, which Node's permission model requires.
func (b *readBoundary) collapse(indices []int) []string {
	held := map[string]int{}
	for _, index := range indices {
		for directory := path.Dir(b.sources[index]); directory != "."; directory = path.Dir(directory) {
			held[directory]++
		}
	}
	var granted []string
	for _, index := range indices {
		source := b.sources[index]
		top := source
		for directory := path.Dir(source); directory != "."; directory = path.Dir(directory) {
			if held[directory] == b.below[directory] {
				top = directory
			}
		}
		if len(granted) == 0 || granted[len(granted)-1] != top {
			granted = append(granted, top)
		}
	}
	slices.Sort(granted)
	return slices.Compact(granted)
}

// resolvedRoots are the registered roots as a launch sees them now: a root
// with "*" segments names each directory it matches.
func (b *readBoundary) resolvedRoots() []string {
	var roots []string
	for _, root := range b.roots {
		if !strings.Contains(root, "*") {
			roots = append(roots, root)
			continue
		}
		// Resolved at each launch: an earlier unit may have made the root.
		matches, _ := filepath.Glob(filepath.Join(b.root, root))
		for _, match := range matches {
			if relative, err := filepath.Rel(b.root, match); err == nil {
				roots = append(roots, relative)
			}
		}
	}
	return roots
}

// newReadBoundary is the run's boundary, or nil when the plan confines no
// unit. A plan that confines a unit cannot run where the kernel cannot
// enforce the boundary: running it unconfined would trade the guarantee away
// silently.
func newReadBoundary(plan *harnessplan.Plan, launcher, root, results string) (*readBoundary, error) {
	if plan == nil || len(plan.ReadBoundary.Units) == 0 {
		return nil, nil
	}
	if err := harnessconfine.Available(); err != nil {
		return nil, err
	}
	boundary := &readBoundary{launcher: launcher, root: root, units: plan.ReadBoundary.Units, roots: slices.Clone(plan.ReadBoundary.Roots)}
	for _, input := range plan.SourceInputs {
		boundary.sources = append(boundary.sources, input.Path)
	}
	if relative, err := filepath.Rel(root, results); err == nil && filepath.IsLocal(relative) {
		boundary.roots = append(boundary.roots, relative)
	}
	return boundary, nil
}

// reads are the paths a confined unit may read inside the checkout.
func (b *readBoundary) reads(unitID string) ([]string, bool) {
	unit, ok := b.units[unitID]
	if !ok {
		return nil, false
	}
	reads := make([]string, 0, len(unit.Sources)+len(unit.Unkeyed)+len(b.roots)+1)
	for _, index := range slices.Concat(unit.Sources, unit.Unkeyed) {
		reads = append(reads, b.sources[index])
	}
	if unit.Git {
		reads = append(reads, gitMetadata)
	}
	return append(reads, b.resolvedRoots()...), true
}

// confine rewrites a unit's command to start inside its boundary and
// reports whether the unit is confined. The read list travels on an
// anonymous in-memory file, which leaves nothing behind. It must be the
// command's first extra file, so call confine before anything else adds
// one; release the file once the command has started or failed to.
func (b *readBoundary) confine(cmd *exec.Cmd, unitID string) (release func(), confined bool, err error) {
	release = func() {}
	if b == nil {
		return release, false, nil
	}
	reads, ok := b.reads(unitID)
	if !ok {
		return release, false, nil
	}
	if len(cmd.ExtraFiles) != 0 {
		return release, false, fmt.Errorf("the read list must be the first inherited descriptor")
	}
	list, err := memoryFile("cartulary-read-list", harnessconfine.Boundary{Reads: reads}.Encode())
	if err != nil {
		return release, false, err
	}
	executable := cmd.Path
	if !filepath.IsAbs(executable) {
		executable = filepath.Join(b.root, executable)
	}
	cmd.Args = append([]string{b.launcher, harnessconfine.Command, "--root", b.root, "--", executable}, cmd.Args[1:]...)
	cmd.Path = b.launcher
	cmd.ExtraFiles = []*os.File{list}
	return func() { list.Close() }, true, nil
}

// nodeRefusal is how Node reports a refused open: the kernel's code, the
// call and the path in quotes.
var nodeRefusal = regexp.MustCompile(`EACCES: permission denied, [a-z]+ '([^'\\]+)'`)

// rowRefusals is one permission-error line for each file a unit's row runner
// recorded as refused. A JavaScript row runner keeps a failed test's error in
// its failure details, beside the unit's logs, and prints none of it, so the
// unit's own output says nothing about a refused read. The details hold whole
// stack traces on one line, so only the refused path is taken from them.
func rowRefusals(runRoot string, u unit) []byte {
	ids := rowIDs(u)
	if len(ids) == 0 || runRoot == "" {
		return nil
	}
	file, err := os.Open(filepath.Join(runRoot, "unit-logs", "row-"+ids[0], "vitest-failure-details.json"))
	if err != nil {
		return nil
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 8<<20))
	if err != nil {
		return nil
	}
	var lines []byte
	for _, match := range nodeRefusal.FindAllSubmatch(data, -1) {
		lines = fmt.Appendf(lines, "permission denied: %s\n", match[1])
	}
	return lines
}

// held reports whether a path relative to the checkout is a file of the
// source snapshot.
func (b *readBoundary) held(relative string) bool {
	b.snapshotOnce.Do(func() {
		b.snapshot = make(map[string]bool, len(b.sources))
		for _, source := range b.sources {
			b.snapshot[source] = true
		}
	})
	return b.snapshot[relative]
}

var (
	refusedLine = regexp.MustCompile(`(?i)permission denied|\bEACCES\b`)
	refusedPath = regexp.MustCompile(`/[^\s'":,()\\]+`)
	// relativePath is a token shaped like a path relative to the checkout.
	relativePath = regexp.MustCompile(`[A-Za-z0-9_.@+-]+(?:/[A-Za-z0-9_.@+-]+)*`)
)

const (
	maximumRefusals = 8
	// gitMetadata is Git's directory, or in a linked worktree the file that
	// names it.
	gitMetadata = ".git"
)

// refusals is one line for a failed confined unit's log when its output
// reports a permission error, naming the checkout files the error lines
// mention. The kernel refuses an undeclared read with a permission error,
// and the tool that met it prints the path as it used it; this line says
// what that error means here. A path is named when the tool printed it
// absolute, or relative to the checkout and it is a file of the source
// snapshot. Paths printed relative to another directory are not resolved.
func (b *readBoundary) refusals(unitID string, outputs ...[]byte) []byte {
	paths, reported := b.refused(outputs...)
	if !reported {
		return nil
	}
	refused := ""
	if len(paths) > maximumRefusals {
		refused = fmt.Sprintf(" refused=%s (and %d more)", strings.Join(paths[:maximumRefusals], ","), len(paths)-maximumRefusals)
	} else if len(paths) > 0 {
		refused = " refused=" + strings.Join(paths, ",")
	}
	return fmt.Appendf(nil, "\n[READ-BOUNDARY] unit=%s%s: the unit ran confined to the repository files its cache key holds, and its output reports a permission error (TH-HARNESS-REQ-876)\n", unitID, refused)
}

// refused are the checkout files the permission errors in a unit's output
// name, and whether the output reports a permission error at all.
func (b *readBoundary) refused(outputs ...[]byte) (paths []string, reported bool) {
	prefix := b.root + "/"
	for _, output := range outputs {
		for _, line := range bytes.Split(output, []byte("\n")) {
			if !refusedLine.Match(line) {
				continue
			}
			reported = true
			for _, match := range refusedPath.FindAll(line, -1) {
				if relative, ok := strings.CutPrefix(string(match), prefix); ok && !slices.Contains(paths, relative) {
					paths = append(paths, relative)
				}
			}
			for _, match := range relativePath.FindAllIndex(line, -1) {
				// A token that continues an absolute path was handled above.
				if match[0] > 0 && line[match[0]-1] == '/' {
					continue
				}
				if token := string(line[match[0]:match[1]]); b.held(token) && !slices.Contains(paths, token) {
					paths = append(paths, token)
				}
			}
		}
	}
	return paths, reported
}

// explain is what a failed confined unit's log gains: the refusal line when
// its output reports a permission error, and the hint when no refused file
// is named.
func (b *readBoundary) explain(u unit, outputs ...[]byte) []byte {
	lines := b.refusals(u.ID, outputs...)
	if paths, _ := b.refused(outputs...); len(paths) == 0 {
		lines = append(lines, hint(u)...)
	}
	return lines
}

// hint is one line for a failed confined unit whose output names no refused
// file. The kernel reports a refused read only to the program that tried
// it, and a program may print nothing of it, so such a failure may or may
// not be the boundary's. The exact test is the same work outside the
// boundary, and the line gives its command. The line is not a refusal line:
// it claims nothing about what the kernel did.
func hint(u unit) []byte {
	line := fmt.Sprintf("\n[READ-BOUNDARY-HINT] unit=%s: the unit ran confined and its output names no refused file; a read the boundary refused may still be the cause (TH-HARNESS-REQ-876)", u.ID)
	if command := diagnosticCommand(u); command != "" {
		line += ". The same work outside the boundary: " + command
	}
	return []byte(line + "\n")
}

// maximumDiagnosticRows bounds the rows a hint's command names, which keeps
// the command within what a ROWS value may hold.
const maximumDiagnosticRows = 16

// diagnosticCommand is the command that runs a unit's work outside the
// boundary: its operation, or its rows. The rows of a unit that spans
// owners are those of the first owner, since a slice names one.
func diagnosticCommand(u unit) string {
	if operation, ok := strings.CutPrefix(u.ID, "operation:"); ok {
		return "make test-slice OPERATION=" + operation + " READ_BOUNDARY=off"
	}
	owner := ""
	var rows []string
	for _, id := range rowIDs(u) {
		parts := strings.SplitN(id, ".", 3)
		if len(parts) != 3 {
			continue
		}
		if owner == "" {
			owner = parts[0] + "." + parts[1]
		}
		if strings.HasPrefix(id, owner+".") && len(rows) < maximumDiagnosticRows {
			rows = append(rows, id)
		}
	}
	if len(rows) == 0 {
		return ""
	}
	return "make test-slice OWNER=" + owner + " ROWS=" + strings.Join(rows, ",") + " READ_BOUNDARY=off"
}

// Refusal is what a failed confined unit's log says the kernel refused.
type Refusal struct {
	// Paths are the checkout files the unit's permission errors name,
	// relative to the checkout; More says the line left some out.
	Paths []string
	More  bool
}

var refusalLine = regexp.MustCompile(`(?m)^\[READ-BOUNDARY\] unit=(.+?)(?: refused=(\S+)( \(and \d+ more\))?)?: the unit ran confined`)

// Refusals reads the refusal lines of a finished run's unit logs, by unit. A
// unit whose permission errors named no checkout file has a refusal with no
// path.
func Refusals(runRoot string) (map[string]Refusal, error) {
	refused := map[string]Refusal{}
	logs, err := filepath.Glob(filepath.Join(runRoot, "unit-logs", "*", "stderr.log"))
	if err != nil {
		return nil, err
	}
	for _, log := range logs {
		data, err := os.ReadFile(log)
		if err != nil {
			return nil, err
		}
		for _, match := range refusalLine.FindAllSubmatch(data, -1) {
			refusal := refused[string(match[1])]
			if len(match[2]) != 0 {
				refusal.Paths = append(refusal.Paths, strings.Split(string(match[2]), ",")...)
			}
			refusal.More = refusal.More || len(match[3]) != 0
			refused[string(match[1])] = refusal
		}
	}
	return refused, nil
}
