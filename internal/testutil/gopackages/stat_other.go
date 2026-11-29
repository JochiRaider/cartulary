//go:build !linux

package gopackages

import (
	"io/fs"
	"time"
)

// changeTime is a file's modification time where no status-change time is
// read.
func changeTime(info fs.FileInfo) time.Time { return info.ModTime() }

// statIdentity is what a stat says about an executable.
func statIdentity(info fs.FileInfo) []int64 {
	return []int64{info.Size(), info.ModTime().UnixNano()}
}
