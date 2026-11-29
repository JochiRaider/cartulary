package gopackages

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Tree is the working tree as a Source: every file on disk beneath the
// checkout, whether Git tracks it or not, identified by its content. It is
// the view of a caller that has no snapshot. Each file is read once, so the
// digests a caller takes from it are those its answers were checked against.
type Tree struct {
	root    string
	digests map[string]digested
	members map[string][]Member
}

type digested struct {
	digest string
	err    error
}

// WorkingTree returns the working tree of the checkout at root.
func WorkingTree(root string) *Tree {
	return &Tree{root: root, digests: map[string]digested{}, members: map[string][]Member{}}
}

// View names the view.
func (t *Tree) View() string { return "working-tree" }

func (t *Tree) absolute(name string) string {
	return filepath.Join(t.root, filepath.FromSlash(name))
}

// Text returns the text of a file.
func (t *Tree) Text(name string) (string, error) {
	data, err := os.ReadFile(t.absolute(name))
	return string(data), err
}

// Digest returns the SHA-256 of the file at a path relative to the checkout,
// as this view first read it.
func (t *Tree) Digest(name string) (string, error) {
	known, ok := t.digests[name]
	if !ok {
		known.digest, known.err = fileDigest(t.absolute(name))
		t.digests[name] = known
	}
	return known.digest, known.err
}

// member identifies an entry that is not a directory: a regular file by its
// content, a link by its target, anything else by its kind.
func (t *Tree) member(name string, mode fs.FileMode) Member {
	identity := name + "\x00"
	switch {
	case mode.IsRegular():
		if digest, err := t.Digest(name); err == nil {
			identity += digest
		} else {
			identity += "unreadable"
		}
	case mode&fs.ModeSymlink != 0:
		target, _ := os.Readlink(t.absolute(name))
		identity += "link\x00" + target
	default:
		identity += mode.Type().String()
	}
	return Member{Path: name, Identity: []byte(identity)}
}

// Member returns the file at a path, when the tree holds one.
func (t *Tree) Member(name string) (Member, bool) {
	info, err := os.Lstat(t.absolute(name))
	if err != nil || info.IsDir() {
		return Member{}, false
	}
	return t.member(name, info.Mode()), true
}

// Members returns the files directly in a directory, or with deep every file
// beneath it, in path order.
func (t *Tree) Members(directory string, deep bool) []Member {
	key := directory
	if deep {
		key += "\x00"
	}
	if known, ok := t.members[key]; ok {
		return known
	}
	members := []Member{}
	if deep {
		_ = filepath.WalkDir(t.absolute(directory), func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return nil
			}
			if relative, err := filepath.Rel(t.root, name); err == nil {
				members = append(members, t.member(filepath.ToSlash(relative), entry.Type()))
			}
			return nil
		})
	} else if entries, err := os.ReadDir(t.absolute(directory)); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				members = append(members, t.member(path.Join(directory, entry.Name()), entry.Type()))
			}
		}
	}
	slices.SortFunc(members, func(a, b Member) int { return strings.Compare(a.Path, b.Path) })
	t.members[key] = members
	return members
}
