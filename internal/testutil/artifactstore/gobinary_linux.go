//go:build linux

package artifactstore

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/cryptographicbuildreceipt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const goBinaryKeySchemaID = "cartulary.go_binary_key.v1"

// producerImplementation is this producer's own source: how it builds is part
// of what it builds.
const producerImplementation = "internal/testutil/artifactstore/gobinary_linux.go"

// receiptWriter is the code and contract that turn a built binary into its
// cryptographic receipt; the receipt's bytes depend on them.
var receiptWriter = []string{
	"tools/harness/readiness/cryptographic-build-cli.mjs",
	"tools/harness/readiness/cryptographic-module.mjs",
	"tools/schemas/" + cryptographicbuildreceipt.ID + ".schema.json",
}

// goSettings are the effective Go settings a build reads, as `go env` reports
// them after every configuration source has applied.
var goSettings = []string{"CGO_ENABLED", "GOAMD64", "GOARCH", "GOEXPERIMENT", "GOFIPS140", "GOFLAGS", "GOOS", "GOTOOLCHAIN", "GOVERSION"}

// GoBinary produces one Go binary and its cryptographic receipt. Its key
// covers what the build reads and nothing a launcher contributes: this
// declaration, every repository file of the package's import closure, the
// module files, the effective Go settings, the pinned cryptographic module
// and the receipt writer.
type GoBinary struct {
	// Module is the module root the package belongs to.
	Module string
	// Package is the package path to build, relative to Module.
	Package string
	// Tags are the build tags, comma-separated.
	Tags string
	// Name is the binary's file name in its root; the receipt is Name.crypto.json.
	Name string
	// Go and Node are the executables; Env is the environment both run with.
	Go, Node string
	Env      []string
	// Wrap, when set, wraps the build command, such as in a run step.
	Wrap func(command []string) []string
	// Ready, when set, readies the Go toolchain before the first Go command;
	// a key the kept answers give starts none (P6-5).
	Ready func() error
}

func (b GoBinary) ready() error {
	if b.Ready == nil {
		return nil
	}
	return b.Ready()
}

// ID names the producer in key records.
func (b GoBinary) ID() string { return "go-binary" }

// buildArgs trim source paths (D27), so a binary's bytes do not depend on
// where its checkout lies. They do not depend on the checkout's Git state
// either: every store build runs under the pinned Go environment, whose
// GOFLAGS turn VCS stamping off (G104), and the key holds the effective
// GOFLAGS.
func (b GoBinary) buildArgs() []string {
	args := []string{"build", "-trimpath"}
	if b.Tags != "" {
		args = append(args, "-tags", b.Tags)
	}
	return args
}

func (b GoBinary) run(name string, args []string, env []string) ([]byte, error) {
	command := exec.Command(name, args...)
	command.Dir = b.Module
	command.Env = env
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w: %s", filepath.Base(name), strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return output, nil
}

// Closure lists the repository files of the package's import closure that a
// build reads, relative to the module root.
func (b GoBinary) Closure() ([]string, error) {
	build, err := openGoBuild(b.Module, b.Go, b.Env, b.Ready, "")
	if err != nil {
		return nil, err
	}
	return build.files("", b.Package, b.Tags)
}

// Key digests everything the binary and its receipt depend on.
func (b GoBinary) Key() (string, error) { return b.KeptKey("") }

// KeptKey is Key, with the Go command's answers kept in directory: while
// they hold, the key starts no Go command (P6-5).
func (b GoBinary) KeptKey(directory string) (string, error) {
	build, err := openGoBuild(b.Module, b.Go, b.Env, b.Ready, directory)
	if err != nil {
		return "", err
	}
	defer build.packages.Save()
	closure, err := build.files("", b.Package, b.Tags)
	if err != nil {
		return "", err
	}
	if len(closure) == 0 {
		return "", fmt.Errorf("%s has no repository files", b.Package)
	}
	effective, err := build.packages.Settings(goSettings)
	if err != nil {
		return "", err
	}
	node, err := b.run(b.Node, []string{"--version"}, b.Env)
	if err != nil {
		return "", err
	}
	inputs, err := build.digests(slices.Concat([]string{"go.mod", "go.sum", producerImplementation}, receiptWriter, closure))
	if err != nil {
		return "", err
	}
	return b.keyFrom(inputs, effective, strings.TrimSpace(string(node)))
}

// keyFrom digests the key's parts: the digest of each input file, the
// effective Go settings and the Node version.
func (b GoBinary) keyFrom(inputs map[string]string, effective map[string]string, nodeVersion string) (string, error) {
	pins, err := os.ReadFile(filepath.Join(b.Module, "tools/toolchain_pins.json"))
	if err != nil {
		return "", err
	}
	var pinned struct {
		GoToolchain         string          `json:"go_toolchain"`
		CryptographicModule json.RawMessage `json:"cryptographic_module"`
	}
	if err := json.Unmarshal(pins, &pinned); err != nil {
		return "", err
	}
	data, err := json.Marshal(map[string]any{
		"schema_id": goBinaryKeySchemaID, "producer": b.ID(), "package": b.Package, "tags": b.Tags, "name": b.Name,
		"outputs": []string{b.Name, b.Name + ".crypto.json"}, "node_version": nodeVersion,
		"build_arguments": b.buildArgs(), "settings": effective, "inputs": inputs,
		"go_toolchain": pinned.GoToolchain, "cryptographic_module": pinned.CryptographicModule,
	})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// Build verifies the pinned cryptographic module, builds the binary into
// staging and writes its receipt beside it, so a binary the receipt rejects
// never reaches a root.
func (b GoBinary) Build(staging string) error {
	if err := b.ready(); err != nil {
		return err
	}
	env := append(slices.Clone(b.Env), "GO="+b.Go)
	if _, err := b.run(b.Node, []string{"tools/harness/readiness/cryptographic-build-cli.mjs", "verify"}, env); err != nil {
		return err
	}
	binary := filepath.Join(staging, b.Name)
	build := append(append([]string{b.Go}, b.buildArgs()...), "-o", binary, b.Package)
	if b.Wrap != nil {
		build = b.Wrap(build)
	}
	command := exec.Command(build[0], build[1:]...)
	command.Dir, command.Env, command.Stdout, command.Stderr = b.Module, b.Env, os.Stderr, os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("build %s: %w", b.Package, err)
	}
	_, err := b.run(b.Node, []string{"tools/harness/readiness/cryptographic-build-cli.mjs", "receipt", binary, binary + ".crypto.json"}, env)
	return err
}
