// Package mutationvalue is the immutable history entry of a Links write: its
// target kind and identity, operation, and before and after values. Each side
// is the canonical map of a codec row value, so it is flat by construction.
package mutationvalue

import (
	"fmt"
	"maps"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/valuecodec"
)

// Value is one history entry. Nothing writes its sides after construction and
// the accessors return copies, so a copied Value shares nothing mutable.
type Value struct {
	targetKind    string
	targetID      string
	operationKind string
	// before and after are canonical maps, nil for an absent side.
	before map[string]any
	after  map[string]any
}

// NewRecordLink returns the entry of a record_link write. Its target is the
// link that the sides hold, and both sides must hold the same link.
func NewRecordLink(operation string, before, after *valuecodec.RecordLinkMutationValue) (Value, error) {
	var linkID uuid.UUID
	switch {
	case before != nil && after != nil && before.RecordLinkID != after.RecordLinkID:
		return Value{}, fmt.Errorf("links: record-link mutation sides hold different links")
	case after != nil:
		linkID = after.RecordLinkID
	case before != nil:
		linkID = before.RecordLinkID
	}
	return newValue(valuecodec.TargetRecordLink, linkID.String(), operation, sideMap(before), sideMap(after))
}

// NewRecordTag returns the entry of a record_tag write. targetID is the
// producer's choice of side (Core 02 REQ-02-268) and must match the canonical
// target grammar.
func NewRecordTag(operation string, targetID string, before, after *valuecodec.RecordTagMutationValue) (Value, error) {
	return newValue(valuecodec.TargetRecordTag, targetID, operation, sideMap(before), sideMap(after))
}

func newValue(targetKind string, targetID string, operation string, before, after map[string]any) (Value, error) {
	if err := validateTarget(targetKind, targetID); err != nil {
		return Value{}, err
	}
	if err := validateSides(operation, before, after); err != nil {
		return Value{}, err
	}
	return Value{targetKind: targetKind, targetID: targetID, operationKind: operation, before: before, after: after}, nil
}

func (value Value) TargetKind() string {
	return value.targetKind
}

func (value Value) TargetID() string {
	return value.targetID
}

func (value Value) OperationKind() string {
	return value.operationKind
}

// BeforeValue returns a copy of the before side as a map[string]any, or an
// untyped nil when the entry has none.
func (value Value) BeforeValue() any {
	return readSide(value.before)
}

// AfterValue returns a copy of the after side as a map[string]any, or an
// untyped nil when the entry has none.
func (value Value) AfterValue() any {
	return readSide(value.after)
}

func readSide(side map[string]any) any {
	if side == nil {
		return nil
	}
	return maps.Clone(side)
}

func sideMap[T interface{ Map() map[string]any }](side *T) map[string]any {
	if side == nil {
		return nil
	}
	return (*side).Map()
}

func validateTarget(kind string, id string) error {
	switch kind {
	case valuecodec.TargetRecordLink:
		parsed, err := uuid.Parse(id)
		if err != nil || parsed == uuid.Nil || parsed.String() != id {
			return fmt.Errorf("links: invalid record-link mutation target %q", id)
		}
	case valuecodec.TargetRecordTag:
		if _, _, err := valuecodec.ParseRecordTagTargetID(id); err != nil {
			return fmt.Errorf("links: invalid record-tag mutation target %q", id)
		}
	default:
		return fmt.Errorf("links: invalid mutation target kind %q", kind)
	}
	return nil
}

func validateSides(operation string, before, after map[string]any) error {
	switch operation {
	case valuecodec.OperationCreate:
		if before != nil || after == nil {
			return fmt.Errorf("links: create mutation requires only an after value")
		}
	case valuecodec.OperationPatch, valuecodec.OperationDelete:
		if before == nil || after == nil {
			return fmt.Errorf("links: %s mutation requires before and after values", operation)
		}
	default:
		return fmt.Errorf("links: invalid mutation operation %q", operation)
	}
	return nil
}
