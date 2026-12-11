//go:build linux

package harnessplan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"github.com/JochiRaider/cartulary/internal/testutil/executableinput"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/executableinputpolicy"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSourceSnapshot(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatal("git is required to enumerate repository inputs")
	}
	root := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		command := exec.Command("git", append([]string{"-c", "user.name=planner", "-c", "user.email=planner@example.invalid", "-c", "commit.gpgsign=false"}, args...)...)
		command.Dir = root
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, output)
		}
	}
	write := func(relative, content string, mode os.FileMode) {
		t.Helper()
		path := filepath.Join(root, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
		// The snapshot records modes, so the fixture must not depend on the
		// caller's umask: nested real runs execute under umask 077.
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q")
	write(executableinput.PolicyPath, `{"schema_id":"`+executableinputpolicy.ID+`","restricted_roots":["notes"],"documentation_maintenance_roots":["tools/notes"],"machine_evidence_roots":["evidence"]}`, 0o644)
	write("main.go", "package main\n", 0o644)
	write("tools/run.sh", "#!/bin/sh\n", 0o755)
	write("notes/guide.go", "package notes\n", 0o644)
	write("guide.md", "# guide\n", 0o644)
	write("pkg/README", "read me\n", 0o644)
	write("pkg/Readme.txt", "read me\n", 0o644)
	write("pkg/guide.mkd", "# guide\n", 0o644)
	write("tools/notes/trace.mjs", "export {};\n", 0o644)
	write(".gitignore", "ignored.go\n", 0o644)
	write("ignored.go", "package ignored\n", 0o644)
	write("removed.go", "package removed\n", 0o644)
	if err := os.Symlink("main.go", filepath.Join(root, "link.go")); err != nil {
		t.Fatal(err)
	}
	run("add", "-A")
	run("commit", "-q", "-m", "fixture")
	if err := os.Remove(filepath.Join(root, "removed.go")); err != nil {
		t.Fatal(err)
	}
	write("untracked.go", "package untracked\n", 0o644)

	t.Run("enumerates executable source and its state", func(t *testing.T) {
		snapshot, err := CaptureSource(root)
		if err != nil {
			t.Fatal(err)
		}
		// Git does not ignore the graph cache here, so no memo is kept: it
		// would become a source input itself.
		if _, err := os.Stat(filepath.Join(root, GraphCacheDirectory)); snapshot.Memoized || !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("memoized %v, graph cache %v", snapshot.Memoized, err)
		}
		var paths []string
		kinds := map[string]SourceInput{}
		for _, input := range snapshot.Inputs {
			paths = append(paths, input.Path)
			kinds[input.Path] = input
		}
		want := []string{".gitignore", "link.go", "main.go", "tools/executable_input_policy.json", "tools/run.sh", "untracked.go"}
		if !slices.Equal(paths, want) {
			t.Fatalf("paths = %v, want %v", paths, want)
		}
		if kinds["link.go"].Kind != "symlink" || kinds["tools/run.sh"].Mode != "0755" || kinds["main.go"].Mode != "0644" {
			t.Fatalf("kinds and modes = %+v", kinds)
		}
		if snapshot.State != "dirty" || len(snapshot.Commit) != 40 {
			t.Fatalf("state %s, commit %q", snapshot.State, snapshot.Commit)
		}
		again, err := CaptureSource(root)
		if err != nil || !slices.Equal(again.Inputs, snapshot.Inputs) {
			t.Fatal("snapshot is not deterministic")
		}
	})

	t.Run("a committed worktree is clean", func(t *testing.T) {
		run("add", "-A")
		run("commit", "-q", "-m", "settle")
		snapshot, err := CaptureSource(root)
		if err != nil || snapshot.State != "clean" {
			t.Fatalf("state %s, %v", snapshot.State, err)
		}
		write("guide.md", "# changed guide\n", 0o644)
		if snapshot, err := CaptureSource(root); err != nil || snapshot.State != "clean" {
			t.Fatalf("documentation changed the executable state: %s, %v", snapshot.State, err)
		}
	})

	t.Run("Git's index is part of the snapshot: tracking a file changes it, documentation does not", func(t *testing.T) {
		capture := func() SourceSnapshot {
			t.Helper()
			snapshot, err := CaptureSource(root)
			if err != nil {
				t.Fatal(err)
			}
			if now, err := IndexDigest(root); err != nil || now != snapshot.Index {
				t.Fatalf("IndexDigest = %s, %v; the snapshot holds %s", now, err, snapshot.Index)
			}
			return snapshot
		}
		before := capture()
		write("staged.go", "package staged\n", 0o644)
		untracked := capture()
		run("add", "staged.go")
		tracked := capture()
		// The files are byte for byte the same; only Git's view moved (G122).
		if untracked.Index != before.Index || !slices.Equal(tracked.Inputs, untracked.Inputs) || tracked.Index == untracked.Index {
			t.Fatalf("index before %s, untracked %s, tracked %s", before.Index, untracked.Index, tracked.Index)
		}
		write("guide.md", "# staged guide\n", 0o644)
		write("notes/guide.go", "package notes // staged\n", 0o644)
		run("add", "guide.md", "notes/guide.go")
		if documentation := capture(); documentation.Index != tracked.Index {
			t.Fatal("staging documentation changed the snapshot's index")
		}
		run("commit", "-q", "-m", "track")
	})

	t.Run("a settled file keeps its digest until its identity changes", func(t *testing.T) {
		defer func(margin time.Duration) { settleMargin = margin }(settleMargin)
		settleMargin = -time.Hour // every file counts as settled
		write(".gitignore", "ignored.go\n.cache/\n", 0o644)
		write("memo.txt", "one\n", 0o644)
		digestOf := func(snapshot SourceSnapshot) string {
			for _, input := range snapshot.Inputs {
				if input.Path == "memo.txt" {
					return input.ByteDigest
				}
			}
			t.Fatal("memo.txt is not in the snapshot")
			return ""
		}
		first, err := CaptureSource(root)
		if err != nil || !first.Memoized {
			t.Fatalf("memoized %v, %v", first.Memoized, err)
		}
		// A recorded digest is used while the file's identity is unchanged.
		memo := filepath.Join(root, GraphCacheDirectory, digestMemoName)
		data, err := os.ReadFile(memo)
		if err != nil {
			t.Fatal(err)
		}
		forged := "sha256:" + strings.Repeat("0", 64)
		if err := os.WriteFile(memo, []byte(strings.Replace(string(data), digestOf(first), forged, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		if second, err := CaptureSource(root); err != nil || digestOf(second) != forged {
			t.Fatalf("the memo was not consulted: %v", err)
		}
		// A change with the same size and modification time still moves the
		// change time, so the file is hashed again.
		info, err := os.Stat(filepath.Join(root, "memo.txt"))
		if err != nil {
			t.Fatal(err)
		}
		write("memo.txt", "two\n", 0o644)
		if err := os.Chtimes(filepath.Join(root, "memo.txt"), info.ModTime(), info.ModTime()); err != nil {
			t.Fatal(err)
		}
		third, err := CaptureSource(root)
		sum := sha256.Sum256([]byte("two\n"))
		if err != nil || digestOf(third) != "sha256:"+hex.EncodeToString(sum[:]) {
			t.Fatalf("a changed file kept its recorded digest: %v", err)
		}
	})

	t.Run("a nested repository fails the snapshot", func(t *testing.T) {
		nested := filepath.Join(root, "vendor/other")
		if err := os.MkdirAll(nested, 0o755); err != nil {
			t.Fatal(err)
		}
		command := exec.Command("git", "init", "-q")
		command.Dir = nested
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, output)
		}
		if _, err := CaptureSource(root); !errors.Is(err, ErrPlan) {
			t.Fatalf("CaptureSource = %v, want ErrPlan", err)
		}
	})

	// The JavaScript and Go classifiers agree on one shared corpus
	// (TH-HARNESS-REQ-607); the JavaScript half is checked by the catalog
	// metadata tests.
	t.Run("the classifier matches the shared corpus", func(t *testing.T) {
		//cartulary:reads tools/harness/tests/fixtures/documentation-path-corpus.json
		data, err := os.ReadFile(checkout.Path(t, "tools/harness/tests/fixtures/documentation-path-corpus.json"))
		if err != nil {
			t.Fatal(err)
		}
		var corpus struct {
			Policy   executableinput.Policy `json:"policy"`
			Paths    [][2]string            `json:"paths"`
			Pathspec []string               `json:"pathspec"`
		}
		if err := json.Unmarshal(data, &corpus); err != nil || len(corpus.Paths) == 0 {
			t.Fatalf("corpus: %v", err)
		}
		for _, entry := range corpus.Paths {
			if got := corpus.Policy.Classify(entry[0]); string(got) != entry[1] {
				t.Errorf("Classify(%q) = %s, want %s", entry[0], got, entry[1])
			}
		}
		if got := corpus.Policy.Pathspec(); !slices.Equal(got, corpus.Pathspec) {
			t.Errorf("Pathspec() = %q, want %q", got, corpus.Pathspec)
		}
	})
}
