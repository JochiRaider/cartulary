package revisions

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// DeleteRestoreReceipt is the RecordDeleteRestoreData body of a soft delete or
// restore, and the idempotency receipt that replays it. Fields are declared in
// member-name order, so the encoding is the contract's sorted object.
type DeleteRestoreReceipt struct {
	ChangeSetID     uuid.UUID  `json:"change_set_id"`
	Deleted         bool       `json:"deleted"`
	DeletedAt       *time.Time `json:"deleted_at"`
	DeletedByUserID *uuid.UUID `json:"deleted_by_user_id"`
	IncidentID      uuid.UUID  `json:"incident_id"`
	RecordID        uuid.UUID  `json:"record_id"`
	RowVersion      int64      `json:"row_version"`
}

// RollbackReceipt is the RecordRollbackData body of a rollback, and the
// idempotency receipt that replays it. Fields are declared in member-name
// order.
type RollbackReceipt struct {
	AffectedRecordIDs   []uuid.UUID    `json:"affected_record_ids"`
	IncidentID          uuid.UUID      `json:"incident_id"`
	RecordID            uuid.UUID      `json:"record_id"`
	RollbackChangeSetID uuid.UUID      `json:"rollback_change_set_id"`
	RowVersion          int64          `json:"row_version"`
	Target              RollbackTarget `json:"target"`
	TargetChangeSetID   uuid.UUID      `json:"target_change_set_id"`
}

// commandReceipt is a command response that idempotency stores and replays.
type commandReceipt interface {
	DeleteRestoreReceipt | RollbackReceipt
	validate() error
}

func (receipt DeleteRestoreReceipt) validate() error {
	switch {
	case receipt.ChangeSetID == uuid.Nil || receipt.IncidentID == uuid.Nil || receipt.RecordID == uuid.Nil:
		return errors.New("delete restore receipt has a nil identifier")
	case receipt.RowVersion < 1:
		return errors.New("delete restore receipt row version is not positive")
	case receipt.Deleted != (receipt.DeletedAt != nil) || receipt.Deleted != (receipt.DeletedByUserID != nil):
		return errors.New("delete restore receipt tombstone does not match its deleted state")
	case receipt.DeletedByUserID != nil && *receipt.DeletedByUserID == uuid.Nil:
		return errors.New("delete restore receipt has a nil deleting user")
	case receipt.DeletedAt != nil && receipt.DeletedAt.Location() != time.UTC:
		return errors.New("delete restore receipt tombstone time is not UTC")
	}
	return nil
}

func (receipt RollbackReceipt) validate() error {
	switch {
	case receipt.IncidentID == uuid.Nil || receipt.RecordID == uuid.Nil ||
		receipt.RollbackChangeSetID == uuid.Nil || receipt.TargetChangeSetID == uuid.Nil:
		return errors.New("rollback receipt has a nil identifier")
	case receipt.RowVersion < 1:
		return errors.New("rollback receipt row version is not positive")
	case receipt.AffectedRecordIDs == nil:
		return errors.New("rollback receipt has no affected record list")
	}
	for _, id := range receipt.AffectedRecordIDs {
		if id == uuid.Nil {
			return errors.New("rollback receipt has a nil affected record")
		}
	}
	return receipt.Target.validate()
}

// validate accepts the members of exactly one RecordRollbackTarget variant.
func (target RollbackTarget) validate() error {
	valid := false
	switch target.Kind {
	case "history_entry":
		valid = strings.TrimSpace(target.HistoryEntryRef) != "" && target.ChangeSetID == "" && target.RestoreToRevisionNo == 0
	case "change_set":
		parsed, err := uuid.Parse(target.ChangeSetID)
		valid = err == nil && parsed.String() == target.ChangeSetID && target.HistoryEntryRef == "" && target.RestoreToRevisionNo == 0
	case "row_restore":
		valid = target.RestoreToRevisionNo >= 1 && target.HistoryEntryRef == "" && target.ChangeSetID == ""
	}
	if !valid {
		return fmt.Errorf("rollback target %q is not a valid target", target.Kind)
	}
	return nil
}

// encodeCommandReceipt returns the JSON that idempotency stores. A receipt
// that fails validation is never stored, so every stored receipt can replay.
func encodeCommandReceipt[R commandReceipt](receipt R) ([]byte, error) {
	if err := receipt.validate(); err != nil {
		return nil, err
	}
	return json.Marshal(receipt)
}

// decodeCommandReceipt reads a stored receipt. Revisions wrote it, so it must
// be exactly the JSON value its type encodes: a missing, extra or misspelled
// member, a non-canonical value or a failed validation is corruption, which
// fails the replay as a server error.
func decodeCommandReceipt[R commandReceipt](data []byte) (R, error) {
	var receipt, zero R
	stored, err := canonicaljson.DecodeStrict(data)
	if err != nil {
		return zero, fmt.Errorf("decode command receipt: %w", err)
	}
	// The strict decode admitted exactly one value, and every receipt field
	// has a concrete type, so the typed decode reads that value exactly.
	if err := json.Unmarshal(data, &receipt); err != nil {
		return zero, fmt.Errorf("decode command receipt: %w", err)
	}
	encoded, err := encodeCommandReceipt(receipt)
	if err != nil {
		return zero, fmt.Errorf("decode command receipt: %w", err)
	}
	canonical, err := canonicaljson.DecodeStrict(encoded)
	if err != nil {
		return zero, fmt.Errorf("decode command receipt: %w", err)
	}
	if !reflect.DeepEqual(stored, canonical) {
		return zero, errors.New("decode command receipt: stored value is not the receipt it decodes to")
	}
	return receipt, nil
}
