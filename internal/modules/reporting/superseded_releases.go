package reporting

import (
	"context"
	"errors"
	"io"

	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/platform/jobs/jobcontract"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// A release recorded before the REQ-RPT-039b step keeps the bytes it
// recorded. Readiness, recovery, download and portable export check such a
// release only by comparing those bytes with the digests it recorded, in the
// schema domains it recorded them under. These names are digest domains and
// a retained Job registration only: Reporting decodes nothing under them, and
// a superseded Job never admits, prepares or renders a release.
const (
	supersededReleaseJobKind          = "snapshot_reporting.release_create_v4"
	supersededRenderAdmissionDomain   = "cartulary.reporting_render_admission.v1"
	supersededBundleManifestDomain    = "cartulary.render_bundle_manifest.v3"
	supersededRedactionManifestDomain = "cartulary.redaction_manifest.v5"
	supersededRevealMapDomain         = "cartulary.reporting_token_reveal_map.v3"
)

var (
	errSupersededReleaseDigest = errors.New("reporting: recorded release bytes differ from their recorded digests")
	errSupersededRevealMap     = errors.New("reporting: superseded release reveal map differs from its stored token manifest")
)

// RetainedJobDefinitions returns the Job definitions Reporting no longer
// admits or runs but whose finished Jobs it retains as history: the release
// Job admitted before the REQ-RPT-039b step. The Jobs catalog recognizes them,
// so every retained Job row stays catalog-backed (Core 01), and no runtime
// selection includes them.
func RetainedJobDefinitions() []jobs.Definition {
	return []jobs.Definition{supersededReleaseJobDefinition()}
}

// supersededReleaseJobDefinition is the registration a release Job admitted
// before the step retains. Only this owner reads such a Job's payload, and
// only as history.
func supersededReleaseJobDefinition() jobs.Definition {
	return jobs.Definition{
		JobKind:        supersededReleaseJobKind,
		ProgressUnitID: "snapshot_reporting.release_create.render_attempt.v1",
		HandlerName:    JobWorkerKind,
		Terminal: jobcontract.TerminalContract{
			SchemaID:     jobcontract.TerminalSuccessSchema,
			SuccessCodes: []string{reportingJobReleaseCreatedCode},
			Resources:    []jobcontract.ResourceContract{{Kind: "release", SchemaID: jobcontract.ResourceIDSchema, MinRefs: 1, MaxRefs: 1}},
		},
		// The policy of the retired v4 job-kind contract, whose canonical
		// digest the Jobs assembly test recomputes from these facts.
		Extension: &jobs.ExtensionPolicy{
			OwnerProfileID:     ProfileID,
			IdentitySchemaID:   "cartulary.route_scoped_idempotency_identity.v1",
			IdempotencyPolicy:  "required",
			CancellationPolicy: "precommit_observable",
			OperationKind:      "snapshot_reporting.release_create",
			ContractSHA256:     "01f935fd97d039dc4ff4e69a294e105674ebc3fdf4c9aeebbcba3c3fbdfd9db2",
			ProofRequired:      true,
			MaxProofBytes:      1048576,
		},
	}
}

// readSupersededReleaseJobTx returns the retained Job id and reports whether
// it is a release Job admitted before the step. A Job of any other kind is
// not superseded; the caller checks it as current history.
func readSupersededReleaseJobTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (jobs.RetainedExtensionJob, bool, error) {
	retained, err := jobs.ReadRetainedExtensionJob(ctx, tx, id, supersededReleaseJobDefinition())
	if errors.Is(err, jobs.ErrInvalidJobDefinition) {
		return jobs.RetainedExtensionJob{}, false, nil
	}
	if err != nil {
		return jobs.RetainedExtensionJob{}, false, err
	}
	if retained.OwnerProfileID != ProfileID || retained.HandlerName != JobWorkerKind {
		return jobs.RetainedExtensionJob{}, false, errors.New("reporting: retained Job registration differs from its owner")
	}
	return retained, true, nil
}

// supersededReleaseTx reports whether the stored release was recorded by a
// release Job admitted before the step.
func supersededReleaseTx(ctx context.Context, tx pgx.Tx, releaseID uuid.UUID) (bool, error) {
	var job uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT create_job_id FROM reporting_releases WHERE release_id=$1`, releaseID).Scan(&job); err != nil {
		return false, err
	}
	_, superseded, err := readSupersededReleaseJobTx(ctx, tx, job)
	return superseded, err
}

// recordedDigest is the digest of stored JSON in domain. JSONB storage keeps
// no byte order, so the digest is over the canonical bytes, the bytes it was
// recorded over.
func recordedDigest(domain string, stored []byte) (string, error) {
	canonical, err := canonicalReportingBytes(stored)
	if err != nil {
		return "", err
	}
	return reportingObjectDigest(domain, canonical), nil
}

// recordedDigestMatches compares stored JSON with the digest recorded for it
// in domain.
func recordedDigestMatches(domain string, stored []byte, digest string) bool {
	computed, err := recordedDigest(domain, stored)
	return err == nil && computed == digest
}

// validateSupersededReleaseJobTx checks one release Job admitted before the
// step, and its outcome, only against the digests they recorded. It reports
// whether the Job recorded a release.
func validateSupersededReleaseJobTx(ctx context.Context, tx pgx.Tx, id uuid.UUID, retained jobs.RetainedExtensionJob) (bool, error) {
	var kind, recipeSHA string
	var recipe, seal []byte
	var sealSHA *string
	err := tx.QueryRow(ctx, `SELECT job_kind,request_json,render_admission_sha256,render_preparation_json,render_preparation_sha256 FROM reporting_job_payloads WHERE job_id=$1`, id).Scan(&kind, &recipe, &recipeSHA, &seal, &sealSHA)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, retainedRenderInputMissing()
	}
	if err != nil {
		return false, err
	}
	if kind != reportingJobKindReleaseCreate || !recordedDigestMatches(supersededRenderAdmissionDomain, recipe, recipeSHA) ||
		(seal == nil) != (sealSHA == nil) || seal != nil && !recordedDigestMatches(renderPreparationSchema, seal, *sealSHA) {
		return false, errSupersededReleaseDigest
	}
	failed, err := supersededFailureRecordTx(ctx, tx, id)
	if err != nil {
		return false, err
	}
	status := retained.Resource.Status
	if failed != (status == jobs.StatusFailed || status == jobs.StatusCanceled) {
		return false, errors.New("reporting: superseded release Job failure evidence differs from its outcome")
	}
	record, err := getReleaseRecordByCreateJobIDTx(ctx, tx, id)
	if errors.Is(err, ErrNotFound) {
		if status == jobs.StatusSucceeded {
			return false, errors.New("reporting: successful superseded release Job has no release")
		}
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if record.ReleaseState == ReleaseStateRenderFailed {
		if !failed {
			return false, errors.New("reporting: superseded failed release has no failure evidence")
		}
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM reporting_render_bundles WHERE release_id=$1)`, record.ReleaseID).Scan(&exists); err != nil {
			return false, err
		}
		if exists {
			return false, errors.New("reporting: superseded failed release has output")
		}
		return true, nil
	}
	if record.RedactionManifestSHA256 == nil || !recordedDigestMatches(supersededRedactionManifestDomain, record.RedactionManifestJSON, *record.RedactionManifestSHA256) {
		return false, errSupersededReleaseDigest
	}
	if err := validateSupersededReleaseArtifactsTx(ctx, tx, record.ReleaseID, record.OutputSHA256); err != nil {
		return false, err
	}
	return true, nil
}

// supersededFailureRecordTx reports whether a failure record is stored for
// the Job, after comparing it with its recorded digest.
func supersededFailureRecordTx(ctx context.Context, tx pgx.Tx, id uuid.UUID) (bool, error) {
	var raw []byte
	var digest string
	err := tx.QueryRow(ctx, `SELECT record_json,record_sha256 FROM reporting_render_failure_records WHERE job_id=$1`, id).Scan(&raw, &digest)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if reportingObjectDigest(renderFailureRecordSchema, raw) != digest {
		return false, errSupersededReleaseDigest
	}
	return true, nil
}

// validateSupersededReleaseArtifactsTx compares a superseded release's
// stored bundle manifest, files and reveal map with their recorded digests.
// outputSHA256, when given, is the release's recorded output digest. A
// release stores a reveal map exactly when it stores a token manifest file;
// the stored file records, not the superseded manifest, say which.
func validateSupersededReleaseArtifactsTx(ctx context.Context, tx pgx.Tx, releaseID uuid.UUID, outputSHA256 *string) error {
	var manifestSHA string
	var manifest []byte
	if err := tx.QueryRow(ctx, `SELECT bundle_manifest_sha256,bundle_manifest_json FROM reporting_render_bundles WHERE release_id=$1`, releaseID).Scan(&manifestSHA, &manifest); err != nil {
		return err
	}
	if !recordedDigestMatches(supersededBundleManifestDomain, manifest, manifestSHA) || outputSHA256 != nil && *outputSHA256 != manifestSHA {
		return errSupersededReleaseDigest
	}
	files, err := supersededReleaseFilesTx(ctx, tx, releaseID)
	if err != nil {
		return err
	}
	tokenized := false
	for _, file := range files {
		if err := verifyStoredReleaseFile(ctx, tx, releaseID, file); err != nil {
			return err
		}
		tokenized = tokenized || file.Role == renderBundleRoleTokenManifest
	}
	var reveal []byte
	var revealSHA string
	err = tx.QueryRow(ctx, `SELECT canonical_bytes,reveal_map_sha256 FROM reporting_release_reveal_maps WHERE release_id=$1`, releaseID).Scan(&reveal, &revealSHA)
	if errors.Is(err, pgx.ErrNoRows) {
		if tokenized {
			return errSupersededRevealMap
		}
		return nil
	}
	if err != nil {
		return err
	}
	if !tokenized {
		return errSupersededRevealMap
	}
	if reportingObjectDigest(supersededRevealMapDomain, reveal) != revealSHA {
		return errSupersededReleaseDigest
	}
	return nil
}

// supersededReleaseFilesTx lists a superseded release's stored file records
// in path order. The records, not the superseded manifest, name the files.
func supersededReleaseFilesTx(ctx context.Context, tx pgx.Tx, releaseID uuid.UUID) ([]RenderBundleManifestFile, error) {
	rows, err := tx.Query(ctx, `SELECT bundle_path,role,media_type,file_sha256,size_bytes FROM reporting_render_bundle_files WHERE release_id=$1 ORDER BY bundle_path`, releaseID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (RenderBundleManifestFile, error) {
		var file RenderBundleManifestFile
		err := row.Scan(&file.Path, &file.Role, &file.MediaType, &file.SHA256, &file.SizeBytes)
		return file, err
	})
}

// verifyStoredReleaseFile streams one stored file and compares its size and
// SHA-256 with its record, without holding the file.
func verifyStoredReleaseFile(ctx context.Context, query releaseFileQueryer, releaseID uuid.UUID, file RenderBundleManifestFile) error {
	reader := openReleaseFile(ctx, query, releaseID, file)
	_, err := io.Copy(io.Discard, reader)
	return errors.Join(err, reader.Close())
}
