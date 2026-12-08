package evidence

import (
	"context"
	"fmt"

	"github.com/JochiRaider/cartulary/internal/modules/evidence/internal/policy"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

func RecoveryObjectInventory(
	source recovery.ObjectSource,
) recovery.ObjectInventoryProvider {
	return recovery.NewObjectInventoryProvider(
		"module.evidence",
		"evidence.blobs",
		"evidence.snapshot_blob_inventory.v2",
		func(ctx context.Context, snapshot recovery.Snapshot) ([]recovery.ObjectMember, error) {
			rows, err := snapshot.QueryRows(ctx, sqlshape.Literal(`
SELECT object_blob_id::text, storage_key,
       COALESCE(observed_content_type, content_type_hint, 'application/octet-stream'),
       byte_size, observed_size, observed_sha256_hex, expected_sha256_hex
  FROM object_blobs
 WHERE upload_state IN ('available', 'quarantined')
 ORDER BY object_blob_id ASC
`))
			if err != nil {
				return nil, fmt.Errorf("inventory Evidence recovery objects: %w", err)
			}
			defer rows.Close()
			var members []recovery.ObjectMember
			for rows.Next() {
				var logicalID, storageKey, contentType string
				var digest, expected *string
				var observed *int64
				var size int64
				if err := rows.Scan(&logicalID, &storageKey, &contentType, &size, &observed, &digest, &expected); err != nil {
					return nil, fmt.Errorf("scan Evidence recovery object: %w", err)
				}
				if !policy.ValidRecoveryBlobMetadata(size, observed, digest, expected) {
					return nil, fmt.Errorf("%w: invalid finalized Evidence object metadata", recovery.ErrInvalidBackupArtifact)
				}
				members = append(members, recovery.StoredObjectMember(
					source, logicalID, storageKey, contentType, size, *digest,
				))
			}
			if err := rows.Err(); err != nil {
				return nil, fmt.Errorf("iterate Evidence recovery objects: %w", err)
			}
			return members, nil
		},
	)
}
