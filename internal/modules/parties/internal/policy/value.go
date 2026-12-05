package policy

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/JochiRaider/cartulary/internal/gen/partypolicy"
	"github.com/JochiRaider/cartulary/internal/gen/stringcontracts"
)

type Error struct {
	ReasonCode string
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

func FieldKeys() []string { return partypolicy.FieldKeys() }

func LookupField(fieldKey string) (partypolicy.Field, bool) {
	return partypolicy.LookupField(fieldKey)
}

// Fields returns the generated registry's fields in registry order. It is the
// only list of Party fields, source columns, requiredness and enum values:
// every Go-side field list derives from it, and each SQL statement that names
// Party columns is pinned to it by a drift test.
func Fields() []partypolicy.Field {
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
		return Value{}, &Error{ReasonCode: "unsupported_field_key"}
	}
	if raw == nil {
		if field.Clearable {
			return nullValue(fieldKey), nil
		}
		return Value{}, &Error{ReasonCode: "field_not_nullable"}
	}

	stored, reason := normalize(field, *raw)
	if reason != "" {
		if reason == "normalized_empty" && field.Clearable {
			return nullValue(fieldKey), nil
		}
		if reason == "normalized_empty" && field.Required {
			reason = "field_required"
		}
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

// AdmitStored verifies a stored or portable Party representation and returns
// the same immutable value used for request admission. Callers that require
// canonical storage can compare the returned StoredValue with their input.
func AdmitStored(fieldKey string, stored *string) (Value, *Error) {
	return Admit(fieldKey, stored)
}

// AdmitStoredExact admits a stored or portable representation only when
// admission would not change it, including an optional empty string that
// would become null. It never rewrites history.
func AdmitStoredExact(fieldKey string, raw *string) (Value, bool) {
	admitted, err := AdmitStored(fieldKey, raw)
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

func normalize(field partypolicy.Field, raw string) (string, string) {
	if len(field.EnumValues) > 0 {
		if slices.Contains(field.EnumValues, raw) {
			return raw, ""
		}
		return "", "invalid_enum_value"
	}

	var normalized string
	if field.StringContractID == "multiline_body_v1" {
		normalized = norm.NFC.String(raw)
		normalized = strings.ReplaceAll(normalized, "\r\n", "\n")
		normalized = strings.ReplaceAll(normalized, "\r", "\n")
		normalized = strings.TrimFunc(normalized, unicode.IsSpace)
	} else {
		// Single-line contracts preserve interior whitespace exactly, so an
		// interior control is rejected below instead of being rewritten.
		normalized = norm.NFC.String(strings.TrimFunc(raw, unicode.IsSpace))
	}
	if normalized == "" {
		return "", "normalized_empty"
	}
	if !utf8.ValidString(normalized) {
		return "", "invalid_utf8"
	}
	for _, character := range normalized {
		if field.StringContractID == "multiline_body_v1" && (character == '\n' || character == '\t') {
			continue
		}
		// The string contracts reject C0/C1 controls only. Format characters
		// such as ZWNJ and ZWJ are source data (REQ-01-489..REQ-01-498).
		if unicode.Is(unicode.Cc, character) {
			return "", "control_character_not_allowed"
		}
	}
	if utf8.RuneCountInString(normalized) > field.MaxUnicodeScalars {
		return "", "max_unicode_scalars_exceeded"
	}

	switch field.StringContractID {
	case "email_address_v1":
		for _, character := range normalized {
			if unicode.IsSpace(character) {
				return "", "invalid_email_address"
			}
		}
		parts := strings.Split(normalized, "@")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return "", "invalid_email_address"
		}
	case "timezone_name_v1":
		if _, ok := stringcontracts.LookupTimezoneName(normalized); !ok {
			return "", "invalid_timezone_name"
		}
	}
	return normalized, ""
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
