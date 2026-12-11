package recoveryassembly

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/rootedfs"
	"github.com/google/uuid"
)

type transferDirectory struct {
	*FilesystemStorage
	parent      *rootedfs.Root
	name        string
	destination string
	retained    bool
}

// transferStagePrefix names an export stage: the prefix and the canonical
// operation ID of the export that created it.
const transferStagePrefix = "transfer-stage-"

// NewTransferDirectory stages an export beside its destination, named by the
// export's operation ID. It first removes every sibling stage whose operation
// ID owner proves is an earlier export of this deployment; it lists only the
// parent's child directories, follows no link and touches no other name.
func NewTransferDirectory(ctx context.Context, output string, operationID uuid.UUID, owner recovery.TransferStageOwner) (recovery.TransferDirectory, error) {
	if !filepath.IsAbs(output) || filepath.Clean(output) != output || operationID == uuid.Nil || owner == nil {
		return nil, recovery.ErrInvalidTransfer
	}
	parent, err := rootedfs.Open(filepath.Dir(output))
	if err != nil {
		return nil, err
	}
	destination, err := rootedfs.ParseReference(filepath.Base(output))
	if err != nil {
		parent.Close()
		return nil, err
	}
	if err := removeOwnedStages(ctx, parent, operationID, owner); err != nil {
		parent.Close()
		return nil, fmt.Errorf("remove earlier transfer stages: %w", err)
	}
	occupied, err := parent.Exists(destination)
	if err != nil {
		parent.Close()
		return nil, fmt.Errorf("check transfer destination: %w", err)
	}
	if occupied {
		parent.Close()
		return nil, recovery.ErrInvalidTransfer
	}
	name := transferStagePrefix + operationID.String()
	if err := parent.MakePrivateDir(rootedfs.MustParseReference(name)); err != nil {
		parent.Close()
		return nil, err
	}
	root, err := rootedfs.Open(filepath.Join(filepath.Dir(output), name))
	if err != nil {
		_ = parent.RemoveEmptyDir(rootedfs.MustParseReference(name))
		parent.Close()
		return nil, err
	}
	return &transferDirectory{FilesystemStorage: &FilesystemStorage{root: root}, parent: parent, name: name, destination: destination.String()}, nil
}

// removeOwnedStages removes the stages of this deployment's earlier exports.
// A name that is not exactly a stage name, and a stage the journal does not
// prove, are left alone.
func removeOwnedStages(ctx context.Context, parent *rootedfs.Root, current uuid.UUID, owner recovery.TransferStageOwner) error {
	owned := []rootedfs.Reference{}
	err := parent.VisitRootDirectories(ctx, func(child rootedfs.Reference) error {
		raw, ok := strings.CutPrefix(child.String(), transferStagePrefix)
		if !ok {
			return nil
		}
		id, err := uuid.Parse(raw)
		if err != nil || id == uuid.Nil || id.String() != raw || id == current {
			return nil
		}
		proven, err := owner(ctx, id)
		if err != nil {
			return err
		}
		if proven {
			owned = append(owned, child)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, stage := range owned {
		if err := removeStageTree(ctx, parent, stage); err != nil {
			return err
		}
	}
	return nil
}

// removeStageTree removes a stage and everything in it. A stage holds only
// regular files and directories, so any other entry fails the removal. It
// reads each directory whole before it removes anything from it.
func removeStageTree(ctx context.Context, parent *rootedfs.Root, stage rootedfs.Reference) error {
	entries := []rootedfs.DirectoryEntry{}
	err := parent.VisitDirectory(ctx, stage, func(entry rootedfs.DirectoryEntry) error {
		entries = append(entries, entry)
		return nil
	})
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Directory {
			err = removeStageTree(ctx, parent, entry.Reference)
		} else {
			err = parent.RemoveRegular(entry.Reference)
		}
		if err != nil {
			return err
		}
	}
	return parent.RemoveEmptyDir(stage)
}

func OpenTransferDirectory(input string) (recovery.TransferDirectory, error) {
	if !filepath.IsAbs(input) || filepath.Clean(input) != input {
		return nil, recovery.ErrInvalidTransfer
	}
	if _, err := rootedfs.ParseReference(filepath.Base(input)); err != nil {
		return nil, err
	}
	parent, err := rootedfs.Open(filepath.Dir(input))
	if err != nil {
		return nil, err
	}
	root, err := rootedfs.Open(input)
	if err != nil {
		parent.Close()
		return nil, err
	}
	return &transferDirectory{FilesystemStorage: &FilesystemStorage{root: root}, parent: parent, name: filepath.Base(input), retained: true}, nil
}

func (d *transferDirectory) ListArtifacts(ctx context.Context, maximum int) ([]string, error) {
	if maximum < 1 {
		return nil, recovery.ErrInvalidTransfer
	}
	if err := d.root.Check(); err != nil {
		return nil, err
	}
	names := []string{}
	directories := []string{}
	count := 0
	var visit func(rootedfs.Reference) error
	visit = func(ref rootedfs.Reference) error {
		return d.parent.VisitDirectory(ctx, ref, func(entry rootedfs.DirectoryEntry) error {
			count++
			if len(strings.TrimPrefix(entry.Reference.String(), d.name+"/")) > 512 {
				return recovery.ErrInvalidTransfer
			}
			if count > maximum*512+1 {
				return recovery.ErrInvalidTransfer
			}
			if entry.Directory {
				directories = append(directories, strings.TrimPrefix(entry.Reference.String(), d.name+"/"))
				return visit(entry.Reference)
			}
			name := strings.TrimPrefix(entry.Reference.String(), d.name+"/")
			if len(name) > 512 || len(names) >= maximum {
				return recovery.ErrInvalidTransfer
			}
			names = append(names, name)
			return nil
		})
	}
	if err := visit(rootedfs.MustParseReference(d.name)); err != nil {
		return nil, err
	}
	if err := d.root.Check(); err != nil {
		return nil, err
	}
	prefixes := map[string]bool{}
	for _, name := range names {
		for dir := filepath.Dir(name); dir != "."; dir = filepath.Dir(dir) {
			prefixes[dir] = true
		}
	}
	for _, dir := range directories {
		if !prefixes[dir] {
			return nil, recovery.ErrInvalidTransfer
		}
	}
	sort.Strings(names)
	return names, nil
}
func (d *transferDirectory) Publish(ctx context.Context) error {
	if d.retained || d.destination == "" {
		return recovery.ErrInvalidTransfer
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := d.root.PublishSiblingExclusive(rootedfs.MustParseReference(d.destination)); err != nil {
		return err
	}
	d.name = d.destination
	d.retained = true
	return nil
}
func (d *transferDirectory) Close() error {
	if d.parent == nil {
		return nil
	}
	var cleanupErr error
	if !d.retained {
		if err := d.root.Check(); err != nil {
			cleanupErr = err
		} else {
			cleanupErr = removeStageTree(context.Background(), d.parent, rootedfs.MustParseReference(d.name))
		}
	}
	err := errors.Join(cleanupErr, d.FilesystemStorage.Close(), d.parent.Close())
	d.parent = nil
	return err
}
