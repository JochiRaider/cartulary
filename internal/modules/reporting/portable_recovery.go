package reporting

import (
	"context"
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/artifactport"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ValidateRetainedSnapshotModels admits native snapshots before readiness.
// Keep this separate from incident portability: deployment history has no
// portable-catalog cardinality bound and needs no exported reference catalog.
func ValidateRetainedSnapshotModels(ctx context.Context, jobReader jobs.RetainedJobReader, pool *pgxpool.Pool, references reference_data.RetainedBindingValidator) error {
	return validateRetainedSnapshotModels(ctx, jobReader, pool, references, retainedPageSize)
}

func validateRetainedSnapshotModels(ctx context.Context, jobReader jobs.RetainedJobReader, pool *pgxpool.Pool, references reference_data.RetainedBindingValidator, pageSize int) error {
	if jobReader == nil || pool == nil || references == nil {
		return errors.New("reporting: incomplete snapshot recovery dependencies")
	}
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// Pending, interrupted and captured requests are authoritative recovery
	// state too. Validate them before a restored worker can be dispatched.
	err = eachRetainedKeyTx(ctx, tx, snapshotCreateJobs, pageSize, func(id uuid.UUID) error {
		var captured bool
		if err := tx.QueryRow(ctx, `SELECT request_json IS NOT NULL FROM reporting_job_payloads WHERE job_id=$1`, id).Scan(&captured); err != nil {
			return err
		}
		admission, err := readSnapshotAdmissionTx(ctx, jobReader, tx, id)
		if err != nil {
			return err
		}
		if err := references.ValidateBindingTx(ctx, tx, admission.ReferencePacks); err != nil {
			return err
		}
		if captured {
			if _, err := getSnapshotPayloadTx(ctx, jobReader, tx, id); err != nil {
				return err
			}
		}
		retained, err := jobReader.ReadRetainedExtensionJob(ctx, tx, id)
		if err != nil {
			return err
		}
		if retained.Resource.Status == jobs.StatusSucceeded && !captured {
			return errors.New("reporting: successful snapshot Job has no capture")
		}
		return nil
	})
	if err != nil {
		return err
	}
	err = eachRetainedKeyTx(ctx, tx, retainedSnapshots, pageSize, func(id uuid.UUID) error {
		record, err := getSnapshotRecordTx(ctx, tx, id)
		if err != nil {
			return err
		}
		model, err := decodeSnapshotRecordCapture(record)
		if err != nil {
			return err
		}
		payload, err := getSnapshotPayloadTx(ctx, jobReader, tx, record.CreateJobID)
		if err != nil {
			return err
		}
		if err := validateSnapshotAdmissionBinding(payload, record.CreateJobID, record); err != nil {
			return err
		}
		return references.ValidateBindingTx(ctx, tx, model.ReferencePacks)
	})
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ValidateRetainedArtifacts checks restored source evidence before readiness.
// It never requires source freshness at restore time, renders content, adopts
// source trust or resolves the destination's active selection.
func ValidateRetainedArtifacts(ctx context.Context, pool *pgxpool.Pool, references interface {
	ExportTx(context.Context, pgx.Tx, uuid.UUID, []reference_data.SetBinding) ([]byte, error)
}) error {
	if pool == nil || references == nil {
		return errors.New("reporting: incomplete artifact recovery dependencies")
	}
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	last := uuid.Nil
	for {
		var incident uuid.UUID
		err := tx.QueryRow(ctx, `SELECT incident_id FROM reporting_imported_artifact_files WHERE incident_id>$1 GROUP BY incident_id ORDER BY incident_id LIMIT 1`, last).Scan(&incident)
		if errors.Is(err, pgx.ErrNoRows) {
			break
		}
		if err != nil {
			return err
		}
		last = incident
		var operations int
		if err := tx.QueryRow(ctx, `SELECT count(DISTINCT operation_id) FROM reporting_imported_artifact_files WHERE incident_id=$1`, incident).Scan(&operations); err != nil {
			return err
		}
		if operations != 1 {
			return artifactport.ErrInvalid
		}
		files, err := loadImportedArtifactMembers(ctx, tx, incident)
		if err != nil {
			return err
		}
		refs, err := references.ExportTx(ctx, tx, incident, nil)
		if err != nil {
			return err
		}
		_, err = (PortableReferenceSource{}).PrepareArtifactImport(ctx, artifactport.ImportRequest{IncidentID: incident, OperationID: incident, References: refs, Bundle: files})
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
