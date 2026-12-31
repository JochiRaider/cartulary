package policy

import (
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/gen/partypolicy"
	"github.com/JochiRaider/cartulary/internal/gen/stringcontracts"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
)

type Error struct {
	ReasonCode mutationreason.Reason
}

func (e *Error) Error() string { return "parties: field admission failed" }

// Value is the immutable result of applying one Party registry entry. All
// representations are calculated together so consumers cannot normalize the
// same source value differently.
type Value struct {
	fieldKey             string
	storedValue          *string
	equalityValue        *string
	exactMatchClaimValue *string
	canonicalHashValue   any
}

func (v Value) FieldKey() string { return v.fieldKey }

func (v Value) StoredValue() (string, bool) {
	return optionalString(v.storedValue)
}

func (v Value) EqualityValue() (string, bool) {
	return optionalString(v.equalityValue)
}

func (v Value) ExactMatchClaimValue() (string, bool) {
	return optionalString(v.exactMatchClaimValue)
}

func (v Value) CanonicalHashValue() any { return v.canonicalHashValue }

// RecordType is the Records type of a Party.
const RecordType = "party"

// ViewSchemaID is the Workbook view schema of the Parties surface.
const ViewSchemaID = partypolicy.ViewSchemaID

func FieldKeys() []string { return partypolicy.FieldKeys() }

func LookupField(fieldKey string) (partypolicy.Field, bool) {
	return partypolicy.LookupField(fieldKey)
}

// Fields returns the generated registry's fields in registry order. It is the
// only list of Party fields, source columns, requiredness and enum values:
// every Go-side field list derives from it, and each SQL statement that names
// Party columns is pinned to it by a drift test.
func Fields() []partypolicy.Field { return slices.Clone(registryFields) }

// registryFields is built once, so a generated registry that omits a field
// fails at start-up instead of on a request.
var registryFields = func() []partypolicy.Field {
	keys := partypolicy.FieldKeys()
	fields := make([]partypolicy.Field, 0, len(keys))
	for _, fieldKey := range keys {
		field, ok := partypolicy.LookupField(fieldKey)
		if !ok {
			panic("parties policy: generated registry omits field " + fieldKey)
		}
		fields = append(fields, field)
	}
	return fields
}()

// StoredField is one registry field of a retained Party source, such as a
// revision snapshot, a rollback value or a bundle row, whose members are keyed
// by source column.
type StoredField struct {
	Field partypolicy.Field
	Text  *string // the member's text; nil for null
}

// StoredSourceError names a retained source member that is missing, is
// neither a string nor null, or holds a value that admission would not store.
type StoredSourceError struct{ FieldKey string }

func (e *StoredSourceError) Error() string {
	return "parties: stored field " + e.FieldKey + " is not a value the field stores"
}

// ReadStoredSource is the one decoder of a retained Party source. It returns
// every registry field in registry order, and fails on the first member, in
// registry order, that is missing or is neither a string nor null.
func ReadStoredSource(source map[string]any) ([]StoredField, error) {
	fields := make([]StoredField, 0, len(registryFields))
	for _, field := range registryFields {
		stored := StoredField{Field: field}
		raw, present := source[field.SourceColumn]
		text, isText := raw.(string)
		if !present || (raw != nil && !isText) {
			return nil, &StoredSourceError{FieldKey: field.FieldKey}
		}
		if isText {
			stored.Text = &text
		}
		fields = append(fields, stored)
	}
	return fields, nil
}

// AdmitStoredSource admits a complete retained Party source: every registry
// field is a member of it and holds, null included, exactly the value that
// admission would store. The values are keyed by field.
func AdmitStoredSource(source map[string]any) (map[string]Value, error) {
	fields, err := ReadStoredSource(source)
	if err != nil {
		return nil, err
	}
	values := make(map[string]Value, len(fields))
	for _, field := range fields {
		value, exact := AdmitStoredExact(field.Field.FieldKey, field.Text)
		if !exact {
			return nil, &StoredSourceError{FieldKey: field.Field.FieldKey}
		}
		values[field.Field.FieldKey] = value
	}
	return values, nil
}

// SourceColumns returns each registry field's parties column in registry order.
func SourceColumns() []string {
	fields := Fields()
	columns := make([]string, 0, len(fields))
	for _, field := range fields {
		columns = append(columns, field.SourceColumn)
	}
	return columns
}

// ClaimField binds one registry field to its exact-match claim role. The role
// is the database claim key kind of REQ-02-271.
type ClaimField struct {
	FieldKey string
	KeyKind  string
}

// ClaimFields lists the registry's claim-bearing fields in field-key order.
// Locking, matching, refresh and safe conflict reporting derive from it.
func ClaimFields() []ClaimField {
	fields := make([]ClaimField, 0, 2)
	for _, fieldKey := range partypolicy.FieldKeys() {
		field, ok := partypolicy.LookupField(fieldKey)
		if ok && field.ClaimRole != "" {
			fields = append(fields, ClaimField{FieldKey: fieldKey, KeyKind: field.ClaimRole})
		}
	}
	slices.SortFunc(fields, func(left, right ClaimField) int {
		return strings.Compare(left.FieldKey, right.FieldKey)
	})
	return fields
}

// Admit applies the sole Party field registry. A nil raw value represents JSON
// null. Optional normalized-empty strings produce the same authoritative-null
// result; required fields reject both forms.
func Admit(fieldKey string, raw *string) (Value, *Error) {
	field, ok := partypolicy.LookupField(fieldKey)
	if !ok {
		return Value{}, &Error{ReasonCode: mutationreason.UnsupportedFieldKey}
	}
	if raw == nil {
		if field.Clearable {
			return nullValue(fieldKey), nil
		}
		return Value{}, &Error{ReasonCode: mutationreason.FieldNotNullable}
	}

	stored, empty, reason := normalize(field, *raw)
	if empty && field.Clearable {
		return nullValue(fieldKey), nil
	}
	if !reason.IsZero() {
		return Value{}, &Error{ReasonCode: reason}
	}

	equality := stored
	if field.EqualityPosture == "locale_independent_case_insensitive" {
		equality = fieldnorm.EmailAddressKey(stored)
	}
	value := Value{
		fieldKey:           fieldKey,
		storedValue:        stringPointer(stored),
		equalityValue:      stringPointer(equality),
		canonicalHashValue: stored,
	}
	if field.ClaimRole != "" {
		claim := equality
		value.exactMatchClaimValue = stringPointer(claim)
	}
	if field.CanonicalHashPosture == "equality_value_or_null" {
		value.canonicalHashValue = equality
	}
	return value, nil
}

// AdmitStoredExact admits a stored or portable representation only when
// admission would not change it, including an optional empty string that
// would become null. It never rewrites history.
func AdmitStoredExact(fieldKey string, raw *string) (Value, bool) {
	admitted, err := Admit(fieldKey, raw)
	if err != nil {
		return Value{}, false
	}
	stored, present := admitted.StoredValue()
	if raw == nil {
		return admitted, !present
	}
	return admitted, present && stored == *raw
}

// IsStoredExact reports whether AdmitStoredExact accepts raw.
func IsStoredExact(fieldKey string, raw *string) bool {
	_, exact := AdmitStoredExact(fieldKey, raw)
	return exact
}

// normalize returns the stored form of raw and the zero Reason, or the reason
// raw is inadmissible. empty reports text that the field's string contract
// admits and that is empty after normalization. It carries the reason
// invalid_value, and Admit clears a clearable field with it instead.
func normalize(field partypolicy.Field, raw string) (stored string, empty bool, reason mutationreason.Reason) {
	if len(field.EnumValues) > 0 {
		if slices.Contains(field.EnumValues, raw) {
			return raw, false, mutationreason.Reason{}
		}
		return "", false, mutationreason.InvalidValue
	}

	contract, _ := stringcontracts.LookupContract(field.StringContractID)
	normalized, outcome := fieldnorm.NormalizeContractText(contract, raw)
	switch {
	case outcome == fieldnorm.TextValue:
		return normalized, false, mutationreason.Reason{}
	case outcome == fieldnorm.TextEmpty:
		return "", true, mutationreason.InvalidValue
	case outcome == fieldnorm.TextForm && contract == stringcontracts.EmailAddressV1:
		return "", false, mutationreason.InvalidEmail
	case outcome == fieldnorm.TextForm && contract == stringcontracts.TimezoneNameV1:
		return "", false, mutationreason.InvalidTimezoneName
	default:
		return "", false, mutationreason.InvalidValue
	}
}

func nullValue(fieldKey string) Value {
	return Value{fieldKey: fieldKey, canonicalHashValue: nil}
}

func optionalString(value *string) (string, bool) {
	if value == nil {
		return "", false
	}
	return *value, true
}

func stringPointer(value string) *string { return &value }
