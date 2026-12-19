// Package cachemaintenance implements offline Linux maintenance for Cartulary caches.
package cachemaintenance

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/artifactstore"
	"github.com/JochiRaider/cartulary/internal/testutil/cachepressure"
)

type target struct {
	name, root, pending string
	plan                func(bool) (cachepressure.Plan, error)
	remove              func(*cachepressure.Group) error
}

func gitPath(args ...string) (string, error) {
	data, err := exec.Command("git", append([]string{"rev-parse"}, args...)...).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(string(data), "\n"), nil
}

// Maintain previews both caches, or applies their pressure plans while admission is held.
func Maintain(apply bool) error {
	repo, err := gitPath("--show-toplevel")
	if err != nil {
		return err
	}
	gitDir, err := gitPath("--absolute-git-dir")
	if err != nil {
		return err
	}
	cacheHome, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	machine := filepath.Join(cacheHome, "cartulary")
	goRoot := filepath.Join(machine, "go", "build")
	if configured := os.Getenv("GO_CACHE_DIR"); configured != "" && configured != goRoot {
		return fmt.Errorf("GO_CACHE_DIR differs from the operator-owned default %s", goRoot)
	}
	if configured := os.Getenv("CARTULARY_MACHINE_CACHE_DIR"); configured != "" && configured != machine {
		return fmt.Errorf("the operator only maintains the default machine cache %s", machine)
	}
	if !filepath.IsAbs(goRoot) || goRoot == repo || strings.HasPrefix(goRoot, repo+"/") {
		return fmt.Errorf("expected an absolute machine cache outside the worktree")
	}
	workspace, err := artifactstore.OpenWorkspace(repo, nil)
	if err != nil {
		return err
	}
	storeRoot, err := workspace.Directory("artifact_store")
	if err != nil || !strings.HasPrefix(storeRoot, filepath.Join(repo, ".cache", "cartulary")+"/") {
		return fmt.Errorf("invalid checkout artifact store %q", storeRoot)
	}
	store := artifactstore.Store{Root: storeRoot}
	tracked, err := exec.Command("git", "-C", repo, "ls-files", "-z", "--", storeRoot).Output()
	if err != nil {
		return err
	}
	if len(tracked) != 0 {
		return fmt.Errorf("tracked files overlap the artifact store %s", storeRoot)
	}
	targets := []target{
		{"Go build cache", goRoot, filepath.Join(machine, ".go-pressure-pending"),
			func(resume bool) (cachepressure.Plan, error) { return goPlan(goRoot, resume) }, removeGoGroup},
		{"Artifact store", storeRoot, filepath.Join(gitDir, "cartulary-artifact-pressure-pending"),
			func(resume bool) (cachepressure.Plan, error) { return store.PressurePlan(time.Now(), resume) }, store.RemovePressureGroup},
	}
	var locks []*os.File
	defer func() {
		for _, f := range locks {
			f.Close()
		}
	}()
	if err := lockWorktrees(&locks, apply); err != nil {
		return err
	}
	if apply {
		if err := checkGoIdle(); err != nil {
			return err
		}
	}
	plans := make([]cachepressure.Plan, len(targets))
	for i, t := range targets {
		info, err := os.Lstat(t.root)
		if os.IsNotExist(err) {
			fmt.Printf("%s absent: %s\n", t.name, t.root)
			continue
		}
		if err != nil {
			return err
		}
		if err := cachepressure.RealDirectory(t.root); err != nil {
			return err
		}
		if err := checkMounts(t.root); err != nil {
			return err
		}
		if err := lockPath(&locks, t.root, false); err != nil {
			return err
		}
		stat := info.Sys().(*syscall.Stat_t)
		// Existence is the complete journal entry. Even a crash immediately
		// after O_EXCL creation leaves a valid marker for this cache inode.
		targets[i].pending += fmt.Sprintf("-%d-%d", stat.Dev, stat.Ino)
		pending, err := os.Lstat(targets[i].pending)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err == nil && !pending.Mode().IsRegular() {
			return fmt.Errorf("invalid maintenance marker %s", targets[i].pending)
		}
		plan, err := t.plan(err == nil)
		if err != nil {
			return fmt.Errorf("%s: %w", t.name, err)
		}
		plans[i] = plan
		records, outputs := 0, 0
		for _, g := range plan.Groups {
			records += len(g.Records)
			outputs += len(g.Outputs)
		}
		fmt.Printf("%s %s\n  allocated %.3f GiB; trigger %.0f GiB; target %.0f GiB\n  planned %d bytes (%.3f GiB); projected %.3f GiB; groups %d; records %d; output paths %d\n",
			t.name, t.root, gib(plan.Before), gib(plan.High), gib(plan.Low), plan.Reclaim, gib(plan.Reclaim),
			gib(plan.Before-plan.Reclaim), len(plan.Groups), records, outputs)
		if plan.Active && plan.Before-plan.Reclaim > plan.Low {
			fmt.Printf("  protected data keeps %.3f GiB above target\n", gib(plan.Before-plan.Reclaim-plan.Low))
		}
	}
	if !apply {
		fmt.Println("Dry run complete.")
		return nil
	}
	for i, t := range targets {
		p := plans[i]
		if !p.Active {
			continue
		}
		if p.Before > p.Low {
			if err := markPending(t.pending); err != nil {
				return err
			}
		}
		for _, g := range p.Groups {
			if err := t.remove(g); err != nil {
				return fmt.Errorf("%s group %s: %w", t.name, g.ID, err)
			}
		}
		after, err := cachepressure.Measure(t.root)
		if err != nil {
			return err
		}
		fmt.Printf("%s reclaimed %d bytes; remaining %.3f GiB\n", t.name, p.Before-after, gib(after))
		if after > p.Low {
			return fmt.Errorf("%s: protected data prevents reaching the low watermark", t.name)
		}
		if err := os.Remove(t.pending); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func gib(n int64) float64 { return float64(n) / float64(cachepressure.GiB) }

func markPending(name string) error {
	f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if os.IsExist(err) {
		return nil // Already verified under admission.
	}
	if err != nil {
		return err
	}
	return f.Close()
}
