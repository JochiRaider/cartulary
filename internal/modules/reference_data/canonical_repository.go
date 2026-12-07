package reference_data

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/contractadmission"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
)

// canonicalRepository is private owner persistence behind consumer and
// application operations. Other source owners receive Consumer or pin ports.
type canonicalRepository struct {
	pool       retainedContentQuery
	storage    ArtifactStorage
	invalidate func(context.Context, string, string) error
}

// A repository is built by one of the three constructors below and nowhere
// else, so each site names what a read does when it finds retained bytes
// definitively lost.

// repository reads through the pool. Loss is published before the read fails.
func (c *integrityService) repository() *canonicalRepository {
	return &canonicalRepository{pool: c.pool, storage: c.storage, invalidate: c.InvalidateUnavailablePack}
}

// sourceRepository reads inside a source owner's transaction. Loss rolls that
// transaction back and is then published: the integrity mutation cannot take
// its guards while the source transaction holds them, and the source
// operation cannot commit after its read failed.
func (c *integrityService) sourceRepository(tx pgx.Tx) *canonicalRepository {
	return &canonicalRepository{pool: tx, storage: c.storage, invalidate: c.invalidateAfterRollback(tx)}
}

// observingRepository reads without publishing. It serves a caller's
// consistent read, which a read must not roll back, and startup
// reconciliation. Loss fails the read; the integrity scan, or the next
// publishing read, records it.
func observingRepository(db retainedContentQuery, storage ArtifactStorage) *canonicalRepository {
	return &canonicalRepository{pool: db, storage: storage}
}

// consumer returns the consumer with independent owner integrity publication
// enabled, including when operator administration is disabled. Every read
// passes the availability gate, and entries are answered from the index: that
// path opens no retained object and detects no loss. A read of a dataset
// descriptor, by GetPackDescriptor or by a lookup in a dataset pack, verifies
// the object it opens. Definitive loss found there may change health/selection
// and append audit attestations before the read returns pack_unavailable.
// Operational read failures do not publish invalidation. The integrity service
// rechecks content and guards publication against concurrent replacement; a
// failed read does not guarantee that an integrity transaction committed.
//
// Callers must not hold source/publication guards while using this consumer.
// Use Runtime.RegistryAssignments for source transactions so definitive loss releases
// the entire transaction before independent integrity publication acquires guards.
func (c *integrityService) consumer(codec *pagination.Codec) (Consumer, error) {
	if codec == nil {
		return nil, errors.New("reference pack: incomplete consumer dependencies")
	}
	return observeConsumer(newPackConsumer(c.repository(), codec, c.now), c.observer), nil
}

// versionObjectID derives the owner identifier under which the objects of a
// version are referenced. The identifier is persisted (D-7), so the
// derivation never changes.
func versionObjectID(key, version string) string {
	return "rpver_" + packformat.Digest([]byte(key+"\x00"+version))
}

// versionObjectIDSQL is the same derivation over a reference_pack_candidates
// row aliased c, for a statement that selects the object references of many
// versions at once. The availability truth table compares the two forms.
const versionObjectIDSQL = `'rpver_'||encode(sha256(convert_to(c.pack_key,'UTF8')||decode('00','hex')||convert_to(c.pack_version,'UTF8')),'hex')`

func (r *canonicalRepository) CurrentSet(ctx context.Context) (PackSet, error) {
	var data []byte
	var id, digest string
	err := r.pool.QueryRow(ctx, `SELECT s.canonical_set,s.pack_set_id,s.pack_set_sha256 FROM reference_pack_current_set c JOIN reference_pack_sets s USING(pack_set_id) WHERE c.singleton`).Scan(&data, &id, &digest)
	if errors.Is(err, pgx.ErrNoRows) {
		return PackSet{}, consumerError("pack_unavailable")
	}
	if err != nil {
		return PackSet{}, err
	}
	return decodeRetainedSet(data, id, digest)
}
func (r *canonicalRepository) RetainedSet(ctx context.Context, id string) (PackSet, error) {
	set, _, err := r.readSet(ctx, id)
	return set, err
}

// readSet reads one retained set and the provenance document recorded with
// it. The one statement serves every reader of a retained set.
func (r *canonicalRepository) readSet(ctx context.Context, id string) (set PackSet, provenance []byte, err error) {
	var data []byte
	var digest string
	err = r.pool.QueryRow(ctx, `SELECT canonical_set,canonical_provenance,pack_set_sha256 FROM reference_pack_sets WHERE pack_set_id=$1`, id).Scan(&data, &provenance, &digest)
	if errors.Is(err, pgx.ErrNoRows) {
		return PackSet{}, nil, consumerError("pack_set_not_found")
	}
	if err != nil {
		return PackSet{}, nil, err
	}
	set, err = decodeRetainedSet(data, id, digest)
	return set, provenance, err
}
func decodeRetainedSet(data []byte, id, digest string) (PackSet, error) {
	set, err := packformat.DecodeBoundSet(data, id, digest)
	if err != nil {
		return PackSet{}, consumerError("pack_unavailable")
	}
	return packSetFromFormat(set), nil
}

// anchors decodes the provenance document of a set and authenticates it
// against the retained manifests of the members. anchors[i] is the anchor of
// set.Members[i]: admission of the document requires that correspondence, so
// one call serves every member, and no caller searches the result.
func (r *canonicalRepository) anchors(ctx context.Context, set PackSet, provenance []byte) ([]PackProvenance, error) {
	anchors, err := decodeRetainedProvenance(provenance, set)
	if err != nil {
		return nil, err
	}
	if err := contractadmission.ValidateLocalProvenance(ctx, r.pool, provenance, set.format(), false); err != nil {
		if contractadmission.IsIncompatible(err) {
			return nil, consumerError("pack_unavailable")
		}
		return nil, err
	}
	return anchors, nil
}

// Member resolves one member of a retained set for a consumer read: the
// member, its anchor, and the availability gate. It reads and decodes the set
// once. A key that the set does not hold is unavailable.
func (r *canonicalRepository) Member(ctx context.Context, setID, key string) (PackSetMember, PackProvenance, error) {
	set, provenance, err := r.readSet(ctx, setID)
	if err != nil {
		return PackSetMember{}, PackProvenance{}, err
	}
	index := slices.IndexFunc(set.Members, func(m PackSetMember) bool { return m.Key == key })
	if index < 0 {
		return PackSetMember{}, PackProvenance{}, consumerError("pack_unavailable")
	}
	anchors, err := r.anchors(ctx, set, provenance)
	if err != nil {
		return PackSetMember{}, PackProvenance{}, err
	}
	if err := r.requireAvailable(ctx, setID, anchors[index]); err != nil {
		return PackSetMember{}, PackProvenance{}, err
	}
	return set.Members[index], anchors[index], nil
}

// requireAvailable is the availability gate of consumer reads: the recorded
// version condition and a complete index for the exact content. It opens no
// retained object. An operation that needs retained bytes verifies the bytes
// it opens, and the integrity scan checks the versions no byte read touches.
func (r *canonicalRepository) requireAvailable(ctx context.Context, setID string, p PackProvenance) error {
	var health string
	var failure *string
	var removed, pinned, indexed bool
	err := r.pool.QueryRow(ctx, `SELECT c.health,c.last_failure_code,c.removed,EXISTS(SELECT 1 FROM reference_pack_pins WHERE pack_set_id=$1),
 EXISTS(SELECT 1 FROM reference_pack_index_generations i WHERE i.index_id=c.current_index_id AND i.complete AND i.manifest_sha256=v.manifest_sha256 AND i.payload_sha256=v.payload_sha256)
 FROM reference_pack_candidates c JOIN reference_pack_versions v USING(pack_key,pack_version)
 WHERE c.pack_key=$2 AND c.pack_version=$3 AND v.manifest_sha256=$4 AND v.payload_sha256=$5`, setID, p.PackKey, p.PackVersion, p.ManifestSHA256, p.PayloadSHA256).Scan(&health, &failure, &removed, &pinned, &indexed)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return consumerError("pack_unavailable")
		}
		return err
	}
	if !indexed || !versionReadable(health, failure, removed, pinned) {
		return consumerError("pack_unavailable")
	}
	return nil
}

// requireRetained is requireAvailable plus the complete retained-member check.
// Retention binding and startup reconciliation use it: they vouch for every
// byte of the version, not for one read.
func (r *canonicalRepository) requireRetained(ctx context.Context, setID string, p PackProvenance) error {
	if err := r.requireAvailable(ctx, setID, p); err != nil {
		return err
	}
	if err := checkRetainedVersion(ctx, r.pool, r.storage, p.PackKey, p.PackVersion); err != nil {
		var rejected *ContentRejection
		if errors.As(err, &rejected) && r.invalidate != nil {
			if err := r.invalidate(ctx, p.PackKey, p.PackVersion); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				// Definitive loss remains unavailable even when its independent
				// consequence transaction cannot publish (for example, Base loss
				// has no healthy fallback). Preserve the internal cause as well.
				return errors.Join(consumerError("pack_unavailable"), err)
			}
		}
		return consumerError("pack_unavailable")
	}

	return nil
}
func (r *canonicalRepository) Entry(ctx context.Context, member PackSetMember, id string) (json.RawMessage, error) {
	var data []byte
	err := r.pool.QueryRow(ctx, `SELECT i.canonical_item FROM reference_pack_candidates c JOIN reference_pack_indexes i ON i.index_id=c.current_index_id WHERE c.pack_key=$1 AND c.pack_version=$2 AND i.entry_id=$3 AND i.entry_kind IN ('entry','object')`, member.Key, member.Version, id).Scan(&data)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, consumerError("entry_not_found")
	}
	return json.RawMessage(data), err
}

type lookupPosition struct {
	Order []byte `json:"order"`
	ID    string `json:"id"`
}

func encodeLookupPosition(order []byte, id string) string {
	data, _ := json.Marshal(lookupPosition{order, id})
	return base64.RawURLEncoding.EncodeToString(data)
}
func decodeLookupPosition(raw string) (lookupPosition, error) {
	if raw == "" {
		return lookupPosition{}, nil
	}
	data, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return lookupPosition{}, consumerError("cursor_invalid")
	}
	var p lookupPosition
	if json.Unmarshal(data, &p) != nil || p.ID == "" || len(p.ID) > 512 || len(p.Order) > 65536 {
		return lookupPosition{}, consumerError("cursor_invalid")
	}
	return p, nil
}
func (r *canonicalRepository) Lookup(ctx context.Context, member PackSetMember, q packformat.LookupInput, after string, limit int) ([]indexedItem, error) {
	p, err := decodeLookupPosition(after)
	if err != nil {
		return nil, err
	}
	var rows pgx.Rows
	if q.NetworkAddress == nil {
		digest := sha256.Sum256([]byte(q.Value))
		rows, err = r.pool.Query(ctx, `SELECT i.canonical_item,k.sort_key,k.entry_id FROM reference_pack_candidates c JOIN reference_pack_lookup_keys k ON k.index_id=c.current_index_id JOIN reference_pack_indexes i USING(index_id,entry_kind,entry_id)
 WHERE c.pack_key=$1 AND c.pack_version=$2 AND k.lookup_kind=$3 AND k.lookup_sha256=$4 AND k.lookup_value=$5 AND ($6='' OR (k.sort_key,k.entry_id COLLATE "C")>($7,$6 COLLATE "C"))
 ORDER BY k.sort_key,k.entry_id COLLATE "C" LIMIT $8`, member.Key, member.Version, q.Kind, digest[:], []byte(q.Value), p.ID, p.Order, limit)
	} else {
		// Network membership is evaluated against the validated canonical CIDR
		// identifier. Ordering remains the profile's address/prefix index order.
		rows, err = r.pool.Query(ctx, `SELECT i.canonical_item,k.sort_key,k.entry_id FROM reference_pack_candidates c JOIN reference_pack_lookup_keys k ON k.index_id=c.current_index_id JOIN reference_pack_indexes i USING(index_id,entry_kind,entry_id)
 WHERE c.pack_key=$1 AND c.pack_version=$2 AND k.lookup_kind='network' AND $3::inet <<= k.entry_id::cidr AND ($4='' OR (k.sort_key,k.entry_id COLLATE "C")>($5,$4 COLLATE "C"))
 ORDER BY k.sort_key,k.entry_id COLLATE "C" LIMIT $6`, member.Key, member.Version, q.NetworkAddress.String(), p.ID, p.Order, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []indexedItem{}
	for rows.Next() {
		var data, order []byte
		var id string
		if err := rows.Scan(&data, &order, &id); err != nil {
			return nil, err
		}
		items = append(items, indexedItem{Item: data, Position: encodeLookupPosition(order, id)})
	}
	return items, rows.Err()
}

// pinCurrentTx is called inside the consuming owner's admission transaction.
// It captures one current set and never silently rebases after locking.
func pinCurrentTx(ctx context.Context, tx pgx.Tx, ownerKind, ownerID string, operationID uuid.UUID) (PackSet, error) {
	var before, digest string
	var data []byte
	if err := tx.QueryRow(ctx, `SELECT s.pack_set_id,s.canonical_set,s.pack_set_sha256 FROM reference_pack_current_set c JOIN reference_pack_sets s USING(pack_set_id) WHERE singleton`).Scan(&before, &data, &digest); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PackSet{}, consumerError("pack_unavailable")
		}
		return PackSet{}, err
	}
	set, err := decodeRetainedSet(data, before, digest)
	if err != nil {
		return PackSet{}, err
	}
	for _, member := range set.Members {
		if err := lockKeyStateTx(ctx, tx, member.Key); err != nil {
			return PackSet{}, err
		}
	}
	var current *string
	if err := tx.QueryRow(ctx, `SELECT pack_set_id FROM reference_pack_current_set WHERE singleton FOR UPDATE`).Scan(&current); err != nil {
		return PackSet{}, err
	}
	if current == nil || before != *current {
		return PackSet{}, &OperationRejection{Reason: ReasonStaleAdmissionState}
	}
	err = insertPinTx(ctx, tx, set.ID, ownerKind, ownerID, operationID)
	return set, err
}

func insertPinTx(ctx context.Context, tx pgx.Tx, setID, ownerKind, ownerID string, operationID uuid.UUID) error {
	if ownerKind == "" || ownerID == "" || strings.ContainsRune(ownerKind, 0) || strings.ContainsRune(ownerID, 0) || operationID == uuid.Nil {
		return errors.New("reference pack: invalid pin owner")
	}
	_, err := tx.Exec(ctx, `INSERT INTO reference_pack_pins(owner_kind,owner_id,pack_set_id,operation_id) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, ownerKind, ownerID, setID, operationID)
	return err
}
