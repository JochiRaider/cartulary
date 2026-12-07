package reference_data

import (
	"context"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// This file states what the end of an attempt records: the member count of
// an attempt result and the terminal write. The coordinator, the portable path
// and Job-owned termination all end attempts through it. classifyAbort, in
// coordinator_execution.go, decides the outcome that they record.

// attemptMemberCount is the member count that an attempt result reports for
// an operation that selected the given number of members. An import selects
// no member until its container is verified, and counts as one.
func attemptMemberCount(kind string, selected int64) int64 {
	if kind == "import" && selected == 0 {
		return 1
	}
	return selected
}

// recordTerminalResultTx is the one terminal write of an operation. It
// records the canonical attempt result on the unfinished attempt and on the
// operation, and appends the completion audit. attempt names the attempt that
// ends; nil ends whichever attempt of the operation is unfinished, which is
// all that Job-owned termination knows.
//
// It reports how many attempt rows and operation rows it closed. Each caller
// decides whether a row that was already closed is an error.
func recordTerminalResultTx(ctx context.Context, tx pgx.Tx, operation uuid.UUID, attempt *uuid.UUID, completed time.Time, outcome string, members, failures int64) (attempts, operations int64, err error) {
	result, err := packformat.EncodeAttemptResult(outcome, members, failures)
	if err != nil {
		return 0, 0, err
	}
	closed, err := tx.Exec(ctx, `UPDATE reference_pack_attempts SET completed_at=$2,outcome=$3,canonical_result=$4 WHERE operation_id=$1 AND ($5::uuid IS NULL OR attempt_id=$5) AND completed_at IS NULL`, operation, completed, outcome, result, attempt)
	if err != nil {
		return 0, 0, err
	}
	attempts = closed.RowsAffected()
	closed, err = tx.Exec(ctx, `UPDATE reference_pack_operations SET terminal_at=$2,final_outcome=$3 WHERE operation_id=$1 AND terminal_at IS NULL`, operation, completed, result)
	if err != nil {
		return 0, 0, err
	}
	operations = closed.RowsAffected()
	return attempts, operations, appendPackAuditTx(ctx, tx, operation, "verification_completed", outcome, completed, "", "", nil)
}
