package cachemaintenance

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/cachepressure"
)

func TestPressure(t *testing.T) {
	t.Run("shared admission", testPressureAdmission)
	root := t.TempDir()
	write := func(path, data string, at time.Time) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	id := func(c string) string { return strings.Repeat(c, 64) }
	file := func(digest, suffix string) string {
		return filepath.Join(root, digest[:2], digest+suffix)
	}
	old, recent := time.Unix(100, 0), time.Unix(300, 0)
	action := func(key, output string, when time.Time) {
		data := fmt.Sprintf("v1 %s %s %20d %20d\n", key, output, 4, when.UnixNano())
		write(file(key, "-a"), data, when)
	}
	// One recently used key protects the shared output and its older key.
	action(id("a"), id("f"), old)
	action(id("b"), id("f"), recent)
	write(file(id("f"), "-d"), "data", old)
	binary := file(id("c"), "-d")
	write(filepath.Join(binary, "generator"), "binary", old)
	if err := os.Chtimes(binary, old, old); err != nil {
		t.Fatal(err)
	}
	action(id("d"), id("c"), old)
	write(filepath.Join(root, "fuzz", "keep"), "caller data", old)

	groups, err := goGroups(root)
	if err != nil || len(groups) != 2 {
		t.Fatalf("groups %d, err %v", len(groups), err)
	}
	before, err := cachepressure.Measure(root)
	if err != nil {
		t.Fatal(err)
	}
	if p := cachepressure.Select(before, before+1, 0, false, groups); p.Active || len(p.Groups) != 0 {
		t.Fatal("collection below the trigger")
	}
	p := cachepressure.Select(before, before, before-1, false, groups)
	if len(p.Groups) != 1 || p.Groups[0].ID != id("c") || len(p.Groups[0].Records) != 1 {
		t.Fatalf("unexpected plan %+v", p)
	}
	resumed := cachepressure.Select(before, before+1, before-1, true, groups)
	if resumed.Reclaim != p.Reclaim {
		t.Fatal("interrupted collection must still reach its target")
	}
	afterPreview, err := cachepressure.Measure(root)
	if err != nil || afterPreview != before {
		t.Fatalf("preview changed the fixture: %d, %v", afterPreview, err)
	}
	if err := removeGoGroup(p.Groups[0]); err != nil {
		t.Fatal(err)
	}
	after, err := cachepressure.Measure(root)
	if err != nil || before-after != p.Reclaim {
		t.Fatalf("allocated %d -> %d, predicted reclaim %d: %v", before, after, p.Reclaim, err)
	}
	for _, path := range []string{file(id("a"), "-a"), file(id("b"), "-a"), file(id("f"), "-d"), filepath.Join(root, "fuzz", "keep")} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
	write(file(id("e"), "-a"), "unrecognized record", old)
	if _, err := goGroups(root); err == nil {
		t.Fatal("accepted an unsupported action record")
	}
}
