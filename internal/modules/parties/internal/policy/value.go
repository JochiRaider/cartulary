package policy

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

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
	Field   partypolicy.Field
	Present bool    // the source has a member for the field
	Text    *string // the member's text; nil for null or an absent member
}

// AdmitExact admits the field's stored text only when admission would store it
// unchanged. An absent field admits as null.
func (f StoredField) AdmitExact() (Value, bool) { return AdmitStoredExact(f.Field.FieldKey, f.Text) }

// StoredSourceError names a retained source member that is neither a string
// nor null.
type StoredSourceError struct{ FieldKey string }

func (e *StoredSourceError) Error() string {
	return "parties: stored field " + e.FieldKey + " is neither a string nor null"
}

// ReadStoredSource is the one decoder of a retained Party source. It returns
// every registry field in registry order, and fails on the first member, in
// registry order, that is neither a string nor null.
func ReadStoredSource(source map[string]any) ([]StoredField, error) {
	fields := make([]StoredField, 0, len(registryFields))
	for _, field := range registryFields {
		stored := StoredField{Field: field}
		raw, present := source[field.SourceColumn]
		stored.Present = present
		if present && raw != nil {
			text, ok := raw.(string)
			if !ok {
				return nil, &StoredSourceError{FieldKey: field.FieldKey}
			}
			stored.Text = &text
		}
		fields = append(fields, stored)
	}
	return fields, nil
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
		equality = foldASCIICase(stored)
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

	if !utf8.ValidString(raw) {
		return "", false, mutationreason.InvalidValue
	}
	// The shared string-contract rules (REQ-01-489..REQ-01-498) apply first.
	// A multiline body rejects every C0/C1 control except LF and TAB before
	// trimming, so trimming cannot hide a boundary control. A single line is
	// trimmed first, and any control left in it is rejected; interior
	// whitespace is preserved exactly. Format characters such as ZWNJ and ZWJ
	// are source data on both.
	var normalized string
	var admitted bool
	if field.StringContractID == "multiline_body_v1" {
		normalized, admitted = fieldnorm.NormalizeMultiline(raw)
	} else if strings.TrimFunc(raw, unicode.IsSpace) != "" {
		normalized, admitted = fieldnorm.NormalizeLine(raw)
	} else {
		admitted = true
	}
	if !admitted {
		return "", false, mutationreason.InvalidValue
	}
	if normalized == "" {
		return "", true, mutationreason.InvalidValue
	}
	if utf8.RuneCountInString(normalized) > field.MaxUnicodeScalars {
		return "", false, mutationreason.InvalidValue
	}

	switch field.StringContractID {
	case "email_address_v1":
		for _, character := range normalized {
			if unicode.IsSpace(character) {
				return "", false, mutationreason.InvalidEmail
			}
		}
		parts := strings.Split(normalized, "@")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return "", false, mutationreason.InvalidEmail
		}
	case "timezone_name_v1":
		if _, ok := stringcontracts.LookupTimezoneName(normalized); !ok {
			return "", false, mutationreason.InvalidTimezoneName
		}
	}
	return normalized, false, mutationreason.Reason{}
}

// foldASCIICase is the locale-independent case-insensitive representation:
// it maps only A-Z to a-z, and every other scalar compares exactly after NFC.
// The database derives the identical claim with lower(... COLLATE "C"), so the
// claim key never depends on a Unicode, Go, libc or PostgreSQL version.
func foldASCIICase(value string) string {
	return strings.Map(func(character rune) rune {
		if 'A' <= character && character <= 'Z' {
			return character + ('a' - 'A')
		}
		return character
	}, value)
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
