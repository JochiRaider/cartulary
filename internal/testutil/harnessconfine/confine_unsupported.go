//go:build !linux

// Package harnessconfine applies a unit's read boundary. The boundary is a
// Linux facility; the harness reference profile is Linux.
package harnessconfine

import (
	"errors"
	"io"
)

// Command is the harness binary's subcommand that confines a unit.
const Command = "confine"

// ErrUnavailable reports a host that cannot enforce the boundary.
var ErrUnavailable = errors.New("the read boundary needs Linux")

// Available reports whether this host can confine a unit.
func Available() error { return ErrUnavailable }

// Main is the confine subcommand.
func Main([]string, io.Writer) int { return 2 }
