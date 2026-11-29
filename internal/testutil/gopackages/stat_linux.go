package gopackages

import (
	"io/fs"
	"syscall"
	"time"
)

// changeTime is the later of a file's modification and status-change times.
// The status-change time moves on every change and cannot be set back.
func changeTime(info fs.FileInfo) time.Time {
	modified := info.ModTime()
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		if changed := time.Unix(stat.Ctim.Unix()); changed.After(modified) {
			return changed
		}
	}
	return modified
}

// statIdentity is what a stat says about an executable: the same identity
// means the same program.
func statIdentity(info fs.FileInfo) []int64 {
	identity := []int64{info.Size(), info.ModTime().UnixNano()}
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		identity = append(identity, int64(stat.Dev), int64(stat.Ino), stat.Ctim.Nano())
	}
	return identity
}
