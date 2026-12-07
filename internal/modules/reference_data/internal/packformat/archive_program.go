package packformat

import (
	"context"
	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
	"io"
)

func Extract(ctx context.Context, source io.ReaderAt, size int64, limits ArchiveLimits, destination Destination) (Inventory, error) {
	return envelope.Extract(ctx, source, size, limits, destination)
}
func ArchiveChecks(ctx context.Context, source io.ReaderAt, size int64, limits ArchiveLimits) (map[string]CheckFunc, func(Destination) (Inventory, error), error) {
	return envelope.ArchiveChecks(ctx, source, size, limits)
}
