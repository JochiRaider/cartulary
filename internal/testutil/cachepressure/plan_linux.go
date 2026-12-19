// Package cachepressure plans offline cache collection using allocated filesystem bytes.
package cachepressure

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"syscall"
)

const GiB int64 = 1 << 30

// Group holds an output and the records that reference it. Used is the latest
// modification (last-use) time among them, in nanoseconds.
type Group struct {
	ID      string
	Used    int64
	Bytes   int64
	Records []string
	Outputs []string
}

type Plan struct {
	Before, High, Low int64
	Active            bool
	Reclaim           int64
	Groups            []*Group
}

// Select chooses whole groups, oldest first, until usage reaches low. Resume
// finishes an interrupted collection even if usage has already crossed high.
func Select(before, high, low int64, resume bool, eligible []*Group) Plan {
	p := Plan{Before: before, High: high, Low: low}
	if before < high && !resume {
		return p
	}
	p.Active = true
	sort.Slice(eligible, func(i, j int) bool {
		if eligible[i].Used == eligible[j].Used {
			return eligible[i].ID < eligible[j].ID
		}
		return eligible[i].Used < eligible[j].Used
	})
	for _, group := range eligible {
		if before-p.Reclaim <= low {
			break
		}
		if group.Bytes > 0 {
			p.Groups = append(p.Groups, group)
			p.Reclaim += group.Bytes
		}
	}
	return p
}

func Blocks(info fs.FileInfo) int64 { return info.Sys().(*syscall.Stat_t).Blocks * 512 }

// Measure counts directory allocation too. Cache formats own single-link
// files. Refuse ambiguous ownership rather than counting externally linked
// bytes as reclaimable. WalkDir never follows symlinks.
func Measure(path string) (int64, error) {
	var size int64
	err := filepath.WalkDir(path, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.IsDir() && (!info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1) {
			return fmt.Errorf("unexpected cache file type or link count at %s", name)
		}
		size += Blocks(info)
		return nil
	})
	return size, err
}

func Digest(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// RealDirectory rejects symlink components, including the cache root itself.
func RealDirectory(path string) error {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	if resolved != path {
		return fmt.Errorf("cache path traverses a symlink: %s", path)
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("expected a cache directory at %s", path)
	}
	return nil
}
