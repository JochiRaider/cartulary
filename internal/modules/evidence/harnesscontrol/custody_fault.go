// Package harnesscontrol holds the Evidence custody fault fixture (Testing
// Harness §12.2.10). Only the harness server profile and tests import it, so
// ordinary builds contain neither the route nor the control function.
package harnesscontrol

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

const (
	CustodyFaultSchemaID       = "cartulary.test.evidence_custody_fault.v1"
	CustodyFaultResultSchemaID = "cartulary.test.evidence_custody_fault_result.v1"
)

var (
	ErrIncidentNotFound       = errors.New("incident not found")
	ErrEvidenceRecordNotFound = errors.New("evidence record not found")
	// ErrNotACustodyFault names a lifecycle state that, with the record's
	// current linked Blob, satisfies the Core 02 REQ-02-190 bridge or is not
	// one the fixture writes.
	ErrNotACustodyFault = errors.New("lifecycle state is not a custody fault for the current blob")
)

// ProjectionRefresher is the Evidence grid projection refresher that every
// Evidence product write calls in its own transaction.
type ProjectionRefresher interface {
	RefreshEvidenceTx(context.Context, pgx.Tx, uuid.UUID) error
}

// CustodyFaultResult is the route's success data.
type CustodyFaultResult struct {
	SchemaID        string  `json:"schema_id"`
	RecordID        string  `json:"record_id"`
	LifecycleState  string  `json:"lifecycle_state"`
	BlobUploadState *string `json:"blob_upload_state"`
}

// SetCustodyFault persists one Evidence custody state that REQ-02-190 forbids
// every product write to produce: quarantined over a Blob in any upload state
// but quarantined, or available or released over no Blob or a Blob in any
// upload state but available. It changes the Evidence row's lifecycle state
// and refreshes the record's Evidence grid projection row from it in the same
// transaction, as product writes do; it runs no product validation, version,
// history, audit, collaboration or handle effect. Integration tests that need
// such a state call this function; the harness route calls nothing else.
func SetCustodyFault(ctx context.Context, db dbport.DB, projections ProjectionRefresher, incidentID, recordID uuid.UUID, lifecycleState string) (CustodyFaultResult, error) {
	if projections == nil {
		return CustodyFaultResult{}, errors.New("custody fault requires the evidence projection refresher")
	}
	tx, err := db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return CustodyFaultResult{}, fmt.Errorf("begin custody fault: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var incidentExists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM incidents WHERE id = $1)`, incidentID).Scan(&incidentExists); err != nil {
		return CustodyFaultResult{}, fmt.Errorf("read custody fault incident: %w", err)
	}
	if !incidentExists {
		return CustodyFaultResult{}, ErrIncidentNotFound
	}
	// REQ-02-190a lock order: the record envelope with its Evidence row, then
	// the incident (shared), then the Blob.
	var blobID *uuid.UUID
	err = tx.QueryRow(ctx, `
SELECT e.object_blob_id
  FROM evidence e
  JOIN records r
    ON r.record_id = e.record_id
   AND r.incident_id = e.incident_id
   AND r.record_type = 'evidence'
   AND r.deleted_at IS NULL
 WHERE e.incident_id = $1
   AND e.record_id = $2
   FOR UPDATE OF r, e`, incidentID, recordID).Scan(&blobID)
	if errors.Is(err, pgx.ErrNoRows) {
		return CustodyFaultResult{}, ErrEvidenceRecordNotFound
	}
	if err != nil {
		return CustodyFaultResult{}, fmt.Errorf("lock custody fault evidence: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT 1 FROM incidents WHERE id = $1 FOR SHARE`, incidentID); err != nil {
		return CustodyFaultResult{}, fmt.Errorf("lock custody fault incident: %w", err)
	}
	var blobState *string
	if blobID != nil {
		var state string
		if err := tx.QueryRow(ctx, `SELECT upload_state FROM object_blobs WHERE object_blob_id = $1 FOR SHARE`, *blobID).Scan(&state); err != nil {
			return CustodyFaultResult{}, fmt.Errorf("read custody fault blob: %w", err)
		}
		blobState = &state
	}
	if !IsCustodyFault(lifecycleState, blobState) {
		return CustodyFaultResult{}, ErrNotACustodyFault
	}
	if _, err := tx.Exec(ctx, `UPDATE evidence SET lifecycle_state = $3 WHERE incident_id = $1 AND record_id = $2`, incidentID, recordID, lifecycleState); err != nil {
		return CustodyFaultResult{}, fmt.Errorf("write custody fault: %w", err)
	}
	if err := projections.RefreshEvidenceTx(ctx, tx, recordID); err != nil {
		return CustodyFaultResult{}, fmt.Errorf("refresh custody fault projection: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return CustodyFaultResult{}, fmt.Errorf("commit custody fault: %w", err)
	}
	return CustodyFaultResult{SchemaID: CustodyFaultResultSchemaID, RecordID: recordID.String(), LifecycleState: lifecycleState, BlobUploadState: blobState}, nil
}

// IsCustodyFault reports whether lifecycleState over the linked Blob's upload
// state (nil when none is linked) violates REQ-02-190, which is exactly the
// set the fixture admits. Test seeds use it to send such states here.
func IsCustodyFault(lifecycleState string, blobUploadState *string) bool {
	switch lifecycleState {
	case "quarantined":
		return blobUploadState != nil && *blobUploadState != "quarantined"
	case "available", "released":
		return blobUploadState == nil || *blobUploadState != "available"
	default:
		return false
	}
}
