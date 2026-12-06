package reference_data

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
)

// mandatoryRegistryKeys are the Base registries every current set holds, in
// publication order. They are the required profiles of the compiled catalog,
// which must be exactly its type registries.
var mandatoryRegistryKeys = checkedRegistryKeys(packformat.RequiredKeys(), packformat.Profiles())

// checkedRegistryKeys binds the two registry rules at initialization: a
// profile is required exactly when it is a type registry, so required-key
// users and IsTypeRegistry users cannot disagree.
func checkedRegistryKeys(required []string, profiles []packformat.Profile) []string {
	for _, p := range profiles {
		if slices.Contains(required, p.Key) != packformat.IsTypeRegistry(p.Key) {
			panic("reference pack: required profiles and type registries differ: " + p.Key)
		}
	}
	return required
}

// RegistryAssignments participates in a source owner's existing transaction.
// Acquire before locking source records. A multi-owner mutation acquires all
// mandatory registry guards together, in publication order, so participants
// cannot invert the order by assigning different kinds of record in turn.
// The returned consumer uses that transaction; do not substitute a standalone
// NewConsumer while these guards are held. Callers own normal commit/rollback,
// but definitive content loss may already have rolled back the whole transaction.
type RegistryAssignments interface {
	BeginTx(context.Context, pgx.Tx) (RegistryAssignment, error)
}

// RegistryAssignment exposes the same exact-set consumer operations over the
// guarded transaction. RecordUsage is required after adding or changing a type
// assignment; unchanged identities and unrelated edits do not advance usage.
// Neither the session nor its consumer may escape the calling transaction.
// Definitive authoritative content loss rolls back the source transaction
// before attempting independent integrity publication, and returns
// pack_unavailable. Treat this as failure of the whole source operation; never
// continue or commit it. Operational storage failures do not publish invalidity.
// A failed read does not prove that an integrity consequence committed. Neither
// the assignment nor embedded Consumer may be used after commit or rollback.
type RegistryAssignment interface {
	Consumer
	RecordUsage(context.Context, string) error
}

type registryAssignments struct {
	storage   ArtifactStorage
	codec     *pagination.Codec
	now       func() time.Time
	integrity *integrityService
}

type registryAssignment struct {
	Consumer
	tx       pgx.Tx
	recorded map[string]bool
}

func (c *integrityService) registryAssignments(codec *pagination.Codec) (RegistryAssignments, error) {
	if codec == nil {
		return nil, errors.New("reference pack: incomplete registry assignment dependencies")
	}
	return &registryAssignments{storage: c.storage, codec: codec, now: c.now, integrity: c}, nil
}

func (r *registryAssignments) BeginTx(ctx context.Context, tx pgx.Tx) (RegistryAssignment, error) {
	if tx == nil {
		return nil, consumerError("pack_unavailable")
	}
	for _, key := range mandatoryRegistryKeys {
		if _, err := lockKeyRevisionTx(ctx, tx, key); err != nil {
			return nil, err
		}
	}
	var setID *string
	if err := tx.QueryRow(ctx, `SELECT pack_set_id FROM reference_pack_current_set WHERE singleton FOR UPDATE`).Scan(&setID); err != nil {
		return nil, err
	}
	if setID == nil {
		return nil, consumerError("pack_unavailable")
	}
	for _, key := range mandatoryRegistryKeys {
		var revision int64
		if err := tx.QueryRow(ctx, `SELECT revision FROM reference_pack_registry_usage WHERE pack_key=$1 FOR UPDATE`, key).Scan(&revision); err != nil {
			return nil, err
		}
	}
	return &registryAssignment{
		Consumer: observeConsumer(newPackConsumer(&canonicalRepository{pool: tx, storage: r.storage, invalidate: r.integrity.invalidateAfterRollback(tx)}, r.codec, r.now), r.integrity.observer),
		tx:       tx, recorded: map[string]bool{},
	}, nil
}

func (r *registryAssignment) RecordUsage(ctx context.Context, key string) error {
	if !slices.Contains(mandatoryRegistryKeys, key) {
		return consumerError("invalid_pack_request")
	}
	if r.recorded[key] {
		return nil
	}
	result, err := r.tx.Exec(ctx, `UPDATE reference_pack_registry_usage SET revision=revision+1 WHERE pack_key=$1`, key)
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return consumerError("pack_unavailable")
	}
	r.recorded[key] = true
	return nil
}
