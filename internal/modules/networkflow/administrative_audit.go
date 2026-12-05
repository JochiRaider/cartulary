package networkflow

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/administrativeaudit"
)

// networkFlowAuditEvent is one Network Flow administrative audit occurrence.
// The writer supplies its source and time.
type networkFlowAuditEvent struct {
	ActorUserID *uuid.UUID
	IncidentID  *uuid.UUID
	EventKind   string
	ClientTxnID *string
	RequestID   *string
	BeforeJSON  any
	AfterJSON   any
}

// auditAppender appends Network Flow audit occurrences inside the caller's
// transaction. Unit tests substitute it to observe transaction outcomes.
type auditAppender interface {
	appendNetworkFlowAuditTx(context.Context, pgx.Tx, networkFlowAuditEvent) error
}

// administrativeAuditWriter writes Network Flow occurrences to Core's
// administrative audit ledger. They carry the ledger's wall-clock time rather
// than Network Flow's injected business clock: the ledger is ordered by that
// time, and deterministic runs freeze the business clock.
type administrativeAuditWriter struct{}

func (administrativeAuditWriter) appendNetworkFlowAuditTx(ctx context.Context, tx pgx.Tx, event networkFlowAuditEvent) error {
	_, err := administrativeaudit.AppendRawTx(ctx, tx, administrativeaudit.RawEvent{
		ActorUserID: event.ActorUserID,
		IncidentID:  event.IncidentID,
		EventSource: "network_flow",
		EventKind:   event.EventKind,
		ClientTxnID: event.ClientTxnID,
		RequestID:   event.RequestID,
		Before:      event.BeforeJSON,
		After:       event.AfterJSON,
		OccurredAt:  time.Now().UTC(),
	})
	return err
}
