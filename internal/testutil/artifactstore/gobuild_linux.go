//go:build linux

package artifactstore

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/JochiRaider/cartulary/internal/testutil/gopackages"
)

// goBuild is what a Go producer's key asks: which files a build of a
// package reads, their content, and the effective Go settings. The package
// provider answers the first and last (G94), the same provider that decides
// the planner's closures, so a binary's key and the closure of a unit that
// runs it hold the same files. The store has no snapshot; its view is the
// working tree, which also holds the generated files a build embeds.
type goBuild struct {
	packages *gopackages.Provider
	tree     *gopackages.Tree
}

// openGoBuild opens the provider for the checkout at root. With a directory,
// the Go command's answers are kept there between builds.
func openGoBuild(root, goExecutable string, env []string, ready func() error, directory string) (goBuild, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return goBuild{}, err
	}
	tree := gopackages.WorkingTree(root)
	tool := gopackages.Tool{Executable: goExecutable, Environment: env, Ready: ready}
	return goBuild{packages: gopackages.Open(root, tool, tree, directory), tree: tree}, nil
}

// files lists the repository files a build of a ./package in a module
// directory reads: every non-test source of each kind Go compiles and every
// embedded file of its import closure, relative to the checkout.
func (g goBuild) files(moduleDir, pkg, tags string) ([]string, error) {
	directory := path.Join(moduleDir, strings.TrimPrefix(pkg, "./"))
	closure, err := g.packages.Closure(gopackages.Variant{Module: moduleDir, Tags: tags}, []string{directory}, false)
	if err != nil {
		return nil, fmt.Errorf("go list %s: %w", pkg, err)
	}
	return gopackages.Files(closure), nil
}

// digests maps each named repository file to the digest of its content, as
// the view read it when it checked the answers.
func (g goBuild) digests(names []string) (map[string]string, error) {
	inputs := map[string]string{}
	for _, name := range names {
		digest, err := g.tree.Digest(name)
		if err != nil {
			return nil, err
		}
		inputs[name] = digest
	}
	return inputs, nil
}
