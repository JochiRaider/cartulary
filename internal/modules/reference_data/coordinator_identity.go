package reference_data

import (
	"context"
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Imports verify their admitted new container. Reverify and refresh must also
// verify the exact established logical content; the retained container is not
// permission to repair a missing or altered published member.
type operationVerificationIdentity struct {
	*referenceDependencies
	// retained inspects the established content of the member that a reverify
	// or refresh verifies. An import has none, and it is nil. The three checks
	// share its one read of the inventory; whoever sets it closes it.
	retained    *retainedInspection
	operationID uuid.UUID
}

func (i operationVerificationIdentity) checkRetainedPresence(ctx context.Context) error {
	return i.retained.check(ctx, retainedPresence)
}

func (i operationVerificationIdentity) checkRetainedLength(ctx context.Context) error {
	return i.retained.check(ctx, retainedLengths)
}

func (i operationVerificationIdentity) checkRetainedIntegrity(ctx context.Context) error {
	return i.retained.check(ctx, retainedHashes)
}

// Verification classifies immutable-identity failures before proposing any
// publication. Captured key revisions protect this read until finalization;
// publication repeats the verdicts under its locks and rejects stale admission
// first.
func (c *referenceDependencies) checkReleaseSequence(ctx context.Context, m packformat.Manifest, manifestSHA, payloadSHA string) error {
	return releaseSequenceVerdict(ctx, c.pool, m, manifestSHA, payloadSHA)
}

// An operation verifies operator-imported content, so a logical version that
// another distribution holds collides.
func (c *referenceDependencies) checkLogicalVersion(ctx context.Context, m packformat.Manifest, manifestSHA, payloadSHA string) error {
	if err := distributionVerdict(ctx, c.pool, m, packformat.OperatorImported); err != nil {
		return err
	}
	return contentIdentityVerdict(ctx, c.pool, m, manifestSHA, payloadSHA)
}

// identityQuery reads the retained identities that a verdict compares. A pool
// and a transaction both satisfy it.
type identityQuery interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

// The three verdicts below are the one statement of the immutable-identity
// rules. Verification and publication both call them, so a candidate gets the
// same rejection wherever the rule fires.

// releaseSequenceVerdict holds a repository's releases of one key in order:
// the sequence never falls below the highest retained one unless the candidate
// is that exact retained release, and one sequence names one content identity.
func releaseSequenceVerdict(ctx context.Context, db identityQuery, m packformat.Manifest, manifestSHA, payloadSHA string) error {
	var highest int64
	var exactSequence, conflictingSequence bool
	if err := db.QueryRow(ctx, `SELECT coalesce(max(pack_release_sequence),0),coalesce(bool_or(pack_release_sequence=$3 AND manifest_sha256=$4 AND payload_sha256=$5),false),coalesce(bool_or(pack_release_sequence=$3 AND (manifest_sha256<>$4 OR payload_sha256<>$5)),false) FROM reference_pack_versions WHERE repository_id IS NOT DISTINCT FROM $1 AND pack_key=$2`, m.Repository, m.Key, m.Sequence, manifestSHA, payloadSHA).Scan(&highest, &exactSequence, &conflictingSequence); err != nil {
		return err
	}
	if m.Sequence < highest && !exactSequence {
		return &ContentRejection{Code: "pack_release_sequence_rollback", CheckID: "sequence_rollback"}
	}
	if conflictingSequence {
		return &ContentRejection{Code: "pack_release_sequence_collision", CheckID: "sequence_collision"}
	}
	return nil
}

// distributionVerdict holds a logical version to one distribution kind.
func distributionVerdict(ctx context.Context, db identityQuery, m packformat.Manifest, distribution packformat.DistributionKind) error {
	var retained packformat.DistributionKind
	err := db.QueryRow(ctx, `SELECT distribution_kind FROM reference_pack_candidates WHERE pack_key=$1 AND pack_version=$2`, m.Key, m.Version).Scan(&retained)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if retained != distribution {
		return &ContentRejection{Code: "pack_version_collision", CheckID: "logical_collision"}
	}
	return nil
}

// contentIdentityVerdict holds a logical version to one content identity.
func contentIdentityVerdict(ctx context.Context, db identityQuery, m packformat.Manifest, manifestSHA, payloadSHA string) error {
	var manifest, payload string
	err := db.QueryRow(ctx, `SELECT manifest_sha256,payload_sha256 FROM reference_pack_versions WHERE pack_key=$1 AND pack_version=$2`, m.Key, m.Version).Scan(&manifest, &payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if manifest != manifestSHA || payload != payloadSHA {
		return &ContentRejection{Code: "pack_version_collision", CheckID: "logical_collision"}
	}
	return nil
}

func (i operationVerificationIdentity) resolveDependency(ctx context.Context, d packformat.Dependency) (packformat.Manifest, bool, error) {
	var revision, admitted int64
	err := i.pool.QueryRow(ctx, `SELECT k.revision,f.admitted_revision FROM reference_pack_key_state k JOIN reference_pack_operation_dependency_keys f USING(pack_key) WHERE f.operation_id=$1 AND k.pack_key=$2`, i.operationID, d.Key).Scan(&revision, &admitted)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && revision != admitted {
		return packformat.Manifest{}, false, &OperationRejection{Reason: ReasonStaleAdmissionState}
	}
	if err != nil {
		return packformat.Manifest{}, false, err
	}
	return resolveRetainedDependency(ctx, i.pool, i.storage, d, false)
}

func resolveRetainedDependency(ctx context.Context, db retainedContentQuery, storage VerificationStorage, d packformat.Dependency, historical bool) (packformat.Manifest, bool, error) {
	var raw []byte
	var digest, health string
	var distribution packformat.DistributionKind
	var removed, successful bool
	err := db.QueryRow(ctx, `SELECT v.manifest_bytes,v.payload_sha256,c.distribution_kind,c.health,c.removed,c.current_envelope_id IS NOT NULL FROM reference_pack_versions v JOIN reference_pack_candidates c USING(pack_key,pack_version) WHERE v.pack_key=$1 AND v.pack_version=$2`, d.Key, d.Version).Scan(&raw, &digest, &distribution, &health, &removed, &successful)
	if errors.Is(err, pgx.ErrNoRows) {
		return packformat.Manifest{}, false, nil
	}
	if err != nil {
		return packformat.Manifest{}, false, err
	}
	if digest != d.SHA256 || !successful || !historical && (removed || health != "verified_available") {
		return packformat.Manifest{}, false, nil
	}
	manifest, err := distribution.DecodeManifest(raw)
	if err != nil {
		return packformat.Manifest{}, false, errHistoricalIntegrity
	}
	if err := checkRetainedVersion(ctx, db, storage, d.Key, d.Version); err != nil {
		var rejection *ContentRejection
		if errors.As(err, &rejection) {
			return packformat.Manifest{}, false, nil
		}
		return packformat.Manifest{}, false, err
	}
	return manifest, true, nil
}
