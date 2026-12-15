package jobs

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ReleaseRestoredAttemptsTx runs inside Recovery's restore transaction. It
// releases the execution attempt every restored non-terminal Job copied from
// its backup, for every job kind, so the target claims the Job without
// consuming a failure: a copied attempt never runs on the target (Core 01
// §3.3.9.3). Status, failure count and retry schedule stay as the backup
// holds them. A restored non-terminal Job whose failure budget is already
// spent is not resumable and refuses the restore.
func ReleaseRestoredAttemptsTx(ctx context.Context, tx pgx.Tx) (int64, error) {
	if ctx == nil || tx == nil {
		return 0, ErrInvalidJobDefinition
	}
	var spent bool
	if err := tx.QueryRow(ctx, `
SELECT EXISTS (
       SELECT 1
         FROM jobs
        WHERE status IN ('queued', 'running', 'cancel_requested')
          AND handler_failure_count >= $1)
`, DefaultHandlerMaxAttempts).Scan(&spent); err != nil {
		return 0, fmt.Errorf("inspect restored Common Jobs: %w", err)
	}
	if spent {
		return 0, fmt.Errorf("%w: a restored nonterminal job has no failure budget left", ErrInvalidJobDefinition)
	}
	tag, err := tx.Exec(ctx, `
UPDATE jobs
   SET handler_attempt_id = NULL,
       handler_lease_expires_at = NULL
 WHERE status IN ('queued', 'running', 'cancel_requested')
   AND handler_attempt_id IS NOT NULL
`)
	if err != nil {
		return 0, fmt.Errorf("release restored Common Job execution attempts: %w", err)
	}
	return tag.RowsAffected(), nil
}
