package querypage

import (
	"slices"

	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

// ComparisonFilters projects decoded operands for SQL and cursor binding.
// Preserve the wire forms in response metadata and saved queries.
func ComparisonFilters(schemaID string, filters []viewschema.Filter) []viewschema.Filter {
	result := slices.Clone(filters)
	for i, filter := range filters {
		field, ok := viewschema.LookupField(schemaID, filter.FieldKey)
		if !ok || !viewschema.FoldsFilterOperands(filter.FieldKey, field.ReadKind) {
			continue
		}
		if value, ok := filter.Arg["value"].(string); ok {
			result[i].Arg = map[string]any{"value": fieldnorm.FoldCase(value)}
		} else if values, ok := filter.Arg["values"].([]any); ok {
			keys := slices.Clone(values)
			for j, value := range values {
				if text, ok := value.(string); ok {
					keys[j] = fieldnorm.FoldCase(text)
				}
			}
			result[i].Arg = map[string]any{"values": keys}
		}
	}
	return result
}

// FoldSQL is the database equivalent of fieldnorm.FoldCase. The Unicode
// bridge is fixed for this build. Literal constants keep expressions identical
// across predicates, ordering, and the two sides of keyset comparisons.
func FoldSQL(value sqlshape.Fragment) sqlshape.Fragment {
	// In UTF-8, matching byte and character counts prove there are no
	// non-ASCII characters to bridge. Skip the per-character translation
	// scan for these values, including long projection sort keys.
	bridged := sqlshape.Format(`CASE WHEN octet_length(%s) = char_length(%s) THEN %s ELSE translate(%s, %s, %s) END`,
		value, value, value, value, foldUpper, foldLower)
	return sqlshape.Format(`casefold((%s) COLLATE pg_catalog.pg_unicode_fast) COLLATE "C"`, bridged)
}

var foldUpper, foldLower = foldBridge()

// foldBridge is the capitals whose full case folds are new in Unicode 17,
// with the lowercase letters each folds to: U+A7CE, U+A7D2 and U+A7D4, and the
// Beria Erfe capitals U+16EA0 to U+16EB8, whose lowercase letters lie 27 code
// points on. A test folds every code point both ways and fails on any change
// to either side.
func foldBridge() (sqlshape.Fragment, sqlshape.Fragment) {
	upper := []rune{0xA7CE, 0xA7D2, 0xA7D4}
	lower := []rune{0xA7CF, 0xA7D3, 0xA7D5}
	for r := rune(0x16EA0); r <= 0x16EB8; r++ {
		upper = append(upper, r)
		lower = append(lower, r+27)
	}
	return sqlshape.Quote(string(upper)), sqlshape.Quote(string(lower))
}
