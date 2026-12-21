package facts

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
)

// TimelineTagLabelsAreCanonicalTx checks both active and tombstoned bindings
// in the caller's snapshot. A logical restore bypasses normal writer admission.
// A failed read is a FactReadError.
func TimelineTagLabelsAreCanonicalTx(ctx context.Context, tx pgx.Tx) (bool, error) {
	rows, err := tx.Query(ctx, `
SELECT tag_name, normalized_tag_name FROM public.links_timeline_tag_labels_v1`)
	canonical, err := collectFacts(rows, err, func(row pgx.CollectableRow) (bool, error) {
		var label, key string
		if err := row.Scan(&label, &key); err != nil {
			return false, err
		}
		return fieldnorm.IsCanonicalTagLabel(label, key), nil
	})
	if err != nil {
		return false, err
	}
	return !slices.Contains(canonical, false), nil
}
