//go:build linux

package harnessruntime

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/JochiRaider/cartulary/internal/testutil/harnessplan"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/executableinputpolicy"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnesscacherecord"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessrowresult"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func writeFixtureFile(t *testing.T, name string, data []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, data, mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(name, mode); err != nil {
		t.Fatal(err)
	}
}
func nativeCacheFixture(t *testing.T, mode string) (*nativeCache, unit) {
	t.Helper()
	root := t.TempDir()
	run := filepath.Join(root, "results")
	if err := os.Mkdir(run, 0700); err != nil {
		t.Fatal(err)
	}
	u := engineUnit("row:fixture", 1)
	u.CachePolicy = "content_addressed"
	u.Digest = "sha256:" + strings.Repeat("a", 64)
	row := "harness.command_surface.unit.fixture"
	u.Evidence = []string{"rows/" + row + ".json", "unit-results/fixture.json"}
	u.Rows = []rowBinding{{ID: row, Runner: "shell"}}
	u.Artifacts = []artifact{{Type: "file", Path: "bin/program", Destination: "repository_artifact", Mode: "0755", Producer: u.ID}, {Type: "directory", Path: "bundle", Destination: "run_root", Mode: "0750", Producer: u.ID}}
	profile, policy, input, dependency, strategy := "test.fixture", "content_addressed", "sha256:"+strings.Repeat("b", 64), "sha256:"+strings.Repeat("c", 64), "broad"
	fact := cacheFact{UnitID: u.ID, Eligible: true, Profile: &profile, Policy: &policy, InputDigest: &input, DependencyDigest: &dependency, Strategy: &strategy,
		Items: []cacheItem{{ID: u.ID, Rows: []string{row}, InputDigest: "sha256:" + strings.Repeat("d", 64), Strategy: strategy, DependencyDigest: dependency}}}
	source := []byte("current source")
	writeFixtureFile(t, filepath.Join(root, "input.txt"), source, 0644)
	p := enginePlan(u)
	p.facts.Manifest = map[string]any{"cache_mode": mode}
	p.facts.Cache = []cacheFact{fact}
	p.facts.SourceInputs = []sourceInput{{Path: "input.txt", Kind: "file", Mode: "0644", Digest: bytesDigest(source)}}
	p.facts.CacheInputs = map[string][]int{dependency: {0}}
	c := newNativeCache(p, root, run)
	writeFixtureFile(t, filepath.Join(root, "bin/program"), []byte("program bytes"), 0755)
	writeFixtureFile(t, filepath.Join(run, "bundle/sub/content"), []byte("content bytes"), 0644)
	if err := os.Chmod(filepath.Join(run, "bundle"), 0750); err != nil {
		t.Fatal(err)
	}
	payload := map[string]any{"schema_id": harnessrowresult.ID, "row_id": row, "terminal_state": "passed", "duration_ms": 19, "exit_code": 0, "failure_class": nil, "failure_reason": nil, "failure_diagnostic": nil, "runner": "shell", "started_at": "2026-10-11T00:00:00.000Z", "finished_at": "2026-10-11T00:00:00.019Z", "wall_duration_ms": 19}
	bytes, err := documentBytes(harnessrowresult.ID, payload)
	if err != nil {
		t.Fatal(err)
	}
	writeFixtureFile(t, filepath.Join(run, u.Evidence[0]), bytes, 0600)
	t.Cleanup(func() {
		if err := c.Close(); err != nil {
			t.Error(err)
		}
	})
	return c, u
}
func TestRuntimeCacheTransactions(t *testing.T) {
	t.Run("a_restore_into_the_repository_excludes_proofs", func(t *testing.T) {
		// The fixture's unit restores a file into the repository. While its
		// lookup is between the renames, no proof of repository files starts.
		c, u := nativeCacheFixture(t, "normal")
		if err := c.Store(context.Background(), u, true); err != nil {
			t.Fatal(err)
		}
		c.BeforeRename = func(int) error {
			if c.files.TryRLock() {
				c.files.RUnlock()
				t.Error("a proof could start during a restore into the repository")
			}
			return nil
		}
		if result, err := c.Lookup(context.Background(), u); err != nil || result.Outcome != "hit" {
			t.Fatal(result, err)
		}
		if !c.files.TryLock() {
			t.Fatal("the restore kept the repository")
		}
		c.files.Unlock()
	})
	for _, phase := range []string{"read", "restore"} {
		t.Run("cancelled_"+phase+"_preserves_cache_and_outputs", func(t *testing.T) {
			c, u := nativeCacheFixture(t, "normal")
			if err := c.Store(context.Background(), u, true); err != nil {
				t.Fatal(err)
			}
			record := filepath.Join(c.directory(c.facts[u.ID], c.facts[u.ID].Items[0]), "record.json")
			before, err := os.ReadFile(record)
			if err != nil {
				t.Fatal(err)
			}
			output := filepath.Join(c.root, "bin/program")
			writeFixtureFile(t, output, []byte("current output"), 0755)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if phase == "read" {
				c.Fresh = func(context.Context, cacheItem) error { cancel(); return nil }
			} else {
				c.BeforeRename = func(int) error { cancel(); return ctx.Err() }
			}
			if _, err = c.Lookup(ctx, u); !errors.Is(err, context.Canceled) {
				t.Fatal("cache cancellation lost", err)
			}
			after, err := os.ReadFile(record)
			if err != nil || string(after) != string(before) {
				t.Fatal("valid cache quarantined or changed", err)
			}
			data, err := os.ReadFile(output)
			if err != nil || string(data) != "current output" {
				t.Fatal("cancelled restore changed output", err)
			}
		})
	}
	t.Run("cancelled_freshness_is_not_configuration_failure", func(t *testing.T) {
		c, u := nativeCacheFixture(t, "normal")
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := c.Lookup(ctx, u); !errors.Is(err, context.Canceled) {
			t.Fatal("cache cancellation lost", err)
		}
	})
	ctx := context.Background()
	t.Run("round_trip_and_fresh_semantic_rows", func(t *testing.T) {
		c, u := nativeCacheFixture(t, "normal")
		if err := c.Store(ctx, u, true); err != nil {
			t.Fatal(err)
		}
		directory := c.directory(c.facts[u.ID], c.facts[u.ID].Items[0])
		if _, err := os.Stat(filepath.Join(directory, "record.json")); err != nil {
			t.Fatal(err)
		}
		writeFixtureFile(t, filepath.Join(c.root, "bin/program"), []byte("damaged"), 0755)
		if err := os.RemoveAll(filepath.Join(c.run, "bundle")); err != nil {
			t.Fatal(err)
		}
		hit, err := c.Lookup(ctx, u)
		if err != nil || hit.Outcome != "hit" {
			t.Fatalf("%+v %v", hit, err)
		}
		bytes, _ := os.ReadFile(filepath.Join(c.root, "bin/program"))
		if string(bytes) != "program bytes" {
			t.Fatal(string(bytes))
		}
		bytes, _ = os.ReadFile(filepath.Join(c.run, "bundle/sub/content"))
		if string(bytes) != "content bytes" {
			t.Fatal(string(bytes))
		}
		bytes, _ = os.ReadFile(filepath.Join(c.run, u.Evidence[0]))
		var row map[string]any
		if err := json.Unmarshal(bytes, &row); err != nil {
			t.Fatal(err)
		}
		if row["duration_ms"] != float64(0) || row["started_at"] == "2026-10-11T00:00:00.000Z" {
			t.Fatal("historical execution evidence replayed")
		}
	})
	t.Run("off_skips_all_cache_input_work", func(t *testing.T) {
		c, u := nativeCacheFixture(t, "off")
		c.Fresh = func(context.Context, cacheItem) error {
			t.Error("off inspected inputs")
			return errors.New("unexpected")
		}
		hit, err := c.Lookup(ctx, u)
		if err != nil || hit.Reason != "mode_off" {
			t.Fatal(hit, err)
		}
		if err := c.Store(ctx, u, true); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(c.base()); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("off created cache")
		}
	})
	t.Run("fresh_selection_executes_a_reusable_result", func(t *testing.T) {
		c, u := nativeCacheFixture(t, "normal")
		if err := c.Store(ctx, u, true); err != nil {
			t.Fatal(err)
		}
		if hit, err := c.Lookup(ctx, u); err != nil || hit.Outcome != "hit" {
			t.Fatalf("stored result not reusable: %+v %v", hit, err)
		}
		c.fresh[u.Rows[0].ID] = true
		hit, err := c.Lookup(ctx, u)
		if err != nil || hit.Outcome != "bypass" || hit.Reason != "fresh_selection" {
			t.Fatalf("fresh row reused: %+v %v", hit, err)
		}
	})
	t.Run("cold_reads_bypassed_writes_allowed", func(t *testing.T) {
		c, u := nativeCacheFixture(t, "cold")
		if err := c.Store(ctx, u, true); err != nil {
			t.Fatal(err)
		}
		hit, err := c.Lookup(ctx, u)
		if err != nil || hit.Reason != "cold_read_bypass" {
			t.Fatal(hit, err)
		}
	})
	t.Run("input_change_blocks_reuse", func(t *testing.T) {
		c, u := nativeCacheFixture(t, "normal")
		if err := c.Store(ctx, u, true); err != nil {
			t.Fatal(err)
		}
		writeFixtureFile(t, filepath.Join(c.root, "input.txt"), []byte("changed source"), 0644)
		if _, err := c.Lookup(ctx, u); err == nil {
			t.Fatal("stale input reused")
		}
	})
	t.Run("concurrent_valid_entry_is_immutable", func(t *testing.T) {
		c, u := nativeCacheFixture(t, "normal")
		if err := c.Store(ctx, u, true); err != nil {
			t.Fatal(err)
		}
		name := filepath.Join(c.directory(c.facts[u.ID], c.facts[u.ID].Items[0]), "record.json")
		before, _ := os.ReadFile(name)
		writeFixtureFile(t, filepath.Join(c.root, "bin/program"), []byte("another valid output"), 0755)
		if err := c.Store(ctx, u, true); err != nil {
			t.Fatal(err)
		}
		after, _ := os.ReadFile(name)
		if string(before) != string(after) {
			t.Fatal("valid concurrent entry replaced")
		}
	})
	for _, corruption := range []string{"identity", "digest", "duplicate", "surplus", "symlink"} {
		t.Run("reject_"+corruption, func(t *testing.T) {
			c, u := nativeCacheFixture(t, "normal")
			if err := c.Store(ctx, u, true); err != nil {
				t.Fatal(err)
			}
			directory := c.directory(c.facts[u.ID], c.facts[u.ID].Items[0])
			recordPath := filepath.Join(directory, "record.json")
			bytes, err := os.ReadFile(recordPath)
			if err != nil {
				t.Fatal(err)
			}
			switch corruption {
			case "identity":
				bytes = []byte(strings.Replace(string(bytes), `"item_id":"row:fixture"`, `"item_id":"foreign"`, 1))
			case "digest":
				bytes = []byte(strings.Replace(string(bytes), `"output_digest":"sha256:`, `"output_digest":"sha256:0`, 1))
			case "duplicate":
				bytes = []byte(strings.Replace(string(bytes), `"schema_id":`, `"schema_id":"`+harnesscacherecord.ID+`","schema_id":`, 1))
			case "surplus":
				writeFixtureFile(t, filepath.Join(directory, "artifacts/0/surplus"), nil, 0600)
			case "symlink":
				name := filepath.Join(directory, "artifacts/0/0")
				if err := os.Remove(name); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(c.root, "bin/program"), name); err != nil {
					t.Fatal(err)
				}
			}
			if corruption == "identity" || corruption == "digest" || corruption == "duplicate" {
				writeFixtureFile(t, recordPath, bytes, 0600)
			}
			hit, err := c.Lookup(ctx, u)
			if err != nil || hit.Reason != "record_invalid" {
				t.Fatalf("%+v %v", hit, err)
			}
			entries, _ := filepath.Glob(filepath.Join(filepath.Dir(directory), ".quarantine-*"))
			if len(entries) != 1 {
				t.Fatal("failed evidence was not quarantined")
			}
		})
	}
}
func TestRuntimePublicationRollback(t *testing.T) {
	t.Run("parent_replacement", func(t *testing.T) {
		base := t.TempDir()
		run := filepath.Join(base, "run")
		moved := filepath.Join(base, "moved")
		writeFixtureFile(t, filepath.Join(run, "a"), []byte("original"), 0600)
		err := publishOutputs(context.Background(), base, run, []publishItem{{Type: "file", Path: "a", Destination: "run_root", Mode: "0600", Bytes: []byte("new")}}, func(int) error {
			if err := os.Rename(run, moved); err != nil {
				return err
			}
			writeFixtureFile(t, filepath.Join(run, "sentinel"), []byte("foreign"), 0600)
			return nil
		})
		if err == nil {
			t.Fatal("replaced parent accepted")
		}
		bytes, _ := os.ReadFile(filepath.Join(run, "sentinel"))
		if string(bytes) != "foreign" {
			t.Fatal("foreign parent modified")
		}
		bytes, _ = os.ReadFile(filepath.Join(moved, "a"))
		if string(bytes) != "original" {
			t.Fatal("original output changed")
		}
	})
	t.Run("replacement_is_not_rollback_authority", func(t *testing.T) {
		run := t.TempDir()
		writeFixtureFile(t, filepath.Join(run, "a"), []byte("original"), 0600)
		items := []publishItem{{Type: "file", Path: "a", Destination: "run_root", Mode: "0600", Bytes: []byte("new")}, {Type: "file", Path: "b", Destination: "run_root", Mode: "0600", Bytes: []byte("new-b")}}
		err := publishOutputs(context.Background(), run, run, items, func(index int) error {
			if index == 1 {
				if err := os.Rename(filepath.Join(run, "a"), filepath.Join(run, "moved")); err != nil {
					return err
				}
				writeFixtureFile(t, filepath.Join(run, "a"), []byte("replacement"), 0600)
				return errors.New("publication interrupted")
			}
			return nil
		})
		if !errors.Is(err, errIncompletePublication) {
			t.Fatal("missing incomplete rollback classification", err)
		}
		bytes, _ := os.ReadFile(filepath.Join(run, "a"))
		if string(bytes) != "replacement" {
			t.Fatal("replacement was deleted")
		}
		backups, _ := filepath.Glob(filepath.Join(run, ".cartulary-cache-backup-*"))
		if len(backups) != 1 {
			t.Fatal("recovery backup lost")
		}
		bytes, _ = os.ReadFile(backups[0])
		if string(bytes) != "original" {
			t.Fatal("original backup lost")
		}
	})
	root := t.TempDir()
	run := t.TempDir()
	writeFixtureFile(t, filepath.Join(run, "a"), []byte("old-a"), 0600)
	writeFixtureFile(t, filepath.Join(run, "b"), []byte("old-b"), 0600)
	items := []publishItem{{Type: "file", Path: "a", Destination: "run_root", Mode: "0600", Bytes: []byte("new-a")}, {Type: "file", Path: "b", Destination: "run_root", Mode: "0600", Bytes: []byte("new-b")}}
	err := publishOutputs(context.Background(), root, run, items, func(index int) error {
		if index == 1 {
			return errors.New("injected disk failure")
		}
		return nil
	})
	if err == nil {
		t.Fatal("failure not propagated")
	}
	for _, name := range []string{"a", "b"} {
		bytes, _ := os.ReadFile(filepath.Join(run, name))
		if string(bytes) != "old-"+name {
			t.Fatal("partial publication", name, string(bytes))
		}
	}
	entries, _ := os.ReadDir(run)
	if len(entries) != 2 {
		t.Fatal("staging leaked", entries)
	}
	if err := os.Remove(filepath.Join(run, "b")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "external"), filepath.Join(run, "b")); err != nil {
		t.Fatal(err)
	}
	if err := publishOutputs(context.Background(), root, run, items, nil); err == nil {
		t.Fatal("symlink destination accepted")
	}
	bytes, _ := os.ReadFile(filepath.Join(run, "a"))
	if string(bytes) != "old-a" {
		t.Fatal("unsafe second output changed first")
	}
}

func TestRuntimeCacheFreshness(t *testing.T) {
	t.Run("a recently changed entry is read at every lookup", func(t *testing.T) {
		c, u := nativeCacheFixture(t, "normal")
		fact := c.facts[u.ID].Items[0]
		if err := c.freshInputs(context.Background(), fact); err != nil {
			t.Fatal(err)
		}
		if _, ok := c.verified[0]; ok {
			t.Fatal("an entry changed within the racy margin was remembered")
		}
		// A same-size rewrite within one timestamp tick keeps every identity
		// field; only reading the content detects it.
		writeFixtureFile(t, filepath.Join(c.root, "input.txt"), []byte("changed source"), 0644)
		if err := c.freshInputs(context.Background(), fact); err == nil {
			t.Fatal("an edited source entry was reused")
		}
	})
	t.Run("a settled entry is proven once until its identity changes", func(t *testing.T) {
		c, u := nativeCacheFixture(t, "normal")
		c.Now = func() time.Time { return time.Now().Add(time.Hour) }
		fact := c.facts[u.ID].Items[0]
		if err := c.freshInputs(context.Background(), fact); err != nil {
			t.Fatal(err)
		}
		if _, ok := c.verified[0]; !ok {
			t.Fatal("a settled entry's identity was not remembered")
		}
		// An unchanged entry is not read again: an impossible snapshot digest
		// still passes while the identity holds.
		c.plan.facts.SourceInputs[0].Digest = "sha256:" + strings.Repeat("0", 64)
		if err := c.freshInputs(context.Background(), fact); err != nil {
			t.Fatalf("an unchanged entry was read again: %v", err)
		}
		writeFixtureFile(t, filepath.Join(c.root, "input.txt"), []byte("a longer changed source"), 0644)
		if err := c.freshInputs(context.Background(), fact); err == nil {
			t.Fatal("an entry whose identity changed was not read again")
		}
	})
	t.Run("a whole-snapshot key also proves Git's index", func(t *testing.T) {
		c, u := nativeCacheFixture(t, "normal")
		git := func(args ...string) {
			t.Helper()
			command := exec.Command("git", append([]string{"-C", c.root}, args...)...)
			if output, err := command.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v: %s", args, err, output)
			}
		}
		git("init", "-q")
		writeFixtureFile(t, filepath.Join(c.root, "tools/executable_input_policy.json"), []byte(`{"schema_id":"`+executableinputpolicy.ID+`","restricted_roots":["notes"],"documentation_maintenance_roots":[],"machine_evidence_roots":["evidence"]}`), 0644)
		writeFixtureFile(t, filepath.Join(c.root, "later.txt"), []byte("present before the run\n"), 0644)
		git("add", "input.txt", "tools/executable_input_policy.json")
		index, err := harnessplan.IndexDigest(c.root)
		if err != nil {
			t.Fatal(err)
		}
		strategy := "snapshot"
		unitFact := c.facts[u.ID]
		unitFact.Strategy = &strategy
		unitFact.Items[0].Strategy = strategy
		c.facts[u.ID] = unitFact
		fact := unitFact.Items[0]
		c.plan.gitIndex = index
		if err := c.freshInputs(context.Background(), fact); err != nil {
			t.Fatalf("the planned index was not proven: %v", err)
		}
		// Git begins tracking a file during the run, its bytes unchanged: the
		// key no longer describes what the unit may ask Git, so the unit is
		// neither reused nor recorded (G122).
		git("add", "later.txt")
		if err := c.freshInputs(context.Background(), fact); err == nil {
			t.Fatal("a result keyed on the whole snapshot was proven under a changed index")
		}
		if result, err := c.Lookup(context.Background(), u); err == nil {
			t.Fatalf("lookup under a changed index = %+v", result)
		}
		if err := c.Store(context.Background(), u, true); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(c.directory(unitFact, fact)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("a result was recorded under a changed index: %v", err)
		}
		// A key on any other strategy never asks Git.
		broad := fact
		broad.Strategy = "broad"
		if err := c.freshInputs(context.Background(), broad); err != nil {
			t.Fatalf("a broad key consulted Git's index: %v", err)
		}
		// A plan that holds no index proves no whole-snapshot key.
		git("reset", "-q", "later.txt")
		c.plan.gitIndex, c.indexProof = "", nil
		if err := c.freshInputs(context.Background(), fact); err == nil {
			t.Fatal("a whole-snapshot key was proven without a planned index")
		}
	})
}

// TestRuntimeCacheItems covers records per item (G115): a unit replays the
// items whose records are valid, runs the rest alone, and records only what
// it ran.
func TestRuntimeCacheItems(t *testing.T) {
	ctx := context.Background()
	fixture := func(t *testing.T) (*nativeCache, unit) {
		t.Helper()
		root := t.TempDir()
		run := filepath.Join(root, "results")
		if err := os.Mkdir(run, 0700); err != nil {
			t.Fatal(err)
		}
		a, b := "harness.fixture.unit.a", "harness.fixture.unit.b"
		u := engineUnit("go:fixture", 1)
		u.CachePolicy = "content_addressed"
		u.Digest = "sha256:" + strings.Repeat("a", 64)
		u.Command = command{Executable: "go", Args: []string{"test", "-json", "-count=1", "-p=1", "-run", "^(?:TestA|TestB)$", "./internal/fixture"}, Environment: map[string]string{}}
		u.Rows = []rowBinding{{ID: a, Runner: "go", Selectors: []string{"TestA"}}, {ID: b, Runner: "go", Selectors: []string{"TestB"}}}
		u.Evidence = []string{"rows/" + a + ".json", "rows/" + b + ".json", "unit-results/go-fixture.json"}
		profile, policy, input, dependency, strategy := "test.fixture", "content_addressed", "sha256:"+strings.Repeat("b", 64), "sha256:"+strings.Repeat("c", 64), "go_packages"
		fact := cacheFact{UnitID: u.ID, Eligible: true, Profile: &profile, Policy: &policy, InputDigest: &input, DependencyDigest: &dependency, Strategy: &strategy,
			Items: []cacheItem{
				{ID: a, Rows: []string{a}, InputDigest: "sha256:" + strings.Repeat("1", 64), Strategy: strategy, DependencyDigest: dependency},
				{ID: b, Rows: []string{b}, InputDigest: "sha256:" + strings.Repeat("2", 64), Strategy: strategy, DependencyDigest: dependency},
			}}
		source := []byte("current source")
		writeFixtureFile(t, filepath.Join(root, "input.txt"), source, 0644)
		p := enginePlan(u)
		p.facts.Manifest = map[string]any{"cache_mode": "normal"}
		p.facts.Cache = []cacheFact{fact}
		p.facts.SourceInputs = []sourceInput{{Path: "input.txt", Kind: "file", Mode: "0644", Digest: bytesDigest(source)}}
		p.facts.CacheInputs = map[string][]int{dependency: {0}}
		for _, row := range []string{a, b} {
			payload := map[string]any{"schema_id": harnessrowresult.ID, "row_id": row, "terminal_state": "passed", "duration_ms": 19, "exit_code": 0, "failure_class": nil, "failure_reason": nil, "failure_diagnostic": nil, "runner": "go", "started_at": "2026-10-11T00:00:00.000Z", "finished_at": "2026-10-11T00:00:00.019Z", "wall_duration_ms": 19}
			bytes, err := documentBytes(harnessrowresult.ID, payload)
			if err != nil {
				t.Fatal(err)
			}
			writeFixtureFile(t, filepath.Join(run, "rows", row+".json"), bytes, 0600)
		}
		return newNativeCache(p, root, run), u
	}
	t.Run("every item's record makes the unit a hit", func(t *testing.T) {
		c, u := fixture(t)
		if err := c.Store(ctx, u, true); err != nil {
			t.Fatal(err)
		}
		for _, item := range c.facts[u.ID].Items {
			if _, err := os.Stat(filepath.Join(c.directory(c.facts[u.ID], item), "record.json")); err != nil {
				t.Fatalf("item %s was not recorded: %v", item.ID, err)
			}
		}
		if err := os.RemoveAll(filepath.Join(c.run, "rows")); err != nil {
			t.Fatal(err)
		}
		hit, err := c.Lookup(ctx, u)
		if err != nil || hit.Outcome != "hit" || hit.Rows != nil {
			t.Fatalf("%+v %v", hit, err)
		}
		for _, name := range u.Evidence {
			if _, err := os.Stat(filepath.Join(c.run, name)); err != nil {
				t.Fatalf("a hit did not publish %s: %v", name, err)
			}
		}
	})
	t.Run("a missing item runs alone while the rest replay", func(t *testing.T) {
		c, u := fixture(t)
		if err := c.Store(ctx, u, true); err != nil {
			t.Fatal(err)
		}
		missing := c.facts[u.ID].Items[1]
		if err := os.RemoveAll(c.directory(c.facts[u.ID], missing)); err != nil {
			t.Fatal(err)
		}
		if err := os.RemoveAll(filepath.Join(c.run, "rows")); err != nil {
			t.Fatal(err)
		}
		result, err := c.Lookup(ctx, u)
		if err != nil || result.Outcome != "miss" || result.Reason != "items_missing" || !slices.Equal(result.Rows, missing.Rows) {
			t.Fatalf("%+v %v", result, err)
		}
		// The lookup publishes nothing for a unit that still runs: a unit that
		// is never admitted has no rows of its own.
		if _, err := os.Stat(filepath.Join(c.run, "rows", u.Rows[0].ID+".json")); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("a lookup published a row of a unit that still runs", err)
		}
		// The unit's worker replays the valid item: its row is published; the
		// missing item's and the unit's result are the run's to publish.
		if err := c.Replay(ctx, u); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(c.run, "rows", u.Rows[0].ID+".json")); err != nil {
			t.Fatal("the replayed row was not published", err)
		}
		if err := c.Replay(ctx, u); err == nil {
			t.Fatal("a second replay found something to publish")
		}
		for _, name := range []string{"rows/" + missing.ID + ".json", "unit-results/go-fixture.json"} {
			if _, err := os.Stat(filepath.Join(c.run, name)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("a partial replay published %s", name)
			}
		}
		// The unit runs the missing item alone.
		run, ok := u.only(result.Rows)
		if !ok || len(run.Rows) != 1 || run.Rows[0].ID != missing.ID || run.Command.Args[5] != "^(?:TestB)$" ||
			!slices.Equal(run.Evidence, []string{"rows/" + missing.ID + ".json", "unit-results/go-fixture.json"}) {
			t.Fatalf("narrowed unit %+v %v", run, ok)
		}
		// After the run passes, only the item it ran is recorded again: the
		// replayed item's record is untouched.
		kept := filepath.Join(c.directory(c.facts[u.ID], c.facts[u.ID].Items[0]), "record.json")
		before, err := os.ReadFile(kept)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(kept); err != nil {
			t.Fatal(err)
		}
		writeFixtureFile(t, kept, before, 0600)
		info, _ := os.Stat(kept)
		payload := map[string]any{"schema_id": harnessrowresult.ID, "row_id": missing.ID, "terminal_state": "passed", "duration_ms": 3, "exit_code": 0, "failure_class": nil, "failure_reason": nil, "failure_diagnostic": nil, "runner": "go", "started_at": "2026-10-11T00:00:00.000Z", "finished_at": "2026-10-11T00:00:00.003Z", "wall_duration_ms": 3}
		bytes, err := documentBytes(harnessrowresult.ID, payload)
		if err != nil {
			t.Fatal(err)
		}
		writeFixtureFile(t, filepath.Join(c.run, "rows", missing.ID+".json"), bytes, 0600)
		if err := c.Store(ctx, u, true); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(c.directory(c.facts[u.ID], missing), "record.json")); err != nil {
			t.Fatal("the item the unit ran was not recorded", err)
		}
		if after, err := os.Stat(kept); err != nil || !os.SameFile(info, after) {
			t.Fatal("a replayed item was recorded again", err)
		}
		if hit, err := c.Lookup(ctx, u); err != nil || hit.Outcome != "hit" {
			t.Fatalf("%+v %v", hit, err)
		}
	})
	t.Run("a unit's result names the items it ran", func(t *testing.T) {
		c, u := fixture(t)
		a, b := c.facts[u.ID].Items[0].ID, c.facts[u.ID].Items[1].ID
		for name, want := range map[string][]string{"partial": {b}, "whole": {a, b}, "not run": {}} {
			var got []string
			switch name {
			case "partial":
				got = c.plan.itemsRun(u.ID, cacheResult{Outcome: "miss", Reason: "items_missing", Rows: []string{b}}, true)
			case "whole":
				got = c.plan.itemsRun(u.ID, cacheResult{Outcome: "miss", Reason: "record_missing"}, true)
			default:
				got = c.plan.itemsRun(u.ID, cacheResult{Outcome: "hit"}, false)
			}
			if !slices.Equal(got, want) {
				t.Fatalf("%s: items run %v, want %v", name, got, want)
			}
		}
	})
	// A failed row's result: an assertion, or a Vitest file that failed to
	// load.
	failRow := func(t *testing.T, c *nativeCache, row, state, class, reason string, exit int) {
		t.Helper()
		payload := map[string]any{"schema_id": harnessrowresult.ID, "row_id": row, "terminal_state": state, "duration_ms": 3, "exit_code": exit, "failure_class": class, "failure_reason": reason, "failure_diagnostic": nil, "runner": "go", "started_at": "2026-10-11T00:00:00.000Z", "finished_at": "2026-10-11T00:00:00.003Z", "wall_duration_ms": 3}
		bytes, err := documentBytes(harnessrowresult.ID, payload)
		if err != nil {
			t.Fatal(err)
		}
		writeFixtureFile(t, filepath.Join(c.run, "rows", row+".json"), bytes, 0600)
	}
	for _, failure := range []struct {
		state, class, reason string
		exit                 int
	}{{"failed", "product", "test_assertion_failure", 10}, {"infrastructure_failed", "infra", "preflight_error", 3}} {
		t.Run("a unit failed by a row "+failure.state+" records only its passed items", func(t *testing.T) {
			c, u := fixture(t)
			failedRow := c.facts[u.ID].Items[1]
			failRow(t, c, failedRow.ID, failure.state, failure.class, failure.reason, failure.exit)
			if err := c.Store(ctx, u, false); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(c.directory(c.facts[u.ID], c.facts[u.ID].Items[0]), "record.json")); err != nil {
				t.Fatal("the passed item was not recorded", err)
			}
			if _, err := os.Stat(c.directory(c.facts[u.ID], failedRow)); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("the failed item was recorded")
			}
			result, err := c.Lookup(ctx, u)
			if err != nil || result.Outcome != "miss" || result.Reason != "items_missing" || !slices.Equal(result.Rows, failedRow.Rows) {
				t.Fatalf("the next lookup = %+v %v", result, err)
			}
		})
	}
	t.Run("a failed unit whose rows all passed records nothing", func(t *testing.T) {
		// No row failed, so the unit's failure is its own: no item is
		// proven, and the next run runs the whole unit again.
		c, u := fixture(t)
		if err := c.Store(ctx, u, false); err != nil {
			t.Fatal(err)
		}
		for _, item := range c.facts[u.ID].Items {
			if _, err := os.Stat(c.directory(c.facts[u.ID], item)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("item %s was recorded", item.ID)
			}
		}
		if result, err := c.Lookup(ctx, u); err != nil || result.Outcome != "miss" || result.Reason != "record_missing" {
			t.Fatalf("the next lookup = %+v %v", result, err)
		}
	})
	t.Run("a failed unit with no rows records nothing", func(t *testing.T) {
		// An operation is one item with no rows: its result is the unit's,
		// so a failure leaves no record and the next run runs it again. The
		// same unit records when it passes.
		c, u := nativeCacheFixture(t, "normal")
		u.Rows, u.Evidence = nil, []string{"unit-results/fixture.json"}
		f := c.facts[u.ID]
		f.Items = []cacheItem{{ID: u.ID, Rows: []string{}, InputDigest: f.Items[0].InputDigest, Strategy: f.Items[0].Strategy, DependencyDigest: f.Items[0].DependencyDigest}}
		c.facts[u.ID] = f
		if err := c.Store(ctx, u, false); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(c.directory(f, f.Items[0])); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("a failed operation was recorded")
		}
		if result, err := c.Lookup(ctx, u); err != nil || result.Outcome != "miss" || result.Reason != "record_missing" {
			t.Fatalf("the lookup after a failure = %+v %v", result, err)
		}
		if err := c.Store(ctx, u, true); err != nil {
			t.Fatal(err)
		}
		if result, err := c.Lookup(ctx, u); err != nil || result.Outcome != "hit" {
			t.Fatalf("the lookup after a pass = %+v %v", result, err)
		}
	})
	t.Run("a record in progress does not hold a lookup", func(t *testing.T) {
		// Rows go to the run root and records to unique staging names, so a
		// record being written and a lookup share the repository (G155).
		c, u := fixture(t)
		entered, release := make(chan struct{}), make(chan struct{})
		// Only the first proof, the record's, waits.
		var first atomic.Bool
		c.Fresh = func(ctx context.Context, item cacheItem) error {
			if first.CompareAndSwap(false, true) {
				close(entered)
				<-release
			}
			return c.freshInputs(ctx, item)
		}
		stored := make(chan error, 1)
		go func() { stored <- c.Store(ctx, u, true) }()
		<-entered
		looked := make(chan error, 1)
		go func() { _, err := c.Lookup(ctx, u); looked <- err }()
		select {
		case err := <-looked:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("a lookup waited for a record in progress")
		}
		close(release)
		if err := <-stored; err != nil {
			t.Fatal(err)
		}
	})
	t.Run("the cache removes what it has not used for a month", func(t *testing.T) {
		// Two records: a lookup finds one valid and marks it used. A month
		// later the other is removed, with an old staging directory; the used
		// record, a recent quarantine and everything else stay.
		c, u := fixture(t)
		if err := c.Store(ctx, u, true); err != nil {
			t.Fatal(err)
		}
		fact := c.facts[u.ID]
		kept, stale := c.directory(fact, fact.Items[0]), c.directory(fact, fact.Items[1])
		start := time.Now()
		old := start.Add(-cacheRecordLifetime - time.Hour)
		staging, quarantine := filepath.Join(filepath.Dir(kept), ".staging-old"), filepath.Join(filepath.Dir(kept), ".quarantine-recent")
		for _, directory := range []string{staging, quarantine} {
			if err := os.Mkdir(directory, 0700); err != nil {
				t.Fatal(err)
			}
		}
		for _, name := range []string{filepath.Join(kept, "record.json"), filepath.Join(stale, "record.json"), staging} {
			if err := os.Chtimes(name, old, old); err != nil {
				t.Fatal(err)
			}
		}
		// Only the first item is found valid: the second item's record is
		// moved away for the lookup and back, so nothing marks it used.
		away := stale + ".away"
		if err := os.Rename(stale, away); err != nil {
			t.Fatal(err)
		}
		if result, err := c.Lookup(ctx, u); err != nil || result.Reason != "items_missing" {
			t.Fatal(result, err)
		}
		if err := os.Rename(away, stale); err != nil {
			t.Fatal(err)
		}
		exists := func(name string) bool { _, err := os.Lstat(name); return err == nil }
		c.collect()
		if !exists(kept) || exists(stale) || exists(staging) || !exists(quarantine) {
			t.Fatal("collection kept or removed the wrong entries", exists(kept), exists(stale), exists(staging), exists(quarantine))
		}
		// The store was looked at; within the interval it is not looked at again.
		if err := os.Chtimes(filepath.Join(kept, "record.json"), old, old); err != nil {
			t.Fatal(err)
		}
		c.collect()
		if !exists(kept) {
			t.Fatal("the store was collected twice within the interval")
		}
		c.Now = func() time.Time { return start.Add(cacheCollectionInterval + time.Hour) }
		c.collect()
		if exists(kept) {
			t.Fatal("a record unused for a month survived the next collection")
		}
	})
	t.Run("a record is the item's alone", func(t *testing.T) {
		c, u := fixture(t)
		if err := c.Store(ctx, u, true); err != nil {
			t.Fatal(err)
		}
		first, second := c.facts[u.ID].Items[0], c.facts[u.ID].Items[1]
		// The first item's record under the second's key names another item.
		if err := os.RemoveAll(c.directory(c.facts[u.ID], second)); err != nil {
			t.Fatal(err)
		}
		copied := exec.Command("cp", "-a", c.directory(c.facts[u.ID], first), c.directory(c.facts[u.ID], second))
		if output, err := copied.CombinedOutput(); err != nil {
			t.Fatal(err, string(output))
		}
		result, err := c.Lookup(ctx, u)
		if err != nil || result.Outcome != "miss" || !slices.Equal(result.Rows, second.Rows) {
			t.Fatalf("%+v %v", result, err)
		}
	})
}
