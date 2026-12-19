//go:build linux

package artifactstore

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/cachepressure"
)

const (
	PressureHigh = 32 * cachepressure.GiB
	PressureLow  = 24 * cachepressure.GiB
)

// PressurePlan runs with exclusive worktree admission. Build-time age
// collection stays bounded; an offline pressure pass can drop older live keys
// and collect their objects without racing a consumer using a sealed root.
func (s Store) PressurePlan(now time.Time, resume bool) (cachepressure.Plan, error) {
	before, err := cachepressure.Measure(s.Root)
	if err != nil {
		return cachepressure.Plan{}, err
	}
	if before < PressureHigh && !resume {
		return cachepressure.Select(before, PressureHigh, PressureLow, false, nil), nil
	}
	groups, err := s.pressureGroups(now)
	if err != nil {
		return cachepressure.Plan{}, err
	}
	return cachepressure.Select(before, PressureHigh, PressureLow, resume, groups), nil
}

func (s Store) pressureGroups(now time.Time) ([]*cachepressure.Group, error) {
	groups := map[string]*cachepressure.Group{}
	keys := s.path("keys")
	err := filepath.WalkDir(keys, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			if name == keys && os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(name, ".json") {
			return nil
		}
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		var r record
		if err := json.Unmarshal(data, &r); err != nil || r.SchemaID != recordSchemaID ||
			!cachepressure.Digest(r.Key) || !cachepressure.Digest(r.Root) ||
			filepath.Base(filepath.Dir(name)) != r.Producer || s.recordPath(r.Producer, r.Key) != name {
			return fmt.Errorf("unrecognized artifact key %s", name)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		g := groups[r.Root]
		if g == nil {
			g = &cachepressure.Group{ID: r.Root}
			groups[r.Root] = g
		}
		g.Records = append(g.Records, name)
		g.Bytes += cachepressure.Blocks(info)
		g.Used = max(g.Used, info.ModTime().UnixNano())
		return nil
	})
	if err != nil {
		return nil, err
	}
	objects := s.path("objects")
	entries, err := os.ReadDir(objects)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	var eligible []*cachepressure.Group
	for _, entry := range entries {
		id := strings.TrimSuffix(entry.Name(), ".json")
		if id == entry.Name() || !cachepressure.Digest(id) {
			continue
		}
		m, err := s.manifest(id)
		if err != nil {
			return nil, err
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		g := groups[id]
		if g == nil {
			g = &cachepressure.Group{ID: id}
		}
		g.Used = max(g.Used, info.ModTime().UnixNano())
		if now.Sub(time.Unix(0, g.Used)) <= unrecordedGrace {
			continue
		}
		root := s.RootPath(id)
		bytes, err := measuredManifestRoot(root, m)
		if err != nil {
			return nil, err
		}
		g.Outputs = []string{root, s.path("objects", entry.Name())}
		g.Bytes += bytes + cachepressure.Blocks(info)
		eligible = append(eligible, g)
	}
	return eligible, nil
}

// Check names against the sealed manifest without rehashing gigabytes of
// payload. Missing files can result from an interrupted removal.
func measuredManifestRoot(root string, m manifest) (int64, error) {
	allowed := map[string]bool{".": true}
	for _, f := range m.Files {
		if !fs.ValidPath(f.Path) || f.Path == "." || strings.Contains("/"+f.Path+"/", "/.git/") {
			return 0, fmt.Errorf("invalid path in manifest for %s", root)
		}
		allowed[f.Path] = false
		for parent := filepath.Dir(f.Path); parent != "."; parent = filepath.Dir(parent) {
			allowed[parent] = true
		}
	}
	var bytes int64
	err := filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
		if name == root && os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, name)
		dir, ok := allowed[rel]
		if err != nil || !ok || dir != entry.IsDir() {
			return fmt.Errorf("unmanifested entry %s", name)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		bytes += cachepressure.Blocks(info)
		return nil
	})
	return bytes, err
}

// RemovePressureGroup is called under the same admission as PressurePlan.
// Remove all keys first; on interruption the manifest still identifies the
// unreferenced root for the next pass.
func (s Store) RemovePressureGroup(g *cachepressure.Group) error {
	for _, name := range g.Records {
		if err := os.Remove(name); err != nil {
			return err
		}
	}
	if err := removeTree(s.RootPath(g.ID)); err != nil {
		return err
	}
	return os.Remove(s.path("objects", g.ID+".json"))
}
