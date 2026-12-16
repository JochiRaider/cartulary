package reporting

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ValidateRetainedSensitiveArtifacts verifies private adjuncts independently of
// shareable export inventories. Recovery must retain them even though incident
// portability deliberately does not. It never reconstructs an absent map.
func ValidateRetainedSensitiveArtifacts(ctx context.Context, pool *pgxpool.Pool) error {
	return validateRetainedSensitiveArtifacts(ctx, pool, retainedPageSize)
}

func validateRetainedSensitiveArtifacts(ctx context.Context, pool *pgxpool.Pool, pageSize int) error {
	if pool == nil {
		return fmt.Errorf("reporting: missing sensitive recovery database")
	}
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// Previews are read before releases.
	err = eachRetainedKeyTx(ctx, tx, retainedPreviewOutputs, pageSize, func(id uuid.UUID) error { return validateSensitiveArtifactTx(ctx, tx, true, id) })
	if err != nil {
		return err
	}
	err = eachRetainedKeyTx(ctx, tx, retainedReleaseBundles, pageSize, func(id uuid.UUID) error { return validateSensitiveArtifactTx(ctx, tx, false, id) })
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// validateSensitiveArtifactTx checks one retained preview output or release
// render bundle and its private adjuncts, read by key.
func validateSensitiveArtifactTx(ctx context.Context, tx pgx.Tx, preview bool, id uuid.UUID) error {
	parent := `SELECT b.bundle_manifest_json,b.bundle_manifest_sha256,s.canonical_bytes,s.reveal_map_sha256 FROM reporting_render_bundles b LEFT JOIN reporting_release_reveal_maps s USING(release_id) WHERE b.release_id=$1`
	files := `SELECT role,bundle_path,inline_bytes,file_sha256,size_bytes FROM reporting_render_bundle_files WHERE release_id=$1 AND role IN ('token_manifest','redaction_manifest')`
	if preview {
		parent = `SELECT b.bundle_manifest_json,b.bundle_manifest_sha256,s.canonical_bytes,s.reveal_map_sha256 FROM reporting_composition_preview_outputs b LEFT JOIN reporting_preview_reveal_maps s USING(preview_attempt_id) WHERE b.preview_attempt_id=$1`
		files = `SELECT role,bundle_path,inline_bytes,file_sha256,size_bytes FROM reporting_composition_preview_output_files WHERE preview_attempt_id=$1 AND role IN ('token_manifest','redaction_manifest')`
	}
	var digest string
	var raw, private []byte
	var privateDigest *string
	if err := tx.QueryRow(ctx, parent, id).Scan(&raw, &digest, &private, &privateDigest); err != nil {
		return err
	}
	manifest, _, err := decodePortableObject[RenderBundleManifest](raw, digest)
	if err != nil || validateBundleIdentity(manifest) != nil || manifest.SchemaID != RenderBundleManifestSchemaID || manifest.ManifestVersion != RenderBundleManifestVersion {
		return fmt.Errorf("reporting: invalid retained sensitive artifact parent")
	}
	named := manifest.ReleaseID
	if preview {
		named = manifest.PreviewAttemptID
	}
	if named == nil || *named != id.String() {
		return fmt.Errorf("reporting: inconsistent retained sensitive artifact identity")
	}
	evidenceFiles := map[string]RenderBundleManifestFile{}
	for _, file := range manifest.Files {
		if !shareableBundleMember(file) {
			return fmt.Errorf("reporting: private member in retained shareable inventory")
		}
		if file.Role == renderBundleRoleTokenManifest || file.Role == renderBundleRoleRedactionManifest {
			if _, exists := evidenceFiles[file.Role]; exists {
				return fmt.Errorf("reporting: duplicate retained redaction evidence")
			}
			evidenceFiles[file.Role] = file
		}
	}
	rows, err := tx.Query(ctx, files, id)
	if err != nil {
		return err
	}
	evidence := map[string][]byte{}
	for rows.Next() {
		var role, path, fileSHA string
		var content []byte
		var size int64
		if err := rows.Scan(&role, &path, &content, &fileSHA, &size); err != nil {
			rows.Close()
			return err
		}
		file, declared := evidenceFiles[role]
		_, duplicate := evidence[role]
		if !declared || duplicate || path != file.Path || fileSHA != file.SHA256 || size != file.SizeBytes || size != int64(len(content)) || hashHex(content) != fileSHA {
			rows.Close()
			return fmt.Errorf("reporting: invalid retained redaction evidence bytes")
		}
		evidence[role] = content
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if len(evidenceFiles) != len(evidence) {
		return fmt.Errorf("reporting: missing retained redaction evidence bytes")
	}
	r := RenderedRelease{
		RenderBundle: RenderBundle{Manifest: manifest}, Redaction: RedactionResult{TokenManifestJSON: evidence[renderBundleRoleTokenManifest], RevealMapJSON: private},
		RedactionManifestJSON: evidence[renderBundleRoleRedactionManifest], RedactionManifestSHA256: manifest.RedactionManifestSHA256,
	}
	if privateDigest != nil {
		r.Redaction.RevealMapSHA256 = *privateDigest
	}
	if manifest.TokenManifestSHA256 != nil {
		r.Redaction.TokenManifestSHA256 = *manifest.TokenManifestSHA256
	}
	return validateRevealMap(r)
}
