package reference_data

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
)

// testIdentityVerdictCopies records the release-sequence and logical-version
// verdicts as verification evaluates them and as publication repeats them under
// its locks. Both call the same verdict functions and read the same retained
// versions, so the rejections are equal.
//
// published is the prepared form of a version that publication has committed.
func testIdentityVerdictCopies(t *testing.T, pool *pgxpool.Pool, c *verificationService, published preparedVersion, operation uuid.UUID) {
	ctx := context.Background()
	retained := published.Content.Manifest
	var builtin string
	if err := pool.QueryRow(ctx, `SELECT pack_version FROM reference_pack_candidates WHERE pack_key=$1 AND distribution_kind='packaged_builtin' ORDER BY pack_version COLLATE "C" LIMIT 1`, retained.Key).Scan(&builtin); err != nil {
		t.Fatal(err)
	}
	if retained.Sequence < 1 {
		t.Fatal("the fixture release sequence must leave room for a rollback", retained.Sequence)
	}
	other := packformat.Digest([]byte("identity verdict copies"))
	for _, tc := range []struct {
		name, code, check string
		logical           bool
		alter             func(*packformat.Manifest)
	}{
		{name: "sequence rollback", code: "pack_release_sequence_rollback", check: "sequence_rollback", alter: func(m *packformat.Manifest) {
			m.Version, m.Sequence = "identity-rollback", retained.Sequence-1
		}},
		{name: "sequence collision", code: "pack_release_sequence_collision", check: "sequence_collision", alter: func(m *packformat.Manifest) {
			m.Version = "identity-collision"
		}},
		{name: "logical version collision", code: "pack_version_collision", check: "logical_collision", logical: true, alter: func(m *packformat.Manifest) {
			m.Sequence = retained.Sequence + 1
		}},
		{name: "distribution collision", code: "pack_version_collision", check: "logical_collision", logical: true, alter: func(m *packformat.Manifest) {
			m.Version, m.Sequence = builtin, retained.Sequence+1
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			manifest := retained
			tc.alter(&manifest)
			verify := c.checkReleaseSequence
			if tc.logical {
				verify = c.checkLogicalVersion
			}
			var rejected *ContentRejection
			if err := verify(ctx, manifest, other, other); !errors.As(err, &rejected) {
				t.Fatal("verification admitted the identity conflict", err)
			}
			if *rejected != (ContentRejection{Code: tc.code, CheckID: tc.check}) {
				t.Fatalf("verification verdict: %+v", *rejected)
			}
			content := *published.Content
			content.Manifest, content.ManifestSHA256, content.PayloadSHA256 = manifest, other, other
			altered := published
			altered.Content = &content
			tx, err := pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(ctx)
			rejected = nil
			if _, err := publishVersionTx(ctx, tx, altered, operation, nil); !errors.As(err, &rejected) {
				t.Fatal("publication admitted the identity conflict", err)
			}
			if *rejected != (ContentRejection{Code: tc.code, CheckID: tc.check}) {
				t.Fatalf("publication verdict: %+v", *rejected)
			}
		})
	}
}
