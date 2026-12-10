package recoveryassembly

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/rootedfs"
)

type temporaryWork struct {
	root *rootedfs.Root
}

// OpenTemporaryWork opens roots.temporary_work for unnamed staging. Every
// staged file is an unnamed inode on that filesystem: it never appears in the
// directory, and the kernel reclaims it on close or process exit.
func OpenTemporaryWork(path string) (recovery.TemporaryWork, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, fmt.Errorf("recovery staging requires a canonical absolute temporary work root")
	}
	root, err := rootedfs.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open recovery temporary work: %w", err)
	}
	return &temporaryWork{root: root}, nil
}

func (work *temporaryWork) Stage(ctx context.Context, maxBytes int64, write func(io.Writer) error) (recovery.StagedFile, error) {
	if work == nil || work.root == nil {
		return nil, errors.New("recovery temporary work is closed")
	}
	file, err := work.root.Stage(ctx, maxBytes, write)
	if err != nil {
		return nil, err
	}
	return file, nil
}

// Close releases the root. Files staged through it stay readable until their
// own Close.
func (work *temporaryWork) Close() error {
	if work == nil || work.root == nil {
		return nil
	}
	err := work.root.Close()
	work.root = nil
	return err
}
