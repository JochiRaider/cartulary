package reporting

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/artifactport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (source PortableReferenceSource) ExportArtifactsTx(ctx context.Context, tx pgx.Tx, incident uuid.UUID, references []byte, write artifactport.WriteFile) error {
	if tx == nil || incident == uuid.Nil || write == nil {
		return artifactport.ErrInvalid
	}
	refs, err := reference_data.DecodeIncidentBundleReferences(references)
	if err != nil {
		return artifactport.ErrInvalid
	}
	catalog := emptyPortableCatalog(incident)
	retained, err := loadImportedArtifactMembers(ctx, tx, incident)
	if err != nil {
		return err
	}
	if len(retained.members) > 0 {
		// Validation does not adopt source attestations as destination trust.
		if _, err := source.PrepareArtifactImport(ctx, artifactport.ImportRequest{IncidentID: incident, OperationID: incident, References: references, Bundle: retained}); err != nil {
			return err
		}
		catalogBytes, readErr := incidentportability.ReadControl(ctx, retained, portableArtifactCatalogPath, portableCatalogBytes)
		if readErr != nil {
			return readErr
		}
		catalog, err = decodePortableCatalog(catalogBytes, incident)
		if err != nil {
			return err
		}
		for _, member := range retained.Members() {
			if member.Path == portableArtifactCatalogPath {
				continue
			}
			reader, err := incidentportability.OpenVerifiedMember(ctx, retained, member)
			if err != nil {
				return err
			}
			writeErr := write(ctx, member.Path, member.ByteSize, reader)
			closeErr := reader.Close()
			if writeErr != nil {
				return writeErr
			}
			if closeErr != nil {
				return closeErr
			}
		}
	}
	snapshots := map[string]reference_data.SetBinding{}
	for _, s := range catalog.Snapshots {
		raw, err := incidentportability.ReadControl(ctx, retained, s.CapturePath, incidentportability.MaxControlMemberBytes)
		if err != nil {
			return err
		}
		model, _, err := decodePortableObject[snapshotCapture](raw, s.CaptureSHA256)
		if err != nil {
			return err
		}
		snapshots[s.SnapshotID] = model.ReferencePacks
	}
	rows, err := tx.Query(ctx, `SELECT s.snapshot_id,s.source_capture_sha256,p.request_json->'source_capture' FROM reporting_snapshots s JOIN reporting_job_payloads p ON p.job_id=s.create_job_id WHERE s.incident_id=$1 ORDER BY s.snapshot_id`, incident)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id uuid.UUID
		var digest string
		var raw []byte
		if err := rows.Scan(&id, &digest, &raw); err != nil {
			rows.Close()
			return err
		}
		model, data, err := decodePortableObject[snapshotCapture](raw, digest)
		if err != nil || validateSnapshotCapture(model) != nil || model.DerivationVersion != DerivationVersion || model.SnapshotID != id.String() || model.IncidentID != incident.String() {
			rows.Close()
			return artifactport.ErrInvalid
		}
		if _, duplicate := snapshots[id.String()]; duplicate || len(catalog.Snapshots) >= portableSnapshotLimit {
			rows.Close()
			return artifactport.ErrInvalid
		}
		if err := reference_data.ValidatePortableBinding(refs, model.ReferencePacks); err != nil {
			rows.Close()
			return artifactport.ErrInvalid
		}
		name := portableCapturePath(id.String())
		if err := write(ctx, name, int64(len(data)), bytes.NewReader(data)); err != nil {
			rows.Close()
			return err
		}
		snapshots[id.String()] = model.ReferencePacks
		catalog.Snapshots = append(catalog.Snapshots, portableSnapshot{SnapshotID: id.String(), CapturePath: name, CaptureSHA256: digest})
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	// Retain only release identities while the cursor is open. Each manifest and
	// its validation inputs are released before opening the next release.
	ids := []uuid.UUID{}
	rows, err = tx.Query(ctx, `SELECT release_id FROM reporting_releases WHERE incident_id=$1 ORDER BY release_id`, incident)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		if len(catalog.Releases)+len(ids) >= portableReleaseLimit {
			rows.Close()
			return artifactport.ErrInvalid
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, r := range catalog.Releases {
		seen[r.ReleaseID] = true
	}
	for _, id := range ids {
		var snapshot, job uuid.UUID
		var digest string
		var raw []byte
		if err := tx.QueryRow(ctx, `SELECT r.snapshot_id,r.create_job_id,b.bundle_manifest_sha256,b.bundle_manifest_json FROM reporting_releases r JOIN reporting_render_bundles b USING(release_id) WHERE r.incident_id=$1 AND r.release_id=$2`, incident, id).Scan(&snapshot, &job, &digest, &raw); err != nil {
			return err
		}
		if len(raw) > int(incidentportability.MaxControlMemberBytes) || seen[id.String()] {
			return artifactport.ErrInvalid
		}
		if _, superseded, err := readSupersededReleaseJobTx(ctx, tx, job); err != nil {
			return err
		} else if superseded {
			descriptor, err := exportSupersededReleaseTx(ctx, tx, id, snapshot, digest, raw, write)
			if err != nil {
				return err
			}
			seen[id.String()] = true
			catalog.Releases = append(catalog.Releases, descriptor)
			continue
		}
		manifest, data, err := decodePortableObject[RenderBundleManifest](raw, digest)
		if err != nil || validateBundleIdentity(manifest) != nil || manifest.ReleaseID != id.String() || manifest.SnapshotID != snapshot.String() || manifest.SchemaID != RenderBundleManifestSchemaID || manifest.ManifestVersion != RenderBundleManifestVersion || len(manifest.Files) == 0 || len(manifest.Files) > 10000 || seen[id.String()] {
			return artifactport.ErrInvalid
		}
		binding, exists := snapshots[snapshot.String()]
		expected, _ := canonicaljson.Marshal(binding)
		actual, _ := canonicaljson.Marshal(manifest.ReferencePacks)
		if !exists || !bytes.Equal(expected, actual) {
			return artifactport.ErrInvalid
		}
		descriptor := portableRelease{ReleaseID: id.String(), SnapshotID: snapshot.String(), ManifestPath: portableManifestPath(id.String()), ManifestSHA256: digest}
		seen[id.String()] = true
		previous := ""
		primary := false
		publicArtifacts := []RenderBundleFile{}
		for _, f := range manifest.Files {
			if !portableMemberPath(f.Path) || f.Path <= previous || f.SizeBytes < 0 || !portableDigestPattern.MatchString(f.SHA256) || !shareableBundleMember(f) {
				return artifactport.ErrInvalid
			}
			previous = f.Path
			var digest, role, media string
			var size int64
			err := tx.QueryRow(ctx, `SELECT file_sha256,size_bytes,role,media_type FROM reporting_render_bundle_files WHERE release_id=$1 AND bundle_path=$2`, descriptor.ReleaseID, f.Path).Scan(&digest, &size, &role, &media)
			if err != nil {
				return err
			}
			if digest != f.SHA256 || size != f.SizeBytes || role != f.Role || media != f.MediaType {
				return artifactport.ErrInvalid
			}
			reader := openReleaseFile(ctx, tx, id, f)
			h := sha256.New()
			var evidence bytes.Buffer
			stream := io.TeeReader(io.LimitReader(reader, size+1), h)
			capture := f.Role == renderBundleRoleRedactionManifest || f.Role == renderBundleRoleRedactionProfileView || f.Role == renderBundleRoleTokenManifest || f.Role == renderBundleRoleLocalAsset
			if f.Role == renderBundleRoleLocalAsset && size > 50<<20 {
				_ = reader.Close()
				return artifactport.ErrInvalid
			}
			if capture {
				stream = io.TeeReader(stream, &evidence)
			}
			err = write(ctx, portableReleasePath(descriptor.ReleaseID, f.Path), size, stream)
			closeErr := reader.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
			if hex.EncodeToString(h.Sum(nil)) != digest {
				return artifactport.ErrInvalid
			}
			if capture {
				publicArtifacts = append(publicArtifacts, RenderBundleFile{RenderBundleManifestFile: f, Bytes: evidence.Bytes()})
			}
			if f.Path == manifest.PrimaryPath && f.MediaType == manifest.PrimaryMediaType {
				primary = true
			}
		}
		if !primary || validatePublicRedactionArtifacts(manifest, publicArtifacts) != nil || validateBundleFilesSelfContained(publicArtifacts) != nil {
			return artifactport.ErrInvalid
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM reporting_render_bundle_files WHERE release_id=$1`, descriptor.ReleaseID).Scan(&count); err != nil {
			return err
		}
		if count != len(manifest.Files) {
			return artifactport.ErrInvalid
		}
		if err := write(ctx, descriptor.ManifestPath, int64(len(data)), bytes.NewReader(data)); err != nil {
			return err
		}
		catalog.Releases = append(catalog.Releases, descriptor)
	}
	slices.SortFunc(catalog.Snapshots, func(a, b portableSnapshot) int { return strings.Compare(a.SnapshotID, b.SnapshotID) })
	slices.SortFunc(catalog.Releases, func(a, b portableRelease) int { return strings.Compare(a.ReleaseID, b.ReleaseID) })
	data, err := canonicaljson.Marshal(catalog)
	if err != nil {
		return err
	}
	if _, err := decodePortableCatalog(data, incident); err != nil {
		return err
	}
	return write(ctx, portableArtifactCatalogPath, int64(len(data)), bytes.NewReader(data))
}

// exportSupersededReleaseTx exports a release recorded before the
// REQ-RPT-039b step with the bytes it recorded, checked only against the
// digests it recorded: the manifest under its recorded schema domain, and
// each stored file's size and SHA-256. The stored file records, not the
// superseded manifest, name the files.
func exportSupersededReleaseTx(ctx context.Context, tx pgx.Tx, id, snapshot uuid.UUID, digest string, raw []byte, write artifactport.WriteFile) (portableRelease, error) {
	data, err := canonicalReportingBytes(raw)
	if err != nil || reportingObjectDigest(supersededBundleManifestDomain, data) != digest {
		return portableRelease{}, artifactport.ErrInvalid
	}
	var primaryPath, primaryMedia string
	if err := tx.QueryRow(ctx, `SELECT primary_bundle_path,primary_media_type FROM reporting_render_bundles WHERE release_id=$1`, id).Scan(&primaryPath, &primaryMedia); err != nil {
		return portableRelease{}, err
	}
	files, err := supersededReleaseFilesTx(ctx, tx, id)
	if err != nil {
		return portableRelease{}, err
	}
	if len(files) == 0 || len(files) > 10000 {
		return portableRelease{}, artifactport.ErrInvalid
	}
	descriptor := portableRelease{ReleaseID: id.String(), SnapshotID: snapshot.String(), ManifestPath: portableManifestPath(id.String()), ManifestSHA256: digest}
	primary := false
	for _, f := range files {
		if !portableMemberPath(f.Path) || f.SizeBytes < 0 || !portableDigestPattern.MatchString(f.SHA256) {
			return portableRelease{}, artifactport.ErrInvalid
		}
		reader := openReleaseFile(ctx, tx, id, f)
		h := sha256.New()
		err := write(ctx, portableReleasePath(descriptor.ReleaseID, f.Path), f.SizeBytes, io.TeeReader(io.LimitReader(reader, f.SizeBytes+1), h))
		closeErr := reader.Close()
		if err != nil {
			return portableRelease{}, err
		}
		if closeErr != nil {
			return portableRelease{}, closeErr
		}
		if hex.EncodeToString(h.Sum(nil)) != f.SHA256 {
			return portableRelease{}, artifactport.ErrInvalid
		}
		if f.Path == primaryPath && f.MediaType == primaryMedia {
			primary = true
		}
	}
	if !primary {
		return portableRelease{}, artifactport.ErrInvalid
	}
	if err := write(ctx, descriptor.ManifestPath, int64(len(data)), bytes.NewReader(data)); err != nil {
		return portableRelease{}, err
	}
	return descriptor, nil
}
