package cachemaintenance

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

func testPressureAdmission(t *testing.T) {
	// The worktree admission and the operator open the shared cache independently.
	cache := t.TempDir()
	//cartulary:reads tools/harness/workspace/admission.sh
	script, err := os.ReadFile(checkout.Path(t, "tools/harness/workspace/admission.sh"))
	if err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()
	admission := filepath.Join(repo, "tools/harness/workspace/admission.sh")
	if err := os.MkdirAll(filepath.Dir(admission), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(admission, script, 0o700); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", repo, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %s, %v", out, err)
	}
	t.Setenv("GO_CACHE_DIR", cache)
	t.Setenv("HARNESS_ACCOUNTING", "off")
	t.Setenv("HARNESS_DIAGNOSTICS", "off")
	var locks []*os.File
	if err := lockPath(&locks, cache, false); err != nil {
		t.Fatal(err)
	}
	out, runErr := exec.Command("bash", admission, "run", "--", "true").CombinedOutput()
	if err := locks[0].Close(); err != nil {
		t.Fatal(err)
	}
	if runErr == nil || !strings.Contains(string(out), "shared Go cache maintenance is active") {
		t.Fatalf("managed writer entered during maintenance: %v, %s", runErr, out)
	}
	// The admitted child inherits the shared directory lock.
	check := exec.Command("bash", admission, "run", "--", "bash", "-c", `exec 6<"$GO_CACHE_DIR"; ! flock -n -x 6`)
	if out, err := check.CombinedOutput(); err != nil {
		t.Fatalf("admitted child lost shared cache lock: %v, %s", err, out)
	}
	if err := lockPath(&locks, filepath.Join(repo, "absent-lock"), false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(repo, "absent-lock")); !os.IsNotExist(err) {
		t.Fatal("preview created an admission file")
	}
	// Simulate another worktree with a shared hold on the existing cache.
	f, err := os.Open(cache)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_SH); err != nil {
		t.Fatal(err)
	}
	if err := lockPath(&locks, cache, false); err == nil {
		t.Fatal("maintenance entered during managed use")
	}
}
