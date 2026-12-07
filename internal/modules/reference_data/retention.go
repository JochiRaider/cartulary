package reference_data

import (
	"bytes"
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// SetBinding is retained with a consumer artifact. Provenance is the immutable
// first-success anchor of the set, never the current administrative envelope.
type SetBinding struct {
	SetID      string           `json:"pack_set_id"`
	SHA256     string           `json:"pack_set_sha256"`
	Provenance []PackProvenance `json:"provenance"`
}

// Retention participates in the caller's admission transaction. Owners never
// inspect Reference Data tables, storage references or index generations.
type Retention interface {
	RetainedBindingValidator
	CaptureCurrentTx(context.Context, pgx.Tx, string, string, uuid.UUID) (SetBinding, error)
	CaptureRetainedTx(context.Context, pgx.Tx, string, string, string, uuid.UUID) (SetBinding, error)
	ExportReferencesTx(context.Context, pgx.Tx, []string) ([]byte, error)
	ValidateBinding(context.Context, SetBinding) error
}

// RetainedBindingValidator checks historical identity inside the consumer's
// consistent read. It does not create pins, select the current set, mutate
// availability or apply today's freshness policy to historical attestations.
type RetainedBindingValidator interface {
	ValidateBindingTx(context.Context, pgx.Tx, SetBinding) error
}

type retention struct {
	repository *canonicalRepository
	integrity  *integrityService
}

func (c *integrityService) retention() Retention {
	return &retention{repository: c.repository(), integrity: c}
}
func (r *retention) CaptureCurrentTx(ctx context.Context, tx pgx.Tx, ownerKind, ownerID string, operationID uuid.UUID) (SetBinding, error) {
	set, err := pinCurrentTx(ctx, tx, ownerKind, ownerID, operationID)
	if err != nil {
		return SetBinding{}, err
	}
	return r.bindingTx(ctx, tx, set.ID)
}

// CaptureRetainedTx pins an exact historical set. It does not resolve the
// current set or change deployment-wide activation. Removal and pin creation
// serialize on the same ordered pack-key guards.
func (r *retention) CaptureRetainedTx(ctx context.Context, tx pgx.Tx, setID, ownerKind, ownerID string, operationID uuid.UUID) (SetBinding, error) {
	if tx == nil || !setIDPattern.MatchString(setID) {
		return SetBinding{}, consumerError("invalid_pack_request")
	}
	set, err := observingRepository(tx, r.integrity.storage).RetainedSet(ctx, setID)
	if err != nil {
		return SetBinding{}, err
	}
	for _, member := range set.Members {
		if _, err := lockKeyRevisionTx(ctx, tx, member.Key); err != nil {
			return SetBinding{}, err
		}
	}
	// Check availability before adding the new pin, so that the new pin cannot
	// itself authorize a previously unpinned invalid version.
	binding, err := r.bindingTx(ctx, tx, set.ID)
	if err != nil {
		return SetBinding{}, err
	}
	if err := insertPinTx(ctx, tx, set.ID, ownerKind, ownerID, operationID); err != nil {
		return SetBinding{}, err
	}
	return binding, nil
}

// bindingTx returns the binding of a retained set after the full retained
// check of every member. Loss rolls the caller's transaction back and is then
// published.
func (r *retention) bindingTx(ctx context.Context, tx pgx.Tx, setID string) (SetBinding, error) {
	repository := r.integrity.sourceRepository(tx)
	set, provenance, err := repository.readSet(ctx, setID)
	if err != nil {
		return SetBinding{}, err
	}
	anchors, err := repository.anchors(ctx, set, provenance)
	if err != nil {
		return SetBinding{}, err
	}
	for _, anchor := range anchors {
		if err := repository.requireRetained(ctx, set.ID, anchor); err != nil {
			return SetBinding{}, err
		}
	}
	return SetBinding{SetID: set.ID, SHA256: set.SHA256, Provenance: anchors}, nil
}
func (r *retention) ValidateBinding(ctx context.Context, binding SetBinding) error {
	return validateBinding(ctx, r.repository, binding)
}

// validateBinding checks a binding against the retained set and the full
// retained content of every member, through the repository whose loss policy
// the caller chose.
func validateBinding(ctx context.Context, repository *canonicalRepository, binding SetBinding) error {
	invalid := consumerError("pack_unavailable")
	if !setIDPattern.MatchString(binding.SetID) || binding.Provenance == nil {
		return invalid
	}
	set, provenance, err := repository.readSet(ctx, binding.SetID)
	if err != nil {
		return err
	}
	if set.SHA256 != binding.SHA256 || len(set.Members) != len(binding.Provenance) {
		return invalid
	}
	anchors, err := repository.anchors(ctx, set, provenance)
	if err != nil {
		return err
	}
	for i, anchor := range anchors {
		if err := repository.requireRetained(ctx, set.ID, anchor); err != nil {
			return err
		}
		expected, err := canonicaljson.Marshal(anchor)
		if err != nil {
			return err
		}
		actual, err := canonicaljson.Marshal(binding.Provenance[i])
		if err != nil {
			return err
		}
		if !bytes.Equal(expected, actual) {
			return invalid
		}
	}
	return nil
}

func (r *retention) ValidateBindingTx(ctx context.Context, tx pgx.Tx, binding SetBinding) error {
	if tx == nil {
		return errors.New("reference pack: retained binding transaction required")
	}
	return validateBinding(ctx, observingRepository(tx, r.integrity.storage), binding)
}
