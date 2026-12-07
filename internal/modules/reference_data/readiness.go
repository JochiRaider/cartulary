package reference_data

import (
	"context"
	"errors"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// CheckReadyState checks committed availability without re-verifying historical
// signatures on every readiness request. Startup validates retained bytes and
// trust. After startup the integrity scan, retention binding and each read
// that opens a retained object commit definitive loss through the integrity
// service. Administrative disablement and expired metadata do not invalidate
// historical pins. Current selections must satisfy the stronger live
// eligibility rule.
func CheckReadyState(ctx context.Context, db dbport.DB) error {
	if db == nil {
		return errors.New("reference pack: readiness persistence unavailable")
	}
	var ready bool
	err := db.QueryRow(ctx, `SELECT
 EXISTS(SELECT 1 FROM reference_pack_current_set s WHERE s.singleton AND s.pack_set_id IS NOT NULL
 AND cardinality($1::text[])=(SELECT count(*) FROM reference_pack_set_members m WHERE m.pack_set_id=s.pack_set_id
 AND m.pack_key=ANY($1::text[])))
 AND NOT EXISTS(SELECT 1 FROM reference_pack_candidates c
 JOIN reference_pack_versions v USING(pack_key,pack_version)
 LEFT JOIN reference_pack_index_generations i ON i.index_id=c.current_index_id
 WHERE (EXISTS(SELECT 1 FROM reference_pack_set_members m WHERE m.pack_key=c.pack_key AND m.pack_version=c.pack_version
 AND (EXISTS(SELECT 1 FROM reference_pack_current_set s WHERE s.pack_set_id=m.pack_set_id)
 OR EXISTS(SELECT 1 FROM reference_pack_pins p WHERE p.pack_set_id=m.pack_set_id)))
 OR EXISTS(SELECT 1 FROM reference_pack_version_pins p WHERE p.pack_key=c.pack_key AND p.pack_version=c.pack_version))
 AND (NOT `+readableCandidateSQL+` OR i.index_id IS NULL OR NOT i.complete
 OR i.manifest_sha256<>v.manifest_sha256 OR i.payload_sha256<>v.payload_sha256))
 AND NOT EXISTS(SELECT 1 FROM reference_pack_current_set s JOIN reference_pack_set_members m USING(pack_set_id)
 JOIN reference_pack_candidates c USING(pack_key,pack_version)
 WHERE c.health<>'verified_available' OR c.administratively_disabled OR c.removed)`, mandatoryRegistryKeys).Scan(&ready)
	if err != nil {
		return err
	}
	if !ready {
		return errors.New("reference pack: required content unavailable")
	}
	return nil
}
