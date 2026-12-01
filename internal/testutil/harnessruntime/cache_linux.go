//go:build linux

package harnessruntime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/harnesslocal"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessplan"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessschema"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnesscacherecord"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessrowresult"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessunitresult"
	"golang.org/x/sys/unix"
)

const cacheSchema = harnesscacherecord.ID

type cachedArtifact struct {
	artifact
	Digest  string           `json:"digest"`
	Input   string           `json:"semantic_input_digest"`
	Members []artifactMember `json:"members"`
}
type cachedRow struct {
	ID     string `json:"row_id"`
	Runner string `json:"runner"`
}
type semanticRows struct {
	Status string      `json:"status"`
	Rows   []cachedRow `json:"rows"`
}

// cacheRecord is one item's record (G115): the result of a Go row, of a
// Vitest file's rows, or of a whole unit with no such rows, kept under the
// item's key.
type cacheRecord struct {
	Schema    string           `json:"schema_id"`
	Profile   string           `json:"profile_id"`
	Policy    string           `json:"policy"`
	ItemID    string           `json:"item_id"`
	Input     string           `json:"input_digest"`
	Semantic  semanticRows     `json:"semantic_result"`
	Output    string           `json:"output_digest"`
	Artifacts []cachedArtifact `json:"artifacts"`
	Created   string           `json:"created_at"`
}
type cacheEntry struct {
	record    cacheRecord
	items     []publishItem
	directory string
}
type nativeCache struct {
	mu              sync.Mutex
	plan            *Plan
	root, run, mode string
	facts           map[string]cacheFact
	// verified records, per source snapshot entry, the file identity at
	// which this run last proved its content; an entry whose identity is
	// unchanged is not hashed again.
	verified map[int]unix.Stat_t
	// fresh names rows whose units always execute (RunOptions.FreshRows).
	fresh map[string]bool
	// indexFile is Git's index file, once found, and indexProof its identity
	// when this run last proved the plan's index digest against it.
	indexFile  string
	indexProof *unix.Stat_t
	// replayed are, by unit, the items a lookup replayed from their records:
	// the unit runs the rest, and only the rest are recorded after it passes.
	replayed     map[string]map[string]bool
	Now          func() time.Time
	BeforeRename func(int) error
	Fresh        func(context.Context, cacheItem) error
}

// racyMargin exceeds filesystem timestamp granularity; a file changed within
// it of a proof is read again at every lookup.
const racyMargin = time.Second

func newNativeCache(plan *Plan, root, run string) *nativeCache {
	c := &nativeCache{plan: plan, root: root, run: run, mode: plan.facts.Manifest["cache_mode"].(string), facts: map[string]cacheFact{}, verified: map[int]unix.Stat_t{}, fresh: map[string]bool{},
		replayed: map[string]map[string]bool{}, Now: time.Now}
	for _, fact := range plan.facts.Cache {
		c.facts[fact.UnitID] = fact
	}
	c.Fresh = c.freshInputs
	return c
}
func textValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
func (c *nativeCache) base() string { return filepath.Join(c.root, ".cache/cartulary/graph-v2") }
func (c *nativeCache) directory(f cacheFact, item cacheItem) string {
	return filepath.Join(c.base(), textValue(f.Profile), strings.TrimPrefix(item.InputDigest, "sha256:"))
}

// freshInputs proves that the closure's files still match the run's source
// snapshot. A file is read again only when its identity (device, inode,
// mode, size, modification and change times) differs from the identity at
// which this run last proved it. As in Git's racy-timestamp rule, an identity
// is remembered only when the file's change time precedes the proof by a
// margin wider than filesystem timestamp granularity: a later write must then
// move the change time, so an edit during the run still blocks reuse.
// Callers hold c.mu, which also guards verified.
func (c *nativeCache) freshInputs(ctx context.Context, item cacheItem) error {
	settled := c.Now().Add(-racyMargin)
	if item.Strategy == "snapshot" {
		if err := c.freshIndex(settled); err != nil {
			return err
		}
	}
	for _, index := range c.plan.facts.CacheInputs[item.DependencyDigest] {
		entry := c.plan.facts.SourceInputs[index]
		if !safeRelative(entry.Path) {
			return errPlan
		}
		name := filepath.Join(c.root, entry.Path)
		var identity unix.Stat_t
		if err := unix.Lstat(name, &identity); err != nil {
			return harnesslocal.ErrUnsafe
		}
		if prior, ok := c.verified[index]; ok && stableStat(prior, identity) {
			continue
		}
		if err := verifyInput(ctx, name, entry); err != nil {
			return err
		}
		var after unix.Stat_t
		if unix.Lstat(name, &after) == nil && stableStat(identity, after) && time.Unix(identity.Ctim.Unix()).Before(settled) {
			c.verified[index] = identity
		}
	}
	return nil
}

// freshIndex proves that Git's index over the snapshot's paths is still the
// one the plan's whole-snapshot keys hold (G122): a unit keyed on the whole
// snapshot may ask Git which files it tracks, so a file Git began or stopped
// tracking during the run blocks its reuse and its record, as an edit does.
// The index is digested again only when its file's identity differs from the
// identity of the last proof, under the same racy-timestamp rule as a file.
func (c *nativeCache) freshIndex(settled time.Time) error {
	if c.plan.gitIndex == "" {
		return harnesslocal.ErrUnsafe
	}
	if c.indexFile == "" {
		output, err := exec.Command("git", "-C", c.root, "rev-parse", "--path-format=absolute", "--git-path", "index").Output()
		if err != nil {
			return harnesslocal.ErrUnsafe
		}
		c.indexFile = strings.TrimSpace(string(output))
	}
	var identity unix.Stat_t
	known := unix.Lstat(c.indexFile, &identity) == nil
	if known && c.indexProof != nil && stableStat(*c.indexProof, identity) {
		return nil
	}
	c.indexProof = nil
	digest, err := harnessplan.IndexDigest(c.root)
	if err != nil || digest != c.plan.gitIndex {
		return harnesslocal.ErrUnsafe
	}
	var after unix.Stat_t
	if known && unix.Lstat(c.indexFile, &after) == nil && stableStat(identity, after) && time.Unix(identity.Ctim.Unix()).Before(settled) {
		c.indexProof = &identity
	}
	return nil
}

// verifyInput proves one snapshot entry's content and mode by reading it.
func verifyInput(ctx context.Context, name string, entry sourceInput) error {
	if entry.Kind == "symlink" {
		parent, err := openOutputParent(name, false)
		if err != nil {
			return err
		}
		var before, after unix.Stat_t
		err = unix.Fstatat(int(parent.file.Fd()), parent.leaf, &before, unix.AT_SYMLINK_NOFOLLOW)
		if err != nil || before.Mode&unix.S_IFMT != unix.S_IFLNK {
			parent.close()
			return harnesslocal.ErrUnsafe
		}
		buffer := make([]byte, 4097)
		n, err := unix.Readlinkat(int(parent.file.Fd()), parent.leaf, buffer)
		if err != nil || n >= len(buffer) {
			parent.close()
			return harnesslocal.ErrUnsafe
		}
		err = unix.Fstatat(int(parent.file.Fd()), parent.leaf, &after, unix.AT_SYMLINK_NOFOLLOW)
		same := err == nil && stableStat(before, after) && parent.check() == nil
		parent.close()
		if !same || bytesDigest(buffer[:n]) != entry.Digest || fmt.Sprintf("%04o", before.Mode&07777) != entry.Mode {
			return harnesslocal.ErrUnsafe
		}
		return nil
	}
	digest, mode, err := streamRegular(ctx, name, nil)
	if err != nil {
		return err
	}
	if digest != entry.Digest || modeString(mode) != entry.Mode {
		return harnesslocal.ErrUnsafe
	}
	return nil
}

// Lookup replays an eligible unit's items whose records are valid (G115).
// When every item's record is valid the unit is a hit: its rows, artifacts
// and result are published at once. When some are, their rows are published
// and the unit is a miss whose result names the rows it still runs. Every
// item's closure is proved first: a change after the source snapshot is a
// configuration error, never a stale reuse.
func (c *nativeCache) Lookup(ctx context.Context, u unit) (cacheResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	f, ok := c.facts[u.ID]
	if !ok {
		return cacheResult{}, errPlan
	}
	result := cacheResult{Profile: textValue(f.Profile)}
	if u.CachePolicy == "none" {
		result.Outcome = "bypass"
		result.Reason = "policy_none"
		return result, nil
	}
	for _, row := range u.Rows {
		if c.fresh[row.ID] {
			result.Outcome = "bypass"
			result.Reason = "fresh_selection"
			return result, nil
		}
	}
	if !f.Eligible || c.mode == "off" {
		result.Outcome = "bypass"
		result.Reason = textValue(f.Reason)
		if c.mode == "off" {
			result.Reason = "mode_off"
		}
		return result, nil
	}
	if len(f.Items) == 0 || len(f.Items) > 1 && len(u.Artifacts) != 0 {
		return cacheResult{}, errPlan
	}
	for _, item := range f.Items {
		if err := c.Fresh(ctx, item); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return cacheResult{}, err
			}
			return cacheResult{}, failed("config", "configuration_error")
		}
	}
	result.Outcome = "miss"
	result.Reason = "record_missing"
	if c.mode == "cold" {
		result.Reason = "cold_read_bypass"
		return result, nil
	}
	var entries []cacheEntry
	var hits []cacheItem
	outputs := map[string]string{}
	for _, item := range f.Items {
		directory := c.directory(f, item)
		if _, err := os.Lstat(directory); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return cacheResult{}, err
		}
		entry, err := c.readEntry(ctx, directory, u, f, item)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return cacheResult{}, err
			}
			result.Reason = "record_invalid"
			if err := c.quarantine(directory); err != nil {
				return cacheResult{}, err
			}
			continue
		}
		entries, hits = append(entries, entry), append(hits, item)
		outputs[item.ID] = entry.record.Output
	}
	if len(hits) == 0 {
		return result, nil
	}
	whole := len(hits) == len(f.Items)
	var items []publishItem
	for _, entry := range entries {
		rows, err := rowEvidence(u, entry.record.Semantic, c.Now())
		if err != nil {
			return cacheResult{}, err
		}
		items = append(append(items, entry.items...), rows...)
	}
	if whole {
		unitResult, err := unitEvidence(u)
		if err != nil {
			return cacheResult{}, err
		}
		items = append(items, unitResult)
	}
	if err := publishOutputs(ctx, c.root, c.run, items, c.BeforeRename); err != nil {
		if errors.Is(err, errIncompletePublication) {
			return cacheResult{}, failed("artifact", "artifact_error")
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return cacheResult{}, err
		}
		result.Reason = "restore_rejected"
		return result, nil
	}
	if !whole {
		replayed := map[string]bool{}
		for _, item := range hits {
			replayed[item.ID] = true
		}
		c.replayed[u.ID] = replayed
		for _, item := range f.Items {
			if !replayed[item.ID] {
				result.Rows = append(result.Rows, item.Rows...)
			}
		}
		slices.Sort(result.Rows)
		result.Reason = "items_missing"
		return result, nil
	}
	result.Outcome = "hit"
	result.Reason = "record_valid"
	result.OutputDigest = outputs[f.Items[0].ID]
	if len(f.Items) > 1 {
		digest, err := semanticDigest(outputs)
		if err != nil {
			return cacheResult{}, err
		}
		result.OutputDigest = digest
	}
	return result, nil
}

// itemArtifacts are the reusable artifacts an item's record holds: the
// unit's, when the unit is one item, and none otherwise.
func itemArtifacts(u unit, f cacheFact) []artifact {
	if len(f.Items) != 1 {
		return nil
	}
	return u.Artifacts
}

func (c *nativeCache) readEntry(ctx context.Context, directory string, u unit, f cacheFact, item cacheItem) (cacheEntry, error) {
	root, err := harnesslocal.OpenDirectory(directory, true)
	if err != nil {
		return cacheEntry{}, err
	}
	defer root.Close()
	bytes, err := harnesslocal.ReadFileAt(root, "record.json", 32*1024*1024, false)
	if err != nil {
		return cacheEntry{}, err
	}
	value, err := harnessschema.Decode(bytes)
	if err != nil || harnessschema.Validate(cacheSchema, value) != nil {
		return cacheEntry{}, harnesslocal.ErrUnsafe
	}
	var record cacheRecord
	if err := json.Unmarshal(bytes, &record); err != nil {
		return cacheEntry{}, err
	}
	declared := itemArtifacts(u, f)
	if record.Schema != cacheSchema || record.Profile != textValue(f.Profile) || record.Policy != u.CachePolicy || record.ItemID != item.ID || record.Input != item.InputDigest || len(record.Artifacts) != len(declared) {
		return cacheEntry{}, harnesslocal.ErrUnsafe
	}
	if err := validateSemanticRows(u, item, record.Semantic); err != nil {
		return cacheEntry{}, err
	}
	artifactsRoot := filepath.Join(directory, "artifacts")
	members, err := walkArtifact(ctx, artifactsRoot)
	if err != nil {
		return cacheEntry{}, err
	}
	expected := map[string]string{}
	items := []publishItem{}
	for i, manifest := range record.Artifacts {
		if manifest.artifact != declared[i] || manifest.Input != record.Input {
			return cacheEntry{}, harnesslocal.ErrUnsafe
		}
		prefix := strconv.Itoa(i)
		expected[prefix] = "directory"
		item := publishItem{Path: manifest.Path, Destination: manifest.Destination, Mode: manifest.Mode, Type: manifest.Type, Digest: manifest.Digest, Members: manifest.Members, Payloads: map[string]string{}}
		if manifest.Type == "file" {
			if len(manifest.Members) != 0 {
				return cacheEntry{}, harnesslocal.ErrUnsafe
			}
			item.Source = filepath.Join(artifactsRoot, prefix, "0")
			expected[prefix+"/0"] = "file"
			digest, mode, err := streamRegular(ctx, item.Source, nil)
			if err != nil {
				return cacheEntry{}, err
			}
			if mode != 0600 || digest != manifest.Digest {
				return cacheEntry{}, harnesslocal.ErrUnsafe
			}
		} else {
			byPath := map[string]artifactMember{}
			previous := ""
			for j, member := range manifest.Members {
				if !safeRelative(member.Path) || member.Path <= previous {
					return cacheEntry{}, harnesslocal.ErrUnsafe
				}
				previous = member.Path
				parent := filepath.ToSlash(filepath.Dir(member.Path))
				if parent != "." && byPath[parent].Type != "directory" {
					return cacheEntry{}, harnesslocal.ErrUnsafe
				}
				byPath[member.Path] = member
				if member.Type == "directory" {
					digest, err := directoryDigest(member)
					if err != nil || digest != member.Digest {
						return cacheEntry{}, harnesslocal.ErrUnsafe
					}
				} else {
					relative := prefix + "/" + strconv.Itoa(j)
					expected[relative] = "file"
					source := filepath.Join(artifactsRoot, relative)
					digest, mode, err := streamRegular(ctx, source, nil)
					if err != nil {
						return cacheEntry{}, err
					}
					if mode != 0600 || digest != member.Digest {
						return cacheEntry{}, harnesslocal.ErrUnsafe
					}
					item.Payloads[member.Path] = source
				}
			}
			digest, err := semanticDigest(manifest.Members)
			if err != nil || digest != manifest.Digest {
				return cacheEntry{}, harnesslocal.ErrUnsafe
			}
		}
		items = append(items, item)
	}
	if len(expected) != len(members) {
		return cacheEntry{}, harnesslocal.ErrUnsafe
	}
	for _, member := range members {
		if expected[member.Path] != member.Type || member.Type == "directory" && member.Mode != "0700" || member.Type == "file" && member.Mode != "0600" {
			return cacheEntry{}, harnesslocal.ErrUnsafe
		}
	}
	digest, err := semanticDigest(map[string]any{"semantic_result": record.Semantic, "artifacts": record.Artifacts})
	if err != nil || digest != record.Output {
		return cacheEntry{}, harnesslocal.ErrUnsafe
	}
	if harnesslocal.CheckDirectory(root, directory) != nil {
		return cacheEntry{}, harnesslocal.ErrUnsafe
	}
	return cacheEntry{record: record, items: items, directory: directory}, nil
}

// validateSemanticRows proves a record's rows are exactly its item's, each
// with the runner its unit binds it to.
func validateSemanticRows(u unit, item cacheItem, result semanticRows) error {
	ids := []string{}
	bindings := map[string]string{}
	for _, row := range u.Rows {
		bindings[row.ID] = row.Runner
	}
	for _, row := range result.Rows {
		if bindings[row.ID] != row.Runner {
			return harnesslocal.ErrUnsafe
		}
		ids = append(ids, row.ID)
	}
	slices.Sort(ids)
	if result.Status != "passed" || !slices.Equal(ids, item.Rows) {
		return harnesslocal.ErrUnsafe
	}
	return nil
}

// rowEvidence is the current-run row results a record replays.
func rowEvidence(u unit, result semanticRows, now time.Time) ([]publishItem, error) {
	items := []publishItem{}
	stamp := now.UTC().Format("2006-01-02T15:04:05.000Z")
	for _, row := range result.Rows {
		value := map[string]any{"schema_id": harnessrowresult.ID, "row_id": row.ID, "runner": row.Runner, "terminal_state": "passed", "duration_ms": 0, "wall_duration_ms": 0, "exit_code": 0, "failure_class": nil, "failure_reason": nil, "failure_diagnostic": nil, "started_at": stamp, "finished_at": stamp}
		bytes, err := documentBytes(harnessrowresult.ID, value)
		if err != nil {
			return nil, err
		}
		items = append(items, publishItem{Type: "file", Path: "rows/" + row.ID + ".json", Destination: "run_root", Mode: "0600", Bytes: append(bytes, '\n')})
	}
	return items, nil
}

// unitEvidence is the result of a unit whose every item was replayed.
func unitEvidence(u unit) (publishItem, error) {
	for _, name := range u.Evidence {
		if strings.HasPrefix(name, "unit-results/") {
			value := map[string]any{"schema_id": harnessunitresult.ID, "unit_id": u.ID, "semantic_digest": u.Digest, "status": "passed", "exit_code": nil, "signal": nil, "failure_class": nil, "failure_reason": nil, "evidence_outputs": u.Evidence, "missing_outputs": []string{}, "items_run": []string{}}
			bytes, err := documentBytes(harnessunitresult.ID, value)
			if err != nil {
				return publishItem{}, err
			}
			return publishItem{Type: "file", Path: name, Destination: "run_root", Mode: "0600", Bytes: append(bytes, '\n')}, nil
		}
	}
	return publishItem{}, harnesslocal.ErrUnsafe
}

// snapshot is the record of one item a passed run executed: its rows'
// published results and, for a unit that is one item, its artifacts.
func (c *nativeCache) snapshot(ctx context.Context, u unit, f cacheFact, item cacheItem) (cacheRecord, []publishItem, error) {
	record := cacheRecord{Schema: cacheSchema, Profile: textValue(f.Profile), Policy: u.CachePolicy, ItemID: item.ID, Input: item.InputDigest, Semantic: semanticRows{Status: "passed", Rows: []cachedRow{}}, Artifacts: []cachedArtifact{}, Created: c.Now().UTC().Format("2006-01-02T15:04:05.000Z")}
	items := []publishItem{}
	for _, row := range item.Rows {
		bytes, err := harnesslocal.ReadFile(filepath.Join(c.run, "rows", row+".json"), 16*1024*1024, false)
		if err != nil {
			return cacheRecord{}, nil, err
		}
		value, err := harnessschema.Decode(bytes)
		if err != nil || harnessschema.Validate(harnessrowresult.ID, value) != nil {
			return cacheRecord{}, nil, harnesslocal.ErrUnsafe
		}
		object := value.(map[string]any)
		if object["row_id"] != row || object["terminal_state"] != "passed" {
			return cacheRecord{}, nil, harnesslocal.ErrUnsafe
		}
		record.Semantic.Rows = append(record.Semantic.Rows, cachedRow{ID: row, Runner: object["runner"].(string)})
	}
	for i, declared := range itemArtifacts(u, f) {
		base := c.root
		if declared.Destination == "run_root" {
			base = c.run
		}
		name := filepath.Join(base, declared.Path)
		info, err := os.Lstat(name)
		if err != nil || modeString(info.Mode().Perm()) != declared.Mode {
			return cacheRecord{}, nil, harnesslocal.ErrUnsafe
		}
		manifest := cachedArtifact{artifact: declared, Input: record.Input, Members: []artifactMember{}}
		if declared.Type == "file" {
			digest, _, err := streamRegular(ctx, name, nil)
			if err != nil {
				return cacheRecord{}, nil, err
			}
			manifest.Digest = digest
			items = append(items, publishItem{Type: "file", Path: fmt.Sprintf("artifacts/%d/0", i), Destination: "run_root", Mode: "0600", Source: name, Digest: digest})
		} else {
			if !info.IsDir() {
				return cacheRecord{}, nil, harnesslocal.ErrUnsafe
			}
			members, err := walkArtifact(ctx, name)
			if err != nil {
				return cacheRecord{}, nil, err
			}
			manifest.Members = members
			manifest.Digest, err = semanticDigest(members)
			if err != nil {
				return cacheRecord{}, nil, err
			}
			for j, member := range members {
				if member.Type == "file" {
					items = append(items, publishItem{Type: "file", Path: fmt.Sprintf("artifacts/%d/%d", i, j), Destination: "run_root", Mode: "0600", Source: filepath.Join(name, member.Path), Digest: member.Digest})
				}
			}
		}
		record.Artifacts = append(record.Artifacts, manifest)
	}
	var err error
	record.Output, err = semanticDigest(map[string]any{"semantic_result": record.Semantic, "artifacts": record.Artifacts})
	return record, items, err
}

// Store records each item of a passed unit that its run executed; the
// items a lookup replayed already have their records. An item whose
// closure changed during the run, or whose result cannot be read back, is
// not recorded, and no other item depends on it.
func (c *nativeCache) Store(ctx context.Context, u unit) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	f, ok := c.facts[u.ID]
	if !ok {
		return errPlan
	}
	replayed := c.replayed[u.ID]
	delete(c.replayed, u.ID)
	if c.mode == "off" || !f.Eligible {
		return nil
	}
	for _, item := range f.Items {
		if replayed[item.ID] {
			continue
		}
		if err := c.storeItem(ctx, u, f, item); err != nil {
			return err
		}
	}
	return nil
}

func (c *nativeCache) storeItem(ctx context.Context, u unit, f cacheFact, item cacheItem) error {
	if c.Fresh(ctx, item) != nil {
		return nil
	}
	record, items, err := c.snapshot(ctx, u, f, item)
	if err != nil {
		return nil
	}
	bytes, err := documentBytes(cacheSchema, record)
	if err != nil {
		return err
	}
	base := filepath.Join(c.base(), textValue(f.Profile))
	parent, err := harnesslocal.PrivateDirectory(base)
	if err != nil {
		return err
	}
	defer parent.Close()
	name := ".staging-" + uuid()
	if err := unix.Mkdirat(int(parent.Fd()), name, 0700); err != nil {
		return err
	}
	staging := filepath.Join(base, name)
	var identity unix.Stat_t
	if err := unix.Fstatat(int(parent.Fd()), name, &identity, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return err
	}
	owned := true
	defer func() {
		if owned {
			_ = removeOwnedOutput(parent, name, identity)
		}
	}()
	artifacts, err := harnesslocal.PrivateDirectory(filepath.Join(staging, "artifacts"))
	if err != nil {
		return err
	}
	artifacts.Close()
	for i := range record.Artifacts {
		directory, err := harnesslocal.PrivateDirectory(filepath.Join(staging, "artifacts", strconv.Itoa(i)))
		if err != nil {
			return err
		}
		directory.Close()
	}
	if err := publishOutputs(ctx, c.root, staging, items, nil); err != nil {
		return err
	}
	if err := harnesslocal.PublishNew(filepath.Join(staging, "record.json"), append(bytes, '\n')); err != nil {
		return err
	}
	if _, err := c.readEntry(ctx, staging, u, f, item); err != nil {
		return err
	}
	if c.Fresh(ctx, item) != nil {
		return nil
	}
	destination := filepath.Base(c.directory(f, item))
	for attempt := 0; attempt < 2; attempt++ {
		if err := harnesslocal.CheckDirectory(parent, base); err != nil {
			return err
		}
		err = unix.Renameat2(int(parent.Fd()), name, int(parent.Fd()), destination, unix.RENAME_NOREPLACE)
		if err == nil {
			owned = false
			return parent.Sync()
		}
		if !errors.Is(err, unix.EEXIST) && !errors.Is(err, unix.ENOTEMPTY) {
			return err
		}
		if _, err := c.readEntry(ctx, c.directory(f, item), u, f, item); err == nil {
			return nil
		}
		if err := c.quarantine(c.directory(f, item)); err != nil {
			return err
		}
	}
	return harnesslocal.ErrUnsafe
}
func (c *nativeCache) quarantine(directory string) error {
	parent, err := openOutputParent(directory, false)
	if err != nil {
		return err
	}
	defer parent.close()
	if parent.check() != nil {
		return harnesslocal.ErrUnsafe
	}
	// Quarantine in the same proven parent; the closed prefix cannot be selected
	// as a content-addressed key and preserves corrupt bytes for diagnosis.
	err = unix.Renameat2(int(parent.file.Fd()), parent.leaf, int(parent.file.Fd()), ".quarantine-"+parent.leaf+"-"+uuid(), unix.RENAME_NOREPLACE)
	if errors.Is(err, unix.ENOENT) {
		return nil
	}
	return err
}

// Close releases nothing: every record is published under its key or
// removed with its staging directory when Record returns.
func (c *nativeCache) Close() error {
	return nil
}
