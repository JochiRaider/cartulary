// Package harnessconfine applies a unit's read boundary
// (TH-HARNESS-REQ-876): a Landlock domain in which the unit, and every
// process it starts, can read inside the checkout only the paths the runtime
// lists. Reads outside the checkout, directory listing, and every other kind
// of access stay as they were.
//
// A unit's cache key holds the files it may read. The boundary is that claim
// enforced: a read the key leaves out fails at the read, instead of producing
// a result a later run replays.
package harnessconfine

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	// Command is the harness binary's subcommand that confines a unit.
	Command = "confine"
	// ReadsDescriptor is the descriptor the launcher reads its list from.
	ReadsDescriptor = 3
	// FailureExit is the launcher's exit code when it could not confine or
	// start the unit; FailurePrefix starts the one line it writes then.
	FailureExit   = 125
	FailurePrefix = "harnessconfine: "
	// listHeader opens every read list, so the launcher never takes another
	// descriptor's bytes for one.
	listHeader = "cartulary.read_list.v1"
	// maximumListBytes bounds the read list (a full checkout is about 1 MiB).
	maximumListBytes = 64 << 20
	// handledAccess is what the domain mediates. Reads are the boundary.
	// Moving or linking a file into another directory is mediated because
	// the kernel refuses it in every domain unless a rule allows it; the
	// domain allows it everywhere, and the kernel then still refuses a move
	// or link that would make an unreadable file readable.
	handledAccess = unix.LANDLOCK_ACCESS_FS_READ_FILE | unix.LANDLOCK_ACCESS_FS_READ_DIR | unix.LANDLOCK_ACCESS_FS_REFER
	// minimumABI is the first Landlock ABI that can allow a move or link
	// between directories (Linux 5.19).
	minimumABI = 2
)

// ErrUnavailable reports a kernel that cannot enforce the boundary.
var ErrUnavailable = errors.New("the kernel does not offer the Landlock the read boundary needs")

// Available reports whether this host can confine a unit: Landlock ABI 2 or
// later (Linux 5.19), enabled.
func Available() error {
	version, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, 0, 0, unix.LANDLOCK_CREATE_RULESET_VERSION)
	if errno != 0 {
		return fmt.Errorf("%w (%v)", ErrUnavailable, errno)
	}
	if version < minimumABI {
		return fmt.Errorf("%w: ABI %d, need %d", ErrUnavailable, version, minimumABI)
	}
	return nil
}

// Boundary is what one unit may read inside the checkout.
type Boundary struct {
	// Root is the checkout's absolute, clean path.
	Root string
	// Reads are paths relative to Root: a file, or a directory with all
	// beneath it. A path that does not exist grants nothing, and a symbolic
	// link grants nothing: what it points to needs its own entry.
	Reads []string
}

// Encode is the list as the launcher reads it: the header, then each path,
// every entry ending with a NUL.
func (b Boundary) Encode() []byte {
	size := len(listHeader) + 1
	for _, path := range b.Reads {
		size += len(path) + 1
	}
	out := append(make([]byte, 0, size), listHeader+"\x00"...)
	for _, path := range b.Reads {
		out = append(append(out, path...), 0)
	}
	return out
}

// decode reads an encoded list, refusing paths that could leave the checkout.
func decode(data []byte) ([]string, error) {
	rest, ok := strings.CutPrefix(string(data), listHeader+"\x00")
	if !ok || !strings.HasSuffix(string(data), "\x00") {
		return nil, errors.New("descriptor 3 does not carry a complete read list")
	}
	var reads []string
	for path := range strings.SplitSeq(strings.TrimSuffix(rest, "\x00"), "\x00") {
		if path == "" {
			continue
		}
		if filepath.IsAbs(path) || filepath.Clean(path) != path || path == ".." || strings.HasPrefix(path, "../") {
			return nil, fmt.Errorf("read list names a path outside the checkout: %q", path)
		}
		reads = append(reads, path)
	}
	return reads, nil
}

// ruleset is a Landlock ruleset under construction.
type ruleset struct{ fd int }

func (r ruleset) add(path string, access uint64) error {
	// A rule belongs to the entry itself, never to a link's target: a link
	// beside the checkout must not open the checkout.
	fd, err := unix.Open(path, unix.O_PATH|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if errors.Is(err, unix.ENOENT) || errors.Is(err, unix.ENOTDIR) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer unix.Close(fd)
	rule := unix.LandlockPathBeneathAttr{Allowed_access: access, Parent_fd: int32(fd)}
	if _, _, errno := unix.Syscall6(unix.SYS_LANDLOCK_ADD_RULE, uintptr(r.fd), unix.LANDLOCK_RULE_PATH_BENEATH, uintptr(unsafe.Pointer(&rule)), 0, 0, 0); errno != 0 {
		return fmt.Errorf("allow %s: %w", path, errno)
	}
	return nil
}

// allow lets path be read: the file, or every file beneath the directory.
// A path that does not exist grants nothing, because nothing is there to
// read; a rule on a symbolic link is inert, because reads resolve it first.
func (r ruleset) allow(path string) error {
	return r.add(path, unix.LANDLOCK_ACCESS_FS_READ_FILE)
}

// Restrict confines the calling thread, and whatever it starts or becomes,
// to the boundary. It cannot be undone. The caller must hold its thread
// (runtime.LockOSThread) from before the call until it executes the unit.
func (b Boundary) Restrict() error {
	if !filepath.IsAbs(b.Root) || filepath.Clean(b.Root) != b.Root || b.Root == "/" {
		return errors.New("the checkout root must be an absolute clean path below /")
	}
	if err := Available(); err != nil {
		return err
	}
	handled := uint64(handledAccess)
	fd, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, uintptr(unsafe.Pointer(&handled)), unsafe.Sizeof(handled), 0)
	if errno != 0 {
		return fmt.Errorf("%w (%v)", ErrUnavailable, errno)
	}
	rules := ruleset{fd: int(fd)}
	defer unix.Close(rules.fd)
	// Every directory may be listed: names are not what a key protects. A
	// file may be moved or linked between any two directories.
	if err := rules.add("/", unix.LANDLOCK_ACCESS_FS_READ_DIR|unix.LANDLOCK_ACCESS_FS_REFER); err != nil {
		return err
	}
	// Outside the checkout nothing changes: everything beside the checkout,
	// and beside each directory above it, stays readable.
	directory := "/"
	for segment := range strings.SplitSeq(strings.TrimPrefix(b.Root, "/"), "/") {
		entries, err := os.ReadDir(directory)
		if err != nil {
			return fmt.Errorf("list %s: %w", directory, err)
		}
		for _, entry := range entries {
			if entry.Name() == segment {
				continue
			}
			if err := rules.allow(filepath.Join(directory, entry.Name())); err != nil {
				return err
			}
		}
		directory = filepath.Join(directory, segment)
	}
	for _, read := range b.Reads {
		if err := rules.allow(filepath.Join(b.Root, read)); err != nil {
			return err
		}
	}
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return fmt.Errorf("no_new_privs: %w", err)
	}
	if _, _, errno := unix.Syscall(unix.SYS_LANDLOCK_RESTRICT_SELF, uintptr(rules.fd), 0, 0); errno != 0 {
		return fmt.Errorf("restrict: %w", errno)
	}
	return nil
}

// Main is `cartulary-harness confine --root <checkout> [--reads-from <file>]
// -- <command> [args]`. It reads the read list from ReadsDescriptor, or from
// the named file, confines itself, and becomes the command, which keeps its
// process identity, environment, standard streams and every other descriptor.
// A process whose descriptor 3 is already taken, such as a Node worker whose
// IPC channel it is, names a file instead (G115). On any failure before that
// it writes one line starting with FailurePrefix and returns FailureExit: a
// unit never runs unconfined in a confined unit's place.
func Main(args []string, stderr io.Writer) int {
	fail := func(err error) int {
		fmt.Fprintf(stderr, "%s%v\n", FailurePrefix, err)
		return FailureExit
	}
	usage := errors.New("usage: confine --root <checkout> [--reads-from <file>] -- <command> [arguments]")
	if len(args) < 4 || args[0] != "--root" {
		return fail(usage)
	}
	root, rest, from := args[1], args[2:], ""
	if rest[0] == "--reads-from" {
		if len(rest) < 4 || !filepath.IsAbs(rest[1]) {
			return fail(usage)
		}
		from, rest = rest[1], rest[2:]
	}
	if rest[0] != "--" {
		return fail(usage)
	}
	command := rest[1:]
	if !filepath.IsAbs(command[0]) {
		return fail(errors.New("the command must be an absolute path"))
	}
	var list *os.File
	if from != "" {
		opened, err := os.Open(from)
		if err != nil {
			return fail(fmt.Errorf("open the read list: %w", err))
		}
		list = opened
	} else if list = os.NewFile(ReadsDescriptor, "read-list"); list == nil {
		return fail(errors.New("no read list"))
	}
	data, err := io.ReadAll(io.LimitReader(list, maximumListBytes+1))
	list.Close()
	if err != nil || len(data) > maximumListBytes {
		return fail(errors.New("cannot read the read list"))
	}
	reads, err := decode(data)
	if err != nil {
		return fail(err)
	}
	// The domain belongs to the thread that asks for it, and exec keeps the
	// calling thread's domain.
	runtime.LockOSThread()
	if err := (Boundary{Root: root, Reads: reads}).Restrict(); err != nil {
		return fail(err)
	}
	return fail(fmt.Errorf("start %s: %w", command[0], unix.Exec(command[0], command, os.Environ())))
}
