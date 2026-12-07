package contractadmission

import (
	"context"
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/jackc/pgx/v5"
)

// ValidateLocalProvenance authenticates authority against exact retained
// manifest bytes. allowAbsent is only for portable source history, whose
// missing content cannot be treated as available destination content.
func ValidateLocalProvenance(ctx context.Context, db Reader, data []byte, set packformat.Set, allowAbsent bool) error {
	if packformat.ValidateProvenance(data, set) != nil {
		return incompatible{}
	}
	return validateMemberProvenance(ctx, storedManifests(db), data, set, allowAbsent)
}

// manifestSource returns the binding of one retained version's manifest, and
// whether the version is retained. A manifest that does not satisfy the
// current contract is an incompatible error.
type manifestSource func(ctx context.Context, key, version string) (packformat.ManifestBinding, bool, error)

// bindManifest admits one retained manifest under its stored distribution.
func bindManifest(raw []byte, distribution packformat.DistributionKind) (packformat.Manifest, error) {
	m, err := distribution.DecodeManifest(raw)
	if err != nil {
		return packformat.Manifest{}, incompatible{}
	}
	return m, nil
}

// storedManifests reads and admits one manifest for each lookup.
func storedManifests(db Reader) manifestSource {
	return func(ctx context.Context, key, version string) (packformat.ManifestBinding, bool, error) {
		var raw []byte
		var distribution packformat.DistributionKind
		err := db.QueryRow(ctx, `SELECT v.manifest_bytes,c.distribution_kind FROM public.reference_pack_versions v JOIN public.reference_pack_candidates c USING(pack_key,pack_version) WHERE v.pack_key=$1 AND v.pack_version=$2`, key, version).Scan(&raw, &distribution)
		if errors.Is(err, pgx.ErrNoRows) {
			return packformat.ManifestBinding{}, false, nil
		}
		if err != nil {
			return packformat.ManifestBinding{}, false, err
		}
		m, err := bindManifest(raw, distribution)
		if err != nil {
			return packformat.ManifestBinding{}, true, err
		}
		binding, err := packformat.BindManifest(m, raw)
		if err != nil {
			return packformat.ManifestBinding{}, true, incompatible{}
		}
		return binding, true, nil
	}
}

// validateMemberProvenance checks admitted provenance against each member's
// exact retained manifest.
func validateMemberProvenance(ctx context.Context, manifests manifestSource, data []byte, set packformat.Set, allowAbsent bool) error {
	for _, member := range set.Members {
		binding, retained, err := manifests(ctx, member.Key, member.Version)
		if err != nil {
			return err
		}
		if !retained {
			if allowAbsent {
				continue
			}
			return incompatible{}
		}
		if binding.ValidateProvenance(data, member) != nil {
			return incompatible{}
		}
	}
	return nil
}

func validateLocalSets(ctx context.Context, db Reader, manifests manifestSource) error {
	after := ""
	for {
		var id, digest string
		var raw, provenance []byte
		err := db.QueryRow(ctx, `SELECT pack_set_id,pack_set_sha256,canonical_set,canonical_provenance FROM public.reference_pack_sets WHERE pack_set_id>$1 ORDER BY pack_set_id LIMIT 1`, after).Scan(&id, &digest, &raw, &provenance)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		set, err := packformat.DecodeBoundSet(raw, id, digest)
		if err != nil {
			return incompatible{}
		}
		if packformat.ValidateProvenance(provenance, set) != nil {
			return incompatible{}
		}
		if err := validateMemberProvenance(ctx, manifests, provenance, set, false); err != nil {
			return err
		}
		after = id
	}
}
