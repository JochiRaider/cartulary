package cachemaintenance

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// Take admission for older linked worktrees too. Their writers hold the
// existing workspace lock but may predate shared Go-directory admission.
func lockWorktrees(locks *[]*os.File, create bool) error {
	common, err := gitPath("--path-format=absolute", "--git-common-dir")
	if err != nil {
		return err
	}
	admins := []string{common}
	entries, err := os.ReadDir(filepath.Join(common, "worktrees"))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			admins = append(admins, filepath.Join(common, "worktrees", e.Name()))
		}
	}
	for _, dir := range admins {
		if err := lockPath(locks, filepath.Join(dir, "cartulary-workspace.lock"), create); err != nil {
			return err
		}
	}
	return nil
}

func lockPath(locks *[]*os.File, path string, create bool) error {
	flags := os.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	if create {
		flags |= os.O_CREATE
	}
	f, err := os.OpenFile(path, flags, 0o600)
	if os.IsNotExist(err) && !create {
		return nil
	}
	if err != nil {
		return err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return fmt.Errorf("cache maintenance cannot acquire %s: %w", path, err)
	}
	*locks = append(*locks, f)
	return nil
}

// Unmanaged Go commands do not take advisory locks. The operator must keep
// those clients stopped throughout apply. Also catch already-running tools.
func checkGoIdle() error {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return err
	}
	for _, e := range entries {
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		path, err := os.Readlink(filepath.Join("/proc", e.Name(), "exe"))
		if err != nil {
			continue
		}
		switch filepath.Base(path) {
		case "go", "compile", "link", "asm", "cgo":
			return fmt.Errorf("active Go client %s (pid %s)", path, e.Name())
		}
	}
	return nil
}

// Mountinfo includes bind mounts on the same device. Refuse to cross any
// mount within an owned cache; the cache itself may live on a separate disk.
func checkMounts(root string) error {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return err
	}
	unescape := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 6 {
			return fmt.Errorf("unrecognized mountinfo record")
		}
		if mount := unescape.Replace(fields[4]); strings.HasPrefix(mount, root+"/") {
			return fmt.Errorf("nested mount at %s", mount)
		}
	}
	return nil
}
