package reference_data

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packstate"
)

// Per-key candidate state. Every pack key has one reference_pack_key_state
// row whose lock serializes candidate changes for that key and whose revision
// advances with each committed change, so admitted operations can detect
// concurrent change.

// lockKeyStateTx locks the key's state row when it exists.
func lockKeyStateTx(ctx context.Context, tx pgx.Tx, key string) error {
	_, err := tx.Exec(ctx, `SELECT 1 FROM reference_pack_key_state WHERE pack_key=$1 FOR UPDATE`, key)
	return err
}

// lockKeyRevisionTx locks the key's state row and returns its revision. A
// missing row is pgx.ErrNoRows.
func lockKeyRevisionTx(ctx context.Context, tx pgx.Tx, key string) (int64, error) {
	var revision int64
	err := tx.QueryRow(ctx, `SELECT revision FROM reference_pack_key_state WHERE pack_key=$1 FOR UPDATE`, key).Scan(&revision)
	return revision, err
}

// bumpKeyRevisionTx records a committed candidate change for the key.
func bumpKeyRevisionTx(ctx context.Context, tx pgx.Tx, key string) error {
	_, err := tx.Exec(ctx, `UPDATE reference_pack_key_state SET revision=revision+1 WHERE pack_key=$1`, key)
	return err
}

// loadStateVersionTx reads one candidate as effective-set state.
func loadStateVersionTx(ctx context.Context, tx pgx.Tx, key, version string) (packstate.Version, error) {
	var state packstate.Version
	var manifest, encoded []byte
	var distribution packformat.DistributionKind
	var envelopeID, missingReason *string
	err := tx.QueryRow(ctx, `SELECT c.health,c.administratively_disabled,c.removed,c.missing_reason,c.distribution_kind,c.current_envelope_id,v.manifest_bytes,v.manifest_sha256,v.payload_sha256,e.canonical_envelope FROM reference_pack_candidates c JOIN reference_pack_versions v USING(pack_key,pack_version) LEFT JOIN reference_pack_envelopes e ON e.envelope_id=c.current_envelope_id WHERE c.pack_key=$1 AND c.pack_version=$2`, key, version).Scan(&state.Health, &state.Disabled, &state.Removed, &missingReason, &distribution, &envelopeID, &manifest, &state.Member.ManifestSHA256, &state.Member.PayloadSHA256, &encoded)
	if err != nil {
		return state, err
	}
	state.Builtin = distribution == packformat.PackagedBuiltin
	state.MissingReason = missingReason
	state.Manifest, err = distribution.DecodeManifest(manifest)
	if err != nil {
		return state, err
	}
	m := state.Manifest
	state.Member.Key = m.Key
	state.Member.Version = m.Version
	state.Member.Contract = m.Contract
	state.Member.ProfileID = m.ProfileID
	state.Member.ProfileVersion = m.ProfileVersion
	if envelopeID != nil {
		envelope, err := decodeSuccessfulEnvelope(encoded)
		if err != nil {
			return state, err
		}
		state.Envelope = &packstate.Envelope{ID: *envelopeID, VerifiedAt: envelope.VerifiedAt, ValidUntil: envelope.TrustValidUntil}
		if envelope.ContainerSHA256 != nil {
			state.Envelope.ContainerSHA256 = *envelope.ContainerSHA256
		}
	}
	return state, nil
}
