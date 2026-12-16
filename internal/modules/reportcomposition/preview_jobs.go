package reportcomposition

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
)

// ErrPreviewInputRejected denotes an unsupported or unavailable requested input,
// without disclosing another incident's snapshot or private renderer details.
var ErrPreviewInputRejected = errors.New("reportcomposition: preview input rejected")

// PreviewJobAdmission is what Reporting needs to admit a preview Job: the
// immutable source Composition persists in the same transaction, the route's
// idempotency key and the normalized request replays compare with. The Job's
// scope, submitter and admission time are the source's incident, creator and
// creation time, so they are not repeated here.
type PreviewJobAdmission struct {
	Source         PreviewRenderSource
	IdempotencyKey authn.RouteIdempotencyKey
	Normalized     []byte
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
