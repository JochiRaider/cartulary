package deleterestorecontract

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

type StateTransitionKind string

const (
	StateTransitionDelete  StateTransitionKind = "delete"
	StateTransitionRestore StateTransitionKind = "restore"
)

type StateTransitionRequest struct {
	Kind       StateTransitionKind
	IncidentID uuid.UUID
	RecordID   uuid.UUID
}

type ActiveIdentifierConflict struct {
	EntityType       string
	IdentifierClass  string
	NormalizedValue  string
	BlockingRecordID uuid.UUID
}

type StateTransitionBlock struct {
	ReasonCode               string
	ActiveIdentifierConflict *ActiveIdentifierConflict
	ConflictingFieldKeys     []string
}

type StateTransitionPreparation struct {
	Blocked *StateTransitionBlock
}

// DeleteRestoreSource is the consumer-owned port through which Revisions asks
// a record-type owner to expose its source-specific delete/restore behavior.
// Implementations must use fixed SQL owned by the source module.
type DeleteRestoreSource interface {
	SnapshotTx(context.Context, pgx.Tx, uuid.UUID) (map[string]any, error)
	// SnapshotsTx returns the snapshot of each requested record the source
	// owns, keyed by record, with one read however many records are requested.
	// A record it does not own is absent.
	SnapshotsTx(context.Context, pgx.Tx, []uuid.UUID) (map[uuid.UUID]map[string]any, error)
	UpdateSourceDeleteStateTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, time.Time, bool) error
	// ViewSchemaIDsTx returns the view schema that serves each requested
	// record the source owns, keyed by record, with at most one read however
	// many records are requested. A record it does not own is absent.
	ViewSchemaIDsTx(context.Context, pgx.Tx, []uuid.UUID) (map[uuid.UUID]string, error)
	PrepareStateTransitionTx(context.Context, pgx.Tx, StateTransitionRequest) (StateTransitionPreparation, error)
	ValidateStateTransitionTx(context.Context, pgx.Tx, StateTransitionRequest) (StateTransitionPreparation, error)
}

// EnvelopeMirrorSource is implemented only by sources that persist selected
// record-envelope fields as authoritative mirrors.
type EnvelopeMirrorSource interface {
	// SyncEnvelopeMirrorsTx copies the current envelope fields of every
	// requested record into its source row with one write.
	SyncEnvelopeMirrorsTx(context.Context, pgx.Tx, []uuid.UUID) error
}

// SameViewSchema maps every record to one view schema, for a source whose
// records are all served by the same view.
func SameViewSchema(recordIDs []uuid.UUID, viewSchemaID string) map[uuid.UUID]string {
	views := make(map[uuid.UUID]string, len(recordIDs))
	for _, recordID := range recordIDs {
		views[recordID] = viewSchemaID
	}
	return views
}

// CollectSnapshots reads the rows of a source owner's fixed snapshot query,
// each a record_id and its record/source snapshot object, keyed by record.
func CollectSnapshots(rows pgx.Rows, err error) (map[uuid.UUID]map[string]any, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	snapshots := make(map[uuid.UUID]map[string]any)
	for rows.Next() {
		var recordID uuid.UUID
		var raw []byte
		if err := rows.Scan(&recordID, &raw); err != nil {
			return nil, err
		}
		snapshot, err := DecodeSnapshot(raw)
		if err != nil {
			return nil, err
		}
		snapshots[recordID] = snapshot
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return snapshots, nil
}

// SnapshotOf returns one record's snapshot from an owner's batch read, or
// pgx.ErrNoRows when the owner has no such record.
func SnapshotOf(snapshots map[uuid.UUID]map[string]any, recordID uuid.UUID, err error) (map[string]any, error) {
	if err != nil {
		return nil, err
	}
	snapshot, found := snapshots[recordID]
	if !found {
		return nil, pgx.ErrNoRows
	}
	return snapshot, nil
}

// ErrSnapshotNotObject reports a source snapshot that is neither an object
// nor null.
var ErrSnapshotNotObject = errors.New("snapshot is not a JSON object")

// DecodeSnapshot decodes the stable record/source snapshot object a source
// owner's fixed query returns under the platform's strict rule
// (canonicaljson.DecodeStrict): exactly one value, no duplicate member, valid
// Unicode and exact numbers. null decodes to a nil map.
func DecodeSnapshot(raw []byte) (map[string]any, error) {
	value, err := canonicaljson.DecodeStrict(raw)
	if err != nil || value == nil {
		return nil, err
	}
	snapshot, ok := value.(map[string]any)
	if !ok {
		return nil, ErrSnapshotNotObject
	}
	return snapshot, nil
}
