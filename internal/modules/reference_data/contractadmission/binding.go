package contractadmission

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/JochiRaider/cartulary/referencepacks/format/canonicaljson"
)

// Binding admission exposes only the owner's immutable contract check. Calling
// owners supply their retained public binding and never inspect storage tables.
// A portable catalog can retain a compatible set whose content is unavailable.
const bindingSetQuery = `SELECT canonical_set,pack_set_sha256 FROM public.reference_pack_sets WHERE pack_set_id=$1`

// retainedSet is a set's canonical bytes and, for a local set, its stored
// digest. A set retained only by a portable catalog has no stored digest.
type retainedSet struct {
	canonical []byte
	digest    *string
}

func ValidateBinding(ctx context.Context, db Reader, binding []byte) error {
	set, provenance, err := validateBinding(binding, func(id string) (retainedSet, error) {
		var local retainedSet
		var digest string
		err := db.QueryRow(ctx, bindingSetQuery, id).Scan(&local.canonical, &digest)
		if err == nil {
			local.digest = &digest
			return local, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return retainedSet{}, err
		}
		// Inspect retained canonical bytes, never JSONB's reserialized set text.
		rows, err := db.Query(ctx, `SELECT canonical_references FROM public.reference_pack_portable_catalogs ORDER BY incident_id`)
		if err != nil {
			return retainedSet{}, err
		}
		defer rows.Close()
		var b []byte
		for rows.Next() {
			if err := rows.Scan(&b); err != nil {
				return retainedSet{}, err
			}
			refs, err := packformat.DecodeRetainedPortableReferences(b)
			if err != nil {
				return retainedSet{}, incompatible{}
			}
			for _, set := range refs.Sets {
				if set.ID == id {
					canonical, err := canonicaljson.Marshal(set)
					return retainedSet{canonical: canonical}, err
				}
			}
		}
		return retainedSet{}, rows.Err()
	})
	if err != nil {
		return err
	}
	return validateMemberProvenance(ctx, db, provenance, set, true)
}

// validateBinding decodes the binding, its retained set and its provenance
// once, and returns the bound set with its canonical provenance.
func validateBinding(b []byte, load func(string) (retainedSet, error)) (packformat.Set, []byte, error) {
	var binding struct {
		ID         string          `json:"pack_set_id"`
		SHA        string          `json:"pack_set_sha256"`
		Provenance json.RawMessage `json:"provenance"`
	}
	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&binding) != nil || binding.ID != "rpset_"+binding.SHA {
		return packformat.Set{}, nil, incompatible{}
	}
	retained, err := load(binding.ID)
	if err != nil {
		return packformat.Set{}, nil, err
	}
	if retained.digest != nil && *retained.digest != binding.SHA {
		return packformat.Set{}, nil, incompatible{}
	}
	set, err := packformat.DecodeBoundSet(retained.canonical, binding.ID, binding.SHA)
	if err != nil {
		return packformat.Set{}, nil, incompatible{}
	}
	provenance, err := canonicaljson.Canonicalize(binding.Provenance)
	if err != nil || packformat.ValidateProvenance(provenance, set) != nil {
		return packformat.Set{}, nil, incompatible{}
	}
	return set, provenance, nil
}
