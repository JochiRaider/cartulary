package artifactstore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/cachepressure"
)

func testPressureCollection(t *testing.T) {
	s, views := fixture(t)
	p := &fakeProducer{content: "old"}
	cold := produce(t, s, p, views, Controls{})
	key, err := p.Key()
	if err != nil {
		t.Fatal(err)
	}
	key2 := strings.Repeat("a", 64)
	if err := s.record("second", key2, cold.Root); err != nil {
		t.Fatal(err)
	}
	p.content = "warm"
	warm := produce(t, s, p, views, Controls{})
	now := time.Now()
	old := now.Add(-2 * unrecordedGrace)
	manifest := filepath.Join(s.Root, "objects", cold.Root+".json")
	record := s.recordPath(p.ID(), key)
	for _, name := range []string{manifest, record} {
		if err := os.Chtimes(name, old, old); err != nil {
			t.Fatal(err)
		}
	}
	if groups, err := s.pressureGroups(now); err != nil || len(groups) != 0 {
		t.Fatalf("recent second reference must protect cold root: %v, %v", groups, err)
	}
	second := s.recordPath("second", key2)
	if err := os.Chtimes(second, old, old); err != nil {
		t.Fatal(err)
	}
	before, err := cachepressure.Measure(s.Root)
	if err != nil {
		t.Fatal(err)
	}
	groups, err := s.pressureGroups(now)
	if err != nil || len(groups) != 1 || groups[0].ID != cold.Root || len(groups[0].Records) != 2 {
		t.Fatalf("eligible groups: %v, %v", groups, err)
	}
	if p, err := s.PressurePlan(now, false); err != nil || p.Active || p.Before != before {
		t.Fatalf("below threshold: %+v, %v", p, err)
	}
	predicted := cachepressure.Select(before, before, before-1, false, groups)
	if !s.verify(cold.Root) || !s.verify(warm.Root) {
		t.Fatal("preview changed the objects")
	}
	if err := s.RemovePressureGroup(predicted.Groups[0]); err != nil {
		t.Fatal(err)
	}
	after, err := cachepressure.Measure(s.Root)
	if err != nil || before-after != predicted.Reclaim || !s.verify(warm.Root) {
		t.Fatalf("allocated %d -> %d, predicted reclaim %d: %v", before, after, predicted.Reclaim, err)
	}
	for _, name := range []string{record, second, manifest, s.RootPath(cold.Root)} {
		if _, err := os.Lstat(name); !os.IsNotExist(err) {
			t.Fatalf("still present after fixture collection: %s", name)
		}
	}
}
