package cachemaintenance

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/JochiRaider/cartulary/internal/testutil/cachepressure"
)

const (
	goHigh = 128 * cachepressure.GiB
	goLow  = 96 * cachepressure.GiB
)

// Go stores action records as <action>-a and outputs as <output>-d. Many
// actions can reference the same output. Evict each output with all its
// records, ordered by the most recent use of any member.
func goPlan(root string, resume bool) (cachepressure.Plan, error) {
	before, err := cachepressure.Measure(root)
	if err != nil {
		return cachepressure.Plan{}, err
	}
	if before < goHigh && !resume {
		return cachepressure.Select(before, goHigh, goLow, false, nil), nil
	}
	groups, err := goGroups(root)
	if err != nil {
		return cachepressure.Plan{}, err
	}
	return cachepressure.Select(before, goHigh, goLow, resume, groups), nil
}

func goGroups(root string) ([]*cachepressure.Group, error) {
	groups := map[string]*cachepressure.Group{}
	for shard := 0; shard < 256; shard++ {
		prefix := fmt.Sprintf("%02x", shard)
		dir := filepath.Join(root, prefix)
		entries, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			name := entry.Name()
			if len(name) != 66 || !strings.HasPrefix(name, prefix) ||
				!cachepressure.Digest(name[:64]) || (name[64:] != "-a" && name[64:] != "-d") {
				continue
			}
			path := filepath.Join(dir, name)
			info, err := entry.Info()
			if err != nil {
				return nil, err
			}
			size := cachepressure.Blocks(info)
			id := name[:64]
			record := name[64:] == "-a"
			if record {
				id, err = goOutputID(path, id, info)
			} else if entry.IsDir() {
				// PutExecutable uses a directory containing a single named binary.
				var files []os.DirEntry
				files, err = os.ReadDir(path)
				if err == nil && !executableDirectory(files) {
					return nil, fmt.Errorf("unrecognized Go executable directory %s", path)
				}
				if err == nil && len(files) == 1 {
					var bin os.FileInfo
					bin, err = files[0].Info()
					if err == nil {
						size += cachepressure.Blocks(bin)
					}
				}
			}
			if err != nil {
				return nil, err
			}
			g := groups[id]
			if g == nil {
				g = &cachepressure.Group{ID: id}
				groups[id] = g
			}
			g.Used = max(g.Used, info.ModTime().UnixNano())
			g.Bytes += size
			if record {
				g.Records = append(g.Records, path)
			} else {
				g.Outputs = append(g.Outputs, path)
			}
		}
	}
	eligible := make([]*cachepressure.Group, 0, len(groups))
	for _, g := range groups {
		eligible = append(eligible, g)
	}
	return eligible, nil
}

// A partially removed cached executable can leave its empty directory.
func executableDirectory(files []os.DirEntry) bool {
	return len(files) == 0 || len(files) == 1 && files[0].Type().IsRegular() && files[0].Name() != ".git"
}

func goOutputID(path, action string, info os.FileInfo) (string, error) {
	// The Go disk-cache v1 index entry is exactly 175 bytes including newline.
	if !info.Mode().IsRegular() || info.Size() != 175 {
		return "", fmt.Errorf("unsupported Go action record %s", path)
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOATIME, 0)
	if err != nil {
		return "", err
	}
	defer f.Close()
	var data [175]byte
	n, err := f.ReadAt(data[:], 0)
	fields := bytes.Fields(data[:])
	if err != nil || n != len(data) || data[174] != '\n' || len(fields) != 5 || string(fields[0]) != "v1" ||
		string(fields[1]) != action || !cachepressure.Digest(string(fields[2])) {
		return "", fmt.Errorf("invalid Go action record %s", path)
	}
	for _, value := range fields[3:] {
		v, err := strconv.ParseInt(string(value), 10, 64)
		if err != nil || v < 0 {
			return "", fmt.Errorf("invalid Go action size or timestamp at %s", path)
		}
	}
	return string(fields[2]), nil
}

func removeGoGroup(g *cachepressure.Group) error {
	for _, name := range g.Records {
		if err := os.Remove(name); err != nil {
			return err
		}
	}
	for _, name := range g.Outputs {
		info, err := os.Lstat(name)
		if err != nil {
			return err
		}
		if info.IsDir() {
			files, err := os.ReadDir(name)
			if err != nil {
				return err
			}
			if !executableDirectory(files) {
				return fmt.Errorf("unrecognized Go executable directory %s", name)
			}
			if len(files) == 1 {
				if err := os.Remove(filepath.Join(name, files[0].Name())); err != nil {
					return err
				}
			}
		}
		if err := os.Remove(name); err != nil {
			return err
		}
	}
	return nil
}
