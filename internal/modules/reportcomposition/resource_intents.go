package reportcomposition

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The identity REQ-RC-140 gives a deck's extension_resource_changed event.
const (
	ProfileID    = "snapshot_reporting"
	ResourceKind = "snapshot_reporting.report_composition"
)

// ResourceIntent is Report Composition's source-owned Collaboration producer
// contract. Report Composition owns the payload and stable key; Collaboration
// owns validation, persistence, replay comparison and collision diagnostics.
type ResourceIntent struct {
	IntentKey        string
	IncidentID       uuid.UUID
	CanonicalPayload json.RawMessage
	SourceIdentity   string
	CreatedAt        time.Time
}

// ResourceIntentAppender appends a deck's change event in the transaction
// that commits the change, so an event is announced exactly when its change
// commits.
type ResourceIntentAppender interface {
	AppendResourceIntentTx(context.Context, pgx.Tx, ResourceIntent) error
}

// deckChange is one REQ-RC-140 announcement: its change kind and reason.
type deckChange struct {
	changeKind string
	reasonCode string
}

var (
	deckCreated = deckChange{changeKind: "invalidate", reasonCode: "created"}
	deckRenamed = deckChange{changeKind: "invalidate", reasonCode: "renamed"}
	deckSaved   = deckChange{changeKind: "invalidate", reasonCode: "saved"}
	deckRetired = deckChange{changeKind: "remove", reasonCode: "soft_deleted"}
)

// exportEvent names what happened to an export in the key of its
// announcement, so that storing and deleting one export are two changes.
type exportEvent string

const (
	exportStored  exportEvent = "stored"
	exportDeleted exportEvent = "deleted"
)

// announceExportTx appends the event for a stored or deleted export: the
// deck's exports changed (REQ-RC-140).
func announceExportTx(ctx context.Context, tx pgx.Tx, intents ResourceIntentAppender, record exportRecord, event exportEvent, at time.Time) error {
	if intents == nil {
		return errors.New("report composition resource intent appender is not configured")
	}
	payload, err := json.Marshal(map[string]any{
		"extension_profile_id": ProfileID,
		"resource_kind":        ResourceKind,
		"resource_id":          record.CompositionID.String(),
		"change_kind":          "invalidate",
		"reason_code":          "exports_changed",
	})
	if err != nil {
		return fmt.Errorf("marshal report composition collaboration intent: %w", err)
	}
	return intents.AppendResourceIntentTx(ctx, tx, ResourceIntent{
		IntentKey:        fmt.Sprintf("extension_resource_changed:%s:%s:export:%s:%s", ResourceKind, record.CompositionID, record.ExportID, event),
		IncidentID:       record.IncidentID,
		CanonicalPayload: payload,
		SourceIdentity:   ResourceKind + ":" + record.CompositionID.String(),
		CreatedAt:        at.UTC(),
	})
}

// announceTx appends the event for a deck's committed change. The key names
// the deck, its draft_version after the change and the reason, so each
// change has its own key: a create is version 1, a save adds one and a deck
// is retired once.
func announceTx(ctx context.Context, tx pgx.Tx, intents ResourceIntentAppender, record resourceRecord, change deckChange) error {
	if intents == nil {
		return errors.New("report composition resource intent appender is not configured")
	}
	payload, err := json.Marshal(map[string]any{
		"extension_profile_id": ProfileID,
		"resource_kind":        ResourceKind,
		"resource_id":          record.CompositionID.String(),
		"change_kind":          change.changeKind,
		"reason_code":          change.reasonCode,
	})
	if err != nil {
		return fmt.Errorf("marshal report composition collaboration intent: %w", err)
	}
	return intents.AppendResourceIntentTx(ctx, tx, ResourceIntent{
		IntentKey:        fmt.Sprintf("extension_resource_changed:%s:%s:%d:%s", ResourceKind, record.CompositionID, record.DraftVersion, change.reasonCode),
		IncidentID:       record.IncidentID,
		CanonicalPayload: payload,
		SourceIdentity:   ResourceKind + ":" + record.CompositionID.String(),
		CreatedAt:        record.UpdatedAt.UTC(),
	})
}
