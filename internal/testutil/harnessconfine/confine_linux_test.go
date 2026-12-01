package harnessconfine

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const launchEnvironment = "CARTULARY_CONFINE_TEST_LAUNCH"

// TestMain lets the test binary stand in for the harness binary: started with
// the launch variable set, it is the confine command.
func TestMain(m *testing.M) {
	if os.Getenv(launchEnvironment) == "1" {
		os.Exit(Main(os.Args[1:], os.Stderr))
	}
	os.Exit(m.Run())
}

// launch runs command through the confine launcher with the given list on
// the reads descriptor and returns its output, standard error and exit code.
func launch(t *testing.T, root string, list []byte, command ...string) (string, string, int) {
	t.Helper()
	file, err := os.CreateTemp(t.TempDir(), "read-list")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.Write(list); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], append([]string{"--root", root, "--"}, command...)...)
	cmd.Env = append(os.Environ(), launchEnvironment+"=1")
	if filepath.IsAbs(root) {
		cmd.Dir = root
	}
	cmd.ExtraFiles = []*os.File{file}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	if exit, ok := err.(*exec.ExitError); ok {
		return stdout.String(), stderr.String(), exit.ExitCode()
	}
	if err != nil {
		t.Fatal(err)
	}
	return stdout.String(), stderr.String(), 0
}

func tool(t *testing.T, name string) string {
	t.Helper()
	path, err := exec.LookPath(name)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// checkout writes a small checkout and a file beside it, and returns both.
func checkout(t *testing.T) (root, outside string) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root = filepath.Join(base, "checkout")
	for relative, content := range map[string]string{
		"checkout/keyed.txt":         "keyed",
		"checkout/pkg/inside.txt":    "inside",
		"checkout/pkg/deep/file.txt": "deep",
		"checkout/other.txt":         "other",
		"checkout/out/result.txt":    "result",
		"beside.txt":                 "beside",
	} {
		path := filepath.Join(base, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("other.txt", filepath.Join(root, "link.txt")); err != nil {
		t.Fatal(err)
	}
	// A link beside the checkout that points into it must not open it.
	if err := os.Symlink(root, filepath.Join(base, "alias")); err != nil {
		t.Fatal(err)
	}
	return root, filepath.Join(base, "beside.txt")
}

func TestBoundaryConfinesReadsInsideTheCheckout(t *testing.T) {
	if err := Available(); err != nil {
		t.Fatalf("the harness reference profile requires Landlock: %v", err)
	}
	root, outside := checkout(t)
	list := Boundary{Reads: []string{"keyed.txt", "pkg", "link.txt", "absent.txt", "out"}}.Encode()
	cat, shell := tool(t, "cat"), tool(t, "sh")

	for name, test := range map[string]struct {
		path string
		want string
	}{
		"a listed file":                         {filepath.Join(root, "keyed.txt"), "keyed"},
		"a file beneath a listed directory":     {filepath.Join(root, "pkg/deep/file.txt"), "deep"},
		"a file in a registered root":           {filepath.Join(root, "out/result.txt"), "result"},
		"a file outside the checkout":           {outside, "beside"},
		"a listed file through a relative path": {"keyed.txt", "keyed"},
	} {
		t.Run(name+" is readable", func(t *testing.T) {
			if stdout, stderr, code := launch(t, root, list, cat, test.path); code != 0 || stdout != test.want {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
			}
		})
	}
	for name, path := range map[string]string{
		"a file the list leaves out":            filepath.Join(root, "other.txt"),
		"a listed link's unlisted target":       filepath.Join(root, "link.txt"),
		"the checkout through a link beside it": filepath.Join(filepath.Dir(root), "alias", "other.txt"),
	} {
		t.Run(name+" is refused", func(t *testing.T) {
			stdout, stderr, code := launch(t, root, list, cat, path)
			if code == 0 || stdout != "" || !strings.Contains(stderr, "Permission denied") || strings.Contains(stderr, FailurePrefix) {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
			}
		})
	}

	t.Run("a process the unit starts inherits the boundary", func(t *testing.T) {
		stdout, _, code := launch(t, root, list, shell, "-c", `cat keyed.txt; cat other.txt 2>/dev/null || printf ' refused'`)
		if code != 0 || stdout != "keyed refused" {
			t.Fatalf("exit %d, stdout %q", code, stdout)
		}
	})

	t.Run("directories can be listed and files can be written", func(t *testing.T) {
		stdout, stderr, code := launch(t, root, list, shell, "-c", `ls; printf new > written.txt; test -f other.txt`)
		names := strings.Fields(stdout)
		if code != 0 || !slices.Contains(names, "other.txt") || !slices.Contains(names, "keyed.txt") {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
		}
		if data, err := os.ReadFile(filepath.Join(root, "written.txt")); err != nil || string(data) != "new" {
			t.Fatalf("written file: %q, %v", data, err)
		}
	})

	t.Run("files move and link between directories, but not into readability", func(t *testing.T) {
		// A directory that existed beside the checkout's ancestors when
		// the unit started; one made later in such an ancestor is not
		// readable, because a rule names what exists.
		elsewhere := t.TempDir()
		script := `set -e
printf moved > out/moved.txt
mv out/moved.txt "$1/moved.txt"
ln "$1/moved.txt" out/linked.txt
ln keyed.txt "$1/keyed-link.txt"
cat out/linked.txt "$1/keyed-link.txt"
if ln other.txt "$1/other-link.txt" 2>/dev/null; then printf ' linked'; fi
if mv other.txt "$1/other-moved.txt" 2>/dev/null; then printf ' moved'; fi
if ln other.txt out/other-link.txt 2>/dev/null; then printf ' linked-inside'; fi`
		stdout, stderr, code := launch(t, root, list, shell, "-c", script, "unit", elsewhere)
		if code != 0 || stdout != "movedkeyed" {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
		}
		if data, err := os.ReadFile(filepath.Join(root, "other.txt")); err != nil || string(data) != "other" {
			t.Fatalf("the unlisted file moved: %q, %v", data, err)
		}
	})

	t.Run("the unit keeps its arguments, environment and exit code", func(t *testing.T) {
		stdout, _, code := launch(t, root, list, shell, "-c", `printf '%s %s' "$1" "$`+launchEnvironment+`"; exit 7`, "unit", "argument")
		if code != 7 || stdout != "argument 1" {
			t.Fatalf("exit %d, stdout %q", code, stdout)
		}
	})
}

func TestLauncherNeverStartsAnUnconfinedUnit(t *testing.T) {
	root, _ := checkout(t)
	marker := filepath.Join(root, "started")
	touch := []string{tool(t, "sh"), "-c", "printf x > " + marker}
	for name, list := range map[string][]byte{
		"a descriptor that carries no list": []byte("keyed.txt\x00"),
		"a truncated list":                  bytes.TrimSuffix(Boundary{Reads: []string{"keyed.txt"}}.Encode(), []byte{0}),
		"a path that leaves the checkout":   Boundary{Reads: []string{"../beside.txt"}}.Encode(),
		"an absolute path":                  Boundary{Reads: []string{"/etc/hostname"}}.Encode(),
		"a path that is not clean":          Boundary{Reads: []string{"pkg/../other.txt"}}.Encode(),
	} {
		t.Run(name, func(t *testing.T) {
			_, stderr, code := launch(t, root, list, touch...)
			if code != FailureExit || !strings.HasPrefix(stderr, FailurePrefix) {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			if _, err := os.Stat(marker); err == nil {
				t.Fatal("the unit started")
			}
		})
	}
	t.Run("a relative command or checkout", func(t *testing.T) {
		list := Boundary{}.Encode()
		if _, stderr, code := launch(t, root, list, "sh", "-c", "true"); code != FailureExit || !strings.HasPrefix(stderr, FailurePrefix) {
			t.Fatalf("relative command: exit %d, stderr %q", code, stderr)
		}
		if _, stderr, code := launch(t, "checkout", list, touch...); code != FailureExit || !strings.HasPrefix(stderr, FailurePrefix) {
			t.Fatalf("relative checkout: exit %d, stderr %q", code, stderr)
		}
	})
	t.Run("a command that cannot start", func(t *testing.T) {
		_, stderr, code := launch(t, root, Boundary{}.Encode(), filepath.Join(root, "absent-command"))
		if code != FailureExit || !strings.HasPrefix(stderr, FailurePrefix+"start ") {
			t.Fatalf("exit %d, stderr %q", code, stderr)
		}
	})
}

// TestLauncherReadsItsListFromAFile covers a launch whose descriptor 3 is
// another's, as a Node worker's IPC channel is (G115): the list comes from
// the named file, and descriptor 3 reaches the command untouched.
func TestLauncherReadsItsListFromAFile(t *testing.T) {
	root, _ := checkout(t)
	list := filepath.Join(t.TempDir(), "read-list")
	if err := os.WriteFile(list, Boundary{Reads: []string{"keyed.txt"}}.Encode(), 0o600); err != nil {
		t.Fatal(err)
	}
	channel, err := os.CreateTemp(t.TempDir(), "channel")
	if err != nil {
		t.Fatal(err)
	}
	defer channel.Close()
	if _, err := channel.WriteString("channel bytes"); err != nil {
		t.Fatal(err)
	}
	if _, err := channel.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	run := func(t *testing.T, script string, args ...string) (string, string, int) {
		t.Helper()
		cmd := exec.Command(os.Args[0], append(append([]string{"--root", root}, args...), "--", tool(t, "sh"), "-c", script)...)
		cmd.Env = append(os.Environ(), launchEnvironment+"=1")
		cmd.Dir = root
		cmd.ExtraFiles = []*os.File{channel}
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		if exit, ok := err.(*exec.ExitError); ok {
			return stdout.String(), stderr.String(), exit.ExitCode()
		}
		if err != nil {
			t.Fatal(err)
		}
		return stdout.String(), stderr.String(), 0
	}
	stdout, stderr, code := run(t, "cat <&3; cat keyed.txt; cat other.txt 2>/dev/null || printf ' refused'", "--reads-from", list)
	if code != 0 || stdout != "channel byteskeyed refused" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	for name, args := range map[string][]string{
		"a relative list":  {"--reads-from", "read-list"},
		"an absent list":   {"--reads-from", filepath.Join(t.TempDir(), "absent")},
		"no list after it": {"--reads-from"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, stderr, code := run(t, "printf started", args...); code != FailureExit || !strings.HasPrefix(stderr, FailurePrefix) {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
		})
	}
}
