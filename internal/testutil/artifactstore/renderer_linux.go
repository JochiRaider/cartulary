//go:build linux

package artifactstore

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// SystemPackages pins the distribution packages that the reporting runtime's
// namespace tool, fonts, loader and shared libraries come from
// (TH-HARNESS-REQ-886): the archive, one snapshot date of it, and each
// package's path in it with its digest. An archive stays at its snapshot date
// after a newer build replaces it in the live archive.
type SystemPackages struct {
	Archive  string          `json:"archive"`
	Snapshot string          `json:"snapshot"`
	Packages []SystemPackage `json:"packages"`
}

// SystemPackage is one pinned package: its path in the archive and the
// digest of its archive.
type SystemPackage struct {
	Package string `json:"package"`
	Path    string `json:"path"`
	SHA256  string `json:"sha256"`
}

// acquire keeps every pinned archive in directory under its file name. One
// that is present with its digest is not requested; one that is missing or
// altered is downloaded from its URL under the snapshot date, and kept only
// with the pinned digest. The packaging script verifies each archive again
// before it extracts it.
func (s SystemPackages) acquire(directory string) error {
	if s.Archive == "" || s.Snapshot == "" || len(s.Packages) == 0 {
		return errors.New("tools/toolchain_pins.json pins no reporting_runtime_system packages")
	}
	for _, pinned := range s.Packages {
		name := path.Base(pinned.Path)
		if !strings.HasSuffix(name, ".deb") || strings.HasPrefix(name, ".") || path.Clean(pinned.Path) != pinned.Path || path.IsAbs(pinned.Path) || strings.HasPrefix(pinned.Path, "../") {
			return fmt.Errorf("system package %s has an invalid archive path", pinned.Package)
		}
		if _, err := verifiedArchive(directory, name, s.Archive+"/"+s.Snapshot+"/"+pinned.Path, pinned.SHA256); err != nil {
			return fmt.Errorf("system package %s: %w", pinned.Package, err)
		}
	}
	return nil
}

// ReportRenderer builds the isolated reporting runtime installation, whose
// layout the Reporting NLSpec owns: content-addressed roots and their
// manifests beside a receipt, in its directory. The store builds its
// confinement launcher and the producer acquires the pinned system packages;
// the packaging script keys, reuses, builds, seals and collects installations
// under the renderer's lock.
type ReportRenderer struct {
	// Root is the repository root; Directory the installation directory.
	Root, Directory string
	Store           Store
	// System pins the system packages; Archives keeps their archives.
	System   SystemPackages
	Archives string
	// Sandbox is the confinement launcher.
	Sandbox                 GoBinary
	Node, PNPM, NodeRuntime string
	Env                     []string
	Wrap                    func([]string) []string
	Controls                Controls
}

// ID names the producer.
func (r ReportRenderer) ID() string { return "report-renderer" }

// Produce builds the launcher through the store and acquires the pinned
// system packages, then runs the packaging script with both while holding the
// renderer's lock.
func (r ReportRenderer) Produce() error {
	if err := os.MkdirAll(r.Directory, 0o755); err != nil {
		return err
	}
	unlock, err := lockFile(r.Directory + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	launcher, err := r.Store.Produce(r.Sandbox, map[string]string{}, r.Controls)
	if err != nil {
		return fmt.Errorf("the confinement launcher: %w", err)
	}
	if err := r.System.acquire(r.Archives); err != nil {
		return err
	}
	argv := []string{r.Node, "tools/report-renderer/build-runtime.mjs"}
	if r.Controls.Disable {
		argv = append(argv, "--no-cache")
	}
	if r.Controls.Force {
		argv = append(argv, "--force")
	}
	if r.Wrap != nil {
		argv = r.Wrap(argv)
	}
	command := exec.Command(argv[0], argv[1:]...)
	command.Dir = r.Root
	command.Env = append(nodeEnvironment(slices.Clone(r.Env), r.NodeRuntime), "NODE_BIN="+r.Node, "PNPM="+r.PNPM,
		"RENDER_SANDBOX_BIN="+filepath.Join(r.Store.RootPath(launcher.Root), r.Sandbox.Name), "RENDER_SANDBOX_ROOT="+launcher.Root,
		"RENDER_SYSTEM_PACKAGES="+r.Archives)
	command.Stdout, command.Stderr = os.Stderr, os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("build the reporting runtime: %w", err)
	}
	return nil
}
