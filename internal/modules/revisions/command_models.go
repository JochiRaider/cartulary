package revisions

import (
	"crypto/sha256"
	"encoding/json"
)

const (
	deleteRouteKey   = "records.delete"
	restoreRouteKey  = "records.restore"
	rollbackRouteKey = "records.rollback"
)

type DeleteRestoreRequest struct {
	BaseRowVersion int64
	ClientTxnID    string
	Reason         *string
}

// RollbackTarget is one RecordRollbackTarget variant. Its encoding holds the
// variant's members in name order; the request hash, the target-not-found
// details and the rollback receipt all use it.
type RollbackTarget struct {
	ChangeSetID         string `json:"change_set_id,omitempty"`
	HistoryEntryRef     string `json:"history_entry_ref,omitempty"`
	Kind                string `json:"kind"`
	RestoreToRevisionNo int64  `json:"restore_to_revision_no,omitempty"`
}

type RollbackRequest struct {
	BaseRowVersion int64
	ClientTxnID    string
	Reason         *string
	Target         RollbackTarget
}

func DeleteRestoreRequestHash(request DeleteRestoreRequest) []byte {
	return hashCommandPayload(map[string]any{
		"base_row_version": request.BaseRowVersion,
		"client_txn_id":    request.ClientTxnID,
		"reason":           optionalStringValue(request.Reason),
	})
}

func RollbackRequestHash(request RollbackRequest) []byte {
	return hashCommandPayload(map[string]any{
		"base_row_version": request.BaseRowVersion,
		"reason":           optionalStringValue(request.Reason),
		"target":           request.Target,
	})
}

func hashCommandPayload(payload map[string]any) []byte {
	data, _ := json.Marshal(payload)
	sum := sha256.Sum256(data)
	hash := make([]byte, len(sum))
	copy(hash, sum[:])
	return hash
}

func optionalStringValue(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}
