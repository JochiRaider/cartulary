package packformat

import (
	"context"
	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
	"io"
)

func Extract(ctx context.Context, source io.ReaderAt, size int64, limits ArchiveLimits, destination Destination) (Inventory, error) {
	inventory, err := envelope.Extract(ctx, source, size, limits, destination)
	return inventory, formatError(err)
}
func ArchiveChecks(ctx context.Context, source io.ReaderAt, size int64, limits ArchiveLimits) (map[string]CheckFunc, func(Destination) (Inventory, error), error) {
	checks, extract, err := envelope.ArchiveChecks(ctx, source, size, limits)
	if err != nil {
		return nil, nil, formatError(err)
	}
	return formatChecks(checks), func(destination Destination) (Inventory, error) {
		result, err := extract(destination)
		return result, formatError(err)
	}, nil
}
