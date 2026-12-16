package reportcomposition

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
)

// DefaultPreviewJobLimit is the adopted number of non-terminal preview Jobs
// one incident may hold (REQ-RC-034b). The server assembly configures the
// preview port with it; a preview over it is ErrPreviewLimitExceeded.
const DefaultPreviewJobLimit = 4

// PreviewJobAdmission is what Reporting needs to admit a preview Job: the
// immutable source Composition persists in the same transaction, the route's
// idempotency key and the admitted request, whose normalized bytes replays
// compare with. The Job's scope, submitter and admission time are the
// source's incident, creator and creation time, so they are not repeated
// here.
type PreviewJobAdmission struct {
	Source         PreviewRenderSource
	IdempotencyKey authn.RouteIdempotencyKey
	Request        PreviewRequest
}

// PreviewJobPort is Report Composition's narrow transactional handoff to the
// Reporting owner. Report Composition persists the selected preview source;
// Reporting owns job identity, execution, rendering, and terminal proof.
type PreviewJobPort interface {
	// AdmitPreviewJob queues the Job in the caller's transaction and returns
	// its identity, which becomes the attempt's render_attempt_id.
	AdmitPreviewJob(context.Context, pgx.Tx, PreviewJobAdmission) (uuid.UUID, error)
	// DispatchPreviewJob wakes the runner for a committed Job.
	DispatchPreviewJob(uuid.UUID)
}
