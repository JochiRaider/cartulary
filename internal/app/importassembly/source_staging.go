package importassembly

import (
	"context"
	"fmt"
	"io"

	"github.com/JochiRaider/cartulary/internal/platform/rootedfs"
)

// SourceStaging spools Import uploads into private, unnamed scratch files on
// the temporary_work root. A staged file is reclaimed when its reader closes
// or the process exits, so no upload outlives its request.
type SourceStaging struct {
	root *rootedfs.Root
}

func NewSourceStaging(temporaryRoot string) (*SourceStaging, error) {
	root, err := rootedfs.OpenOrCreate(temporaryRoot)
	if err != nil {
		return nil, fmt.Errorf("open Import source staging: %w", err)
	}
	return &SourceStaging{root: root}, nil
}

func (staging *SourceStaging) StageSource(ctx context.Context, maxBytes int64, write func(io.Writer) error) (io.ReadCloser, error) {
	if staging == nil || staging.root == nil {
		return nil, fmt.Errorf("stage Import source: staging is unavailable")
	}
	return staging.root.Stage(ctx, maxBytes, write)
}

func (staging *SourceStaging) Close() error {
	if staging == nil || staging.root == nil {
		return nil
	}
	return staging.root.Close()
}
