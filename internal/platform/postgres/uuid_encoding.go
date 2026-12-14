package postgres

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// registerUUIDEncoding lets a connection encode a uuid.UUID parameter, alone
// or as an element of a slice or array, by copying its 16 bytes.
//
// uuid.UUID implements driver.Valuer, and pgx encodes a driver.Valuer whose
// codec does not accept its Go type by formatting the value as text and having
// the codec parse that text back: one string allocation and parse for every
// identifier sent. The wrap plan registered here runs before that fallback and
// presents the identifier as a pgtype.UUIDValuer, which the uuid codec encodes
// directly. A parameter whose codec still declines the wrapped value, such as
// a text parameter, keeps the driver.Valuer encoding, so every encoded value
// is the one pgx produced before.
func registerUUIDEncoding(types *pgtype.Map) {
	types.TryWrapEncodePlanFuncs = append([]pgtype.TryWrapEncodePlanFunc{tryWrapUUIDEncodePlan}, types.TryWrapEncodePlanFuncs...)
}

func tryWrapUUIDEncodePlan(value any) (pgtype.WrappedEncodePlanNextSetter, any, bool) {
	identifier, ok := value.(uuid.UUID)
	if !ok {
		return nil, nil, false
	}
	return &uuidEncodePlan{}, uuidValue(identifier), true
}

type uuidEncodePlan struct{ next pgtype.EncodePlan }

func (plan *uuidEncodePlan) SetNext(next pgtype.EncodePlan) { plan.next = next }

func (plan *uuidEncodePlan) Encode(value any, buf []byte) ([]byte, error) {
	return plan.next.Encode(uuidValue(value.(uuid.UUID)), buf)
}

type uuidValue uuid.UUID

func (value uuidValue) UUIDValue() (pgtype.UUID, error) {
	return pgtype.UUID{Bytes: value, Valid: true}, nil
}
